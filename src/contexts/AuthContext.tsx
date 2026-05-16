import React, { createContext, useContext, useState, type ReactNode } from "react";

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
  logout: () => void;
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
    if (token) return fakeUser;
    return null;
  });
  const [loading] = useState(false);

  const login = async () => {
    localStorage.setItem("authToken", "fake-token");
    localStorage.setItem("currentRole", JSON.stringify("ADMIN"));
    setUser(fakeUser);
  };

  const register = async () => {};

  const logout = () => {
    localStorage.removeItem("authToken");
    localStorage.removeItem("currentRole");
    setUser(null);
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
