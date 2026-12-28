import React, { useEffect, useMemo, useState } from "react";
import { Modal, Button, message, Switch } from "antd";
import {
  DeleteOutlined,
  EditOutlined,
  ExclamationCircleOutlined,
  InboxOutlined,
  PlusOutlined,
  SearchOutlined,
} from "@ant-design/icons";
import { Coffee, PackageCheck, AlertTriangle, PackageX, RefreshCw } from "lucide-react";
import { StatCard } from "../../components/StatCard";
import { getErrorMessage } from "../apis/cores/types";
import {
  type AdminCombo,
  CombosApis,
  type ConcessionCategory,
} from "../apis/cores/combos.apis";

const { confirm } = Modal;

const FALLBACK_IMAGE =
  "https://images.unsplash.com/photo-1585647347483-22b66260dfff?w=400&h=400&fit=crop";

const CATEGORY_LABELS: Record<ConcessionCategory, string> = {
  COMBO: "Combo",
  POPCORN: "Bắp rang",
  DRINK: "Nước uống",
  SNACK: "Ăn vặt",
};

const CATEGORY_BADGE: Record<ConcessionCategory, string> = {
  COMBO: "bg-red-900/30 text-red-400 border-red-500/30",
  POPCORN: "bg-amber-900/30 text-amber-400 border-amber-500/30",
  DRINK: "bg-sky-900/30 text-sky-400 border-sky-500/30",
  SNACK: "bg-emerald-900/30 text-emerald-400 border-emerald-500/30",
};

const safeImageUrl = (url?: string): string => {
  if (!url) return FALLBACK_IMAGE;
  try {
    const parsed = new URL(url, window.location.origin);
    if (parsed.protocol === "http:" || parsed.protocol === "https:") {
      return parsed.toString();
    }
  } catch {
    // ignore malformed URL
  }
  return FALLBACK_IMAGE;
};

interface ComboFormState {
  name: string;
  description: string;
  price: string;
  imageUrl: string;
  category: ConcessionCategory;
  stock: string;
  isActive: boolean;
}

const INITIAL_FORM: ComboFormState = {
  name: "",
  description: "",
  price: "69000",
  imageUrl: "",
  category: "COMBO",
  stock: "50",
  isActive: true,
};

