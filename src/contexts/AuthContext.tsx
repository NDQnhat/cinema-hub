import React, { createContext, useContext, useState, type ReactNode } from "react";
import { AuthApis } from "../admin/apis/cores/auth.apis";

interface User {
  id: string;
  firstName: string;
  lastName: string;
  email: string;
  phone: string;
  role: string;
}

interface AuthContextType {
  user: User | null;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (data: { firstName: string; lastName: string; email: string; phone: string; password: string }) => Promise<void>;
  logout: () => Promise<void>;
  updateUser: (userData: Partial<User>) => void;
  isAuthenticated: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

const fakeUser: User = {
  id: "1",
  firstName: "Admin",
  lastName: "User",
  email: "admin@ncc.com",
  phone: "0123456789",
  role: "ADMIN",
};

export const AuthProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(() => {
    const token = localStorage.getItem("authToken");
    const storedUser = localStorage.getItem("userData");
    if (token) {
      if (storedUser) {
        try {
          return JSON.parse(storedUser);
        } catch {
          return fakeUser;
        }
      }
      return fakeUser;
    }
    return null;
  });
  const [loading] = useState(false);

  const login = async (email: string, password: string) => {
    try {
      const response = await AuthApis.login({ email, password });
      if (response && response.accessToken) {
        localStorage.setItem("authToken", response.accessToken);
        localStorage.setItem("refreshToken", response.refreshToken);
        localStorage.setItem("currentRole", JSON.stringify("ADMIN"));
        
        const nameParts = (response.user?.fullName || "").split(" ");
        const firstName = nameParts[0] || "Admin";
        const lastName = nameParts.slice(1).join(" ") || "User";
        
        const loggedUser: User = {
          id: String(response.user?.id || 1),
          firstName,
          lastName,
          email: response.user?.email || email,
          phone: "",
          role: "ADMIN",
        };
        localStorage.setItem("userData", JSON.stringify(loggedUser));
        setUser(loggedUser);
      } else {
        throw new Error("Phản hồi từ server không hợp lệ");
      }
    } catch (err) {
      console.error("Lỗi đăng nhập:", err);
      throw err;
    }
  };

  const register = async () => {};

  const logout = async () => {
    const refreshToken = localStorage.getItem("refreshToken") || "";
    try {
      if (refreshToken) {
        await AuthApis.logout(refreshToken);
      }
    } catch (err) {
      console.error("Lỗi API logout:", err);
    } finally {
      localStorage.removeItem("authToken");
      localStorage.removeItem("refreshToken");
      localStorage.removeItem("currentRole");
      localStorage.removeItem("userData");
      setUser(null);
    }
  };

  const updateUser = (userData: Partial<User>) => {
    setUser((prevUser) => {
      if (!prevUser) return null;
      return { ...prevUser, ...userData };
    });
  };

  return (
    <AuthContext.Provider value={{ user, loading, login, register, logout, updateUser, isAuthenticated: !!user }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) throw new Error("useAuth must be used within an AuthProvider");
  return context;
};
