import { useEffect, useMemo, useState } from "react";
import { Button, Modal, message } from "antd";
import { SearchOutlined } from "@ant-design/icons";
import { CreditCard, Download, Eye, Printer, RefreshCw, XCircle } from "lucide-react";
import { StaffApis, type StaffBookingItem } from "../../apis/cores/staff.apis";
import { getErrorMessage } from "../../apis/cores/types";
import { downloadBookingTicketPdf, printBookingTicket } from "../../../utils/ticketPdf";

const STATUS_BADGE: Record<string, string> = {
  PAID: "bg-emerald-900/30 text-emerald-400 border-emerald-500/30",
  CHECKED_IN: "bg-sky-900/30 text-sky-400 border-sky-500/30",
  COMPLETED: "bg-emerald-900/30 text-emerald-300 border-emerald-500/30",
  PENDING: "bg-amber-900/30 text-amber-400 border-amber-500/30",
  CONFIRMED: "bg-blue-900/30 text-blue-400 border-blue-500/30",
  CANCELLED: "bg-red-900/30 text-red-400 border-red-500/30",
  EXPIRED: "bg-slate-800 text-slate-400 border-slate-700",
  REFUNDED: "bg-purple-900/30 text-purple-300 border-purple-500/30",
};

export default function StaffBookingsPage() {
  const [bookings, setBookings] = useState<StaffBookingItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("ALL");
  const [detailBooking, setDetailBooking] = useState<StaffBookingItem | null>(null);
  const [busyId, setBusyId] = useState<number | null>(null);

  const loadBookings = async () => {
    setLoading(true);
    try {
      const list = await StaffApis.getBookings();
      setBookings(list);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tải danh sách đơn đặt vé"));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadBookings();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return bookings.filter((b) => {
      if (statusFilter !== "ALL" && b.status !== statusFilter) return false;
      if (!q) return true;
      return (
        b.bookingCode.toLowerCase().includes(q) ||
        (b.movieTitle || "").toLowerCase().includes(q) ||
        (b.userFullName || "").toLowerCase().includes(q) ||
        (b.userEmail || "").toLowerCase().includes(q)
      );
    });
  }, [bookings, search, statusFilter]);

  const handlePrintPdf = async (booking: StaffBookingItem) => {
    setBusyId(booking.id);
    try {
      const full = await StaffApis.getBookingById(booking.id);
      await downloadBookingTicketPdf(full);
      message.success(`Đã xuất PDF vé #${full.bookingCode}`);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tải PDF vé"));
    } finally {
      setBusyId(null);
    }
  };

  const handlePrintWindow = async (booking: StaffBookingItem) => {
    setBusyId(booking.id);
    try {
      const full = await StaffApis.getBookingById(booking.id);
      await printBookingTicket(full);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể in vé"));
    } finally {
      setBusyId(null);
    }
  };

  const handleCancelUnpaid = (booking: StaffBookingItem) => {
    Modal.confirm({
      title: `Hủy đơn chưa thanh toán #${booking.bookingCode}?`,
      content: "Ghế sẽ được giải phóng ngay sau khi hủy.",
      okText: "Hủy đơn",
      okType: "danger",
      cancelText: "Đóng",
      onOk: async () => {
        try {
          await StaffApis.updateBookingStatus(booking.id, "CANCELLED");
          message.success("Đã hủy đơn đặt vé");
          await loadBookings();
        } catch (err: unknown) {
          message.error(getErrorMessage(err, "Không thể hủy đơn"));
        }
      },
    });
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
            <CreditCard className="text-red-500" size={24} />
            Đơn đặt vé &amp; In lại vé
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            Tra cứu đơn đặt vé của khách hàng, xuất PDF / in lại vé tại quầy (chức năng hoàn tiền thuộc quyền Admin).
          </p>
        </div>
        <Button icon={<RefreshCw size={14} />} onClick={loadBookings} loading={loading}>
          Làm mới
        </Button>
      </div>

      <div className="flex flex-wrap gap-3 rounded-xl border border-dark-100 bg-[#13161c] p-4">
        <div className="relative flex-1 min-w-[220px]">
          <SearchOutlined className="absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-500" />
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Tìm theo mã đơn, tên phim, khách hàng..."
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] pl-10 pr-4 py-2 text-sm text-white placeholder-gray-500 focus:border-red-500 focus:outline-none"
          />
        </div>
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-gray-200 focus:border-red-500 focus:outline-none"
        >
          <option value="ALL">Mọi trạng thái</option>
          <option value="PAID">Đã thanh toán (PAID)</option>
          <option value="CHECKED_IN">Đã soát vé (CHECKED_IN)</option>
          <option value="COMPLETED">Hoàn tất (COMPLETED)</option>
          <option value="PENDING">Đang chờ (PENDING)</option>
          <option value="CONFIRMED">Đã xác nhận</option>
          <option value="EXPIRED">Hết hạn (EXPIRED)</option>
          <option value="CANCELLED">Đã hủy</option>
          <option value="REFUNDED">Đã hoàn tiền</option>
        </select>
      </div>

      <div className="overflow-hidden rounded-xl border border-dark-100 bg-[#13161c]">
        {loading ? (
          <div className="flex h-48 items-center justify-center">
            <div className="h-8 w-8 animate-spin rounded-full border-2 border-red-500 border-t-transparent" />
          </div>
        ) : filtered.length === 0 ? (
          <div className="py-12 text-center text-sm text-gray-400">Không có đơn đặt vé phù hợp.</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="border-b border-dark-100 bg-[#0f1115] text-xs uppercase text-gray-400">
                  <th className="py-3 px-4">Mã đơn</th>
                  <th className="py-3 px-4">Phim &amp; Suất</th>
                  <th className="py-3 px-4">Khách hàng</th>
                  <th className="py-3 px-4">Ghế</th>
                  <th className="py-3 px-4">Tổng tiền</th>
                  <th className="py-3 px-4">Trạng thái</th>
                  <th className="py-3 px-4 text-right">Thao tác</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-dark-100">
                {filtered.map((b) => {
                  const canPrint =
                    b.status === "PAID" || b.status === "CHECKED_IN" || b.status === "COMPLETED";
                  const canCancel = b.status === "PENDING" || b.status === "CONFIRMED";
                  return (
                    <tr key={b.id} className="hover:bg-[#1a1d24]/60">
                      <td className="py-3 px-4 font-mono font-bold text-white">#{b.bookingCode}</td>
                      <td className="py-3 px-4">
                        <p className="font-medium text-white truncate max-w-[200px]">{b.movieTitle}</p>
                        <p className="text-xs text-gray-400">
                          {b.cinemaName} • {b.roomName}
                        </p>
                      </td>
                      <td className="py-3 px-4">
                        <p className="text-gray-200">{b.userFullName || "Khách tại quầy"}</p>
                        <p className="text-xs text-gray-500">{b.userEmail}</p>
                      </td>
                      <td className="py-3 px-4 text-white font-semibold">{b.seatCodes}</td>
                      <td className="py-3 px-4 text-white font-semibold tabular-nums">
                        {b.finalAmount.toLocaleString("vi-VN")}đ
                      </td>
                      <td className="py-3 px-4">
                        <span
                          className={`inline-flex rounded-full border px-2.5 py-0.5 text-xs font-medium ${STATUS_BADGE[b.status] || "bg-slate-800 text-gray-300 border-slate-700"}`}
                        >
                          {b.status}
                        </span>
                      </td>
                      <td className="py-3 px-4 text-right">
                        <div className="inline-flex items-center gap-1.5">
                          <Button
                            size="small"
                            icon={<Eye size={13} />}
                            onClick={async () => {
                              try {
                                const full = await StaffApis.getBookingById(b.id);
                                setDetailBooking(full);
                              } catch (err: unknown) {
                                message.error(getErrorMessage(err, "Không thể tải chi tiết đơn đặt vé"));
                              }
                            }}
                          />
                          {canPrint && (
                            <>
                              <Button
                                size="small"
                                icon={<Download size={13} />}
                                loading={busyId === b.id}
                                onClick={() => handlePrintPdf(b)}
                                title="Tải PDF vé"
                              >
                                PDF
                              </Button>
                              <Button
                                size="small"
                                icon={<Printer size={13} />}
                                loading={busyId === b.id}
                                onClick={() => handlePrintWindow(b)}
                                title="In vé"
                              />
                            </>
                          )}
                          {canCancel && (
                            <Button
                              size="small"
                              danger
                              icon={<XCircle size={13} />}
                              onClick={() => handleCancelUnpaid(b)}
                            >
                              Hủy
                            </Button>
                          )}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <Modal
        open={Boolean(detailBooking)}
        onCancel={() => setDetailBooking(null)}
        footer={null}
        title={detailBooking ? `Chi tiết đơn #${detailBooking.bookingCode}` : "Chi tiết đơn"}
      >
        {detailBooking && (
          <div className="space-y-3 text-sm mt-3">
            <p className="text-white font-bold text-base">{detailBooking.movieTitle}</p>
            <p className="text-gray-300">
              {detailBooking.cinemaName} • {detailBooking.roomName}
            </p>
            <p className="text-gray-300">
              Suất:{" "}
              {detailBooking.showtimeStartTime
                ? new Date(detailBooking.showtimeStartTime).toLocaleString("vi-VN")
                : "--"}
            </p>
            <p className="text-gray-300">Ghế: {detailBooking.seatCodes}</p>
            <p className="text-gray-300">
              Vé phát hành: {detailBooking.tickets?.map((t) => t.ticketCode).join(", ") || "Chưa phát hành"}
            </p>
            <p className="text-white font-bold">
              Tổng tiền: {detailBooking.finalAmount.toLocaleString("vi-VN")}đ
            </p>
          </div>
        )}
      </Modal>
    </div>
  );
}
