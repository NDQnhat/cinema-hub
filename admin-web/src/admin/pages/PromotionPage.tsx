import React, { useEffect, useMemo, useState } from "react";
import { Modal, Button, message } from "antd";
import {
  DeleteOutlined,
  EditOutlined,
  ExclamationCircleOutlined,
  EyeOutlined,
  SearchOutlined,
} from "@ant-design/icons";
import { Filter, Gift, PlusCircle } from "lucide-react";
import { StatCard } from "../../components/StatCard";
import { PromotionApis } from "../apis/cores/promotions.apis";
import { safeCssUrl } from "../../utils/safeCssUrl";

const { confirm } = Modal;

type DiscountType = "PERCENT" | "FIXED_AMOUNT";
type PromotionStatus = "active" | "inactive" | "upcoming" | "expired";

interface Promotion {
  id: string;
  title: string;
  tag: string;
  code: string;
  discount: string;
  discountType: DiscountType;
  discountValue: number;
  minOrderValue: number;
  maxDiscount: number | null;
  usageLimit: number | null;
  usedCount: number;
  isActive: boolean;
  date: string;
  endDate: string;
  description: string;
  imageUrl: string;
  subtitle?: string;
}

interface FormDataState {
  title: string;
  tag: string;
  code: string;
  discountType: DiscountType;
  discountValue: string;
  minOrderValue: string;
  maxDiscount: string;
  usageLimit: string;
  isActive: boolean;
  date: string;
  endDate: string;
  description: string;
  imageUrl: string;
  subtitle: string;
}

const ITEMS_PER_PAGE = 5;
const DEFAULT_IMAGE =
  "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop";

const STATUS_STYLES: Record<PromotionStatus, string> = {
  active: "bg-red-900/20 text-red-500 border border-red-500/20",
  inactive: "bg-slate-800 text-slate-400 border border-slate-700",
  upcoming: "bg-orange-900/20 text-orange-500 border border-orange-500/20",
  expired: "bg-slate-800 text-slate-400 border border-slate-700",
};

const STATUS_TEXT: Record<PromotionStatus, string> = {
  active: "Hoạt động",
  inactive: "Tạm tắt",
  upcoming: "Sắp tới",
  expired: "Đã hết",
};

const TAG_FILTER_OPTIONS = [
  "Tất cả",
  "Phần trăm",
  "Cố định",
  "Khuyến mãi",
  "Combo",
  "Đặc biệt",
  "VIP",
  "Ưu đãi",
];

const TABLE_HEADERS = [
  "Ảnh",
  "Tên khuyến mãi",
  "Mã code",
  "Giảm giá",
  "Lượt dùng",
  "Thời gian",
  "Trạng thái",
  "Hành động",
];

const emptyForm: FormDataState = {
  title: "",
  tag: "Khuyến mãi",
  code: "",
  discountType: "PERCENT",
  discountValue: "",
  minOrderValue: "0",
  maxDiscount: "",
  usageLimit: "",
  isActive: true,
  date: "",
  endDate: "",
  description: "",
  imageUrl: "",
  subtitle: "",
};

const generateCodeFromTitle = (title: string, id?: string): string => {
  const words = title
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-zA-Z\s]/g, "")
    .split(/\s+/)
    .filter(Boolean);
  const initials = words.map((word) => word.charAt(0).toUpperCase()).join("");
  const suffix = id ? id.replace(/\D/g, "") : "000";
  return `${initials || "KM"}${suffix}`;
};

const formatDate = (date: string): string =>
  date ? new Date(date).toLocaleDateString("vi-VN") : "N/A";

const formatMoney = (value: number): string => `${value.toLocaleString("vi-VN")}đ`;

const getPromotionStatus = (promotion: Promotion): PromotionStatus => {
  if (!promotion.isActive) return "inactive";

  const now = new Date();
  const start = promotion.date ? new Date(`${promotion.date}T00:00:00`) : null;
  const end = promotion.endDate ? new Date(`${promotion.endDate}T23:59:59`) : null;

  if (end && now > end) return "expired";
  if (start && now < start) return "upcoming";
  return "active";
};

