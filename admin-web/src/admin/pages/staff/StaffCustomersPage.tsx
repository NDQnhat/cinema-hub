import React, { useEffect, useState } from "react";
import { Button, Modal, message } from "antd";
import { SearchOutlined, UserAddOutlined } from "@ant-design/icons";
import { Users, RefreshCw } from "lucide-react";
import { StaffApis, type StaffCustomer } from "../../apis/cores/staff.apis";
import { getErrorMessage } from "../../apis/cores/types";

export default function StaffCustomersPage() {
  const [customers, setCustomers] = useState<StaffCustomer[]>([]);
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState("");
  const [modalOpen, setModalOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [form, setForm] = useState({ fullName: "", email: "", phone: "" });

  const loadCustomers = async (search = query) => {
    setLoading(true);
    try {
      const list = await StaffApis.searchCustomers(search);
      setCustomers(list);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tải danh sách khách hàng"));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadCustomers("");
    }, 0);
    return () => window.clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    loadCustomers(query);
  };

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.fullName.trim() || !form.email.trim()) {
      message.warning("Vui lòng nhập họ tên và email khách hàng");
      return;
    }
    setSubmitting(true);
    try {
      await StaffApis.createCustomer(form);
      message.success("Đã tạo tài khoản khách hàng mới");
      setModalOpen(false);
      setForm({ fullName: "", email: "", phone: "" });
      await loadCustomers(query);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tạo khách hàng"));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
            <Users className="text-red-500" size={24} />
            Khách hàng tại quầy
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            Tra cứu khách hàng theo tên, email, số điện thoại hoặc tạo nhanh tài khoản mới.
          </p>
        </div>

        <Button
          type="primary"
          danger
          icon={<UserAddOutlined />}
          onClick={() => setModalOpen(true)}
        >
          Thêm khách hàng
        </Button>
      </div>

      <form
        onSubmit={handleSearch}
        className="flex flex-wrap gap-3 rounded-xl border border-dark-100 bg-[#13161c] p-4"
      >
        <div className="relative flex-1 min-w-[240px]">
          <SearchOutlined className="absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-500" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Tìm theo họ tên, email hoặc SĐT..."
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] pl-10 pr-4 py-2 text-sm text-white placeholder-gray-500 focus:border-red-500 focus:outline-none"
          />
        </div>
        <Button htmlType="submit" type="primary" danger loading={loading}>
          Tìm kiếm
        </Button>
        <Button
          icon={<RefreshCw size={14} />}
          onClick={() => {
            setQuery("");
            loadCustomers("");
          }}
        >
          Làm mới
        </Button>
      </form>

      <div className="overflow-hidden rounded-xl border border-dark-100 bg-[#13161c]">
        {loading ? (
          <div className="flex h-48 items-center justify-center">
            <div className="h-8 w-8 animate-spin rounded-full border-2 border-red-500 border-t-transparent" />
          </div>
        ) : customers.length === 0 ? (
          <div className="py-12 text-center text-sm text-gray-400">
            Không tìm thấy khách hàng nào.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="border-b border-dark-100 bg-[#0f1115] text-xs uppercase text-gray-400">
                  <th className="py-3 px-4">ID</th>
                  <th className="py-3 px-4">Họ và tên</th>
                  <th className="py-3 px-4">Email</th>
                  <th className="py-3 px-4">Số điện thoại</th>
                  <th className="py-3 px-4">Trạng thái</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-dark-100">
                {customers.map((c) => (
                  <tr key={c.id} className="hover:bg-[#1a1d24]/60">
                    <td className="py-3 px-4 text-gray-400 font-mono">#{c.id}</td>
                    <td className="py-3 px-4 font-semibold text-white">{c.fullName}</td>
                    <td className="py-3 px-4 text-gray-300">{c.email}</td>
                    <td className="py-3 px-4 text-gray-300">{c.phone || "--"}</td>
                    <td className="py-3 px-4">
                      <span
                        className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium ${
                          c.isActive
                            ? "bg-emerald-900/30 text-emerald-400"
                            : "bg-red-900/30 text-red-400"
                        }`}
                      >
                        {c.isActive ? "Hoạt động" : "Đã khóa"}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <Modal
        open={modalOpen}
        onCancel={() => !submitting && setModalOpen(false)}
        footer={null}
        title="Tạo nhanh tài khoản khách hàng"
        destroyOnClose
      >
        <form onSubmit={handleCreate} className="space-y-4 mt-4">
          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-1">
              Họ và tên *
            </label>
            <input
              type="text"
              required
              value={form.fullName}
              onChange={(e) => setForm({ ...form, fullName: e.target.value })}
              placeholder="Nguyễn Văn A"
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
            />
          </div>
          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-1">
              Email *
            </label>
            <input
              type="email"
              required
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              placeholder="khachhang@example.com"
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
            />
          </div>
          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-1">
              Số điện thoại
            </label>
            <input
              type="tel"
              value={form.phone}
              onChange={(e) => setForm({ ...form, phone: e.target.value })}
              placeholder="09xxxxxxxx"
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
            />
          </div>
          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setModalOpen(false)} disabled={submitting}>
              Hủy
            </Button>
            <Button type="primary" danger htmlType="submit" loading={submitting}>
              Tạo khách hàng
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
