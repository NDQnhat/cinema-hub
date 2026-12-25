import type { LoginRequest } from "../../../types/request_type/LoginRequest";
import type { LoginData, RefreshTokenData } from "../../../types/response_type/LoginResponseDto";
import { axiosClient } from "./axios-client";

type RawUser = {
  id: number;
  email: string;
  phone?: string | null;
  full_name?: string;
  date_of_birth?: string | null;
  gender?: string | null;
  role_id?: number | null;
  is_active?: boolean;
  last_login_at?: string | null;
  avatar_url?: string | null;
  role?: string | null;
};

type RawAuthData = {
  access_token?: string;
  refresh_token?: string;
  user?: RawUser;
};

const normalizeUser = (user: RawUser): LoginData["user"] => ({
  id: user.id,
  email: user.email,
  fullName: user.full_name || "",
  avatarUrl: user.avatar_url || null,
  isActive: Boolean(user.is_active),
  lastLoginAt: user.last_login_at || "",
  roleId: user.role_id ?? null,
  role: user.role || null,
});

const normalizeLoginData = (data: RawAuthData): LoginData => ({
  accessToken: data.access_token || "",
  refreshToken: data.refresh_token || "",
  user: normalizeUser(data.user as RawUser),
});

type RefreshTokenResponse = {
  access_token?: string;
  refresh_token?: string;
  user?: RawUser;
};

const normalizeRefreshData = (data: RefreshTokenResponse): RefreshTokenData => ({
  accessToken: data.access_token || "",
  refreshToken: data.refresh_token || "",
  user: normalizeUser(data.user as RawUser),
});

export const AuthApis = {
  login: async (data: LoginRequest): Promise<LoginData> => {
    const res = await axiosClient.post("/auth/login", data);
    return normalizeLoginData(res.data?.data || {});
  },

  refresh: async (refreshToken: string): Promise<RefreshTokenData> => {
    const res = await axiosClient.post("/auth/refresh", { refresh_token: refreshToken });
    return normalizeRefreshData(res.data?.data);
  },

  // Logout không cần truyền refreshToken — server đọc từ HttpOnly Cookie
  logout: async () => {
    const res = await axiosClient.post("/auth/logout", {});
    return res.data?.data;
  },
};