import { asRecord, getErrorMessage } from "../apis/cores/types";

const mapPromotion = (rawPromo: unknown): Promotion => {
  const promo = asRecord(rawPromo);
  return {
    id: String(promo.id ?? ""),
    title: String(promo.title || promo.description || `Khuyến mãi ${String(promo.code || "")}`),
    subtitle: String(promo.subtitle || ""),
    tag: String(promo.tag || (promo.discountType === "FIXED_AMOUNT" || promo.discountType === "FIXED" ? "Cố định" : "Phần trăm")),
    code: String(promo.code || ""),
    discount: String(promo.discount || "0%"),
    discountType: (promo.discountType === "FIXED" ? "FIXED_AMOUNT" : String(promo.discountType || "PERCENT")) as Promotion["discountType"],
    discountValue: Number(promo.discountValue || 0),
    minOrderValue: Number(promo.minOrderValue || 0),
    maxDiscount: promo.maxDiscount == null ? null : Number(promo.maxDiscount),
    usageLimit: promo.usageLimit == null ? null : Number(promo.usageLimit),
    usedCount: Number(promo.usedCount || 0),
    isActive: promo.isActive !== false,
    date: String(promo.date || ""),
    endDate: String(promo.endDate || ""),
    description: String(promo.description || ""),
    imageUrl: String(promo.imageUrl || DEFAULT_IMAGE),
  };
};

const errorMessage = (error: unknown, fallback: string) =>
  getErrorMessage(error, fallback);

