import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

const adaptUser = (rawItem: unknown): ApiRecord | null => {
  if (!rawItem || typeof rawItem !== "object") return null;
  const item = asRecord(rawItem);
  const fullName = item.fullName || item.full_name || "";
  const isActive = item.isActive ?? item.is_active ?? true;
  const roleId = item.roleId ?? item.role_id;
  const normalizedRole =
    typeof item.role === "string" && item.role.trim()
      ? item.role.toUpperCase()
      : roleId === 1
        ? "ADMIN"
        : roleId === 2
          ? "STAFF"
          : "USER";
  return {
    ...item,
    id: String(item.id),
    firstName: fullName,
    lastName: "",
    fullName,
    avatarUrl: item.avatarUrl || item.avatar_url || "",
    dateOfBirth: item.dateOfBirth || item.date_of_birth || "",
    role: normalizedRole,
    roleId,
    isActive,
    isBanned: item.isBanned ?? item.is_banned ?? !isActive,
    lastLoginAt: item.lastLoginAt || item.last_login_at || "",
    createdAt: item.createdAt || item.created_at || "",
    updatedAt: item.updatedAt || item.updated_at || "",
  };
};

const roleToId = (role: unknown): number => {
  const normalized = typeof role === "string" ? role.trim().toUpperCase().replace(/^ROLE_/, "") : "";
  if (normalized === "ADMIN") return 1;
  if (normalized === "STAFF") return 2;
  return 3;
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
  create: async (data: ApiRecord) => {
    const payload: ApiRecord = {
      email: data.email,
      phone: data.phone,
      full_name: data.fullName || `${String(data.firstName || "")} ${String(data.lastName || "")}`.trim(),
      avatar_url: data.avatarUrl || undefined,
      date_of_birth: data.dateOfBirth || undefined,
      gender: data.gender || "MALE",
      role_id: roleToId(data.role),
      is_active: data.isActive !== false,
    };
    if (data.password && String(data.password).trim() !== "") {
      payload.password = data.password;
    }
    const res = await axiosClient.post("/admin/users", payload);
    return adaptUser(res.data?.data);
  },
  update: async (uid: string | number, data: ApiRecord) => {
    const payload: ApiRecord = {
      email: data.email,
      phone: data.phone,
      full_name: data.fullName || `${String(data.firstName || "")} ${String(data.lastName || "")}`.trim(),
      avatar_url: data.avatarUrl || undefined,
      date_of_birth: data.dateOfBirth || undefined,
      gender: data.gender || "MALE",
      role_id: roleToId(data.role),
      is_active: data.isActive !== false,
    };
    // Chỉ gửi password khi admin chủ động nhập mật khẩu mới
    if (data.password && String(data.password).trim() !== "") {
      payload.password = data.password;
    }
    const res = await axiosClient.put(`/admin/users/${uid}`, payload);
    return adaptUser(res.data?.data);
  },
};
