import React, { createContext, useContext, useState, type ReactNode } from "react";
import { AuthApis } from "../admin/apis/cores/auth.apis";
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
  localStorage.removeItem("refreshToken");
  localStorage.removeItem("userData");
  localStorage.removeItem("authToken");
  localStorage.removeItem("currentRole");
};

const isJwtExpired = (token: string) => {
  try {
    const payload = JSON.parse(atob(token.split(".")[1] || ""));
    if (!payload?.exp) return false;
    return payload.exp * 1000 <= Date.now();
  } catch {
    return true;
  }
};

const readStoredUser = (): User | null => {
  const token = localStorage.getItem("accessToken");
  const storedUser = localStorage.getItem("userData");

  if (!token || !storedUser || isJwtExpired(token)) {
    clearAuthStorage();
    return null;
  }

  try {
    return JSON.parse(storedUser);
  } catch {
    clearAuthStorage();
    return null;
  }
};

export const AuthProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(() => readStoredUser());
  const [loading] = useState(false);

  const login = async (email: string, password: string) => {
    const response = await AuthApis.login({ email, password });

    if (!response?.accessToken || !response?.refreshToken || !response?.user) {
      throw new Error("Phan hoi tu server khong hop le");
    }

    localStorage.setItem("accessToken", response.accessToken);
    localStorage.setItem("refreshToken", response.refreshToken);
    localStorage.setItem("userData", JSON.stringify(response.user));
    localStorage.removeItem("authToken");
    localStorage.removeItem("currentRole");
    setUser(response.user);
  };

  const logout = async () => {
    const refreshToken = localStorage.getItem("refreshToken") || "";

    try {
      if (refreshToken) {
        await AuthApis.logout(refreshToken);
      }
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
