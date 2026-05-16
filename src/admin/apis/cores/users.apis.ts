const fakeUsers = [
  { id: "1", firstName: "Admin", lastName: "User", email: "admin@ncc.com", phone: "0123456789", role: "ADMIN", isActive: true, createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: "2", firstName: "Nguyen", lastName: "Van A", email: "nguyenvana@email.com", phone: "0987654321", role: "USER", isActive: true, createdAt: "2025-02-01", updatedAt: "2025-02-01" },
  { id: "3", firstName: "Tran", lastName: "Thi B", email: "tranthib@email.com", phone: "0912345678", role: "USER", isActive: false, createdAt: "2025-03-01", updatedAt: "2025-03-01" },
  { id: "4", firstName: "Le", lastName: "Van C", email: "levanc@email.com", phone: "0909090909", role: "USER", isActive: true, createdAt: "2025-04-01", updatedAt: "2025-04-01" },
  { id: "5", firstName: "Pham", lastName: "Thi D", email: "phamthid@email.com", phone: "0977777777", role: "USER", isActive: true, createdAt: "2025-04-15", updatedAt: "2025-04-15" },
];

export const UserApis = {
  getAll: async () => fakeUsers,
  getUserById: async (uid: string) => fakeUsers.find(u => u.id === uid) || fakeUsers[0],
  banUser: async (uid: string) => ({ success: true }),
  unbanUser: async (uid: string) => ({ success: true }),
  deleteUser: async (uid: string) => ({ success: true }),
};
