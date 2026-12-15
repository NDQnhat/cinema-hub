import axiosClient from '../api/axiosClient';
import axios from 'axios';
import { mapAuthResponse, mapUser, unwrapApiResponse, valueOf } from '../api/adapters';
import type { AuthResponse, LoginRequest, RegisterRequest, User } from '../types';

const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1';

const authService = {
  login: async (data: LoginRequest): Promise<AuthResponse> => {
    const res = await axiosClient.post('/auth/login', data);
    return mapAuthResponse(res.data);
  },
  loginWithGoogle: async (idToken: string): Promise<AuthResponse> => {
    const res = await axiosClient.post('/auth/google', { id_token: idToken });
    return mapAuthResponse(res.data);
  },
  register: async (data: RegisterRequest): Promise<{ message: string }> => {
    const res = await axiosClient.post('/auth/register', {
      full_name: data.fullName,
      email: data.email,
      password: data.password,
      phone: data.phone,
    });
    return { message: res.data?.message || 'Registered successfully' };
  },
  sendRegisterOtp: async (data: RegisterRequest): Promise<{ message: string }> => {
    const res = await axiosClient.post('/auth/register/send-otp', {
      full_name: data.fullName,
      email: data.email,
      password: data.password,
      phone: data.phone,
    });
    return { message: res.data?.message || 'Mã xác thực OTP đã được gửi tới email của bạn' };
  },
  verifyRegisterOtp: async (data: RegisterRequest & { otp: string }): Promise<{ message: string }> => {
    const res = await axiosClient.post('/auth/register/verify', {
      full_name: data.fullName,
      email: data.email,
      password: data.password,
      phone: data.phone,
      otp: data.otp.trim(),
    });
    return { message: res.data?.message || 'Đăng ký thành công' };
  },
  forgotPassword: async (email: string): Promise<{ message: string }> => {
    const res = await axiosClient.post('/auth/forgot-password', { email: email.trim() });
    return { message: res.data?.message || 'Mã OTP đặt lại mật khẩu đã được gửi' };
  },
  verifyResetOtp: async (email: string, otp: string): Promise<{ resetToken: string }> => {
    const res = await axiosClient.post('/auth/forgot-password/verify-otp', {
      email: email.trim(),
      otp: otp.trim(),
    });
    const payload = unwrapApiResponse<Record<string, unknown>>(res.data);
    return { resetToken: String(valueOf(payload, 'reset_token', 'resetToken') ?? '') };
  },
  resetPassword: async (data: { email: string; resetToken: string; newPassword: string }): Promise<{ message: string }> => {
    const res = await axiosClient.post('/auth/reset-password', {
      email: data.email.trim(),
      reset_token: data.resetToken,
      new_password: data.newPassword,
    });
    return { message: res.data?.message || 'Đặt lại mật khẩu thành công' };
  },
  // Logout không cần truyền refreshToken — server đọc từ HttpOnly Cookie
  logout: async (): Promise<void> => {
    try {
      await axiosClient.post('/auth/logout', {}, { withCredentials: true });
    } catch {
      // silent — vẫn xóa state local dù API lỗi
    }
  },
  // Refresh không cần truyền token — trình duyệt tự gửi cookie
  refresh: async (): Promise<{ accessToken: string }> => {
    const res = await axios.post(`${BASE_URL}/auth/refresh`, {}, { withCredentials: true });
    const payload = unwrapApiResponse<Record<string, unknown>>(res.data);
    return { accessToken: String(payload.access_token ?? payload.accessToken ?? '') };
  },
  getMe: async (): Promise<User> => {
    const res = await axiosClient.get('/auth/me');
    return mapUser(res.data);
  },
  updateProfile: async (data: { fullName: string; phone?: string }): Promise<User> => {
    const res = await axiosClient.put('/auth/me', {
      full_name: data.fullName,
      phone: data.phone,
    });
    return mapUser(res.data);
  },
};

export default authService;
