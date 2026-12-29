import axios, { AxiosHeaders } from "axios";
import { asRecord } from "./types";

const apiUrl = import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1";
const cacheBusterParam = "_t";

export const axiosClient = axios.create({
  baseURL: apiUrl,
  timeout: 30000,
  headers: {
    "Content-Type": "application/json",
  },
  // Bật withCredentials để trình duyệt tự gửi HttpOnly Cookie (refreshToken)
  withCredentials: true,
});

const isPortalRole = (role: unknown): boolean => {
  const s = String(role ?? "").trim().toUpperCase();
  return s === "ADMIN" || s === "ROLE_ADMIN" || s === "STAFF" || s === "ROLE_STAFF";
};

let logoutEpoch = 0;

const clearAuthStorage = () => {
  logoutEpoch += 1;
  localStorage.removeItem("accessToken");
  // refreshToken KHÔNG còn trong localStorage — nằm trong HttpOnly Cookie
  localStorage.removeItem("userData");
  localStorage.removeItem("authToken");
  localStorage.removeItem("currentRole");
};

const normalizeUser = (rawUser: unknown) => {
  const user = asRecord(rawUser);
  return {
    id: user.id,
    email: user.email,
    fullName: String(user.full_name || ""),
    avatarUrl: user.avatar_url || null,
    isActive: Boolean(user.is_active),
    lastLoginAt: String(user.last_login_at || ""),
    roleId: user.role_id ?? null,
    role: user.role || null,
  };
};

axiosClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem("accessToken");
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }

    if (config.method?.toLowerCase() === "get") {
      if (config.headers instanceof AxiosHeaders) {
        config.headers.set("Cache-Control", "no-cache, no-store, must-revalidate");
        config.headers.set("Pragma", "no-cache");
        config.headers.set("Expires", "0");
      } else {
        const headers = AxiosHeaders.from(config.headers);
        headers.set("Cache-Control", "no-cache, no-store, must-revalidate");
        headers.set("Pragma", "no-cache");
        headers.set("Expires", "0");
        config.headers = headers;
      }

      if (config.params instanceof URLSearchParams) {
        const params = new URLSearchParams(config.params);
        params.set(cacheBusterParam, Date.now().toString());
        config.params = params;
      } else {
        config.params = {
          ...(config.params || {}),
          [cacheBusterParam]: Date.now(),
        };
      }
    }

    return config;
  },
  (error) => Promise.reject(error),
);

let refreshRequest: Promise<string> | null = null;

axiosClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;
    const status = error.response?.status;
    const url = originalRequest?.url || "";

    if (
      status !== 401 ||
      originalRequest?._retry ||
      url.includes("/auth/login") ||
      url.includes("/auth/refresh") ||
      url.includes("/auth/logout")
    ) {
      return Promise.reject(error);
    }

    originalRequest._retry = true;
    const epochAtStart = logoutEpoch;

    try {
      // Gửi refresh request — trình duyệt tự đính kèm HttpOnly Cookie refreshToken
      refreshRequest =
        refreshRequest ||
        axios
          .post(
            `${apiUrl}/auth/refresh`,
            {},
            { headers: { "Content-Type": "application/json" }, withCredentials: true, timeout: 15000 },
          )
          .then((res) => {
            const data = res.data?.data;
            const newAccessToken = data?.access_token;

            if (!newAccessToken) {
              throw new Error("Invalid refresh token response");
            }
            if (epochAtStart !== logoutEpoch) {
              throw new Error("Session cleared during refresh");
            }
            if (data.user) {
              const normalized = normalizeUser(data.user);
              if (!isPortalRole(normalized.role)) {
                throw new Error("Refreshed account does not have portal access");
              }
              localStorage.setItem("accessToken", newAccessToken);
              localStorage.setItem("userData", JSON.stringify(normalized));
              window.dispatchEvent(new CustomEvent("admin:auth-refreshed", { detail: normalized }));
            } else {
              localStorage.setItem("accessToken", newAccessToken);
            }

            return newAccessToken;
          })
          .finally(() => {
            refreshRequest = null;
          });

      const newAccessToken = await refreshRequest;
      originalRequest.headers.Authorization = `Bearer ${newAccessToken}`;
      return axiosClient(originalRequest);
    } catch (refreshError) {
      clearAuthStorage();
      window.dispatchEvent(new Event("admin:auth-cleared"));
      if (window.location.pathname !== "/login") {
        window.location.replace("/login");
      }
      return Promise.reject(refreshError);
    }
  },
);
