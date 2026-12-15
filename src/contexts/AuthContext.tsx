import React, { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { AuthApis } from "../admin/apis/cores/auth.apis";
import { axiosClient } from "../admin/apis/cores/axios-client";
import type { User } from "../types/response_type/LoginResponseDto";

interface AuthContextType {
  user: User | null;
  loading: boolean;
  isLoading: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  updateUser: (userData: Partial<User>) => void;
  isAuthenticated: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

const clearAuthStorage = () => {
  localStorage.removeItem("accessToken");
  // refreshToken KHÔNG còn trong localStorage — nằm trong HttpOnly Cookie
  localStorage.removeItem("userData");
  localStorage.removeItem("authToken");
  localStorage.removeItem("currentRole");
};

const isAdminRole = (user: User | null | undefined) => {
  if (!user) return false;
  if (user.role && ["ADMIN", "ROLE_ADMIN"].includes(user.role.toUpperCase())) return true;
  return user.roleId === 1;
};

const decodeBase64Url = (segment: string) => {
  const normalized = segment.replace(/-/g, "+").replace(/_/g, "/");
  const padding = normalized.length % 4 === 0 ? "" : "=".repeat(4 - (normalized.length % 4));
  return atob(normalized + padding);
};

const isJwtExpired = (token: string) => {
  try {
    const payload = JSON.parse(decodeBase64Url(token.split(".")[1] || ""));
    if (!payload?.exp) return false;
    return payload.exp * 1000 <= Date.now();
  } catch {
    return true;
  }
};

const readStoredUser = (): { user: User | null; needsRefresh: boolean } => {
  const token = localStorage.getItem("accessToken");
  const storedUser = localStorage.getItem("userData");

  if (!token || !storedUser) {
    return { user: null, needsRefresh: Boolean(storedUser) };
  }
  if (isJwtExpired(token)) {
    return { user: null, needsRefresh: true };
  }

  try {
    return { user: JSON.parse(storedUser), needsRefresh: false };
  } catch {
    clearAuthStorage();
    return { user: null, needsRefresh: false };
  }
};

export const AuthProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const [initialState] = useState(() => readStoredUser());
  const [user, setUser] = useState<User | null>(initialState.user);
  const [loading, setLoading] = useState<boolean>(initialState.needsRefresh);

  useEffect(() => {
    const onRefreshed = (e: Event) => {
      const detail = (e as CustomEvent<User>).detail;
      if (detail) setUser(detail);
    };
    const onCleared = () => setUser(null);
    window.addEventListener("admin:auth-refreshed", onRefreshed);
    window.addEventListener("admin:auth-cleared", onCleared);
    return () => {
      window.removeEventListener("admin:auth-refreshed", onRefreshed);
      window.removeEventListener("admin:auth-cleared", onCleared);
    };
  }, []);

  useEffect(() => {
    if (!initialState.needsRefresh) return;
    let cancelled = false;
    axiosClient
      .post("/auth/refresh", {})
      .then((res) => {
        if (cancelled) return;
        const data = res.data?.data;
        const rawUser = data?.user;
        if (!data?.access_token || !rawUser) {
          clearAuthStorage();
          setUser(null);
          return;
        }
        const normalized: User = {
          id: rawUser.id,
          email: rawUser.email,
          fullName: rawUser.full_name || "",
          avatarUrl: rawUser.avatar_url || null,
          isActive: Boolean(rawUser.is_active),
          lastLoginAt: rawUser.last_login_at || "",
          roleId: rawUser.role_id ?? null,
          role: rawUser.role || null,
        };
        if (!isAdminRole(normalized)) {
          clearAuthStorage();
          setUser(null);
          return;
        }
        localStorage.setItem("accessToken", data.access_token);
        localStorage.setItem("userData", JSON.stringify(normalized));
        setUser(normalized);
      })
      .catch(() => {
        if (!cancelled) {
          clearAuthStorage();
          setUser(null);
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [initialState.needsRefresh]);

  const login = async (email: string, password: string) => {
    const response = await AuthApis.login({ email, password });

    if (!response?.accessToken || !response?.user) {
      throw new Error("Phản hồi từ server không hợp lệ");
    }

    if (!isAdminRole(response.user)) {
      try {
        await AuthApis.logout();
      } catch {
        // ignore logout failure
      }
      clearAuthStorage();
      setUser(null);
      throw new Error("Tài khoản này không có quyền quản trị (ADMIN)");
    }

    localStorage.setItem("accessToken", response.accessToken);
    // refreshToken KHÔNG lưu vào localStorage — server ghi qua HttpOnly Set-Cookie header
    localStorage.setItem("userData", JSON.stringify(response.user));
    localStorage.removeItem("authToken");
    localStorage.removeItem("currentRole");
    setUser(response.user);
  };

  const logout = async () => {
    try {
      // Không cần truyền refreshToken — server đọc từ HttpOnly Cookie
      await AuthApis.logout();
    } catch (err) {
      console.error("Logout API failed:", err);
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
    <AuthContext.Provider
      value={{
        user,
        loading,
        isLoading: loading,
        login,
        logout,
        updateUser,
        isAuthenticated: !!user,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) throw new Error("useAuth must be used within an AuthProvider");
  return context;
};