const PromotionPage: React.FC = () => {
  const [promotions, setPromotions] = useState<Promotion[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [tagFilter, setTagFilter] = useState("Tất cả");
  const [currentPage, setCurrentPage] = useState(1);
  const [modalType, setModalType] = useState<"" | "add" | "edit" | "view">("");
  const [selectedData, setSelectedData] = useState<Promotion | null>(null);
  const [formData, setFormData] = useState<FormDataState>(emptyForm);

  const loadPromotions = async () => {
    try {
      setLoading(true);
      const result = await PromotionApis.getPromotions(1, 100);
      setPromotions(Array.isArray(result.data) ? result.data.map(mapPromotion) : []);
    } catch (error) {
      message.error(errorMessage(error, "Không thể tải dữ liệu khuyến mãi"));
      setPromotions([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadPromotions();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => setCurrentPage(1), 0);
    return () => window.clearTimeout(timer);
  }, [search, tagFilter]);

  const filteredData = useMemo(
    () =>
      promotions
        .filter((item) => {
          const query = search.trim().toLowerCase();
          const matchesSearch =
            !query ||
            item.title.toLowerCase().includes(query) ||
            item.code.toLowerCase().includes(query);
          const matchesTag = tagFilter === "Tất cả" || item.tag === tagFilter;
          return matchesSearch && matchesTag;
        })
        .sort((a, b) => new Date(b.date || 0).getTime() - new Date(a.date || 0).getTime()),
    [promotions, search, tagFilter],
  );

  const totalPages = Math.ceil(filteredData.length / ITEMS_PER_PAGE);
  const currentData = filteredData.slice(
    (currentPage - 1) * ITEMS_PER_PAGE,
    currentPage * ITEMS_PER_PAGE,
  );

  const stats = {
    active: promotions.filter((p) => getPromotionStatus(p) === "active").length,
    upcoming: promotions.filter((p) => getPromotionStatus(p) === "upcoming").length,
    expired: promotions.filter((p) => getPromotionStatus(p) === "expired").length,
  };

  const openModal = (type: "add" | "edit" | "view", data: Promotion | null = null) => {
    setModalType(type);
    setSelectedData(data);

    if (type === "add") {
      setFormData(emptyForm);
      return;
    }

    if (type === "edit" && data) {
      setFormData({
        title: data.title,
        tag: data.tag,
        code: data.code,
        discountType: data.discountType,
        discountValue: data.discountValue == null ? "" : String(data.discountValue),
        minOrderValue: String(data.minOrderValue || 0),
        maxDiscount: data.maxDiscount == null ? "" : String(data.maxDiscount),
        usageLimit: data.usageLimit == null ? "" : String(data.usageLimit),
        isActive: data.isActive,
        date: data.date,
        endDate: data.endDate,
        description: data.description,
        imageUrl: data.imageUrl,
        subtitle: data.subtitle || "",
      });
    }
  };

  const closeModal = () => {
    setModalType("");
    setSelectedData(null);
  };

  const validateForm = () => {
    const discountValue = Number(formData.discountValue);
    const minOrderValue = Number(formData.minOrderValue || 0);
    const maxDiscount = formData.maxDiscount.trim() === "" ? null : Number(formData.maxDiscount);
    const usageLimit = formData.usageLimit === "" ? null : Number(formData.usageLimit);

    if (!formData.title.trim() || !formData.date || !formData.endDate) {
      message.warning("Vui lòng điền đầy đủ thông tin bắt buộc");
      return false;
    }
    if (!Number.isFinite(discountValue) || discountValue <= 0) {
      message.warning("Giá trị giảm giá phải lớn hơn 0");
      return false;
    }
    if (formData.discountType === "PERCENT" && discountValue > 100) {
      message.warning("Giảm theo phần trăm không được vượt quá 100%");
      return false;
    }
    if (!Number.isFinite(minOrderValue) || minOrderValue < 0) {
      message.warning("Đơn tối thiểu không được âm");
      return false;
    }
    if (maxDiscount !== null && (!Number.isFinite(maxDiscount) || maxDiscount <= 0)) {
      message.warning("Giảm tối đa phải lớn hơn 0 hoặc để trống");
      return false;
    }
    if (formData.description.trim().length > 255) {
      message.warning("Mô tả khuyến mãi tối đa 255 ký tự");
      return false;
    }
    if (new Date(formData.endDate) < new Date(formData.date)) {
      message.warning("Ngày kết thúc không được trước ngày bắt đầu");
      return false;
    }
    if (usageLimit != null && (!Number.isInteger(usageLimit) || usageLimit <= 0)) {
      message.warning("Giới hạn lượt dùng phải là số nguyên lớn hơn 0 hoặc để trống");
      return false;
    }
    return true;
  };

  const handleSubmit = async () => {
    if (loading || !validateForm()) return;

    try {
      setLoading(true);
      const code =
        formData.code.trim().toUpperCase() ||
        generateCodeFromTitle(formData.title, String(promotions.length + 1));
      const discountValue = Number(formData.discountValue);
      const promotionData = {
        title: formData.title.trim(),
        subtitle: formData.subtitle.trim(),
        tag: formData.tag || (formData.discountType === "FIXED_AMOUNT" ? "Cố định" : "Phần trăm"),
        code,
        discountType: formData.discountType,
        discountValue,
        discountPercent: formData.discountType === "PERCENT" ? discountValue : 0,
        minOrderValue: Number(formData.minOrderValue || 0),
        maxDiscount: formData.maxDiscount,
        usageLimit: formData.usageLimit,
        isActive: formData.isActive,
        date: formData.date,
        endDate: formData.endDate,
        description: formData.description.trim() || formData.title.trim(),
        imageUrl: formData.imageUrl || DEFAULT_IMAGE,
      };

      if (modalType === "add") {
        await PromotionApis.createPromotion(promotionData);
        message.success("Thêm khuyến mãi thành công");
      } else if (modalType === "edit" && selectedData) {
        await PromotionApis.updatePromotion(selectedData.id, promotionData);
        message.success("Cập nhật khuyến mãi thành công");
      }
      closeModal();
      await loadPromotions();
    } catch (error) {
      message.error(
        errorMessage(error, `Không thể ${modalType === "add" ? "thêm" : "cập nhật"} khuyến mãi`),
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
          await loadPromotions();
        } catch (error) {
          message.error(errorMessage(error, "Không thể xóa khuyến mãi"));
        } finally {
          setLoading(false);
        }
      },
    });
  };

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
          placeholder="Ví dụ: Khuyến mãi cuối tuần"
        />
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="text-slate-300 text-sm mb-2 block">Mã code</label>
          <div className="flex gap-2">
            <input
              type="text"
              value={formData.code}
              onChange={(e) => setFormData({ ...formData, code: e.target.value.toUpperCase() })}
              className="flex-1 bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white font-mono focus:outline-none focus:border-[#e50914]"
              placeholder="WEEKEND20"
            />
            <button
              type="button"
              onClick={() => {
                if (!formData.title.trim()) {
                  message.warning("Vui lòng nhập tên khuyến mãi trước");
                  return;
                }
                setFormData({
                  ...formData,
                  code: generateCodeFromTitle(formData.title, String(promotions.length + 1)),
                });
              }}
              className="bg-green-600 hover:bg-green-700 text-white px-3 py-2 rounded font-medium transition-colors whitespace-nowrap text-sm"
            >
              Tạo
            </button>
          </div>
        </div>
        <div>
          <label className="text-slate-300 text-sm mb-2 block">Nhãn</label>
          <select
            value={formData.tag}
            onChange={(e) => setFormData({ ...formData, tag: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          >
            {TAG_FILTER_OPTIONS.filter((item) => item !== "Tất cả").map((item) => (
              <option key={item} value={item}>
                {item}
              </option>
            ))}
          </select>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div>
          <label className="text-slate-300 text-sm mb-2 block">
            Loại giảm giá <span className="text-red-500">*</span>
          </label>
          <select
            value={formData.discountType}
            onChange={(e) =>
              setFormData({ ...formData, discountType: e.target.value as DiscountType })
            }
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          >
            <option value="PERCENT">Phần trăm</option>
            <option value="FIXED_AMOUNT">Số tiền cố định</option>
          </select>
        </div>
        <div>
          <label className="text-slate-300 text-sm mb-2 block">
            Giá trị giảm <span className="text-red-500">*</span>
          </label>
          <input
            type="number"
            min={0}
            max={formData.discountType === "PERCENT" ? 100 : undefined}
            value={formData.discountValue}
            onChange={(e) => setFormData({ ...formData, discountValue: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
            placeholder={formData.discountType === "PERCENT" ? "20" : "50000"}
          />
        </div>
        <div>
          <label className="text-slate-300 text-sm mb-2 block">Trạng thái</label>
          <select
            value={formData.isActive ? "true" : "false"}
            onChange={(e) => setFormData({ ...formData, isActive: e.target.value === "true" })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          >
            <option value="true">Đang bật</option>
            <option value="false">Tạm tắt</option>
          </select>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div>
          <label className="text-slate-300 text-sm mb-2 block">Đơn tối thiểu</label>
          <input
            type="number"
            min={0}
            value={formData.minOrderValue}
            onChange={(e) => setFormData({ ...formData, minOrderValue: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          />
        </div>
        <div>
          <label className="text-slate-300 text-sm mb-2 block">Giảm tối đa</label>
          <input
            type="number"
            min={0}
            value={formData.maxDiscount}
            onChange={(e) => setFormData({ ...formData, maxDiscount: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
            placeholder="Để trống nếu không giới hạn"
          />
        </div>
        <div>
          <label className="text-slate-300 text-sm mb-2 block">Giới hạn lượt dùng</label>
          <input
            type="number"
            min={0}
            value={formData.usageLimit}
            onChange={(e) => setFormData({ ...formData, usageLimit: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
            placeholder="Để trống nếu không giới hạn"
          />
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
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
            onChange={(e) => setFormData({ ...formData, endDate: e.target.value })}
            className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
          />
        </div>
      </div>

      <div>
        <label className="text-slate-300 text-sm mb-2 block">Mô tả</label>
        <textarea
          value={formData.description}
          onChange={(e) => setFormData({ ...formData, description: e.target.value })}
          rows={3}
          className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] resize-none transition-colors"
          placeholder="Nhập mô tả chi tiết về khuyến mãi..."
        />
      </div>
    </div>
  );

  return (
    <main className="flex-1 w-full max-w-7xl mx-auto px-6 py-10 flex flex-col gap-8">
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-4 border-b border-[#2a2f3a] pb-6">
        <div className="space-y-2">
          <div className="flex items-center gap-3">
            <Gift size={30} color="red" />
            <h2 className="text-3xl font-bold text-white">Quản lý khuyến mãi</h2>
          </div>
          <p className="text-slate-400 text-sm max-w-2xl pl-10">
            Quản lý các mã giảm giá, chiến dịch ưu đãi và sự kiện khuyến mãi cho hệ thống đặt vé.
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

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <StatCard title="Đang hoạt động" value={stats.active.toString()} valueColor="text-[#e50914]" icon={<Gift />} />
        <StatCard title="Sắp diễn ra" value={stats.upcoming.toString()} valueColor="text-orange-500" icon={<Filter />} />
        <StatCard title="Đã kết thúc" value={stats.expired.toString()} valueColor="text-slate-400" icon={<SearchOutlined />} />
      </div>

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
          <Filter className="absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400" size={16} />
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

      <div className="bg-[#13161c] border border-[#2a2f3a] rounded overflow-hidden shadow-sm">
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse">
            <thead className="bg-[#161920] border-b border-[#2a2f3a]">
              <tr>
                {TABLE_HEADERS.map((h) => (
                  <th key={h} className="px-6 py-4 text-xs font-semibold text-slate-400 uppercase tracking-wider">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-[#2a2f3a]">
              {loading ? (
                <tr>
                  <td colSpan={8} className="px-6 py-8 text-center text-slate-400">
                    Đang tải...
                  </td>
                </tr>
              ) : currentData.length === 0 ? (
                <tr>
                  <td colSpan={8} className="px-6 py-8 text-center text-slate-400">
                    Không có dữ liệu
                  </td>
                </tr>
              ) : (
                currentData.map((item) => {
                  const status = getPromotionStatus(item);
                  return (
                    <tr key={item.id} className="hover:bg-[#1c2029] transition-colors group">
                      <td className="px-4 py-3">
                        <div className="w-16 h-12 rounded overflow-hidden border border-[#2a2f3a]">
                          <img src={item.imageUrl || DEFAULT_IMAGE} alt={item.title} className="w-full h-full object-cover" />
                        </div>
                      </td>
                      <td className="px-6 py-4">
                        <span className="text-white font-medium group-hover:text-[#e50914]">
                          {item.title}
                        </span>
                      </td>
                      <td className="px-6 py-4">
                        <code className="px-2 py-1 bg-[#0f1115] border border-[#2a2f3a] rounded text-xs font-mono text-[#e50914] font-bold">
                          {item.code || "N/A"}
                        </code>
                      </td>
                      <td className="px-6 py-4 text-sm text-slate-300">
                        <div>{item.discount}</div>
                        <div className="text-xs text-slate-500">
                          {item.discountType === "PERCENT" ? "Phần trăm" : "Cố định"}
                          {item.maxDiscount != null ? `, tối đa ${formatMoney(item.maxDiscount)}` : ""}
                        </div>
                      </td>
                      <td className="px-6 py-4 text-sm text-slate-300">
                        {item.usedCount} / {item.usageLimit ?? "∞"}
                      </td>
                      <td className="px-6 py-4 text-xs text-slate-400 font-mono">
                        {formatDate(item.date)} - {formatDate(item.endDate)}
                      </td>
                      <td className="px-6 py-4">
                        <span className={`inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium ${STATUS_STYLES[status]}`}>
                          {STATUS_TEXT[status]}
                        </span>
                      </td>
                      <td className="px-6 py-4 text-right">
                        <div className="flex justify-center gap-3 text-slate-400">
                          <EyeOutlined className="cursor-pointer hover:text-blue-500 transition-colors text-lg" onClick={() => openModal("view", item)} />
                          <EditOutlined className="cursor-pointer hover:text-yellow-500 transition-colors text-lg" onClick={() => openModal("edit", item)} />
                          <DeleteOutlined className="cursor-pointer hover:text-[#e50914] transition-colors text-lg" onClick={() => handleDelete(item)} />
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

      {totalPages > 1 && (
        <div className="flex justify-center items-center gap-4 mt-6">
          <button
            onClick={() => setCurrentPage((p) => Math.max(p - 1, 1))}
            disabled={currentPage === 1}
            className="px-4 py-2 bg-[#1c2029] border border-[#2a2f3a] rounded text-white hover:bg-[#2a2f3a] transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Trang trước
          </button>
          <span className="text-slate-400 text-sm">
            Trang {currentPage} / {totalPages} ({filteredData.length} khuyến mãi)
          </span>
          <button
            onClick={() => setCurrentPage((p) => Math.min(p + 1, totalPages))}
            disabled={currentPage === totalPages}
            className="px-4 py-2 bg-[#1c2029] border border-[#2a2f3a] rounded text-white hover:bg-[#2a2f3a] transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Trang sau
          </button>
        </div>
      )}

      <Modal
        title={<span className="text-white">Chi tiết khuyến mãi</span>}
        open={modalType === "view" && selectedData !== null}
        onCancel={closeModal}
        footer={[<Button key="close" onClick={closeModal}>Đóng</Button>]}
        width={700}
        className="news-modal"
      >
        {selectedData && (
          <div className="space-y-4 text-white">
            <div className="w-full h-64 bg-cover bg-center rounded-lg border-2 border-[#30363d] shadow-lg" style={{ backgroundImage: safeCssUrl(selectedData.imageUrl, DEFAULT_IMAGE) }} />
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="text-slate-400 text-sm block mb-1">Tên khuyến mãi</label>
                <p className="text-white text-lg font-semibold">{selectedData.title}</p>
              </div>
              <div>
                <label className="text-slate-400 text-sm block mb-1">Mã code</label>
                <p className="text-white text-base font-mono bg-[#1c2029] p-2 rounded border border-[#30363d]">{selectedData.code || "N/A"}</p>
              </div>
              <div>
                <label className="text-slate-400 text-sm block mb-1">Giảm giá</label>
                <p className="text-white text-base font-semibold">{selectedData.discount}</p>
              </div>
              <div>
                <label className="text-slate-400 text-sm block mb-1">Lượt dùng</label>
                <p className="text-white text-base">{selectedData.usedCount} / {selectedData.usageLimit ?? "Không giới hạn"}</p>
              </div>
              <div>
                <label className="text-slate-400 text-sm block mb-1">Thời gian</label>
                <p className="text-white">{formatDate(selectedData.date)} - {formatDate(selectedData.endDate)}</p>
              </div>
              <div>
                <label className="text-slate-400 text-sm block mb-1">Trạng thái</label>
                <span className={`inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium ${STATUS_STYLES[getPromotionStatus(selectedData)]}`}>
                  {STATUS_TEXT[getPromotionStatus(selectedData)]}
                </span>
              </div>
            </div>
            {selectedData.description && (
              <div>
                <label className="text-slate-400 text-sm block mb-2">Mô tả</label>
                <p className="text-white whitespace-pre-wrap leading-relaxed bg-[#1c2029] p-4 rounded-lg border border-[#30363d]">
                  {selectedData.description}
                </p>
              </div>
            )}
          </div>
        )}
      </Modal>

      <Modal
        title={<span className="text-white">{modalType === "add" ? "Thêm" : "Chỉnh sửa"} khuyến mãi</span>}
        open={modalType === "add" || modalType === "edit"}
        onCancel={closeModal}
        onOk={handleSubmit}
        okText={modalType === "add" ? "Thêm" : "Cập nhật"}
        cancelText="Hủy"
        confirmLoading={loading}
        width={760}
        className="news-modal"
      >
        {renderFormContent()}
      </Modal>
    </main>
  );
};

export default PromotionPage;
