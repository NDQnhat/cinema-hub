import { AlertTriangle, Ban, X } from "lucide-react";
import { createPortal } from "react-dom";
import type { SoftDeletePreviewDTO } from "../types/response_type/SoftDeletePreviewDto";

type BlockedModalProps = {
  preview: SoftDeletePreviewDTO | null;
  onClose: () => void;
};

type ConfirmModalProps = {
  preview: SoftDeletePreviewDTO | null;
  confirmText: string;
  loading?: boolean;
  onConfirmTextChange: (value: string) => void;
  onClose: () => void;
  onConfirm: () => void;
};

const formatTime = (value: string) => {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString("vi-VN", {
    hour: "2-digit",
    minute: "2-digit",
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
  });
};

const normalizeConfirmText = (value: string) =>
  value.trim().normalize("NFD").replace(/[\u0300-\u036f]/g, "").toUpperCase();

export const SoftDeleteBlockedModal = ({ preview, onClose }: BlockedModalProps) => {
  if (!preview) return null;

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115]/90 px-4">
      <div className="w-full max-w-3xl rounded-lg border border-red-500/30 bg-gray-900 shadow-2xl">
        <div className="flex items-start justify-between border-b border-red-500/20 p-6">
          <div className="flex gap-3">
            <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-red-500/15 text-red-400">
              <Ban size={24} />
            </div>
            <div>
              <h3 className="text-lg font-bold text-white">Khong the xoa {preview.targetName}</h3>
              <p className="mt-1 text-sm text-red-200">
                He thong phat hien suat chieu hoac ve dang rang buoc voi du lieu nay.
              </p>
            </div>
          </div>
          <button onClick={onClose} className="rounded-lg p-2 text-gray-400 transition hover:bg-white/5 hover:text-white">
            <X size={20} />
          </button>
        </div>

        <div className="max-h-[60vh] space-y-5 overflow-y-auto p-6">
          {preview.showtimes.length > 0 && (
            <section>
              <h4 className="mb-3 text-sm font-semibold uppercase text-red-300">Lich chieu chua dien ra</h4>
              <div className="space-y-2">
                {preview.showtimes.map((item) => (
                  <div key={item.showtimeId} className="rounded-lg border border-red-500/15 bg-red-500/10 p-4 text-sm">
                    <div className="font-semibold text-white">{item.movieTitle}</div>
                    <div className="mt-1 text-gray-300">
                      Phong {item.roomName} - {formatTime(item.startTime)} - {item.status}
                    </div>
                  </div>
                ))}
              </div>
            </section>
          )}

          {preview.tickets.length > 0 && (
            <section>
              <h4 className="mb-3 text-sm font-semibold uppercase text-red-300">Ve da ban ra</h4>
              <div className="space-y-2">
                {preview.tickets.map((item) => (
                  <div key={item.ticketId} className="rounded-lg border border-red-500/15 bg-red-500/10 p-4 text-sm">
                    <div className="font-semibold text-white">
                      {item.ticketCode} - {item.movieTitle}
                    </div>
                    <div className="mt-1 text-gray-300">
                      Phong {item.roomName} - {formatTime(item.startTime)} - {item.status}
                    </div>
                  </div>
                ))}
              </div>
            </section>
          )}
        </div>

        <div className="flex justify-end border-t border-dark-100 p-5">
          <button onClick={onClose} className="rounded-lg bg-dark-200 px-6 py-2.5 text-sm font-semibold text-white transition hover:bg-dark-100">
            Dong
          </button>
        </div>
      </div>
    </div>,
    document.body
  );
};

export const SoftDeleteConfirmModal = ({
  preview,
  confirmText,
  loading,
  onConfirmTextChange,
  onClose,
  onConfirm,
}: ConfirmModalProps) => {
  if (!preview) return null;

  const enabled = normalizeConfirmText(confirmText) === "XOA" && !loading;

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115]/90 px-4">
      <div className="w-full max-w-lg rounded-lg border border-amber-500/30 bg-gray-900 shadow-2xl">
        <div className="flex items-start gap-3 border-b border-amber-500/20 p-6">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-amber-500/15 text-amber-300">
            <AlertTriangle size={24} />
          </div>
          <div>
            <h3 className="text-lg font-bold text-white">Xac nhan xoa mem</h3>
            <p className="mt-1 text-sm text-gray-300">
              Hanh dong nay se an toan bo {preview.roomCount} phong va {preview.seatCount} ghe thuoc {preview.targetName}.
            </p>
          </div>
        </div>

        <div className="space-y-4 p-6">
          <div className="rounded-lg border border-amber-500/20 bg-amber-500/10 p-4 text-sm text-amber-100">
            Du lieu se duoc an khoi man hinh quan tri, nhung van giu lai de bao toan lich su van hanh.
          </div>
          <label className="block">
            <span className="mb-2 block text-sm font-semibold text-gray-200">Nhap XÓA de kich hoat nut xac nhan</span>
            <input
              value={confirmText}
              onChange={(event) => onConfirmTextChange(event.target.value)}
              className="w-full rounded-lg border border-dark-100 bg-dark-200 px-4 py-2.5 text-white outline-none transition focus:border-amber-400"
              placeholder="XÓA"
            />
          </label>
        </div>

        <div className="flex gap-3 border-t border-dark-100 p-5">
          <button onClick={onClose} className="flex-1 rounded-lg bg-dark-200 px-6 py-2.5 text-sm font-semibold text-white transition hover:bg-dark-100">
            Huy
          </button>
          <button
            onClick={onConfirm}
            disabled={!enabled}
            className="flex-1 rounded-lg bg-amber-500 px-6 py-2.5 text-sm font-semibold text-gray-950 transition hover:bg-amber-400 disabled:cursor-not-allowed disabled:bg-gray-700 disabled:text-gray-400"
          >
            {loading ? "Dang xoa..." : "Xac nhan"}
          </button>
        </div>
      </div>
    </div>,
    document.body
  );
};
