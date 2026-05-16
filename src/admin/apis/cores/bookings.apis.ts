const fakeBookings = [
  {
    id: "BK001", userId: "2", showtimeId: "st1", totalSeats: 2, totalPrice: 160000, status: "CONFIRMED", bookingCode: "NCC-001", qrCode: "", createdAt: "2025-05-10T10:00:00", updatedAt: "2025-05-10T10:00:00",
    user: { id: "2", firstName: "Nguyen", lastName: "Van A", email: "nguyenvana@email.com" },
    showtime: { id: "st1", movieId: "1", screenroomId: "sr1", startTime: "2025-05-16T09:00:00", endTime: "2025-05-16T12:00:00" },
    movie: { id: "1", title: "Avengers: Endgame", type: "2D", format: "2D" },
    screenroom: { id: "sr1", name: "Phòng 1", theaterId: "1" },
    theater: { id: "1", name: "NCC Hà Nội" },
    payment: { id: "p1", amount: 160000, status: "COMPLETED" },
  },
  {
    id: "BK002", userId: "3", showtimeId: "st2", totalSeats: 1, totalPrice: 90000, status: "PENDING", bookingCode: "NCC-002", qrCode: "", createdAt: "2025-05-11T14:00:00", updatedAt: "2025-05-11T14:00:00",
    user: { id: "3", firstName: "Tran", lastName: "Thi B", email: "tranthib@email.com" },
    showtime: { id: "st2", movieId: "2", screenroomId: "sr2", startTime: "2025-05-16T11:30:00", endTime: "2025-05-16T14:00:00" },
    movie: { id: "2", title: "The Batman", type: "2D", format: "2D" },
    screenroom: { id: "sr2", name: "Phòng 2", theaterId: "1" },
    theater: { id: "1", name: "NCC Hà Nội" },
    payment: null,
  },
  {
    id: "BK003", userId: "4", showtimeId: "st3", totalSeats: 3, totalPrice: 270000, status: "CANCELED", bookingCode: "NCC-003", qrCode: "", createdAt: "2025-05-09T08:00:00", updatedAt: "2025-05-09T08:00:00",
    user: { id: "4", firstName: "Le", lastName: "Van C", email: "levanc@email.com" },
    showtime: { id: "st3", movieId: "3", screenroomId: "sr3", startTime: "2025-05-16T14:00:00", endTime: "2025-05-16T16:30:00" },
    movie: { id: "3", title: "Spider-Man: No Way Home", type: "2D", format: "2D" },
    screenroom: { id: "sr3", name: "Phòng 3", theaterId: "2" },
    theater: { id: "2", name: "NCC Hồ Chí Minh" },
    payment: null,
  },
];

export const BookingApis = {
  getAll: async () => fakeBookings,
  getById: async (id: string) => fakeBookings.find(b => b.id === id) || fakeBookings[0],
  getByUserId: async (userId: string) => fakeBookings.filter(b => b.userId === userId),
  create: async (data: any) => ({ id: "BK" + Date.now(), ...data }),
  update: async (id: string, data: any) => ({ id, ...data }),
  delete: async (id: string) => ({ success: true }),
};
