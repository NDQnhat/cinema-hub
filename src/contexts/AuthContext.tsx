import React, { createContext, useContext, useState, type ReactNode } from "react";
import { AuthApis } from "../admin/apis/cores/auth.apis";
import type { User } from "../types/response_type/LoginResponseDto";

interface AuthContextType {
  user: User | null;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  updateUser: (userData: Partial<User>) => void;
  isAuthenticated: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

const clearAuthStorage = () => {
  localStorage.removeItem("accessToken");
  localStorage.removeItem("refreshToken");
  localStorage.removeItem("userData");
  localStorage.removeItem("authToken");
  localStorage.removeItem("currentRole");
};

export const AuthProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(() => {
    const token = localStorage.getItem("accessToken");
    const storedUser = localStorage.getItem("userData");

    if (!token || !storedUser) {
      return null;
    }

    try {
      return JSON.parse(storedUser);
    } catch {
      localStorage.removeItem("userData");
      return null;
    }
  });
  const [loading] = useState(false);

  const login = async (email: string, password: string) => {
    try {
      const response = await AuthApis.login({ email, password });

      if (!response?.accessToken || !response?.refreshToken || !response?.user) {
        throw new Error("Phản hồi từ server không hợp lệ");
      }

      localStorage.setItem("accessToken", response.accessToken);
      localStorage.setItem("refreshToken", response.refreshToken);
      localStorage.setItem("userData", JSON.stringify(response.user));
      localStorage.removeItem("authToken");
      localStorage.removeItem("currentRole");
      setUser(response.user);
    } catch (err) {
      console.error("Lỗi đăng nhập:", err);
      throw err;
    }
  };

  const logout = async () => {
    const refreshToken = localStorage.getItem("refreshToken") || "";

    try {
      if (refreshToken) {
        await AuthApis.logout(refreshToken);
      }
    } catch (err) {
      console.error("Lỗi API logout:", err);
    } finally {
      clearAuthStorage();
      setUser(null);
    }
  };

  const updateUser = (userData: Partial<User>) => {
    setUser((prevUser) => {
      if (!prevUser) return null;

      const nextUser = { ...prevUser, ...userData };
      localStorage.setItem("userData", JSON.stringify(nextUser));
      return nextUser;
    });
  };

  return (
    <AuthContext.Provider value={{ user, loading, login, logout, updateUser, isAuthenticated: !!user }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) throw new Error("useAuth must be used within an AuthProvider");
  return context;
};
