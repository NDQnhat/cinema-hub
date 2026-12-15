import React, { useEffect, useMemo, useState } from "react";
import { Button, Modal, message } from "antd";
import { CheckCircle2, Clock, DollarSign, RefreshCw, RotateCcw, XCircle } from "lucide-react";
import { StatCard } from "../../components/StatCard";
import {
  type AdminRefundRequest,
  RefundsApis,
  type RefundRequestStatus,
} from "../apis/cores/refunds.apis";

const STATUS_BADGE: Record<RefundRequestStatus, string> = {
  PENDING: "bg-amber-900/30 text-amber-400 border-amber-500/30",
  APPROVED: "bg-emerald-900/30 text-emerald-400 border-emerald-500/30",
  REJECTED: "bg-red-900/30 text-red-400 border-red-500/30",
};

const STATUS_LABEL: Record<RefundRequestStatus, string> = {
  PENDING: "Chờ duyệt",
  APPROVED: "Đã hoàn tiền",
  REJECTED: "Từ chối",
};

export default function RefundsPage() {
  const [requests, setRequests] = useState<AdminRefundRequest[]>([]);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState<"ALL" | RefundRequestStatus>("ALL");

  const [reviewTarget, setReviewTarget] = useState<{
    item: AdminRefundRequest;
    action: "APPROVE" | "REJECT";
  } | null>(null);
  const [adminNote, setAdminNote] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const loadRequests = async () => {
    setLoading(true);
    try {
      const list = await RefundsApis.getAll("ALL");
      setRequests(list);
    } catch (err: any) {
      message.error(err?.response?.data?.message || "Không thể tải danh sách yêu cầu hoàn tiền");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadRequests();
  }, []);

  const stats = useMemo(() => {
    const pending = requests.filter((r) => r.status === "PENDING").length;
    const approved = requests.filter((r) => r.status === "APPROVED");
    const rejected = requests.filter((r) => r.status === "REJECTED").length;
    const totalRefunded = approved.reduce((sum, r) => sum + r.amount, 0);
    return { pending, approvedCount: approved.length, rejected, totalRefunded };
  }, [requests]);

  const filtered = useMemo(() => {
    if (statusFilter === "ALL") return requests;
    return requests.filter((r) => r.status === statusFilter);
  }, [requests, statusFilter]);

  const openReview = (item: AdminRefundRequest, action: "APPROVE" | "REJECT") => {
    setReviewTarget({ item, action });
    setAdminNote(
      action === "APPROVE"
        ? "Đã duyệt hoàn tiền theo chính sách rạp."
        : "Không đáp ứng điều kiện hoàn tiền."
    );
  };

  const handleSubmitReview = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!reviewTarget) return;
    setSubmitting(true);
    try {
      if (reviewTarget.action === "APPROVE") {
        await RefundsApis.approve(reviewTarget.item.id, adminNote);
        message.success(`Đã duyệt hoàn tiền đơn #${reviewTarget.item.bookingCode}`);
      } else {
        await RefundsApis.reject(reviewTarget.item.id, adminNote);
        message.success(`Đã từ chối yêu cầu hoàn tiền đơn #${reviewTarget.item.bookingCode}`);
      }
      setReviewTarget(null);
      await loadRequests();
    } catch (err: any) {
      message.error(err?.response?.data?.message || "Xử lý yêu cầu hoàn tiền thất bại");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
            <RotateCcw className="text-red-500" size={24} />
            Quản lý Yêu cầu Hoàn tiền (Admin)
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            Xét duyệt hoặc từ chối yêu cầu hoàn tiền từ khách hàng; tự động nhả ghế, hủy vé và ghi AuditLog.
          </p>
        </div>
        <Button icon={<RefreshCw size={14} />} onClick={loadRequests} loading={loading}>
          Làm mới
        </Button>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="Đang chờ duyệt"
          value={String(stats.pending)}
          valueColor="text-amber-400"
          icon={<Clock size={22} />}
        />
        <StatCard
          title="Đã duyệt hoàn"
          value={String(stats.approvedCount)}
          valueColor="text-emerald-400"
          icon={<CheckCircle2 size={22} />}
        />
        <StatCard
          title="Đã từ chối"
          value={String(stats.rejected)}
          valueColor="text-red-400"
          icon={<XCircle size={22} />}
        />
        <StatCard
          title="Tổng tiền đã hoàn"
          value={`${stats.totalRefunded.toLocaleString("vi-VN")}đ`}
          valueColor="text-white"
          icon={<DollarSign size={22} />}
        />
      </div>

      <div className="flex flex-wrap gap-2">
        {(["ALL", "PENDING", "APPROVED", "REJECTED"] as const).map((st) => (
          <button
            key={st}
            type="button"
            onClick={() => setStatusFilter(st)}
            className={`rounded-lg border px-3.5 py-1.5 text-xs font-semibold transition ${
              statusFilter === st
                ? "border-red-500 bg-red-600 text-white"
                : "border-dark-100 bg-[#13161c] text-gray-300 hover:text-white"
            }`}
          >
            {st === "ALL" ? "Tất cả" : STATUS_LABEL[st]}
          </button>
        ))}
      </div>

      <div className="overflow-hidden rounded-xl border border-dark-100 bg-[#13161c]">
        {loading ? (
          <div className="flex h-48 items-center justify-center">
            <div className="h-8 w-8 animate-spin rounded-full border-2 border-red-500 border-t-transparent" />
          </div>
        ) : filtered.length === 0 ? (
          <div className="py-12 text-center text-sm text-gray-400">
            Không có yêu cầu hoàn tiền nào.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="border-b border-dark-100 bg-[#0f1115] text-xs uppercase text-gray-400">
                  <th className="py-3 px-4">Mã đơn &amp; Phim</th>
                  <th className="py-3 px-4">Khách hàng</th>
                  <th className="py-3 px-4">Số tiền</th>
                  <th className="py-3 px-4">Lý do khách gửi</th>
                  <th className="py-3 px-4">Trạng thái</th>
                  <th className="py-3 px-4 text-right">Xét duyệt</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-dark-100">
                {filtered.map((item) => (
                  <tr key={item.id} className="hover:bg-[#1a1d24]/60">
                    <td className="py-3 px-4">
                      <p className="font-mono font-bold text-white">#{item.bookingCode}</p>
                      <p className="text-xs text-gray-400 truncate max-w-[200px]">
                        {item.movieTitle}
                      </p>
                    </td>
                    <td className="py-3 px-4">
                      <p className="text-white font-medium">{item.userFullName}</p>
                      <p className="text-xs text-gray-500">{item.userEmail}</p>
                    </td>
                    <td className="py-3 px-4 font-bold text-white tabular-nums">
                      {item.amount.toLocaleString("vi-VN")}đ
                    </td>
                    <td className="py-3 px-4">
                      <p className="text-gray-300 text-xs max-w-[260px] line-clamp-2">
                        {item.reason}
                      </p>
                      {item.adminNote && (
                        <p className="text-[11px] text-gray-500 mt-1">Admin: {item.adminNote}</p>
                      )}
                    </td>
                    <td className="py-3 px-4">
                      <span
                        className={`inline-flex rounded-full border px-2.5 py-0.5 text-xs font-medium ${STATUS_BADGE[item.status]}`}
                      >
                        {STATUS_LABEL[item.status]}
                      </span>
                    </td>
                    <td className="py-3 px-4 text-right">
                      {item.status === "PENDING" ? (
                        <div className="inline-flex gap-2">
                          <Button
                            size="small"
                            type="primary"
                            danger
                            onClick={() => openReview(item, "APPROVE")}
                          >
                            Duyệt hoàn
                          </Button>
                          <Button size="small" onClick={() => openReview(item, "REJECT")}>
                            Từ chối
                          </Button>
                        </div>
                      ) : (
                        <span className="text-xs text-gray-500">
                          {item.reviewedByName ? `Bởi ${item.reviewedByName}` : "Đã xử lý"}
                        </span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <Modal
        open={Boolean(reviewTarget)}
        onCancel={() => !submitting && setReviewTarget(null)}
        footer={null}
        title={
          reviewTarget?.action === "APPROVE"
            ? `Duyệt hoàn tiền đơn #${reviewTarget?.item.bookingCode}`
            : `Từ chối yêu cầu hoàn tiền #${reviewTarget?.item.bookingCode}`
        }
        destroyOnClose
      >
        {reviewTarget && (
          <form onSubmit={handleSubmitReview} className="space-y-4 mt-3">
            <div className="rounded-lg border border-dark-100 bg-[#0f1115] p-3 text-xs space-y-1 text-gray-300">
              <p>
                Số tiền hoàn:{" "}
                <span className="text-white font-bold">
                  {reviewTarget.item.amount.toLocaleString("vi-VN")}đ
                </span>
              </p>
              <p>Lý do khách hàng: {reviewTarget.item.reason}</p>
            </div>
            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                Ghi chú phản hồi (gửi email cho khách hàng)
              </label>
              <textarea
                rows={3}
                value={adminNote}
                onChange={(e) => setAdminNote(e.target.value)}
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
              />
            </div>
            <div className="flex justify-end gap-2 pt-2">
              <Button onClick={() => setReviewTarget(null)} disabled={submitting}>
                Hủy
              </Button>
              <Button
                type="primary"
                danger={reviewTarget.action === "APPROVE"}
                htmlType="submit"
                loading={submitting}
              >
                {reviewTarget.action === "APPROVE" ? "Xác nhận hoàn tiền" : "Xác nhận từ chối"}
              </Button>
            </div>
          </form>
        )}
      </Modal>
    </div>
  );
}
