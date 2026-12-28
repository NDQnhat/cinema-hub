import {
  CalendarOutlined,
  CloseOutlined,
  DeleteOutlined,
  EditOutlined,
  ExclamationCircleOutlined,
  SearchOutlined,
} from "@ant-design/icons";
import { DatePicker, message, Modal } from "antd";
import dayjs from "dayjs";
import { safeCssUrl } from "../../utils/safeCssUrl";
import {
  CalendarClock,
  Filter,
  History,
  MapPin,
  PlusCircle,
  Radio,
  Ticket,
} from "lucide-react";
import React, { useEffect, useState } from "react";
import { StatCard } from "../../components/StatCard";
import { Select } from "../../components/Select";
import { Input } from "../../components/Input";
import { FestivalApis } from "../apis/cores/festivals.apis";
import type { Festival } from "../../types/models";

type EventStatus = "ongoing" | "upcoming" | "ended";

interface EventItem extends Festival {
  status: EventStatus;
  formattedDate: string;
  isVisible?: boolean;
}

interface FestivalFormData {
  title: string;
  description: string;
  content: string;
  date: string;
  location: string;
  thumbnail: string;
  images: string[];
  isVisible: boolean;
}

const initialFormData: FestivalFormData = {
  title: "",
  description: "",
  content: "",
  date: "",
  location: "",
  thumbnail: "",
  images: [],
  isVisible: true,
};

const statusBadge: Record<EventStatus, string> = {
  ongoing: "bg-red-900/20 text-red-500 border border-red-500/20",
  upcoming: "bg-orange-900/20 text-orange-500 border border-orange-500/20",
  ended: "bg-slate-800 text-slate-400 border border-slate-700",
};

// Helper function to determine event status based on date
const getEventStatus = (dateStr: string): EventStatus => {
  const eventDate = new Date(dateStr);
  const today = new Date();
  today.setHours(0, 0, 0, 0);

  // Consider event as "ongoing" if it's within 7 days from the event date
  const eventEndDate = new Date(eventDate);
  eventEndDate.setDate(eventEndDate.getDate() + 7);

  if (today < eventDate) {
    return "upcoming";
  } else if (today >= eventDate && today <= eventEndDate) {
    return "ongoing";
  } else {
    return "ended";
  }
};

// Helper function to format date
const formatDate = (dateStr: string): string => {
  const date = new Date(dateStr);
  return date.toLocaleDateString("vi-VN", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
  });
};

