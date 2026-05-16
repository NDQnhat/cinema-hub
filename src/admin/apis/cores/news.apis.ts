const fakeNews = [
  { id: "n1", title: "Avengers: Endgame đạt doanh thu kỷ lục", content: "Bộ phim siêu anh hùng Avengers: Endgame đã chính thức vượt mốc doanh thu 2 tỷ đô la trên toàn cầu, trở thành bộ phim có doanh thu cao nhất mọi thời đại.", image: "https://images.unsplash.com/photo-1536440136628-849c177e76a1?w=800&h=600&fit=crop", createdAt: "2025-05-01", updatedAt: "2025-05-01" },
  { id: "n2", title: "Khai trương rạp chiếu phim mới tại Hà Nội", content: "NCC Cinema chính thức khai trương cơ sở mới tại khu đô thị Vinhomes Riverside với 10 phòng chiếu hiện đại, trang bị công nghệ âm thanh Dolby Atmos.", image: "https://images.unsplash.com/photo-1517604931442-7e0c8ed2963c?w=800&h=600&fit=crop", createdAt: "2025-04-28", updatedAt: "2025-04-28" },
  { id: "n3", title: "Chương trình khuyến mãi tháng 5", content: "Chào mừng tháng 5, NCC Cinema triển khai chương trình giảm giá 20% cho tất cả các suất chiếu trước 12h trưa. Áp dụng từ ngày 1/5 đến 31/5.", image: "https://images.unsplash.com/photo-1467810563316-b5476525c0f9?w=800&h=600&fit=crop", createdAt: "2025-04-30", updatedAt: "2025-04-30" },
  { id: "n4", title: "Liên hoan phim quốc tế sắp diễn ra", content: "Liên hoan phim quốc tế lần thứ 10 sẽ diễn ra tại NCC Hà Nội từ ngày 15-20/6 với sự tham gia của nhiều đạo diễn nổi tiếng.", image: "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop", createdAt: "2025-04-25", updatedAt: "2025-04-25" },
  { id: "n5", title: "Công nghệ IMAX mới nhất đã có mặt", content: "NCC Cinema tự hào giới thiệu công nghệ IMAX với Laser - mang đến trải nghiệm hình ảnh sắc nét và sống động nhất.", image: "https://images.unsplash.com/photo-1598899134733-f0e9e6f78f5b?w=800&h=600&fit=crop", createdAt: "2025-04-20", updatedAt: "2025-04-20" },
];

export const NewsApis = {
  getAllNews: async () => fakeNews,
  createNews: async (data: any) => ({ id: "n" + Date.now(), ...data }),
  updateNews: async (id: string, data: any) => ({ id, ...data }),
  deleteNews: async (id: string) => ({ success: true }),
};