export default function CombosPage() {
  const [combos, setCombos] = useState<AdminCombo[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchQuery, setSearchQuery] = useState("");
  const [categoryFilter, setCategoryFilter] = useState<"ALL" | ConcessionCategory>("ALL");
  const [stockFilter, setStockFilter] = useState<
    "ALL" | "IN_STOCK" | "LOW_STOCK" | "OUT_OF_STOCK" | "INACTIVE"
  >("ALL");

  const [formOpen, setFormOpen] = useState(false);
  const [editingCombo, setEditingCombo] = useState<AdminCombo | null>(null);
  const [formData, setFormData] = useState<ComboFormState>(INITIAL_FORM);
  const [submitting, setSubmitting] = useState(false);

  const [stockModalCombo, setStockModalCombo] = useState<AdminCombo | null>(null);
  const [stockMode, setStockMode] = useState<"ADD" | "SET">("ADD");
  const [stockInputValue, setStockInputValue] = useState("20");
  const [stockSubmitting, setStockSubmitting] = useState(false);

  const [togglingId, setTogglingId] = useState<number | null>(null);

  const fetchCombos = async () => {
    setLoading(true);
    try {
      const list = await CombosApis.getAll();
      setCombos(list);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tải danh sách bắp nước"));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void fetchCombos();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  const stats = useMemo(() => {
    const active = combos.filter((c) => c.isActive).length;
    const lowStock = combos.filter((c) => c.stock > 0 && c.stock <= 10).length;
    const outOfStock = combos.filter((c) => c.stock === 0).length;
    return { total: combos.length, active, lowStock, outOfStock };
  }, [combos]);

  const filteredCombos = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return combos.filter((c) => {
      if (q && !c.name.toLowerCase().includes(q) && !c.description.toLowerCase().includes(q)) {
        return false;
      }
      if (categoryFilter !== "ALL" && c.category !== categoryFilter) {
        return false;
      }
      if (stockFilter === "IN_STOCK" && !(c.isActive && c.stock > 10)) return false;
      if (stockFilter === "LOW_STOCK" && !(c.stock > 0 && c.stock <= 10)) return false;
      if (stockFilter === "OUT_OF_STOCK" && c.stock !== 0) return false;
      if (stockFilter === "INACTIVE" && c.isActive) return false;
      return true;
    });
  }, [combos, searchQuery, categoryFilter, stockFilter]);

  const openCreateModal = () => {
    setEditingCombo(null);
    setFormData(INITIAL_FORM);
    setFormOpen(true);
  };

  const openEditModal = (combo: AdminCombo) => {
    setEditingCombo(combo);
    setFormData({
      name: combo.name,
      description: combo.description,
      price: String(combo.price),
      imageUrl: combo.imageUrl,
      category: combo.category,
      stock: String(combo.stock),
      isActive: combo.isActive,
    });
    setFormOpen(true);
  };

  const handleSaveCombo = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formData.name.trim()) {
      message.warning("Vui lòng nhập tên combo / sản phẩm");
      return;
    }
    const parsedPrice = Number(formData.price);
    const parsedStock = Number(formData.stock);
    if (!Number.isFinite(parsedPrice) || parsedPrice < 0) {
      message.warning("Giá bán phải lớn hơn hoặc bằng 0");
      return;
    }
    if (!Number.isInteger(parsedStock) || parsedStock < 0) {
      message.warning("Số lượng tồn kho phải là số nguyên không âm");
      return;
    }

    setSubmitting(true);
    try {
      const payload = {
        name: formData.name.trim(),
        description: formData.description.trim(),
        price: parsedPrice,
        imageUrl: formData.imageUrl.trim(),
        category: formData.category,
        stock: parsedStock,
        isActive: formData.isActive,
      };
      if (editingCombo) {
        await CombosApis.update(editingCombo.id, payload);
        message.success("Cập nhật combo thành công");
      } else {
        await CombosApis.create(payload);
        message.success("Tạo combo mới thành công");
      }
      setFormOpen(false);
      await fetchCombos();
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Lưu combo thất bại"));
    } finally {
      setSubmitting(false);
    }
  };

  const openStockModal = (combo: AdminCombo) => {
    setStockModalCombo(combo);
    setStockMode("ADD");
    setStockInputValue("20");
  };

  const handleSaveStock = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!stockModalCombo) return;
    const valNum = Number(stockInputValue);
    if (!Number.isInteger(valNum)) {
      message.warning("Vui lòng nhập số nguyên hợp lệ");
      return;
    }
    if (stockMode === "SET" && valNum < 0) {
      message.warning("Tồn kho không thể nhỏ hơn 0");
      return;
    }

    setStockSubmitting(true);
    try {
      const payload = stockMode === "SET" ? { stock: valNum } : { delta: valNum };
      await CombosApis.updateStock(stockModalCombo.id, payload);
      message.success("Cập nhật tồn kho thành công");
      setStockModalCombo(null);
      await fetchCombos();
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Cập nhật tồn kho thất bại"));
    } finally {
      setStockSubmitting(false);
    }
  };

  const handleToggleActive = async (combo: AdminCombo, checked: boolean) => {
    setTogglingId(combo.id);
    try {
      await CombosApis.update(combo.id, {
        name: combo.name,
        description: combo.description,
        price: combo.price,
        imageUrl: combo.imageUrl,
        category: combo.category,
        stock: combo.stock,
        isActive: checked,
      });
      setCombos((prev) =>
        prev.map((c) => (c.id === combo.id ? { ...c, isActive: checked } : c))
      );
      message.success(checked ? "Đã mở bán lại sản phẩm" : "Đã tạm ngừng bán sản phẩm");
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể thay đổi trạng thái"));
    } finally {
      setTogglingId(null);
    }
  };

  const handleDelete = (combo: AdminCombo) => {
    confirm({
      title: `Xóa / ngừng bán "${combo.name}"?`,
      icon: <ExclamationCircleOutlined />,
      content:
        "Nếu sản phẩm đã từng nằm trong đơn hàng của khách, hệ thống sẽ tự động chuyển sang trạng thái Ngừng bán để bảo toàn dữ liệu hóa đơn.",
      okText: "Xác nhận",
      okType: "danger",
      cancelText: "Hủy",
      onOk: async () => {
        try {
          const result = await CombosApis.remove(combo.id);
          message.success(
            result.message ||
              (result.deleted
                ? "Đã xóa combo thành công"
                : "Đã chuyển combo sang trạng thái ngừng bán")
          );
          await fetchCombos();
        } catch (err: unknown) {
          message.error(getErrorMessage(err, "Thao tác xóa thất bại"));
        }
      },
    });
  };

  const previewNextStock = useMemo(() => {
    if (!stockModalCombo) return 0;
    const num = Number(stockInputValue);
    if (!Number.isFinite(num)) return stockModalCombo.stock;
    return stockMode === "SET" ? num : stockModalCombo.stock + num;
  }, [stockModalCombo, stockMode, stockInputValue]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight">
            Quản lý Bắp Nước &amp; Tồn Kho
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            Quản lý danh mục combo, đồ ăn vặt, giá bán và nhập/xuất tồn kho theo thời gian thực.
          </p>
        </div>
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={fetchCombos}
            disabled={loading}
            className="flex items-center gap-2 rounded-lg border border-dark-100 bg-dark-200 px-3.5 py-2.5 text-sm font-medium text-gray-300 hover:bg-dark-100 hover:text-white transition"
          >
            <RefreshCw size={15} className={loading ? "animate-spin" : ""} />
            <span>Làm mới</span>
          </button>
          <button
            type="button"
            onClick={openCreateModal}
            className="flex items-center gap-2 rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white shadow-lg shadow-red-600/25 hover:bg-red-700 transition"
          >
            <PlusOutlined />
            <span>Thêm Combo mới</span>
          </button>
        </div>
      </div>

      {/* KPIs */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          title="Tổng sản phẩm"
          value={String(stats.total)}
          valueColor="text-white"
          icon={<Coffee size={22} />}
        />
        <StatCard
          title="Đang mở bán"
          value={String(stats.active)}
          valueColor="text-emerald-400"
          icon={<PackageCheck size={22} />}
        />
        <StatCard
          title="Sắp hết hàng (<= 10)"
          value={String(stats.lowStock)}
          valueColor="text-amber-400"
          icon={<AlertTriangle size={22} />}
        />
        <StatCard
          title="Hết hàng"
          value={String(stats.outOfStock)}
          valueColor="text-red-400"
          icon={<PackageX size={22} />}
        />
      </div>

      {/* Filters */}
      <div className="flex flex-wrap items-center gap-3 rounded-xl border border-dark-100 bg-[#13161c] p-4">
        <div className="relative flex-1 min-w-[220px]">
          <SearchOutlined className="absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-500" />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Tìm theo tên hoặc mô tả combo..."
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] pl-10 pr-4 py-2 text-sm text-white placeholder-gray-500 focus:border-red-500 focus:outline-none"
          />
        </div>

        <select
          value={categoryFilter}
          onChange={(e) => setCategoryFilter(e.target.value as typeof categoryFilter)}
          className="rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-gray-200 focus:border-red-500 focus:outline-none"
        >
          <option value="ALL">Tất cả danh mục</option>
          <option value="COMBO">Combo</option>
          <option value="POPCORN">Bắp rang</option>
          <option value="DRINK">Nước uống</option>
          <option value="SNACK">Ăn vặt</option>
        </select>

        <select
          value={stockFilter}
          onChange={(e) => setStockFilter(e.target.value as typeof stockFilter)}
          className="rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-gray-200 focus:border-red-500 focus:outline-none"
        >
          <option value="ALL">Mọi trạng thái kho</option>
          <option value="IN_STOCK">Còn hàng (&gt; 10)</option>
          <option value="LOW_STOCK">Sắp hết (1 - 10)</option>
          <option value="OUT_OF_STOCK">Hết hàng (0)</option>
          <option value="INACTIVE">Đang ngừng bán</option>
        </select>
      </div>

      {/* Table */}
      <div className="overflow-hidden rounded-xl border border-dark-100 bg-[#13161c]">
        {loading ? (
          <div className="flex h-64 items-center justify-center">
            <div className="h-8 w-8 animate-spin rounded-full border-2 border-red-500 border-t-transparent" />
          </div>
        ) : filteredCombos.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-16 text-center px-4">
            <Coffee className="h-12 w-12 text-gray-600 mb-3" />
            <p className="text-base font-medium text-gray-300">Chưa có sản phẩm phù hợp</p>
            <p className="text-sm text-gray-500 mt-1">
              Thử đổi bộ lọc hoặc bấm &quot;Thêm Combo mới&quot; để tạo sản phẩm.
            </p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-dark-100 bg-[#0f1115] text-xs uppercase tracking-wider text-gray-400">
                  <th className="py-3.5 px-4">Sản phẩm</th>
                  <th className="py-3.5 px-4">Danh mục</th>
                  <th className="py-3.5 px-4">Giá bán</th>
                  <th className="py-3.5 px-4">Tồn kho</th>
                  <th className="py-3.5 px-4">Trạng thái</th>
                  <th className="py-3.5 px-4 text-right">Thao tác</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-dark-100 text-sm">
                {filteredCombos.map((combo) => (
                  <tr key={combo.id} className="hover:bg-[#1a1d24]/60 transition-colors">
                    <td className="py-3.5 px-4">
                      <div className="flex items-center gap-3">
                        <img
                          src={safeImageUrl(combo.imageUrl)}
                          alt={combo.name}
                          onError={(e) => {
                            (e.currentTarget as HTMLImageElement).src = FALLBACK_IMAGE;
                          }}
                          className="h-12 w-12 rounded-lg object-cover border border-dark-100 bg-[#0f1115] shrink-0"
                        />
                        <div className="min-w-0">
                          <p className="font-semibold text-white truncate max-w-[260px]">
                            {combo.name}
                          </p>
                          <p className="text-xs text-gray-400 truncate max-w-[300px]">
                            {combo.description || "Không có mô tả"}
                          </p>
                        </div>
                      </div>
                    </td>
                    <td className="py-3.5 px-4">
                      <span
                        className={`inline-flex items-center rounded-md border px-2.5 py-0.5 text-xs font-medium ${CATEGORY_BADGE[combo.category] || CATEGORY_BADGE.COMBO}`}
                      >
                        {CATEGORY_LABELS[combo.category] || combo.category}
                      </span>
                    </td>
                    <td className="py-3.5 px-4 font-semibold text-white tabular-nums">
                      {combo.price.toLocaleString("vi-VN")}đ
                    </td>
                    <td className="py-3.5 px-4">
                      <div className="flex items-center gap-2">
                        {combo.stock === 0 ? (
                          <span className="inline-flex rounded-full bg-red-900/30 border border-red-500/30 px-2.5 py-0.5 text-xs font-semibold text-red-400">
                            Hết hàng (0)
                          </span>
                        ) : combo.stock <= 10 ? (
                          <span className="inline-flex rounded-full bg-amber-900/30 border border-amber-500/30 px-2.5 py-0.5 text-xs font-semibold text-amber-400">
                            Sắp hết ({combo.stock})
                          </span>
                        ) : (
                          <span className="inline-flex rounded-full bg-emerald-900/30 border border-emerald-500/30 px-2.5 py-0.5 text-xs font-semibold text-emerald-400">
                            Còn {combo.stock}
                          </span>
                        )}
                        <button
                          type="button"
                          onClick={() => openStockModal(combo)}
                          className="rounded border border-dark-100 bg-[#0f1115] px-2 py-1 text-xs font-medium text-gray-300 hover:border-red-500/50 hover:text-white transition"
                          title="Nhập / Điều chỉnh tồn kho"
                        >
                          <InboxOutlined className="mr-1" />
                          Kho
                        </button>
                      </div>
                    </td>
                    <td className="py-3.5 px-4">
                      <div className="flex items-center gap-2">
                        <Switch
                          size="small"
                          checked={combo.isActive}
                          loading={togglingId === combo.id}
                          onChange={(checked) => handleToggleActive(combo, checked)}
                        />
                        <span className={combo.isActive ? "text-emerald-400 text-xs" : "text-gray-500 text-xs"}>
                          {combo.isActive ? "Đang bán" : "Ngừng bán"}
                        </span>
                      </div>
                    </td>
                    <td className="py-3.5 px-4 text-right">
                      <div className="inline-flex items-center gap-2">
                        <Button
                          size="small"
                          icon={<EditOutlined />}
                          onClick={() => openEditModal(combo)}
                        >
                          Sửa
                        </Button>
                        <Button
                          size="small"
                          danger
                          icon={<DeleteOutlined />}
                          onClick={() => handleDelete(combo)}
                        />
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Create / Edit Modal */}
      <Modal
        open={formOpen}
        onCancel={() => !submitting && setFormOpen(false)}
        footer={null}
        title={editingCombo ? `Cập nhật: ${editingCombo.name}` : "Thêm Combo / Bắp nước mới"}
        destroyOnClose
      >
        <form onSubmit={handleSaveCombo} className="space-y-4 mt-4">
          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
              Tên sản phẩm *
            </label>
            <input
              type="text"
              required
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              placeholder="VD: Combo Solo Đôi"
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                Danh mục *
              </label>
              <select
                value={formData.category}
                onChange={(e) =>
                  setFormData({ ...formData, category: e.target.value as ConcessionCategory })
                }
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
              >
                <option value="COMBO">Combo</option>
                <option value="POPCORN">Bắp rang</option>
                <option value="DRINK">Nước uống</option>
                <option value="SNACK">Ăn vặt</option>
              </select>
            </div>
            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                Giá bán (VNĐ) *
              </label>
              <input
                type="number"
                min={0}
                required
                value={formData.price}
                onChange={(e) => setFormData({ ...formData, price: e.target.value })}
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                Tồn kho *
              </label>
              <input
                type="number"
                min={0}
                required
                value={formData.stock}
                onChange={(e) => setFormData({ ...formData, stock: e.target.value })}
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
              />
            </div>
            <div className="flex items-end pb-2 gap-3">
              <Switch
                checked={formData.isActive}
                onChange={(checked) => setFormData({ ...formData, isActive: checked })}
              />
              <span className="text-sm text-gray-300">
                {formData.isActive ? "Đang mở bán" : "Ngừng bán"}
              </span>
            </div>
          </div>

          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
              URL hình ảnh
            </label>
            <input
              type="url"
              value={formData.imageUrl}
              onChange={(e) => setFormData({ ...formData, imageUrl: e.target.value })}
              placeholder="https://..."
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
            />
          </div>

          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
              Mô tả chi tiết
            </label>
            <textarea
              rows={3}
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              placeholder="VD: 1 bắp lớn vị phô mai + 2 Coca size L"
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
            />
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setFormOpen(false)} disabled={submitting}>
              Hủy
            </Button>
            <Button type="primary" danger htmlType="submit" loading={submitting}>
              {editingCombo ? "Lưu thay đổi" : "Tạo sản phẩm"}
            </Button>
          </div>
        </form>
      </Modal>

      {/* Stock Adjustment Modal */}
      <Modal
        open={Boolean(stockModalCombo)}
        onCancel={() => !stockSubmitting && setStockModalCombo(null)}
        footer={null}
        title={stockModalCombo ? `Điều chỉnh kho: ${stockModalCombo.name}` : "Điều chỉnh kho"}
        destroyOnClose
      >
        {stockModalCombo && (
          <form onSubmit={handleSaveStock} className="space-y-4 mt-4">
            <div className="rounded-lg border border-dark-100 bg-[#0f1115] p-3 flex items-center justify-between text-sm">
              <span className="text-gray-400">Tồn kho hiện tại</span>
              <span className="text-lg font-bold text-white tabular-nums">
                {stockModalCombo.stock}
              </span>
            </div>

            <div className="grid grid-cols-2 gap-2">
              <button
                type="button"
                onClick={() => {
                  setStockMode("ADD");
                  setStockInputValue("20");
                }}
                className={`rounded-lg border py-2 text-sm font-medium transition ${
                  stockMode === "ADD"
                    ? "border-red-500 bg-red-600/20 text-white"
                    : "border-dark-100 bg-[#0f1115] text-gray-400"
                }`}
              >
                Nhập / Xuất (+/-)
              </button>
              <button
                type="button"
                onClick={() => {
                  setStockMode("SET");
                  setStockInputValue(String(stockModalCombo.stock));
                }}
                className={`rounded-lg border py-2 text-sm font-medium transition ${
                  stockMode === "SET"
                    ? "border-red-500 bg-red-600/20 text-white"
                    : "border-dark-100 bg-[#0f1115] text-gray-400"
                }`}
              >
                Đặt tồn kho mới
              </button>
            </div>

            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                {stockMode === "ADD"
                  ? "Số lượng thay đổi (dương để nhập kho, âm để xuất bớt)"
                  : "Số lượng tồn kho sau kiểm kê"}
              </label>
              <input
                type="number"
                required
                min={stockMode === "SET" ? 0 : undefined}
                value={stockInputValue}
                onChange={(e) => setStockInputValue(e.target.value)}
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
              />
            </div>

            <div className="rounded-lg border border-dark-100 bg-[#0f1115] p-3 flex items-center justify-between text-sm">
              <span className="text-gray-400">Tồn kho sau cập nhật</span>
              <span
                className={`text-lg font-bold tabular-nums ${
                  previewNextStock < 0
                    ? "text-red-400"
                    : previewNextStock === 0
                      ? "text-amber-400"
                      : "text-emerald-400"
                }`}
              >
                {previewNextStock}
              </span>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <Button onClick={() => setStockModalCombo(null)} disabled={stockSubmitting}>
                Hủy
              </Button>
              <Button
                type="primary"
                danger
                htmlType="submit"
                loading={stockSubmitting}
                disabled={previewNextStock < 0}
              >
                Xác nhận cập nhật
              </Button>
            </div>
          </form>
        )}
      </Modal>
    </div>
  );
}
