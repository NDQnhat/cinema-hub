import React, { useState, useEffect } from "react";
import { Modal, Button, message } from "antd";
import {
  EditOutlined,
  EyeOutlined,
  DeleteOutlined,
  SearchOutlined,
  ExclamationCircleOutlined,
} from "@ant-design/icons";
import { Filter, Gift, PlusCircle } from "lucide-react";
import { StatCard } from "../../components/StatCard";
import { PromotionApis } from "../apis/cores/promotions.apis";

const { confirm } = Modal;

interface Promotion {
  id: string;
  title: string;
  tag: string;
  code?: string;
  discount?: string;
  discountPercent?: number;
  date: string;
  endDate?: string;
  description: string;
  imageUrl: string;
  subtitle?: string;
}

interface FormDataState {
  title: string;
  tag: string;
  code: string;
  discount: string;
  date: string;
  endDate: string;
  description: string;
  imageUrl: string;
  subtitle: string;
}

// Constants
const ITEMS_PER_PAGE = 5;
const STATUS_STYLES: Record<string, string> = {
  active: "bg-red-900/20 text-red-500 border border-red-500/20",
  upcoming: "bg-orange-900/20 text-orange-500 border border-orange-500/20",
  expired: "bg-slate-800 text-slate-400 border border-slate-700",
};

const STATUS_TEXT: Record<string, string> = {
  active: "Hoạt động",
  upcoming: "Sắp tới",
  expired: "Đã hết",
};

const DISCOUNT_OPTIONS = [5, 10, 15, 20, 25, 30, 40, 50];
const TAG_FILTER_OPTIONS = [
  "Tất cả",
  "Combo",
  "Đặc biệt",
  "Khuyến mãi",
  "VIP",
  "Ưu đãi",
  "Gia đình",
  "Trẻ em",
  "Phim mới",
];
const TABLE_HEADERS = [
  "Ảnh",
  "Tên khuyến mãi",
  "Mã Code",
  "Giảm giá",
  "Thời gian",
  "Trạng thái",
  "Hành động",
];

// Utility Functions
const generateRandomDiscount = (): string => {
  const percent =
    DISCOUNT_OPTIONS[Math.floor(Math.random() * DISCOUNT_OPTIONS.length)];
  return `${percent}%`;
};

// Tạo mã code từ chữ cái đầu của mỗi từ trong title + số ngẫu nhiên
const generateCodeFromTitle = (title: string, id?: string): string => {
  const words = title
    .replace(/[^a-zA-ZÀ-ỹ\s]/g, "")
    .split(/\s+/)
    .filter(Boolean);
  const initials = words.map((word) => word.charAt(0).toUpperCase()).join("");
  const suffix = id
    ? id.replace(/\D/g, "")
    : String(Math.floor(Math.random() * 1000)).padStart(3, "0");
  return `${initials}${suffix}`;
};

const getPromotionStatus = (promotion: Promotion): string => {
  const today = new Date();
  today.setHours(0, 0, 0, 0); // Reset to start of day for accurate comparison
  const start = promotion.date ? new Date(promotion.date) : new Date();
  start.setHours(0, 0, 0, 0);
  const end = promotion.endDate
    ? new Date(promotion.endDate)
    : new Date(Date.now() + 30 * 24 * 60 * 60 * 1000);
  end.setHours(23, 59, 59, 999); // End of day

  if (today > end) return "expired";
  if (today < start) return "upcoming";
  return "active";
};

const formatDate = (date: string): string =>
  new Date(date).toLocaleDateString("vi-VN");

