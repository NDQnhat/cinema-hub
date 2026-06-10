export interface User {
  id: number;
  email: string;
  fullName: string;
  avatarUrl: string | null;
  isActive: boolean;
  lastLoginAt: string;
  roleId?: number | null;
  role?: string | null;
}

export interface LoginData {
  accessToken: string;
  refreshToken: string;
  user: User;
}

export interface RefreshTokenData {
  accessToken: string;
  refreshToken: string;
  user: User;
}

export interface LoginResponse {
  success: boolean;
  message: string;
  data: LoginData;
}
