const fakePromotions = [
  { id: "pr1", title: "Giảm 20% vé cuối tuần", subtitle: "Áp dụng cho tất cả các suất chiếu", tag: "Khuyến mãi", code: "WKND20", discount: "20%", discountPercent: 20, date: "2025-05-01", endDate: "2025-06-30", description: "Giảm 20% cho tất cả các vé xem phim vào cuối tuần.", imageUrl: "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop" },
  { id: "pr2", title: "Combo đôi chỉ 150k", subtitle: "2 vé + 2 nước + 1 bắp", tag: "Combo", code: "CB150", discount: "150,000đ", discountPercent: 25, date: "2025-05-01", endDate: "2025-07-31", description: "Combo đôi bao gồm 2 vé xem phim, 2 nước và 1 bắp rang.", imageUrl: "https://images.unsplash.com/photo-1515634928627-2a4e0dae3ddf?w=800&h=600&fit=crop" },
  { id: "pr3", title: "Sinh nhật VIP", subtitle: "Ưu đãi đặc biệt cho ngày sinh nhật", tag: "VIP", code: "BDAY", discount: "50%", discountPercent: 50, date: "2025-06-01", endDate: "2025-08-31", description: "Giảm 50% vé xem phim trong ngày sinh nhật của bạn.", imageUrl: "https://images.unsplash.com/photo-1467810563316-b5476525c0f9?w=800&h=600&fit=crop" },
  { id: "pr4", title: "Mua 1 tặng 1", subtitle: "Các suất chiếu trước 12h", tag: "Đặc biệt", code: "1+1", discount: "100%", discountPercent: 100, date: "2025-04-01", endDate: "2025-05-15", description: "Mua 1 vé tặng 1 vé cho các suất chiếu trước 12h trưa.", imageUrl: "https://images.unsplash.com/photo-1536440136628-849c177e76a1?w=800&h=600&fit=crop" },
  { id: "pr5", title: "Gia đình vui vẻ", subtitle: "Giảm giá cho nhóm 4 người", tag: "Gia đình", code: "FAM4", discount: "15%", discountPercent: 15, date: "2025-05-15", endDate: "2025-06-15", description: "Giảm 15% cho nhóm 4 người khi mua vé cùng lúc.", imageUrl: "https://images.unsplash.com/photo-1608889175123-8ee0f3a3c7b2?w=800&h=600&fit=crop" },
  { id: "pr6", title: "Trẻ em - Ưu đãi đặc biệt", subtitle: "Giảm giá cho khán giả nhí", tag: "Trẻ em", code: "KID10", discount: "10%", discountPercent: 10, date: "2025-03-01", endDate: "2025-04-30", description: "Giảm 10% cho khán giả dưới 12 tuổi.", imageUrl: "https://images.unsplash.com/photo-1586892478025-2b5472317f22?w=800&h=600&fit=crop" },
];

export const PromotionApis = {
  getPromotions: async (page = 1, limit = 100) => ({ data: fakePromotions, total: fakePromotions.length }),
  createPromotion: async (data: any) => ({ id: "pr" + Date.now(), ...data }),
  updatePromotion: async (id: string, data: any) => ({ id, ...data }),
  deletePromotion: async (id: string) => ({ success: true }),
};
