import axios from "axios";

const apiUrl = import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1";
const cacheBusterParam = "_t";

export const axiosClient = axios.create({
  baseURL: apiUrl,
  headers: {
    "Content-Type": "application/json",
  },
});

const clearAuthStorage = () => {
  localStorage.removeItem("accessToken");
  localStorage.removeItem("refreshToken");
  localStorage.removeItem("userData");
  localStorage.removeItem("authToken");
  localStorage.removeItem("currentRole");
};

const normalizeUser = (user: any) => ({
  id: user.id,
  email: user.email,
  fullName: user.full_name || "",
  avatarUrl: user.avatar_url || null,
  isActive: Boolean(user.is_active),
  lastLoginAt: user.last_login_at || "",
  roleId: user.role_id ?? null,
  role: user.role || null,
});

axiosClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem("accessToken");
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }

    if (config.method?.toLowerCase() === "get") {
      const headers = config.headers as any;
      headers["Cache-Control"] = "no-cache, no-store, must-revalidate";
      headers.Pragma = "no-cache";
      headers.Expires = "0";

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

    const refreshToken = localStorage.getItem("refreshToken");
    if (!refreshToken) {
      clearAuthStorage();
      if (window.location.pathname !== "/login") {
        window.location.replace("/login");
      }
      return Promise.reject(error);
    }

    originalRequest._retry = true;

    try {
      refreshRequest =
        refreshRequest ||
        axios
          .post(
            `${apiUrl}/auth/refresh`,
            { refresh_token: refreshToken },
            { headers: { "Content-Type": "application/json" } },
          )
          .then((res) => {
            const data = res.data?.data;
            const newAccessToken = data?.access_token;
            const newRefreshToken = data?.refresh_token;

            if (!newAccessToken || !newRefreshToken) {
              throw new Error("Invalid refresh token response");
            }

            localStorage.setItem("accessToken", newAccessToken);
            localStorage.setItem("refreshToken", newRefreshToken);
            if (data.user) {
              localStorage.setItem("userData", JSON.stringify(normalizeUser(data.user)));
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
      if (window.location.pathname !== "/login") {
        window.location.replace("/login");
      }
      return Promise.reject(refreshError);
    }
  },
);
