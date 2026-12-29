import React, { useState } from "react";
import { message } from "antd";
import {
  Camera,
  CheckCircle2,
  QrCode,
  ScanLine,
  Upload,
  XCircle,
} from "lucide-react";
import { StaffApis, type StaffTicketScanResult } from "../../apis/cores/staff.apis";
import { getErrorMessage } from "../../apis/cores/types";

interface CheckInHistoryEntry {
  key: string;
  input: string;
  success: boolean;
  message: string;
  ticketCode?: string;
  checkedInAt?: string;
  timestamp: string;
}

export default function StaffCheckInPage() {
  const [qrInput, setQrInput] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [lastResult, setLastResult] = useState<{
    success: boolean;
    message: string;
    ticket?: StaffTicketScanResult;
  } | null>(null);
  const [history, setHistory] = useState<CheckInHistoryEntry[]>([]);

  const recordHistory = (entry: Omit<CheckInHistoryEntry, "key" | "timestamp">) => {
    setHistory((prev) => [
      {
        ...entry,
        key: `${Date.now()}-${Math.random()}`,
        timestamp: new Date().toLocaleTimeString("vi-VN"),
      },
      ...prev.slice(0, 14),
    ]);
  };

  const handleScanCode = async (e: React.FormEvent) => {
    e.preventDefault();
    const value = qrInput.trim();
    if (!value) {
      message.warning("Vui lòng nhập hoặc quét mã vé / mã QR");
      return;
    }

    setSubmitting(true);
    try {
      const ticket = await StaffApis.checkInByCode(value);
      const okMsg = `Check-in thành công vé ${ticket.ticketCode}`;
      setLastResult({ success: true, message: okMsg, ticket });
      recordHistory({
        input: value,
        success: true,
        message: okMsg,
        ticketCode: ticket.ticketCode,
        checkedInAt: ticket.checkedInAt,
      });
      message.success(okMsg);
      setQrInput("");
    } catch (err: unknown) {
      const errMsg = getErrorMessage(err, "Mã vé không hợp lệ hoặc đã sử dụng");
      setLastResult({ success: false, message: errMsg });
      recordHistory({ input: value, success: false, message: errMsg });
      message.error(errMsg);
    } finally {
      setSubmitting(false);
    }
  };

  const handleUploadQrImage = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;

    setUploading(true);
    try {
      const ticket = await StaffApis.checkInByImage(file);
      const okMsg = `Quét ảnh thành công — Vé ${ticket.ticketCode} đã check-in`;
      setLastResult({ success: true, message: okMsg, ticket });
      recordHistory({
        input: `[Ảnh] ${file.name}`,
        success: true,
        message: okMsg,
        ticketCode: ticket.ticketCode,
        checkedInAt: ticket.checkedInAt,
      });
      message.success(okMsg);
    } catch (err: unknown) {
      const errMsg = getErrorMessage(err, "Không thể giải mã QR từ ảnh");
      setLastResult({ success: false, message: errMsg });
      recordHistory({ input: `[Ảnh] ${file.name}`, success: false, message: errMsg });
      message.error(errMsg);
    } finally {
      setUploading(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
          <QrCode className="text-red-500" size={26} />
          Soát vé QR Check-in
        </h1>
        <p className="text-sm text-gray-400 mt-1">
          Quét mã QR từ máy quét cầm tay, nhập mã vé thủ công hoặc tải ảnh QR từ khách hàng.
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Input / Upload card */}
        <div className="rounded-xl border border-dark-100 bg-[#13161c] p-6 space-y-5">
          <form onSubmit={handleScanCode} className="space-y-4">
            <label className="block text-xs font-semibold uppercase tracking-wider text-gray-400">
              Mã QR / Mã vé (Hỗ trợ máy quét nối USB)
            </label>
            <div className="flex gap-2">
              <div className="relative flex-1">
                <ScanLine className="absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-500" size={18} />
                <input
                  type="text"
                  autoFocus
                  value={qrInput}
                  onChange={(e) => setQrInput(e.target.value)}
                  placeholder="Token hoặc URL QR đầy đủ từ vé"
                  className="w-full rounded-lg border border-dark-100 bg-[#0f1115] pl-10 pr-4 py-3 text-sm text-white placeholder-gray-500 focus:border-red-500 focus:outline-none font-mono"
                />
              </div>
              <button
                type="submit"
                disabled={submitting || !qrInput.trim()}
                className="rounded-lg bg-red-600 px-5 py-3 text-sm font-semibold text-white hover:bg-red-700 disabled:opacity-50 transition cursor-pointer shrink-0"
              >
                {submitting ? "Đang soát..." : "Check-in"}
              </button>
            </div>
          </form>

          <div className="border-t border-dark-100 pt-5">
            <label className="block text-xs font-semibold uppercase tracking-wider text-gray-400 mb-3">
              Hoặc tải lên ảnh chụp mã QR
            </label>
            <label className="flex flex-col items-center justify-center rounded-xl border-2 border-dashed border-dark-100 bg-[#0f1115] p-6 hover:border-red-500/50 transition cursor-pointer">
              <Camera size={28} className="text-red-400 mb-2" />
              <span className="text-sm font-medium text-white">
                {uploading ? "Đang giải mã QR..." : "Chọn ảnh QR (.png, .jpg, tối đa 5MB)"}
              </span>
              <span className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                <Upload size={12} /> Nhấn để tải ảnh từ máy tính
              </span>
              <input
                type="file"
                accept="image/png,image/jpeg,image/gif"
                disabled={uploading}
                onChange={handleUploadQrImage}
                className="hidden"
              />
            </label>
          </div>
        </div>

        {/* Result & Recent Scans */}
        <div className="rounded-xl border border-dark-100 bg-[#13161c] p-6 space-y-5">
          <h2 className="text-sm font-semibold uppercase tracking-wider text-gray-400">
            Kết quả soát vé gần nhất
          </h2>

          {lastResult ? (
            <div
              className={`rounded-xl border p-4 flex items-start gap-3 ${
                lastResult.success
                  ? "border-emerald-500/40 bg-emerald-950/30"
                  : "border-red-500/40 bg-red-950/30"
              }`}
            >
              {lastResult.success ? (
                <CheckCircle2 className="text-emerald-400 shrink-0 mt-0.5" size={24} />
              ) : (
                <XCircle className="text-red-400 shrink-0 mt-0.5" size={24} />
              )}
              <div>
                <p
                  className={`font-bold text-base ${
                    lastResult.success ? "text-emerald-300" : "text-red-300"
                  }`}
                >
                  {lastResult.success ? "HỢP LỆ — CHO PHÉP VÀO RẠP" : "TỪ CHỐI CHECK-IN"}
                </p>
                <p className="text-sm text-gray-200 mt-1">{lastResult.message}</p>
                {lastResult.ticket && (
                  <p className="text-xs text-gray-400 mt-2 font-mono">
                    Mã vé: {lastResult.ticket.ticketCode} • Trạng thái: {lastResult.ticket.status}
                  </p>
                )}
              </div>
            </div>
          ) : (
            <div className="rounded-xl border border-dark-100 bg-[#0f1115] p-6 text-center text-sm text-gray-500">
              Chưa có lượt soát vé nào trong phiên này.
            </div>
          )}

          <div>
            <h3 className="text-xs font-semibold uppercase tracking-wider text-gray-400 mb-3">
              Lịch sử phiên làm việc ({history.length})
            </h3>
            <div className="space-y-2 max-h-60 overflow-y-auto pr-1">
              {history.map((item) => (
                <div
                  key={item.key}
                  className="flex items-center justify-between gap-3 rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-xs"
                >
                  <div className="min-w-0 flex items-center gap-2">
                    <span
                      className={`h-2 w-2 rounded-full shrink-0 ${
                        item.success ? "bg-emerald-400" : "bg-red-400"
                      }`}
                    />
                    <span className="text-gray-200 truncate">{item.message}</span>
                  </div>
                  <span className="text-gray-500 shrink-0 tabular-nums">{item.timestamp}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
