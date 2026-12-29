import axios, { AxiosError } from 'axios';
import type { AxiosInstance, InternalAxiosRequestConfig } from 'axios';
import useAuthStore from '../stores/authStore';

const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1';

const axiosClient: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
  withCredentials: true,
});

axiosClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = useAuthStore.getState().accessToken || localStorage.getItem('accessToken');
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

const PROTECTED_PATH_PREFIXES = [
  '/my-bookings',
  '/my-promotions',
  '/reviews/create',
  '/profile',
  '/notifications',
  '/membership',
  '/booking/',
  '/payment/',
];

const isProtectedPathname = (pathname: string): boolean =>
  PROTECTED_PATH_PREFIXES.some((prefix) => pathname === prefix || pathname.startsWith(prefix));

let isRefreshing = false;
let failedQueue: Array<{
  resolve: (value: unknown) => void;
  reject: (reason?: unknown) => void;
}> = [];

const processQueue = (error: AxiosError | null, token: string | null = null) => {
  failedQueue.forEach((prom) => {
    if (error) {
      prom.reject(error);
    } else {
      prom.resolve(token);
    }
  });
  failedQueue = [];
};

const isAuthBypassUrl = (url?: string): boolean => {
  if (!url) return false;
  return (
    url.includes('/auth/login') ||
    url.includes('/auth/register') ||
    url.includes('/auth/refresh') ||
    url.includes('/auth/logout') ||
    url.includes('/auth/change-password') ||
    url.includes('/auth/google') ||
    url.includes('/auth/forgot-password') ||
    url.includes('/auth/reset-password')
  );
};

axiosClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const originalRequest = error.config as (InternalAxiosRequestConfig & { _retry?: boolean }) | undefined;

    if (
      error.response?.status === 401 &&
      originalRequest &&
      !originalRequest._retry &&
      !isAuthBypassUrl(originalRequest.url) &&
      Boolean(useAuthStore.getState().accessToken || localStorage.getItem('accessToken'))
    ) {
      originalRequest._retry = true;

      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        })
          .then((token) => {
            if (originalRequest.headers) {
              originalRequest.headers.Authorization = `Bearer ${token}`;
            }
            return axiosClient(originalRequest);
          })
          .catch((err) => Promise.reject(err));
      }

      isRefreshing = true;

      try {
        const response = await axios.post(
          `${BASE_URL}/auth/refresh`,
          {},
          { withCredentials: true, timeout: 15000 }
        );
        const payload = response.data?.data || response.data;
        const accessToken = payload?.access_token ?? payload?.accessToken;
        if (!accessToken || typeof accessToken !== 'string') {
          throw new Error('Invalid refresh response');
        }
        const currentUser = useAuthStore.getState().user;
        const refreshedSub = readJwtSub(accessToken);
        if (
          currentUser?.email &&
          refreshedSub &&
          refreshedSub.toLowerCase() !== currentUser.email.toLowerCase()
        ) {
          throw new Error('Refreshed session belongs to a different account');
        }
        if (currentUser) {
          useAuthStore.getState().setAuth(currentUser, accessToken);
        } else {
          localStorage.setItem('accessToken', accessToken);
        }
        if (originalRequest.headers) {
          originalRequest.headers.Authorization = `Bearer ${accessToken}`;
        }
        processQueue(null, accessToken);
        return axiosClient(originalRequest);
      } catch (refreshError) {
        processQueue(refreshError as AxiosError, null);
        useAuthStore.getState().clearAuth();
        if (window.location.pathname !== '/login' && isProtectedPathname(window.location.pathname)) {
          window.location.href = '/login';
        }
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(error);
  }
);

const readJwtSub = (token: string): string | null => {
  try {
    const parts = token.split('.');
    if (parts.length !== 3) return null;
    const base64 = parts[1].replace(/-/g, '+').replace(/_/g, '/');
    const padded = base64.padEnd(base64.length + ((4 - (base64.length % 4)) % 4), '=');
    const json = atob(padded);
    const parsed = JSON.parse(json) as { sub?: unknown };
    return typeof parsed.sub === 'string' && parsed.sub.trim() !== '' ? parsed.sub.trim() : null;
  } catch {
    return null;
  }
};

export default axiosClient;
