const fakeGenres = [
  { id: 1, name: "Hành động", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: 2, name: "Hài hước", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: 3, name: "Tình cảm", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: 4, name: "Kinh dị", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: 5, name: "Phiêu lưu", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: 6, name: "Khoa học viễn tưởng", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: 7, name: "Hoạt hình", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: 8, name: "Tài liệu", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
];

export const GenresApis = {
  getAlls: async () => ({ genres: fakeGenres }),
};