const FestivalPage: React.FC = () => {
  const [events, setEvents] = useState<EventItem[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [searchTerm, setSearchTerm] = useState<string>("");
  const [filterType, setFilterType] = useState<string>("Tất cả loại");
  const [filterStatus, setFilterStatus] = useState<string>("Tất cả trạng thái");
  const [filterDate, setFilterDate] = useState<dayjs.Dayjs | null>(null);
  const [stats, setStats] = useState({
    ongoing: 0,
    upcoming: 0,
    ended: 0,
  });

  // Modal states
  const [isModalOpen, setIsModalOpen] = useState<boolean>(false);
  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState<boolean>(false);
  const [modalMode, setModalMode] = useState<"add" | "edit">("add");
  const [selectedEvent, setSelectedEvent] = useState<EventItem | null>(null);
  const [formData, setFormData] = useState<FestivalFormData>(initialFormData);
  const [submitting, setSubmitting] = useState<boolean>(false);


  const fetchFestivals = async () => {
    try {
      setLoading(true);
      const response = await FestivalApis.getFestivals(1, 100);

      const processedEvents: EventItem[] = response.data
        .map(
          (
            festival
          ) => { const item = festival as unknown as Festival & { isVisible?: boolean; createdAt?: string }; return ({
            ...item,
            status: getEventStatus(item.date),
            formattedDate: formatDate(item.date),
            isVisible: item.isVisible !== false, // Default to true if not set
          }); }
        )
        // Sort by createdAt descending (newest first)
        .sort(
          (
            a: EventItem & { createdAt?: string },
            b: EventItem & { createdAt?: string }
          ) => {
            const dateA = a.createdAt ? new Date(a.createdAt).getTime() : 0;
            const dateB = b.createdAt ? new Date(b.createdAt).getTime() : 0;
            return dateB - dateA;
          }
        );

      // Calculate statistics
      const statsCount = {
        ongoing: processedEvents.filter((e) => e.status === "ongoing").length,
        upcoming: processedEvents.filter((e) => e.status === "upcoming").length,
        ended: processedEvents.filter((e) => e.status === "ended").length,
      };

      setEvents(processedEvents);
      setStats(statsCount);
    } catch (error) {
      console.error("Error fetching festivals:", error);
      message.error("Không thể tải danh sách sự kiện");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void fetchFestivals();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  // Open Add Modal
  const handleOpenAddModal = () => {
    setModalMode("add");
    setFormData(initialFormData);
    setSelectedEvent(null);
    setIsModalOpen(true);
  };

  // Open Edit Modal
  const handleOpenEditModal = (event: EventItem) => {
    setModalMode("edit");
    setSelectedEvent(event);
    setFormData({
      title: event.title,
      description: event.description,
      content: event.content,
      date: event.date,
      location: event.location || "",
      thumbnail: event.thumbnail,
      images: event.images || [],
      isVisible: event.isVisible !== false,
    });
    setIsModalOpen(true);
  };

  // Open Delete Modal
  const handleOpenDeleteModal = (event: EventItem) => {
    setSelectedEvent(event);
    setIsDeleteModalOpen(true);
  };

  // Handle Form Submit
  const handleSubmit = async () => {
    if (!formData.title.trim()) {
      message.error("Vui lòng nhập tên sự kiện");
      return;
    }
    if (!formData.date) {
      message.error("Vui lòng chọn ngày diễn ra");
      return;
    }

    try {
      setSubmitting(true);
      if (modalMode === "add") {
        await FestivalApis.createFestival({
          ...formData,
          images: formData.images.filter((img) => img.trim() !== ""),
        });
        message.success("Tạo sự kiện thành công!");
      } else if (selectedEvent) {
        await FestivalApis.updateFestival(selectedEvent.id, {
          ...formData,
          images: formData.images.filter((img) => img.trim() !== ""),
        });
        message.success("Cập nhật sự kiện thành công!");
      }
      setIsModalOpen(false);
      fetchFestivals();
    } catch (error) {
      console.error("Error saving festival:", error);
      message.error("Có lỗi xảy ra, vui lòng thử lại");
    } finally {
      setSubmitting(false);
    }
  };

  // Handle Delete
  const handleDelete = async () => {
    if (!selectedEvent) return;
    try {
      setSubmitting(true);
      await FestivalApis.deleteFestival(selectedEvent.id);
      message.success("Xóa sự kiện thành công!");
      setIsDeleteModalOpen(false);
      fetchFestivals();
    } catch (error) {
      console.error("Error deleting festival:", error);
      message.error("Có lỗi xảy ra khi xóa sự kiện");
    } finally {
      setSubmitting(false);
    }
  };

  // Toggle Visibility
  const handleToggleVisibility = async (event: EventItem) => {
    try {
      await FestivalApis.updateFestival(event.id, {
        isVisible: !event.isVisible,
      });
      message.success(
        event.isVisible ? "Đã ẩn sự kiện" : "Đã hiển thị sự kiện"
      );
      fetchFestivals();
    } catch (error) {
      console.error("Error toggling visibility:", error);
      message.error("Có lỗi xảy ra");
    }
  };

  void handleToggleVisibility;

  // Filter events based on search, type, status and date
  const filteredEvents = events.filter((event) => {
    const matchesSearch =
      event.title.toLowerCase().includes(searchTerm.toLowerCase()) ||
      event.id.toLowerCase().includes(searchTerm.toLowerCase()) ||
      (event.location &&
        event.location.toLowerCase().includes(searchTerm.toLowerCase())) ||
      (event.description &&
        event.description.toLowerCase().includes(searchTerm.toLowerCase()));

    const matchesType =
      filterType === "Tất cả loại" ||
      (filterType === "Festival" &&
        event.title.toLowerCase().includes("liên hoan")) ||
      (filterType === "Sự kiện" &&
        event.title.toLowerCase().includes("tuần")) ||
      (filterType === "Triển lãm" &&
        event.title.toLowerCase().includes("triển lãm"));

    const matchesStatus =
      filterStatus === "Tất cả trạng thái" ||
      (filterStatus === "Đang diễn ra" && event.status === "ongoing") ||
      (filterStatus === "Sắp diễn ra" && event.status === "upcoming") ||
      (filterStatus === "Đã kết thúc" && event.status === "ended");

    const matchesDate =
      !filterDate ||
      dayjs(event.date).format("YYYY-MM") === filterDate.format("YYYY-MM");

    return matchesSearch && matchesType && matchesStatus && matchesDate;
  });
  return (
    <main className="w-full max-w-7xl mx-auto px-6 py-10 space-y-8">
      {/* Header */}
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-4 border-b border-[#2a2f3a] pb-6">
        <div className="space-y-2">
          <div className="flex items-center gap-3">
            <Ticket size={30} color="#e50914" />
            <h1 className="text-3xl font-bold text-white">
              Quản lý sự kiện & liên hoan phim
            </h1>
          </div>
          <p className="text-slate-400 text-sm max-w-2xl pl-10">
            Quản lý các sự kiện điện ảnh, liên hoan phim và hoạt động văn hóa
            trong hệ thống NCC.
          </p>
        </div>

        <button
          onClick={handleOpenAddModal}
          className="flex items-center gap-2 bg-[#e50914] hover:bg-red-700 text-white px-5 py-2.5 rounded shadow-lg shadow-red-900/30 transition-all active:scale-95 font-medium"
        >
          <PlusCircle />
          Tạo sự kiện
        </button>
      </div>

      {/* Statistics */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <StatCard
          title="Đang diễn ra"
          value={stats.ongoing.toString()}
          valueColor="text-[#e50914]"
          icon={<Radio />}
        />
        <StatCard
          title="Sắp diễn ra"
          value={stats.upcoming.toString()}
          valueColor="text-white"
          icon={<CalendarOutlined />}
        />
        <StatCard
          title="Đã kết thúc"
          value={stats.ended.toString()}
          valueColor="text-slate-500"
          icon={<History />}
        />
      </div>

      {/* Filters */}
      <div className="p-5 border-b border-[#2a2f3a] flex flex-col md:flex-row gap-4 justify-between items-center flex-wrap">
        <Input
          icon={<SearchOutlined />}
          placeholder="Tìm kiếm theo tên sự kiện, mã, địa điểm..."
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
        />
        <Select
          icon={<Filter />}
          options={["Tất cả loại", "Festival", "Sự kiện", "Triển lãm"]}
          value={filterType}
          onChange={(e) => setFilterType(e.target.value)}
        />
        <Select
          icon={<CalendarClock size={16} />}
          options={[
            "Tất cả trạng thái",
            "Đang diễn ra",
            "Sắp diễn ra",
            "Đã kết thúc",
          ]}
          value={filterStatus}
          onChange={(e) => setFilterStatus(e.target.value)}
        />
        <DatePicker
          picker="month"
          placeholder="Lọc theo tháng"
          value={filterDate}
          onChange={(date) => setFilterDate(date)}
          allowClear
          suffixIcon={<CalendarOutlined style={{ color: "#e50914" }} />}
          className="w-full md:max-w-[200px] h-10 rounded bg-[#0f1115] border border-[#2a2f3a] text-white placeholder-slate-400 focus:border-[#e50914]"
        />
      </div>

      {/* Loading State */}
      {loading && (
        <div className="flex justify-center items-center py-20">
          <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-[#e50914]"></div>
        </div>
      )}

      {/* Table */}
      {!loading && (
        <div className="bg-[#13161c] border border-[#2a2f3a] rounded shadow-sm overflow-x-auto">
          <table className="w-full text-left border-collapse">
            <thead className="bg-[#161920] border-b border-[#2a2f3a]">
              <tr>
                {[
                  "Ảnh",
                  "Tên sự kiện",
                  "Địa điểm",
                  "Thời gian",
                  "Trạng thái",
                  "Hành động",
                ].map((h) => (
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
              {filteredEvents.length === 0 ? (
                <tr>
                  <td
                    colSpan={7}
                    className="px-6 py-10 text-center text-slate-400"
                  >
                    Không có sự kiện nào được tìm thấy
                  </td>
                </tr>
              ) : (
                filteredEvents.map((e) => (
                  <tr
                    key={e.id}
                    className="hover:bg-[#1c2029] transition-colors group"
                  >
                    <td className="px-6 py-4">
                      <div
                        className="w-16 h-[50px] bg-cover bg-center rounded border border-[#2a2f3a]"
                        style={{ backgroundImage: safeCssUrl(e.thumbnail) }}
                      />
                    </td>

                    <td className="px-6 py-4">
                      <div className="flex flex-col max-w-[250px]">
                        <span className="text-white font-medium group-hover:text-[#e50914] line-clamp-2">
                          {e.title}
                        </span>
                        <span className="text-xs text-slate-400">
                          ID: {e.id}
                        </span>
                        <span className="text-xs text-slate-500 line-clamp-1 mt-1">
                          {e.description}
                        </span>
                      </div>
                    </td>

                    <td className="px-6 py-4">
                      <div className="flex items-center gap-2 text-sm text-slate-400">
                        <MapPin size={14} className="text-[#e50914]" />
                        <span className="line-clamp-2 max-w-[150px]">
                          {e.location || "Chưa cập nhật"}
                        </span>
                      </div>
                    </td>

                    <td className="px-6 py-4 text-sm text-slate-400">
                      <div className="flex items-center gap-2">
                        <CalendarOutlined className="text-[#e50914]" />
                        <span>{e.formattedDate}</span>
                      </div>
                    </td>

                    <td className="px-6 py-4">
                      <span
                        className={`inline-flex items-center px-2.5 py-0.5 rounded text-xs font-medium ${
                          statusBadge[e.status]
                        }`}
                      >
                        {e.status === "ongoing"
                          ? "Đang diễn ra"
                          : e.status === "upcoming"
                          ? "Sắp diễn ra"
                          : "Đã kết thúc"}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-right">
                      <div className="flex justify-center gap-3 text-slate-400">
                        <button
                          onClick={() => handleOpenEditModal(e)}
                          className="p-2 hover:bg-[#2a2f3a] rounded transition-colors"
                          title="Chỉnh sửa"
                        >
                          <EditOutlined
                            style={{ fontSize: 18 }}
                            className="hover:text-[#e50914] transition-colors"
                          />
                        </button>
                        <button
                          onClick={() => handleOpenDeleteModal(e)}
                          className="p-2 hover:bg-[#2a2f3a] rounded transition-colors"
                          title="Xóa"
                        >
                          <DeleteOutlined
                            style={{ fontSize: 18 }}
                            className="hover:text-[#e50914] transition-colors"
                          />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}

      {/* Total count */}
      {!loading && (
        <div className="text-sm text-slate-400 text-right">
          Tổng số:{" "}
          <span className="text-white font-medium">
            {filteredEvents.length}
          </span>{" "}
          sự kiện
        </div>
      )}

      {/* Add/Edit Modal */}
      <Modal
        title={
          <div className="flex items-center gap-3 text-white">
            <Ticket size={24} color="#e50914" />
            <span>
              {modalMode === "add" ? "Tạo sự kiện mới" : "Chỉnh sửa sự kiện"}
            </span>
          </div>
        }
        open={isModalOpen}
        onCancel={() => setIsModalOpen(false)}
        footer={null}
        width={700}
        className="festival-modal"
        closeIcon={
          <CloseOutlined className="text-slate-400 hover:text-white" />
        }
      >
        <div className="space-y-4 mt-6">
          {/* Title */}
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">
              Tên sự kiện <span className="text-red-500">*</span>
            </label>
            <input
              type="text"
              value={formData.title}
              onChange={(e) =>
                setFormData({ ...formData, title: e.target.value })
              }
              placeholder="Nhập tên sự kiện..."
              className="w-full px-4 py-2.5 bg-[#0f1115] border border-[#2a2f3a] rounded text-white placeholder-slate-500 focus:outline-none focus:border-[#e50914]"
            />
          </div>

          {/* Description */}
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">
              Mô tả ngắn
            </label>
            <textarea
              value={formData.description}
              onChange={(e) =>
                setFormData({ ...formData, description: e.target.value })
              }
              placeholder="Nhập mô tả ngắn về sự kiện..."
              rows={2}
              className="w-full px-4 py-2.5 bg-[#0f1115] border border-[#2a2f3a] rounded text-white placeholder-slate-500 focus:outline-none focus:border-[#e50914] resize-none"
            />
          </div>

          {/* Content */}
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">
              Nội dung chi tiết
            </label>
            <textarea
              value={formData.content}
              onChange={(e) =>
                setFormData({ ...formData, content: e.target.value })
              }
              placeholder="Nhập nội dung chi tiết..."
              rows={4}
              className="w-full px-4 py-2.5 bg-[#0f1115] border border-[#2a2f3a] rounded text-white placeholder-slate-500 focus:outline-none focus:border-[#e50914] resize-none"
            />
          </div>

          {/* Date and Location */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">
                Ngày diễn ra <span className="text-red-500">*</span>
              </label>
              <DatePicker
                value={formData.date ? dayjs(formData.date) : null}
                onChange={(date) =>
                  setFormData({
                    ...formData,
                    date: date ? date.toISOString() : "",
                  })
                }
                placeholder="Chọn ngày"
                className="w-full h-10 bg-[#0f1115] border border-[#2a2f3a] rounded"
                suffixIcon={<CalendarOutlined style={{ color: "#e50914" }} />}
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-2">
                Địa điểm
              </label>
              <input
                type="text"
                value={formData.location}
                onChange={(e) =>
                  setFormData({ ...formData, location: e.target.value })
                }
                placeholder="Nhập địa điểm..."
                className="w-full px-4 py-2.5 bg-[#0f1115] border border-[#2a2f3a] rounded text-white placeholder-slate-500 focus:outline-none focus:border-[#e50914]"
              />
            </div>
          </div>

          {/* Thumbnail */}
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">
              Ảnh thumbnail (URL)
            </label>
            <input
              type="text"
              value={formData.thumbnail}
              onChange={(e) =>
                setFormData({ ...formData, thumbnail: e.target.value })
              }
              placeholder="Nhập URL ảnh thumbnail..."
              className="w-full px-4 py-2.5 bg-[#0f1115] border border-[#2a2f3a] rounded text-white placeholder-slate-500 focus:outline-none focus:border-[#e50914]"
            />
            {formData.thumbnail && (
              <div className="mt-2">
                <img
                  src={formData.thumbnail}
                  alt="Preview"
                  className="w-32 h-20 object-cover rounded border border-[#2a2f3a]"
                  onError={(e) => {
                    (e.target as HTMLImageElement).style.display = "none";
                  }}
                />
              </div>
            )}
          </div>

          {/* Images */}
          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">
              Danh sách ảnh chi tiết (URLs - mỗi URL một dòng)
            </label>
            <textarea
              value={formData.images.join("\n")}
              onChange={(e) =>
                setFormData({
                  ...formData,
                  images: e.target.value.split("\n"),
                })
              }
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.stopPropagation();
                }
              }}
              placeholder="Nhập URL ảnh, mỗi ảnh một dòng...\nhttps://example.com/image1.jpg\nhttps://example.com/image2.jpg"
              rows={5}
              className="w-full px-4 py-2.5 bg-[#0f1115] border border-[#2a2f3a] rounded text-white placeholder-slate-500 focus:outline-none focus:border-[#e50914] resize-y"
            />
            {formData.images.filter((img) => img.trim() !== "").length > 0 && (
              <div className="mt-2 flex flex-wrap gap-2">
                {formData.images
                  .filter((img) => img.trim() !== "")
                  .map((img, index) => (
                    <div key={index} className="relative group">
                      <img
                        src={img}
                        alt={`Preview ${index + 1}`}
                        className="w-20 h-14 object-cover rounded border border-[#2a2f3a]"
                        onError={(e) => {
                          (e.target as HTMLImageElement).style.display = "none";
                        }}
                      />
                      <button
                        type="button"
                        onClick={() =>
                          setFormData({
                            ...formData,
                            images: formData.images.filter(
                              (url) => url !== img
                            ),
                          })
                        }
                        className="absolute -top-1 -right-1 w-5 h-5 bg-red-600 text-white rounded-full text-xs flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
                      >
                        ×
                      </button>
                    </div>
                  ))}
              </div>
            )}
            <p className="text-xs text-slate-500 mt-1">
              Đã có {formData.images.filter((img) => img.trim() !== "").length}{" "}
              ảnh
            </p>
          </div>

          {/* Visibility */}
          <div className="flex items-center gap-3">
            <input
              type="checkbox"
              id="isVisible"
              checked={formData.isVisible}
              onChange={(e) =>
                setFormData({ ...formData, isVisible: e.target.checked })
              }
              className="accent-[#e50914] scale-125 cursor-pointer"
            />
            <label
              htmlFor="isVisible"
              className="text-sm text-slate-300 cursor-pointer"
            >
              Hiển thị cho người dùng xem
            </label>
          </div>

          {/* Actions */}
          <div className="flex justify-end gap-3 pt-4 border-t border-[#2a2f3a]">
            <button
              onClick={() => setIsModalOpen(false)}
              className="px-5 py-2.5 bg-[#2a2f3a] hover:bg-[#363c4a] text-white rounded transition-colors"
            >
              Hủy
            </button>
            <button
              onClick={handleSubmit}
              disabled={submitting}
              className="px-5 py-2.5 bg-[#e50914] hover:bg-red-700 text-white rounded transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
            >
              {submitting && (
                <div className="animate-spin rounded-full h-4 w-4 border-t-2 border-b-2 border-white"></div>
              )}
              {modalMode === "add" ? "Tạo sự kiện" : "Lưu thay đổi"}
            </button>
          </div>
        </div>
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal
        title={
          <div className="flex items-center gap-3 text-white">
            <ExclamationCircleOutlined
              style={{ color: "#e50914", fontSize: 24 }}
            />
            <span>Xác nhận xóa sự kiện</span>
          </div>
        }
        open={isDeleteModalOpen}
        onCancel={() => setIsDeleteModalOpen(false)}
        footer={null}
        width={500}
        className="festival-modal"
        closeIcon={
          <CloseOutlined className="text-slate-400 hover:text-white" />
        }
      >
        <div className="mt-4">
          <p className="text-slate-300">
            Bạn có chắc chắn muốn xóa sự kiện{" "}
            <span className="text-white font-medium">
              "{selectedEvent?.title}"
            </span>{" "}
            không?
          </p>
          <p className="text-slate-500 text-sm mt-2">
            Hành động này không thể hoàn tác.
          </p>

          <div className="flex justify-end gap-3 pt-6 mt-6 border-t border-[#2a2f3a]">
            <button
              onClick={() => setIsDeleteModalOpen(false)}
              className="px-5 py-2.5 bg-[#2a2f3a] hover:bg-[#363c4a] text-white rounded transition-colors"
            >
              Hủy
            </button>
            <button
              onClick={handleDelete}
              disabled={submitting}
              className="px-5 py-2.5 bg-[#e50914] hover:bg-red-700 text-white rounded transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
            >
              {submitting && (
                <div className="animate-spin rounded-full h-4 w-4 border-t-2 border-b-2 border-white"></div>
              )}
              Xóa sự kiện
            </button>
          </div>
        </div>
      </Modal>
    </main>
  );
};

export default FestivalPage;