// Main Component
const PromotionPage: React.FC = () => {
  const [promotions, setPromotions] = useState<Promotion[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [tagFilter, setTagFilter] = useState("Tất cả");
  const [currentPage, setCurrentPage] = useState(1);
  const [modalType, setModalType] = useState<"" | "add" | "edit" | "view">("");
  const [selectedData, setSelectedData] = useState<Promotion | null>(null);
  const [formData, setFormData] = useState<FormDataState>({
    title: "",
    tag: "",
    code: "",
    discount: "",
    date: "",
    endDate: "",
    description: "",
    imageUrl: "",
    subtitle: "",
  });

  // Load data
  useEffect(() => {
    loadPromotions();
  }, []);

  // Reset pagination when search/tag filter changes
  useEffect(() => {
    setCurrentPage(1);
  }, [search, tagFilter]);

  const loadPromotions = async () => {
    try {
      setLoading(true);
      const result = await PromotionApis.getPromotions(1, 100);
      console.log("Raw API response:", result);

      // Validate data
      if (!result || !Array.isArray(result.data)) {
        console.warn("Invalid API response structure:", result);
        setPromotions([]);
        return;
      }

      // Map data to admin format - data is already transformed by API
      const mappedData: Promotion[] = result.data.map((promo) => ({
        id: promo.id,
        title: promo.title,
        subtitle: promo.subtitle || "",
        tag: promo.tag,
        code: promo.code || "",
        discount: promo.discount || "0%",
        discountPercent: promo.discountPercent || 0,
        date: promo.date,
        endDate: promo.endDate || "",
        description: promo.description,
        imageUrl: promo.imageUrl,
      }));

      console.log("Final data to display:", mappedData);
      setPromotions(mappedData);
    } catch (error) {
      message.error("Không thể tải dữ liệu khuyến mãi");
      console.error("LoadPromotions error:", error);
      setPromotions([]);
    } finally {
      setLoading(false);
    }
  };

  // Filter & paginate
  const filteredData = promotions
    .filter((item) => {
      // Filter by search text
      const title = (item.title || "").toLowerCase();
      const code = (item.code || "").toLowerCase();
      const searchLower = search.toLowerCase();
      const matchesSearch =
        title.includes(searchLower) || code.includes(searchLower);

      // Filter by tag
      const matchesTag = tagFilter === "Tất cả" || item.tag === tagFilter;

      return matchesSearch && matchesTag;
    })
    .sort((a, b) => {
      // Sort by date (newest first)
      const timeA = new Date(a.date || new Date()).getTime();
      const timeB = new Date(b.date || new Date()).getTime();
      return timeB - timeA;
    });

  const totalPages = Math.ceil(filteredData.length / ITEMS_PER_PAGE);
  const currentData = filteredData.slice(
    (currentPage - 1) * ITEMS_PER_PAGE,
    currentPage * ITEMS_PER_PAGE
  );

  // Modal handlers
  const openModal = (
    type: "add" | "edit" | "view",
    data: Promotion | null = null
  ) => {
    setModalType(type);
    setSelectedData(data);

    if (type === "add") {
      setFormData({
        title: "",
        tag: "",
        code: "",
        discount: "",
        date: "",
        endDate: "",
        description: "",
        imageUrl: "",
        subtitle: "",
      });
    } else if (type === "edit" && data) {
      setFormData({
        title: data.title || "",
        tag: data.tag || "",
        code: data.code || "",
        discount: data.discount || "",
        date: data.date || "",
        endDate: data.endDate || "",
        description: data.description || "",
        imageUrl: data.imageUrl || "",
        subtitle: data.subtitle || "",
      });
    }
  };

  const closeModal = () => {
    setModalType("");
    setSelectedData(null);
  };

  const handleSubmit = async () => {
    if (
      !formData.title ||
      !formData.discount ||
      !formData.date ||
      !formData.endDate
    ) {
      return message.warning("Vui lòng điền đầy đủ thông tin bắt buộc");
    }

    try {
      setLoading(true);

      // Parse discount percent from string
      const discountPercent = parseInt(formData.discount.replace("%", "")) || 0;

      // Generate code if not provided
      const code =
        formData.code ||
        generateCodeFromTitle(formData.title, String(promotions.length + 1));

      const promotionData = {
        title: formData.title,
        subtitle: formData.subtitle || "",
        tag: formData.tag || "Khuyến mãi",
        code: code,
        discount: formData.discount.includes("%")
          ? formData.discount
          : `${formData.discount}%`,
        discountPercent: discountPercent,
        date: formData.date,
        endDate: formData.endDate,
        description:
          formData.description ||
          `Giảm ${formData.discount} cho tất cả các suất chiếu.`,
        imageUrl:
          formData.imageUrl ||
          "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop",
      };

      if (modalType === "add") {
        await PromotionApis.createPromotion(promotionData);
        message.success("Thêm khuyến mãi thành công");
      } else if (modalType === "edit" && selectedData) {
        await PromotionApis.updatePromotion(selectedData.id, promotionData);
        message.success("Cập nhật khuyến mãi thành công");
      }
      closeModal();
      loadPromotions();
    } catch (error) {
      message.error(
        `Không thể ${modalType === "add" ? "thêm" : "cập nhật"} khuyến mãi`
      );
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = (item: Promotion) => {
    confirm({
      title: "Xác nhận xóa",
      icon: <ExclamationCircleOutlined />,
      content: `Bạn có chắc chắn muốn xóa khuyến mãi "${item.title}"?`,
      okText: "Xóa",
      okType: "danger",
      cancelText: "Hủy",
      onOk: async () => {
        try {
          setLoading(true);
          await PromotionApis.deletePromotion(item.id);
          message.success("Xóa khuyến mãi thành công");
          loadPromotions();
        } catch (error) {
          message.error("Không thể xóa khuyến mãi");
        } finally {
          setLoading(false);
        }
      },
    });
  };

  const stats = {
    active: promotions.filter((p) => getPromotionStatus(p) === "active").length,
    upcoming: promotions.filter((p) => getPromotionStatus(p) === "upcoming")
      .length,
    expired: promotions.filter((p) => getPromotionStatus(p) === "expired")
      .length,
  };

  // Render Modal Content
  const renderFormContent = () => (
    <div className="space-y-4">
      <div>
        <label className="text-slate-300 text-sm mb-2 block">
          Tên khuyến mãi <span className="text-red-500">*</span>
        </label>
        <input
          type="text"
          value={formData.title}
          onChange={(e) => setFormData({ ...formData, title: e.target.value })}
          className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          placeholder="Ví dụ: Khuyến mãi mua vé với bạn..."
        />
      </div>

      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="text-slate-300 text-sm mb-2 block">
            Nhãn (Tag)
          </label>
          <select
            value={formData.tag}
            onChange={(e) => setFormData({ ...formData, tag: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          >
            <option value="Khuyến mãi">Khuyến mãi</option>
            <option value="Combo">Combo</option>
            <option value="Đặc biệt">Đặc biệt</option>
            <option value="VIP">VIP</option>
            <option value="Ưu đãi">Ưu đãi</option>
            <option value="Gia đình">Gia đình</option>
            <option value="Trẻ em">Trẻ em</option>
            <option value="Phim mới">Phim mới</option>
          </select>
        </div>
        <div>
          <label className="text-slate-300 text-sm mb-2 block">Mã Code</label>
          <div className="flex gap-2">
            <input
              type="text"
              value={formData.code}
              onChange={(e) =>
                setFormData({ ...formData, code: e.target.value.toUpperCase() })
              }
              className="flex-1 bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white font-mono focus:outline-none focus:border-[#e50914]"
              placeholder="Ví dụ: RMBMV001..."
            />
            <button
              type="button"
              onClick={() => {
                if (!formData.title) {
                  message.warning("Vui lòng nhập tên khuyến mãi trước");
                  return;
                }
                const code = generateCodeFromTitle(
                  formData.title,
                  String(promotions.length + 1)
                );
                setFormData({ ...formData, code });
                message.success(`Mã code: ${code}`);
              }}
              className="bg-green-600 hover:bg-green-700 text-white px-3 py-2 rounded font-medium transition-colors whitespace-nowrap text-sm"
            >
              Tạo
            </button>
          </div>
        </div>
      </div>

      <div>
        <label className="text-slate-300 text-sm mb-2 block">
          Giảm giá <span className="text-red-500">*</span>
        </label>
        <div className="flex gap-2">
          <input
            type="text"
            value={formData.discount}
            onChange={(e) =>
              setFormData({ ...formData, discount: e.target.value })
            }
            className="flex-1 bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
            placeholder="Ví dụ: 20%..."
          />
          <button
            type="button"
            onClick={() => {
              const discount = generateRandomDiscount();
              setFormData({ ...formData, discount });
              message.success(`Giảm giá: ${discount}`);
            }}
            className="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded font-medium transition-colors whitespace-nowrap"
          >
            Tạo ngẫu nhiên
          </button>
        </div>
      </div>

      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="text-slate-300 text-sm mb-2 block">
            Ngày bắt đầu <span className="text-red-500">*</span>
          </label>
          <input
            type="date"
            value={formData.date}
            onChange={(e) => setFormData({ ...formData, date: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          />
        </div>
        <div>
          <label className="text-slate-300 text-sm mb-2 block">
            Ngày kết thúc <span className="text-red-500">*</span>
          </label>
          <input
            type="date"
            value={formData.endDate}
            onChange={(e) =>
              setFormData({ ...formData, endDate: e.target.value })
            }
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          />
        </div>
      </div>

      <div>
        <label className="text-slate-300 text-sm mb-2 block">Phụ đề</label>
        <input
          type="text"
          value={formData.subtitle}
          onChange={(e) =>
            setFormData({ ...formData, subtitle: e.target.value })
          }
          className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          placeholder="Nhập phụ đề ngắn..."
        />
      </div>

      <div>
        <label className="text-slate-300 text-sm mb-2 block">Mô tả</label>
        <textarea
          value={formData.description}
          onChange={(e) =>
            setFormData({ ...formData, description: e.target.value })
          }
          rows={3}
          className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] resize-none transition-colors"
          placeholder="Nhập mô tả chi tiết về khuyến mãi..."
        />
      </div>

      <div>
        <label className="text-slate-300 text-sm mb-2 block">URL ảnh</label>
        <input
          type="text"
          value={formData.imageUrl}
          onChange={(e) =>
            setFormData({ ...formData, imageUrl: e.target.value })
          }
          className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] transition-colors"
          placeholder="Nhập URL ảnh..."
        />
        {formData.imageUrl && (
          <div
            className="mt-3 w-full h-48 bg-cover bg-center rounded-lg border-2 border-[#2a2f3a] shadow-lg"
            style={{
              backgroundImage: `url(${formData.imageUrl})`,
              backgroundColor: "#1c2029",
            }}
          />
        )}
      </div>
    </div>
  );

  return (
    <main className="flex-1 w-full max-w-7xl mx-auto px-6 py-10 flex flex-col gap-8">
      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-4 border-b border-[#2a2f3a] pb-6">
        <div className="space-y-2">
          <div className="flex items-center gap-3">
            <Gift size={30} color="red" />
            <h2 className="text-3xl font-bold text-white">
              Quản lý khuyến mãi
            </h2>
          </div>
          <p className="text-slate-400 text-sm max-w-2xl pl-10">
            Quản lý các mã giảm giá, chiến dịch ưu đãi và sự kiện khuyến mãi cho
            hệ thống đặt vé.
          </p>
        </div>
        <button
          onClick={() => openModal("add")}
          className="flex items-center gap-2 bg-[#e50914] hover:bg-red-700 text-white px-5 py-2.5 rounded shadow-lg shadow-red-900/30 transition-all active:scale-95 font-medium"
        >
          <PlusCircle />
          Tạo khuyến mãi
        </button>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <StatCard
          title="Đang hoạt động"
          value={stats.active.toString()}
          valueColor="text-[#e50914]"
          icon={<Gift />}
        />
        <StatCard
          title="Sắp diễn ra"
          value={stats.upcoming.toString()}
          valueColor="text-orange-500"
          icon={<Filter />}
        />
        <StatCard
          title="Đã kết thúc"
          value={stats.expired.toString()}
          valueColor="text-slate-400"
          icon={<SearchOutlined />}
        />
      </div>

      {/* Search & Filter */}
      <div className="bg-[#13161c] border border-[#2a2f3a] rounded p-4 flex flex-col lg:flex-row gap-4">
        <div className="relative flex-1">
          <SearchOutlined className="absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400" />
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Tìm kiếm theo tên hoặc mã code..."
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-10 py-2.5 text-white placeholder-slate-400 focus:outline-none focus:border-[#e50914]"
          />
        </div>
        <div className="relative">
          <Filter
            className="absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400"
            size={16}
          />
          <select
            value={tagFilter}
            onChange={(e) => setTagFilter(e.target.value)}
            className="appearance-none bg-[#13161c] border border-[#2a2f3a] rounded pl-10 pr-8 py-2.5 text-white focus:outline-none focus:border-[#e50914] cursor-pointer"
          >
            {TAG_FILTER_OPTIONS.map((opt) => (
              <option key={opt} value={opt}>
                {opt}
              </option>
            ))}
          </select>
        </div>
      </div>

      {/* Table */}
      <div className="bg-[#13161c] border border-[#2a2f3a] rounded overflow-hidden shadow-sm">
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse">
            <thead className="bg-[#161920] border-b border-[#2a2f3a]">
              <tr>
                {TABLE_HEADERS.map((h) => (
                  <th
                    key={h}
                    className="px-6 py-4 text-xs font-semibold text-slate-400 uppercase tracking-wider"
                  >
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-[#2a2f3a]">
              {loading ? (
                <tr>
                  <td
                    colSpan={7}
                    className="px-6 py-8 text-center text-slate-400"
                  >
                    Đang tải...
                  </td>
                </tr>
              ) : currentData.length === 0 ? (
                <tr>
                  <td
                    colSpan={7}
                    className="px-6 py-8 text-center text-slate-400"
                  >
                    Không có dữ liệu
                  </td>
                </tr>
              ) : (
                currentData.map((item) => {
                  const status = getPromotionStatus(item);
                  return (
                    <tr
                      key={item.id}
                      className="hover:bg-[#1c2029] transition-colors group"
                    >
                      <td className="px-4 py-3">
                        <div className="w-16 h-12 rounded overflow-hidden border border-[#2a2f3a]">
                          <img
                            src={
                              item.imageUrl ||
                              "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop"
                            }
                            alt={item.title}
                            className="w-full h-full object-cover"
                          />
                        </div>
                      </td>
                      <td className="px-6 py-4">
                        <span className="text-white font-medium group-hover:text-[#e50914] truncate">
                          {item.title || "Khuyến mãi"}
                        </span>
                      </td>
                      <td className="px-6 py-4">
                        <code className="px-2 py-1 bg-[#0f1115] border border-[#2a2f3a] rounded text-xs font-mono text-[#e50914] font-bold">
                          {item.code || "N/A"}
                        </code>
                      </td>
                      <td className="px-6 py-4 text-sm text-slate-300">
                        {item.discount || "0%"}
                      </td>
                      <td className="px-6 py-4 text-xs text-slate-400 font-mono">
                        {formatDate(item.date || new Date().toISOString())} -{" "}
                        {formatDate(
                          item.endDate ||
                            new Date(
                              Date.now() + 30 * 24 * 60 * 60 * 1000
                            ).toISOString()
                        )}
                      </td>
                      <td className="px-6 py-4">
                        <span
                          className={`inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium ${STATUS_STYLES[status]}`}
                        >
                          {STATUS_TEXT[status]}
                        </span>
                      </td>
                      <td className="px-6 py-4 text-right">
                        <div className="flex justify-center gap-3 text-slate-400">
                          <EyeOutlined
                            className="cursor-pointer hover:text-blue-500 transition-colors text-lg"
                            onClick={() => openModal("view", item)}
                          />
                          <EditOutlined
                            className="cursor-pointer hover:text-yellow-500 transition-colors text-lg"
                            onClick={() => openModal("edit", item)}
                          />
                          <DeleteOutlined
                            className="cursor-pointer hover:text-[#e50914] transition-colors text-lg"
                            onClick={() => handleDelete(item)}
                          />
                        </div>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="flex justify-center items-center gap-4 mt-6">
          <button
            onClick={() => setCurrentPage((p) => Math.max(p - 1, 1))}
            disabled={currentPage === 1}
            className="px-4 py-2 bg-[#1c2029] border border-[#2a2f3a] rounded text-white hover:bg-[#2a2f3a] transition-colors disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-[#1c2029]"
          >
            Trang trước
          </button>
          <span className="text-slate-400 text-sm">
            Trang {currentPage} / {totalPages} ({filteredData.length} khuyến
            mãi)
          </span>
          <button
            onClick={() => setCurrentPage((p) => Math.min(p + 1, totalPages))}
            disabled={currentPage === totalPages}
            className="px-4 py-2 bg-[#1c2029] border border-[#2a2f3a] rounded text-white hover:bg-[#2a2f3a] transition-colors disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-[#1c2029]"
          >
            Trang sau
          </button>
        </div>
      )}

      {/* View Modal */}
      <Modal
        title={<span className="text-white">Chi tiết khuyến mãi</span>}
        open={modalType === "view" && selectedData !== null}
        onCancel={closeModal}
        footer={[
          <Button key="close" onClick={closeModal}>
            Đóng
          </Button>,
        ]}
        width={700}
        className="news-modal"
      >
        {selectedData && (
          <div className="space-y-4 text-white">
            {selectedData.imageUrl && (
              <div
                className="w-full h-64 bg-cover bg-center rounded-lg border-2 border-[#30363d] shadow-lg"
                style={{
                  backgroundImage: `url(${selectedData.imageUrl})`,
                  backgroundColor: "#1c2029",
                }}
              />
            )}
            <div>
              <label className="text-slate-400 text-sm block mb-1">
                Tên khuyến mãi:
              </label>
              <p className="text-white text-lg font-semibold">
                {selectedData.title || "Khuyến mãi"}
              </p>
            </div>
            <div>
              <label className="text-slate-400 text-sm block mb-1">
                Mã Code:
              </label>
              <p className="text-white text-base font-mono bg-[#1c2029] p-2 rounded border border-[#30363d]">
                {selectedData.code || "N/A"}
              </p>
            </div>
            <div>
              <label className="text-slate-400 text-sm block mb-1">
                Giảm giá:
              </label>
              <p className="text-white text-base font-semibold">
                {selectedData.discount || "0%"}
              </p>
            </div>
            {selectedData.subtitle && (
              <div>
                <label className="text-slate-400 text-sm block mb-1">
                  Phụ đề:
                </label>
                <p className="text-white bg-[#1c2029] p-2 rounded border border-[#30363d]">
                  {selectedData.subtitle}
                </p>
              </div>
            )}
            {selectedData.description && (
              <div>
                <label className="text-slate-400 text-sm block mb-2">
                  Mô tả:
                </label>
                <p className="text-white whitespace-pre-wrap leading-relaxed bg-[#1c2029] p-4 rounded-lg border border-[#30363d]">
                  {selectedData.description}
                </p>
              </div>
            )}
            <div className="grid grid-cols-2 gap-4 pt-2">
              <div>
                <label className="text-slate-400 text-sm block mb-1">
                  Ngày bắt đầu:
                </label>
                <p className="text-white font-medium">
                  {formatDate(selectedData.date || new Date().toISOString())}
                </p>
              </div>
              <div>
                <label className="text-slate-400 text-sm block mb-1">
                  Ngày kết thúc:
                </label>
                <p className="text-white font-medium">
                  {formatDate(
                    selectedData.endDate ||
                      new Date(
                        Date.now() + 30 * 24 * 60 * 60 * 1000
                      ).toISOString()
                  )}
                </p>
              </div>
            </div>
            <div>
              <label className="text-slate-400 text-sm block mb-1">
                Trạng thái:
              </label>
              <span
                className={`inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium ${
                  STATUS_STYLES[getPromotionStatus(selectedData)]
                }`}
              >
                {STATUS_TEXT[getPromotionStatus(selectedData)]}
              </span>
            </div>
          </div>
        )}
      </Modal>

      {/* Add/Edit Modal */}
      <Modal
        title={
          <span className="text-white">
            {modalType === "add" ? "Thêm" : "Chỉnh sửa"} khuyến mãi
          </span>
        }
        open={modalType === "add" || modalType === "edit"}
        onCancel={closeModal}
        onOk={handleSubmit}
        okText={modalType === "add" ? "Thêm" : "Cập nhật"}
        cancelText="Hủy"
        confirmLoading={loading}
        width={700}
        className="news-modal"
      >
        {renderFormContent()}
      </Modal>
    </main>
  );
};

export default PromotionPage;
