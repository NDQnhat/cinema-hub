import React, { useEffect, useMemo, useState } from "react";
import { Button, Modal, message } from "antd";
import { getErrorMessage } from "../apis/cores/types";
import {
  CheckCircle2,
  Clock,
  DollarSign,
  Eye,
  RefreshCw,
  RotateCcw,
  ShieldCheck,
  Upload,
  XCircle,
} from "lucide-react";
import { StatCard } from "../../components/StatCard";
import {
  type AdminRefundRequest,
  REJECTION_REASON_OPTIONS,
  type RejectionReasonCode,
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

const formatCountdown = (seconds: number): string => {
  const s = Math.max(0, Math.floor(seconds));
  const mm = String(Math.floor(s / 60)).padStart(2, "0");
  const ss = String(s % 60).padStart(2, "0");
  return `${mm}:${ss}`;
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
  const [rejectionCode, setRejectionCode] = useState<RejectionReasonCode>("INVALID_BANK_ACCOUNT");
  const [proofFile, setProofFile] = useState<File | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const [proofViewer, setProofViewer] = useState<{
    item: AdminRefundRequest;
    url: string;
    expiresIn: number;
    loading: boolean;
  } | null>(null);
  const proofReqIdRef = React.useRef(0);

  const loadRequests = async () => {
    setLoading(true);
    try {
      const list = await RefundsApis.getAll("ALL");
      setRequests(list);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tải danh sách yêu cầu hoàn tiền"));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadRequests();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  // Countdown for the 10-minute expiring signed proof URL.
  const proofActive = Boolean(proofViewer?.url && proofViewer.expiresIn > 0);
  useEffect(() => {
    if (!proofActive) return;
    const timer = window.setInterval(() => {
      setProofViewer((prev) =>
        prev ? { ...prev, expiresIn: Math.max(0, prev.expiresIn - 1) } : null
      );
    }, 1000);
    return () => window.clearInterval(timer);
  }, [proofActive]);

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
    setProofFile(null);
    setRejectionCode("INVALID_BANK_ACCOUNT");
    setAdminNote(
      action === "APPROVE"
        ? "Đã chuyển khoản hoàn tiền thành công. Bạn có thể xem chứng từ bảo mật (hiệu lực 10 phút/lần mở)."
        : "Thông tin số tài khoản ngân hàng chưa chính xác. Vui lòng cập nhật lại và gửi lại yêu cầu."
    );
  };

  const handleOpenProof = async (item: AdminRefundRequest) => {
    const reqId = ++proofReqIdRef.current;
    setProofViewer({ item, url: "", expiresIn: 0, loading: true });
    try {
      const signed = await RefundsApis.getProofUrl(item.id);
      if (reqId !== proofReqIdRef.current) return;
      setProofViewer({
        item,
        url: signed.url,
        expiresIn: signed.expiresInSeconds || 600,
        loading: false,
      });
    } catch (err: unknown) {
      if (reqId !== proofReqIdRef.current) return;
      message.error(getErrorMessage(err, "Không thể lấy liên kết chứng từ bảo mật"));
      setProofViewer(null);
    }
  };

  const handleSubmitReview = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!reviewTarget || submitting) return;
    if (adminNote.length > 1000) {
      message.warning("Ghi chú phản hồi tối đa 1000 ký tự");
      return;
    }
    setSubmitting(true);
    try {
      if (reviewTarget.action === "APPROVE") {
        if (proofFile) {
          await RefundsApis.uploadProof(reviewTarget.item.id, proofFile);
          // Prevent re-uploading a duplicate orphan proof if approve fails and admin retries (AW-7)
          setProofFile(null);
          setReviewTarget((prev) =>
            prev ? { ...prev, item: { ...prev.item, hasProof: true } } : prev
          );
        }
        await RefundsApis.approve(reviewTarget.item.id, adminNote);
        message.success(`Đã duyệt hoàn tiền đơn #${reviewTarget.item.bookingCode}`);
      } else {
        await RefundsApis.reject(reviewTarget.item.id, adminNote, rejectionCode);
        message.success(`Đã từ chối yêu cầu hoàn tiền đơn #${reviewTarget.item.bookingCode}`);
      }
      setReviewTarget(null);
      setProofFile(null);
      await loadRequests();
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Xử lý yêu cầu hoàn tiền thất bại"));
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
            Kiểm tra tài khoản ngân hàng, đính kèm ảnh chứng từ bảo mật (Cloudinary Private • URL 10 phút) hoặc gửi lý do từ chối.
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
            {st === "ALL" ? "Tất cả" : `${STATUS_LABEL[st]}${st === "PENDING" && stats.pending > 0 ? ` (${stats.pending})` : ""}`}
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
                  <th className="py-3 px-4">Tài khoản nhận hoàn</th>
                  <th className="py-3 px-4">Số tiền</th>
                  <th className="py-3 px-4">Lý do</th>
                  <th className="py-3 px-4">Trạng thái</th>
                  <th className="py-3 px-4 text-right">Thao tác</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-dark-100">
                {filtered.map((item) => (
                  <tr key={item.id} className="hover:bg-[#1a1d24]/60">
                    <td className="py-3 px-4">
                      <p className="font-mono font-bold text-white">#{item.bookingCode}</p>
                      <p className="text-xs text-gray-400 truncate max-w-[180px]">
                        {item.movieTitle}
                      </p>
                    </td>
                    <td className="py-3 px-4">
                      <p className="text-white font-medium">{item.userFullName}</p>
                      <p className="text-xs text-gray-500">{item.userEmail}</p>
                    </td>
                    <td className="py-3 px-4">
                      {item.bankAccountNo ? (
                        <div className="flex items-center gap-2.5 min-w-[200px]">
                          {item.bankLogoUrl && (
                            <img
                              src={item.bankLogoUrl}
                              alt={item.bankShortName || item.bankName || "Bank"}
                              className="h-7 w-11 rounded bg-white p-0.5 object-contain shrink-0"
                            />
                          )}
                          <div className="text-xs leading-tight">
                            <p className="text-white font-semibold">
                              {item.bankShortName || item.bankName || "Ngân hàng"}{" "}
                              {item.bankBin && <span className="text-gray-500 font-normal">({item.bankBin})</span>}
                            </p>
                            <p className="font-mono text-amber-300 font-bold">{item.bankAccountNo}</p>
                            {item.bankAccountName && (
                              <p className="text-gray-400 uppercase">{item.bankAccountName}</p>
                            )}
                          </div>
                        </div>
                      ) : (
                        <span className="text-xs text-gray-500 italic">Chưa cung cấp</span>
                      )}
                    </td>
                    <td className="py-3 px-4 font-bold text-white tabular-nums">
                      {item.amount.toLocaleString("vi-VN")}đ
                    </td>
                    <td className="py-3 px-4">
                      <p className="text-gray-300 text-xs max-w-[220px] line-clamp-2">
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
                      <div className="inline-flex flex-wrap justify-end gap-1.5">
                        {item.hasProof && (
                          <Button
                            size="small"
                            icon={<Eye size={13} />}
                            onClick={() => handleOpenProof(item)}
                          >
                            Chứng từ
                          </Button>
                        )}
                        {item.status === "PENDING" ? (
                          <>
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
                          </>
                        ) : (
                          !item.hasProof && (
                            <span className="text-xs text-gray-500">
                              {item.reviewedByName ? `Bởi ${item.reviewedByName}` : "Đã xử lý"}
                            </span>
                          )
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Review Modal */}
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
            <div className="rounded-lg border border-dark-100 bg-[#0f1115] p-3 text-xs space-y-1.5 text-gray-300">
              <p>
                Số tiền hoàn:{" "}
                <span className="text-red-400 font-extrabold text-sm">
                  {reviewTarget.item.amount.toLocaleString("vi-VN")}đ
                </span>
              </p>
              {reviewTarget.item.bankAccountNo && (
                <div className="flex items-center gap-2 pt-1 border-t border-dark-100">
                  {reviewTarget.item.bankLogoUrl && (
                    <img
                      src={reviewTarget.item.bankLogoUrl}
                      alt={reviewTarget.item.bankShortName || "Bank"}
                      className="h-6 w-10 rounded bg-white p-0.5 object-contain"
                    />
                  )}
                  <div>
                    <p className="text-white font-semibold">
                      {reviewTarget.item.bankShortName || reviewTarget.item.bankName} (BIN: {reviewTarget.item.bankBin})
                    </p>
                    <p className="font-mono text-amber-300 font-bold">
                      {reviewTarget.item.bankAccountNo} — {reviewTarget.item.bankAccountName}
                    </p>
                  </div>
                </div>
              )}
              <p className="pt-1">Lý do khách hàng: {reviewTarget.item.reason}</p>
            </div>

            {reviewTarget.action === "APPROVE" ? (
              <div>
                <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                  Ảnh chứng từ chuyển khoản (Cloudinary Private • URL 10 phút)
                </label>
                <label className="flex items-center justify-center gap-2 rounded-lg border border-dashed border-dark-100 bg-[#0f1115] px-4 py-4 text-xs text-gray-300 cursor-pointer hover:border-red-500/60 transition">
                  <Upload size={15} className="text-red-400" />
                  <span>{proofFile ? proofFile.name : "Chọn ảnh bill chuyển khoản (JPEG/PNG/WebP, ≤ 5 MB)"}</span>
                  <input
                    type="file"
                    accept="image/jpeg,image/png,image/gif,image/webp"
                    className="hidden"
                    onChange={(e) => {
                      const file = e.target.files?.[0] || null;
                      if (file && file.size > 5 * 1024 * 1024) {
                        message.warning("Ảnh chứng từ không được vượt quá 5 MB");
                        e.target.value = "";
                        setProofFile(null);
                        return;
                      }
                      setProofFile(file);
                    }}
                  />
                </label>
                <p className="text-[11px] text-gray-500 mt-1 flex items-center gap-1">
                  <ShieldCheck size={12} className="text-emerald-400" />
                  Ảnh được lưu ở chế độ riêng tư (authenticated); liên kết xem tự hết hạn sau 10 phút.
                </p>
              </div>
            ) : (
              <div>
                <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                  Lý do từ chối
                </label>
                <select
                  value={rejectionCode}
                  onChange={(e) => {
                    const next = e.target.value as RejectionReasonCode;
                    setRejectionCode(next);
                    const found = REJECTION_REASON_OPTIONS.find((o) => o.value === next);
                    if (found) setAdminNote(found.label);
                  }}
                  className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
                >
                  {REJECTION_REASON_OPTIONS.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
              </div>
            )}

            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
                Ghi chú phản hồi (gửi email cho khách hàng)
              </label>
              <textarea
                rows={3}
                maxLength={1000}
                value={adminNote}
                onChange={(e) => setAdminNote(e.target.value)}
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
              />
              <p className="text-[11px] text-gray-500 mt-1 text-right">{adminNote.length}/1000</p>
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

      {/* Signed Proof Viewer Modal */}
      <Modal
        open={Boolean(proofViewer)}
        onCancel={() => setProofViewer(null)}
        footer={null}
        title={`Chứng từ hoàn tiền #${proofViewer?.item.bookingCode || ""}`}
        destroyOnClose
      >
        {proofViewer && (
          <div className="space-y-4 mt-3 text-center">
            {proofViewer.loading ? (
              <div className="py-10 text-sm text-gray-400">Đang cấp liên kết bảo mật...</div>
            ) : proofViewer.expiresIn <= 0 ? (
              <div className="py-8 space-y-3">
                <p className="text-sm text-amber-300">Liên kết chứng từ đã hết hạn (10 phút).</p>
                <Button type="primary" danger onClick={() => handleOpenProof(proofViewer.item)}>
                  Làm mới liên kết xem
                </Button>
              </div>
            ) : (
              <>
                <img
                  src={proofViewer.url}
                  alt="Chứng từ hoàn tiền"
                  className="max-h-[420px] w-full object-contain rounded-lg border border-dark-100 bg-black"
                />
                <div className="flex items-center justify-between text-xs text-gray-400">
                  <span className="inline-flex items-center gap-1.5 text-emerald-400">
                    <ShieldCheck size={14} />
                    Liên kết bảo mật còn hiệu lực: <strong className="font-mono text-white">{formatCountdown(proofViewer.expiresIn)}</strong>
                  </span>
                  <Button size="small" icon={<RefreshCw size={12} />} onClick={() => handleOpenProof(proofViewer.item)}>
                    Làm mới key
                  </Button>
                </div>
              </>
            )}
          </div>
        )}
      </Modal>
    </div>
  );
}
