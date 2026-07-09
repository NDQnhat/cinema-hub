import { axiosClient } from "./axios-client";

const adaptUser = (item: any) => {
  if (!item) return null;
  const fullName = item.fullName || item.full_name || "";
  const isActive = item.isActive ?? item.is_active ?? true;
  return {
    ...item,
    id: String(item.id),
    firstName: fullName,
    lastName: "",
    fullName,
    avatarUrl: item.avatarUrl || item.avatar_url || "",
    dateOfBirth: item.dateOfBirth || item.date_of_birth || "",
    role: (item.roleId ?? item.role_id) === 1 ? "ADMIN" : "USER",
    roleId: item.roleId ?? item.role_id,
    isActive,
    isBanned: item.isBanned ?? item.is_banned ?? !isActive,
    lastLoginAt: item.lastLoginAt || item.last_login_at || "",
    createdAt: item.createdAt || item.created_at || "",
    updatedAt: item.updatedAt || item.updated_at || "",
  };
};

export const UserApis = {
  getAll: async () => {
    const res = await axiosClient.get("/admin/users");
    const list = res.data?.data || [];
    return list.map(adaptUser);
  },
  getUserById: async (uid: string | number) => {
    const res = await axiosClient.get(`/admin/users/${uid}`);
    return adaptUser(res.data?.data);
  },
  banUser: async (uid: string | number) => {
    const res = await axiosClient.put(`/admin/users/${uid}/ban`);
    return adaptUser(res.data?.data);
  },
  unbanUser: async (uid: string | number) => {
    const res = await axiosClient.put(`/admin/users/${uid}/unban`);
    return adaptUser(res.data?.data);
  },
  deleteUser: async (uid: string | number) => {
    const res = await axiosClient.delete(`/admin/users/${uid}`);
    return res.data?.data;
  },
  create: async (data: any) => {
    const payload = {
      email: data.email,
      phone: data.phone,
      password: data.password || "12345678",
      full_name: data.fullName || `${data.firstName || ""} ${data.lastName || ""}`.trim(),
      avatar_url: data.avatarUrl || "https://example.com/avatar.jpg",
      date_of_birth: data.dateOfBirth || "2000-01-01",
      gender: data.gender || "MALE",
      role_id: data.role === "ADMIN" ? 1 : 2,
      is_active: data.isActive !== false,
    };
    const res = await axiosClient.post("/admin/users", payload);
    return adaptUser(res.data?.data);
  },
  update: async (uid: string | number, data: any) => {
    const payload = {
      email: data.email,
      phone: data.phone,
      password: data.password || "newpassword",
      full_name: data.fullName || `${data.firstName || ""} ${data.lastName || ""}`.trim(),
      avatar_url: data.avatarUrl || "https://example.com/avatar.jpg",
      date_of_birth: data.dateOfBirth || "2000-01-01",
      gender: data.gender || "MALE",
      role_id: data.role === "ADMIN" ? 1 : 2,
      is_active: data.isActive !== false,
    };
    const res = await axiosClient.put(`/admin/users/${uid}`, payload);
    return adaptUser(res.data?.data);
  },
};
