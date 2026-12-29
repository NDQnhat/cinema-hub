import React, { useState, useEffect } from "react";
import { Modal, Button, message } from "antd";
import {
  EditOutlined,
  EyeOutlined,
  DeleteOutlined,
  SearchOutlined,
  ExclamationCircleOutlined,
} from "@ant-design/icons";
import { Filter, Newspaper, PlusCircle } from "lucide-react";
import { StatCard } from "../../components/StatCard";
import { NewsApis } from "../apis/cores/news.apis";
import type { News } from "../../types/models";
import type { PostCategory } from "../../types/enum_type/PostCategory";
import { safeCssUrl } from "../../utils/safeCssUrl";

const { confirm } = Modal;

const NewsPage: React.FC = () => {
  const [news, setNews] = useState<News[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [sortFilter, setSortFilter] = useState("Tất cả");
  const [categoryFilter, setCategoryFilter] = useState<PostCategory | "ALL">("ALL");
  const [currentPage, setCurrentPage] = useState(1);
  const [modal, setModal] = useState({
    type: "",
    isOpen: false,
    data: null as News | null,
  });
  const [formData, setFormData] = useState({
    title: "",
    content: "",
    image: "",
    category: "NEWS" as PostCategory,
  });

  const itemsPerPage = 5;

  const loadNews = async () => {
    try {
      setLoading(true);
      const data = await NewsApis.getAllNews();
      setNews(data);
    } catch (error) {
      message.error("Không thể tải dữ liệu tin tức");
      console.error(error);
    } finally {
      setLoading(false);
    }
  };

  // Load news data
  useEffect(() => {
    const timeoutId = window.setTimeout(() => {
      void loadNews();
    }, 0);

    return () => window.clearTimeout(timeoutId);
  }, []);

  // Filter, sort and paginate
  const filteredData = news
    .filter(
      (item) =>
        (categoryFilter === "ALL" || item.category === categoryFilter) &&
        (item.title.toLowerCase().includes(search.toLowerCase()) ||
          item.content.toLowerCase().includes(search.toLowerCase()))
    )
    .sort((a, b) => {
      if (sortFilter === "Mới nhất")
        return (
          new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
        );
      if (sortFilter === "Cũ nhất")
        return (
          new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime()
        );
      return 0;
    });

  const totalPages = Math.ceil(filteredData.length / itemsPerPage);
  const currentData = filteredData.slice(
    (currentPage - 1) * itemsPerPage,
    currentPage * itemsPerPage
  );

  // Modal handlers
  const openModal = (type: string, data: News | null = null) => {
    setModal({ type, isOpen: true, data });
    if (type === "add") setFormData({ title: "", content: "", image: "", category: "NEWS" });
    if (type === "edit" && data)
      setFormData({
        title: data.title,
        content: data.content,
        image: data.image || "",
        category: data.category || "NEWS",
      });
  };

  const closeModal = () => setModal({ type: "", isOpen: false, data: null });

  const handleSubmit = async () => {
    if (!formData.title || !formData.content)
      return message.warning("Vui lòng điền đầy đủ tiêu đề và nội dung");

    try {
      setLoading(true);
      const timestamp = new Date().toISOString();
      if (modal.type === "add") {
        await NewsApis.createNews({
          ...formData,
          createdAt: timestamp,
          updatedAt: timestamp,
        });
        message.success("Thêm tin tức thành công");
      } else if (modal.type === "edit" && modal.data) {
        await NewsApis.updateNews(modal.data.id, {
          ...formData,
          updatedAt: timestamp,
        });
        message.success("Cập nhật tin tức thành công");
      }
      closeModal();
      loadNews();
    } catch {
      message.error(
        `Không thể ${modal.type === "add" ? "thêm" : "cập nhật"} tin tức`
      );
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = (item: News) => {
    confirm({
      title: "Xác nhận xóa",
      icon: <ExclamationCircleOutlined />,
      content: `Bạn có chắc chắn muốn xóa tin tức "${item.title}"?`,
      okText: "Xóa",
      okType: "danger",
      cancelText: "Hủy",
      onOk: async () => {
        try {
          setLoading(true);
          await NewsApis.deleteNews(item.id);
          message.success("Xóa tin tức thành công");
          loadNews();
        } catch {
          message.error("Không thể xóa tin tức");
        } finally {
          setLoading(false);
        }
      },
    });
  };

  const formatDate = (date?: string) => {
    if (!date) return "—";
    const parsed = new Date(date);
    return Number.isNaN(parsed.getTime()) ? "—" : parsed.toLocaleDateString("vi-VN");
  };

  return (
    <main className="flex-1 w-full max-w-7xl mx-auto px-6 py-10 flex flex-col gap-8">
      {/* Page Heading */}
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-4 border-b border-[#2a2f3a] pb-6">
        <div className="space-y-2">
          <div className="flex items-center gap-3">
            <Newspaper size={30} color="red" />
            <h2 className="text-3xl font-bold text-white">Quản lý tin tức</h2>
          </div>
          <p className="text-slate-400 text-sm max-w-2xl pl-10">
            Quản lý các bài viết tin tức, sự kiện và khuyến mãi cho hệ thống.
          </p>
        </div>
        <button
          onClick={() => openModal("add")}
          className="flex items-center gap-2 bg-[#e50914] hover:bg-red-700 text-white px-5 py-2.5 rounded shadow-lg shadow-red-900/30 transition-all active:scale-95 font-medium"
        >
          <PlusCircle />
          Tạo bài viết mới
        </button>
      </div>

      {/* Statistics Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <StatCard
          title="Tổng tin tức"
          value={news.length.toString()}
          valueColor="text-red-500"
          icon={<Newspaper />}
        />
        <StatCard
          title="Đã lọc"
          value={filteredData.length.toString()}
          valueColor="text-white"
          icon={<Filter />}
        />
        <StatCard
          title="Tìm kiếm"
          value={search ? "Đang tìm" : "Tất cả"}
          valueColor="text-slate-400"
          icon={<SearchOutlined />}
        />
      </div>

      {/* Search and Filters */}
      <div className="bg-[#13161c] border border-[#2a2f3a] rounded p-4 flex flex-col lg:flex-row gap-4 justify-between items-start lg:items-center">
        <div className="flex flex-col sm:flex-row w-full lg:w-auto gap-3 flex-1">
          <div className="relative flex-1">
            <SearchOutlined className="absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setCurrentPage(1);
              }}
              placeholder="Tìm kiếm theo tiêu đề hoặc nội dung..."
              className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-10 py-2.5 text-white placeholder-slate-400 focus:outline-none focus:border-[#e50914]"
            />
          </div>
          <div className="relative">
            <Filter
              className="absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400"
              size={16}
            />
            <select
              value={sortFilter}
              onChange={(e) => {
                setSortFilter(e.target.value);
                setCurrentPage(1);
              }}
              className="appearance-none bg-[#13161c] border border-[#2a2f3a] rounded pl-10 pr-8 py-2.5 text-white focus:outline-none focus:border-[#e50914] cursor-pointer min-w-45"
            >
              <option value="Tất cả">Tất cả</option>
              <option value="Mới nhất">Mới nhất</option>
              <option value="Cũ nhất">Cũ nhất</option>
            </select>
          </div>
          <div className="relative">
            <select
              value={categoryFilter}
              onChange={(e) => {
                setCategoryFilter(e.target.value as PostCategory | "ALL");
                setCurrentPage(1);
              }}
              className="appearance-none bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] cursor-pointer min-w-40"
            >
              <option value="ALL">Tất cả danh mục</option>
              <option value="NEWS">Tin tức</option>
              <option value="EVENT">Sự kiện</option>
            </select>
          </div>
        </div>
        <div className="flex items-center gap-2">
          {["Tất cả", "Mới nhất", "Cũ nhất"].map((sort) => (
            <button
              key={sort}
              onClick={() => {
                setSortFilter(sort);
                setCurrentPage(1);
              }}
              className={`px-3 py-1.5 rounded text-xs font-medium transition-all ${
                sortFilter === sort
                  ? "bg-red-900 text-red-500 border border-red-500"
                  : "bg-[#1c2029] text-slate-400 border border-[#2a2f3a] hover:border-red-500"
              }`}
            >
              {sort}
            </button>
          ))}
        </div>
      </div>

      {/* Data Table */}
      <div className="bg-[#13161c] border border-[#2a2f3a] rounded overflow-hidden shadow-sm">
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse">
            {/* HEADER */}
            <thead className="bg-[#161920] border-b border-[#2a2f3a]">
              <tr>
                {[
                  "Ảnh",
                  "Tiêu đề",
                  "Nội dung",
                  "Ngày tạo",
                  "Cập nhật",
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

            {/* BODY */}
            <tbody className="divide-y divide-[#2a2f3a]">
              {loading ? (
                <tr>
                  <td
                    colSpan={6}
                    className="px-6 py-8 text-center text-slate-400"
                  >
                    Đang tải...
                  </td>
                </tr>
              ) : currentData.length === 0 ? (
                <tr>
                  <td
                    colSpan={6}
                    className="px-6 py-8 text-center text-slate-400"
                  >
                    Không có dữ liệu
                  </td>
                </tr>
              ) : (
                currentData.map((item) => (
                  <tr
                    key={item.id}
                    className="hover:bg-[#1c2029] transition-colors group"
                  >
                    {/* IMAGE */}
                    <td className="px-6 py-4">
                      <div
                        className="w-16 h-16 bg-cover bg-center rounded border border-[#2a2f3a]"
                        style={{
                          backgroundImage: safeCssUrl(item.image, "https://via.placeholder.com/80x80?text=No+Image"),
                          backgroundColor: "#1c2029",
                        }}
                      />
                    </td>

                    {/* TITLE */}
                    <td className="px-6 py-4">
                      <div className="flex flex-col max-w-xs">
                        <span className="text-white font-medium group-hover:text-[#e50914] truncate">
                          {item.title}
                        </span>
                        <span className="text-xs text-slate-400">
                          ID: {item.id}
                        </span>
                      </div>
                    </td>

                    {/* CONTENT */}
                    <td className="px-6 py-4 max-w-md">
                      <span className="text-sm text-slate-300 line-clamp-2">
                        {item.content}
                      </span>
                    </td>

                    {/* CREATED DATE */}
                    <td className="px-6 py-4 text-sm text-slate-400">
                      {formatDate(item.createdAt)}
                    </td>

                    {/* UPDATED DATE */}
                    <td className="px-6 py-4 text-sm text-slate-400">
                      {formatDate(item.updatedAt)}
                    </td>

                    {/* ACTIONS */}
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
                ))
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
            Trang {currentPage} / {totalPages} (Tổng: {filteredData.length} tin)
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
        title={<span className="text-white">Chi tiết tin tức</span>}
        open={modal.type === "view" && modal.isOpen}
        onCancel={closeModal}
        footer={[
          <Button key="close" onClick={closeModal}>
            Đóng
          </Button>,
        ]}
        width={700}
        className="news-modal"
      >
        {modal.data && (
          <div className="space-y-4 text-white">
            {modal.data.image && (
              <div
                className="w-full h-64 bg-cover bg-center rounded-lg border-2 border-[#30363d] shadow-lg"
                style={{
                  backgroundImage: safeCssUrl(modal.data.image),
                  backgroundColor: "#1c2029",
                }}
              />
            )}
            <div>
              <label className="text-slate-400 text-sm block mb-1">
                Tiêu đề:
              </label>
              <p className="text-white text-lg font-semibold">
                {modal.data.title}
              </p>
            </div>
            <div>
              <label className="text-slate-400 text-sm block mb-2">
                Nội dung:
              </label>
              <p className="text-white whitespace-pre-wrap leading-relaxed bg-[#1c2029] p-4 rounded-lg border border-[#30363d]">
                {modal.data.content}
              </p>
            </div>
            <div className="grid grid-cols-2 gap-4 pt-2">
              <div>
                <label className="text-slate-400 text-sm block mb-1">
                  Ngày tạo:
                </label>
                <p className="text-white font-medium">
                  {formatDate(modal.data.createdAt)}
                </p>
              </div>
              <div>
                <label className="text-slate-400 text-sm block mb-1">
                  Ngày cập nhật:
                </label>
                <p className="text-white font-medium">
                  {formatDate(modal.data.updatedAt)}
                </p>
              </div>
            </div>
          </div>
        )}
      </Modal>

      {/* Add Modal */}
      <Modal
        title={<span className="text-white">Thêm tin tức mới</span>}
        open={modal.type === "add" && modal.isOpen}
        onCancel={closeModal}
        onOk={handleSubmit}
        okText="Thêm"
        cancelText="Hủy"
        confirmLoading={loading}
        width={700}
        className="news-modal"
      >
        <div className="space-y-4">
          <div>
            <label className="text-slate-300 text-sm mb-2 block">
              Tiêu đề <span className="text-red-500">*</span>
            </label>
            <input
              type="text"
              value={formData.title}
              onChange={(e) =>
                setFormData({ ...formData, title: e.target.value })
              }
              className="w-full bg-[#13161c] border border-[#2a2f3a] rounded px-4 py-2 text-white focus:outline-none focus:border-[#e50914]"
              placeholder="Nhập tiêu đề tin tức..."
            />
          </div>
          <div>
            <label className="text-slate-300 text-sm mb-2 block">
              Nội dung <span className="text-red-500">*</span>
            </label>
            <textarea
              value={formData.content}
              onChange={(e) =>
                setFormData({ ...formData, content: e.target.value })
              }
              rows={6}
              className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] resize-none transition-colors"
              placeholder="Nhập nội dung tin tức..."
            />
          </div>
          <div>
            <label className="text-slate-300 text-sm mb-2 block">Danh mục</label>
            <select
              value={formData.category}
              onChange={(e) => setFormData({ ...formData, category: e.target.value as PostCategory })}
              className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] transition-colors"
            >
              <option value="NEWS">Tin tức</option>
              <option value="EVENT">Sự kiện</option>
            </select>
          </div>
          <div>
            <label className="text-slate-300 text-sm mb-2 block">URL ảnh</label>
            <input
              type="text"
              value={formData.image}
              onChange={(e) =>
                setFormData({ ...formData, image: e.target.value })
              }
              className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] transition-colors"
              placeholder="Nhập URL ảnh..."
            />
            {formData.image && (
              <div
                className="mt-3 w-full h-48 bg-cover bg-center rounded-lg border-2 border-[#2a2f3a] shadow-lg"
                style={{
                  backgroundImage: safeCssUrl(formData.image),
                  backgroundColor: "#1c2029",
                }}
              />
            )}
          </div>
        </div>
      </Modal>

      {/* Edit Modal */}
      <Modal
        title={<span className="text-white">Chỉnh sửa tin tức</span>}
        open={modal.type === "edit" && modal.isOpen}
        onCancel={closeModal}
        onOk={handleSubmit}
        okText="Cập nhật"
        cancelText="Hủy"
        confirmLoading={loading}
        width={700}
        className="news-modal"
      >
        <div className="space-y-4">
          <div>
            <label className="text-slate-300 text-sm mb-2 block">
              Tiêu đề <span className="text-red-500">*</span>
            </label>
            <input
              type="text"
              value={formData.title}
              onChange={(e) =>
                setFormData({ ...formData, title: e.target.value })
              }
              className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] transition-colors"
              placeholder="Nhập tiêu đề tin tức..."
            />
          </div>
          <div>
            <label className="text-slate-300 text-sm mb-2 block">
              Nội dung <span className="text-red-500">*</span>
            </label>
            <textarea
              value={formData.content}
              onChange={(e) =>
                setFormData({ ...formData, content: e.target.value })
              }
              rows={6}
              className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] resize-none transition-colors"
              placeholder="Nhập nội dung tin tức..."
            />
          </div>
          <div>
            <label className="text-slate-300 text-sm mb-2 block">Danh mục</label>
            <select
              value={formData.category}
              onChange={(e) => setFormData({ ...formData, category: e.target.value as PostCategory })}
              className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] transition-colors"
            >
              <option value="NEWS">Tin tức</option>
              <option value="EVENT">Sự kiện</option>
            </select>
          </div>
          <div>
            <label className="text-slate-300 text-sm mb-2 block">URL ảnh</label>
            <input
              type="text"
              value={formData.image}
              onChange={(e) =>
                setFormData({ ...formData, image: e.target.value })
              }
              className="w-full bg-[#1c2029] border border-[#2a2f3a] rounded px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] transition-colors"
              placeholder="Nhập URL ảnh..."
            />
            {formData.image && (
              <div
                className="mt-3 w-full h-48 bg-cover bg-center rounded-lg border-2 border-[#2a2f3a] shadow-lg"
                style={{
                  backgroundImage: safeCssUrl(formData.image),
                  backgroundColor: "#1c2029",
                }}
              />
            )}
          </div>
        </div>
      </Modal>
    </main>
  );
};

export default NewsPage;
