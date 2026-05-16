const fakePayments = [
  { id: "p1", bookingId: "BK001", amount: 160000, paymentMethod: "VNPAY", status: "COMPLETED", transactionId: "VNPAY-001", paymentTime: "2025-05-10T10:05:00", user: { id: "2", firstName: "Nguyen", lastName: "Van A", email: "nguyenvana@email.com" } },
  { id: "p2", bookingId: "BK002", amount: 90000, paymentMethod: "MOMO", status: "PENDING", transactionId: "MOMO-001", paymentTime: null, user: { id: "3", firstName: "Tran", lastName: "Thi B", email: "tranthib@email.com" } },
  { id: "p3", bookingId: "BK003", amount: 270000, paymentMethod: "VNPAY", status: "REFUNDED", transactionId: "VNPAY-003", paymentTime: "2025-05-09T08:10:00", user: { id: "4", firstName: "Le", lastName: "Van C", email: "levanc@email.com" } },
  { id: "p4", bookingId: "BK001", amount: 160000, paymentMethod: "VNPAY", status: "COMPLETED", transactionId: "VNPAY-004", paymentTime: "2025-05-11T09:00:00", user: { id: "2", firstName: "Nguyen", lastName: "Van A", email: "nguyenvana@email.com" } },
  { id: "p5", bookingId: "BK002", amount: 90000, paymentMethod: "MOMO", status: "COMPLETED", transactionId: "MOMO-002", paymentTime: "2025-05-12T15:30:00", user: { id: "3", firstName: "Tran", lastName: "Thi B", email: "tranthib@email.com" } },
];

export const PaymentsApis = {
  getAll: async () => {
    const sorted = [...fakePayments].sort((a, b) => {
      if (a.status === "PENDING") return -1;
      if (b.status === "PENDING") return 1;
      return 0;
    });
    return sorted;
  },
  getById: async (id: string) => fakePayments.find(p => p.id === id) || fakePayments[0],
  getByBookingId: async (bookingId: string) => fakePayments.filter(p => p.bookingId === bookingId),
  create: async (data: any) => ({ id: "p" + Date.now(), ...data }),
  update: async (id: string, data: any) => ({ id, ...data }),
  delete: async (id: string) => ({ success: true }),
};
