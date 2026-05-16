const fakeFestivals = [
  { id: "fv1", title: "Liên hoan phim châu Á 2025", description: "Liên hoan phim quốc tế thường niên", content: "Liên hoan phim châu Á là sự kiện điện ảnh lớn nhất trong năm, quy tụ nhiều bộ phim xuất sắc từ khắp nơi trên thế giới.", date: "2025-06-15", location: "NCC Hà Nội", thumbnail: "https://images.unsplash.com/photo-1536440136628-849c177e76a1?w=800&h=600&fit=crop", images: [], isVisible: true, createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: "fv2", title: "Tuần phim Hàn Quốc", description: "Các tác phẩm điện ảnh Hàn Quốc đặc sắc", content: "Tuần phim Hàn Quốc giới thiệu những bộ phim Hàn Quốc mới nhất và hay nhất.", date: "2025-07-01", location: "NCC Hồ Chí Minh", thumbnail: "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop", images: [], isVisible: true, createdAt: "2025-02-01", updatedAt: "2025-02-01" },
  { id: "fv3", title: "Triển lãm điện ảnh Việt Nam", description: "Triển lãm lịch sử điện ảnh Việt", content: "Triển lãm giới thiệu lịch sử phát triển của điện ảnh Việt Nam qua các thời kỳ.", date: "2025-05-10", location: "NCC Đà Nẵng", thumbnail: "https://images.unsplash.com/photo-1515634928627-2a4e0dae3ddf?w=800&h=600&fit=crop", images: [], isVisible: true, createdAt: "2025-03-01", updatedAt: "2025-03-01" },
];

export const FestivalApis = {
  getFestivals: async (page = 1, limit = 100) => ({ data: fakeFestivals, total: fakeFestivals.length }),
  createFestival: async (data: any) => ({ id: "fv" + Date.now(), ...data }),
  updateFestival: async (id: string, data: any) => ({ id, ...data }),
  deleteFestival: async (id: string) => ({ success: true }),
};
