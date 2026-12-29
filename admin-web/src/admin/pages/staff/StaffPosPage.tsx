import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Button, Modal, message } from "antd";
import { getErrorMessage, getErrorStatus } from "../../apis/cores/types";
import {
  AlertTriangle,
  Banknote,
  Coffee,
  Download,
  Monitor,
  Printer,
  QrCode,
  RefreshCw,
  ShoppingBag,
  Ticket,
  UserPlus,
  Users,
} from "lucide-react";
import {
  StaffApis,
  type StaffBookingItem,
  type StaffComboOption,
  type StaffCustomer,
  type StaffSeatItem,
  type StaffShowtimeOption,
} from "../../apis/cores/staff.apis";
import { validateNoSingleSeatGap } from "../../../utils/seatGapRule";
import { downloadBookingTicketPdf, printBookingTicket } from "../../../utils/ticketPdf";

const BASE_API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1";
const MAX_COMBO_QUANTITY = 50;

const parseStrictCashVnd = (raw: string): number | null => {
  const trimmed = raw.trim().replace(/\s+/g, "");
  if (!trimmed) return 0;
  if (!/^\d+$/.test(trimmed)) return null;
  const parsed = Number(trimmed);
  return Number.isSafeInteger(parsed) && parsed >= 0 ? parsed : null;
};

const todayIso = () => {
  const d = new Date();
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
};

export default function StaffPosPage() {
  const [cinemas, setCinemas] = useState<Array<{ id: number; name: string }>>([]);
  const [selectedCinemaId, setSelectedCinemaId] = useState<number>(0);
  const [selectedDate, setSelectedDate] = useState<string>(todayIso());
  const [showtimes, setShowtimes] = useState<StaffShowtimeOption[]>([]);
  const [selectedShowtimeId, setSelectedShowtimeId] = useState<number>(0);
  const [loadingShowtimes, setLoadingShowtimes] = useState(false);

  const [seats, setSeats] = useState<StaffSeatItem[]>([]);
  const [loadingSeats, setLoadingSeats] = useState(false);
  const [selectedSeatIds, setSelectedSeatIds] = useState<number[]>([]);

  const [combos, setCombos] = useState<StaffComboOption[]>([]);
  const [comboQty, setComboQty] = useState<Record<number, number>>({});

  const [customerMode, setCustomerMode] = useState<"WALK_IN" | "MEMBER">("WALK_IN");
  const [customerSearch, setCustomerSearch] = useState("");
  const [customers, setCustomers] = useState<StaffCustomer[]>([]);
  const [selectedCustomerId, setSelectedCustomerId] = useState<number | null>(null);
  const [quickCustOpen, setQuickCustOpen] = useState(false);
  const [quickCustForm, setQuickCustForm] = useState({ fullName: "", email: "", phone: "" });
  const [quickCustSaving, setQuickCustSaving] = useState(false);

  const [paymentMethod, setPaymentMethod] = useState<"CASH" | "SEPAY">("CASH");
  const [submitting, setSubmitting] = useState(false);
  const [completedBooking, setCompletedBooking] = useState<StaffBookingItem | null>(null);
  const [cashSummary, setCashSummary] = useState<{ given: number; change: number } | null>(null);
  const [cashModalOpen, setCashModalOpen] = useState(false);
  const [cashGivenInput, setCashGivenInput] = useState<string>("");
  const [sepaySession, setSepaySession] = useState<{
    bookingId: number;
    orderCode: string;
    qrUrl: string;
    amount: number;
    transferContent: string;
  } | null>(null);
  const [sepayStatus, setSepayStatus] = useState<"PENDING" | "SUCCESS" | "FAILED">("PENDING");
  const [sepayChecking, setSepayChecking] = useState(false);
  const [sepayCancelling, setSepayCancelling] = useState(false);
  const [pdfBusy, setPdfBusy] = useState(false);

  const eventSourceRef = useRef<EventSource | null>(null);
  const showtimesReqIdRef = useRef(0);
  const seatsReqIdRef = useRef(0);
  const selectedSeatIdsRef = useRef<number[]>([]);
  const sepayFinalizedRef = useRef(false);

  useEffect(() => {
    selectedSeatIdsRef.current = selectedSeatIds;
  }, [selectedSeatIds]);

  useEffect(() => {
    if (!sepaySession && !submitting) return;
    const onBeforeUnload = (evt: BeforeUnloadEvent) => {
      evt.preventDefault();
      evt.returnValue = "";
    };
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [sepaySession, submitting]);

  const refreshCombos = useCallback(async () => {
    try {
      const comboList = await StaffApis.getCombos();
      setCombos(comboList.filter((c) => c.isActive));
    } catch {
      // non-fatal background refresh
    }
  }, []);

  const loadInitialCatalog = useCallback(async () => {
    try {
      const [cinemaList, comboList] = await Promise.all([
        StaffApis.getCinemas(),
        StaffApis.getCombos(),
      ]);
      setCinemas(cinemaList);
      setCombos(comboList.filter((c) => c.isActive));
      if (cinemaList.length > 0) {
        setSelectedCinemaId((prev) => (prev > 0 ? prev : cinemaList[0].id));
      }
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tải danh sách rạp / combo"));
    }
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadInitialCatalog();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [loadInitialCatalog]);

  const loadShowtimes = useCallback(async () => {
    if (!selectedCinemaId || !selectedDate) return;
    const reqId = ++showtimesReqIdRef.current;
    setLoadingShowtimes(true);
    setSelectedShowtimeId(0);
    setSeats([]);
    setSelectedSeatIds([]);
    try {
      const cinemaObj = cinemas.find((c) => c.id === selectedCinemaId);
      const list = await StaffApis.getShowtimesByCinemaAndDate(
        selectedCinemaId,
        selectedDate,
        cinemaObj?.name || ""
      );
      if (reqId !== showtimesReqIdRef.current) return;
      setShowtimes(list);
      if (list.length > 0) {
        setSelectedShowtimeId(list[0].id);
      }
    } catch (err: unknown) {
      if (reqId !== showtimesReqIdRef.current) return;
      message.error(getErrorMessage(err, "Không thể tải suất chiếu"));
    } finally {
      if (reqId === showtimesReqIdRef.current) setLoadingShowtimes(false);
    }
  }, [selectedCinemaId, selectedDate, cinemas]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadShowtimes();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [loadShowtimes]);

  const loadSeats = useCallback(async (stId: number) => {
    if (!stId) return;
    const reqId = ++seatsReqIdRef.current;
    setLoadingSeats(true);
    try {
      const data = await StaffApis.getSeatsByShowtime(stId);
      if (reqId !== seatsReqIdRef.current) return;
      setSeats(data);
    } catch (err: unknown) {
      if (reqId !== seatsReqIdRef.current) return;
      message.error(getErrorMessage(err, "Không thể tải sơ đồ ghế"));
    } finally {
      if (reqId === seatsReqIdRef.current) setLoadingSeats(false);
    }
  }, []);

  // Load seats + SSE real-time subscription
  useEffect(() => {
    if (!selectedShowtimeId) return;
    const initTimer = window.setTimeout(() => {
      setSeats([]);
      setSelectedSeatIds([]);
      void loadSeats(selectedShowtimeId);
    }, 0);

    if (eventSourceRef.current) {
      eventSourceRef.current.close();
      eventSourceRef.current = null;
    }

    const es = new EventSource(
      `${BASE_API_URL}/seats/showtime/${selectedShowtimeId}/stream`,
      { withCredentials: true }
    );
    eventSourceRef.current = es;

    es.addEventListener("seat-update", (evt: MessageEvent) => {
      try {
        const update = JSON.parse(evt.data) as {
          seat_id?: number;
          seatId?: number;
          status?: StaffSeatItem["status"];
        };
        const targetId = update.seat_id ?? update.seatId;
        if (!targetId || !update.status) return;
        const nextStatus = String(update.status).toUpperCase() as StaffSeatItem["status"];

        setSeats((prev) =>
          prev.map((s) => (s.id === targetId ? { ...s, status: nextStatus } : s))
        );

        if (nextStatus !== "AVAILABLE") {
          if (selectedSeatIdsRef.current.includes(targetId)) {
            message.warning("Một ghế bạn đang chọn vừa được khách/quầy khác giữ hoặc đặt");
            setSelectedSeatIds((prev) => prev.filter((id) => id !== targetId));
          }
        }
      } catch {
        // ignore malformed SSE chunk
      }
    });

    return () => {
      window.clearTimeout(initTimer);
      es.close();
      eventSourceRef.current = null;
    };
  }, [selectedShowtimeId, loadSeats]);

  const handleSearchCustomers = async () => {
    try {
      const list = await StaffApis.searchCustomers(customerSearch);
      setCustomers(list);
      setSelectedCustomerId((prev) => {
        if (list.length === 0) return null;
        return prev && list.some((c) => c.id === prev) ? prev : list[0].id;
      });
    } catch {
      message.error("Không thể tìm khách hàng");
    }
  };

  useEffect(() => {
    if (customerMode !== "MEMBER" || customers.length > 0) return;
    const timer = window.setTimeout(() => {
      void handleSearchCustomers();
    }, 0);
    return () => window.clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [customerMode]);

  const groupedRows = useMemo(() => {
    const map = new Map<string, StaffSeatItem[]>();
    for (const s of seats) {
      const key = s.row || "?";
      const arr = map.get(key) || [];
      arr.push(s);
      map.set(key, arr);
    }
    for (const [, arr] of map) {
      arr.sort((a, b) => a.column - b.column);
    }
    return Array.from(map.entries()).sort((a, b) => a[0].localeCompare(b[0]));
  }, [seats]);

  const selectedSeats = useMemo(
    () => seats.filter((s) => selectedSeatIds.includes(s.id)),
    [seats, selectedSeatIds]
  );

  const gapValidation = useMemo(
    () => validateNoSingleSeatGap(seats, selectedSeats),
    [seats, selectedSeats]
  );

  const ticketTotal = useMemo(
    () => selectedSeats.reduce((sum, s) => sum + Number(s.price || 0), 0),
    [selectedSeats]
  );

  const comboTotal = useMemo(
    () =>
      combos.reduce((sum, c) => {
        const q = comboQty[c.id] || 0;
        return sum + q * c.price;
      }, 0),
    [combos, comboQty]
  );

  const grandTotal = ticketTotal + comboTotal;

  const toggleSeat = (seat: StaffSeatItem) => {
    if (seat.status !== "AVAILABLE") return;
    setSelectedSeatIds((prev) =>
      prev.includes(seat.id) ? prev.filter((id) => id !== seat.id) : [...prev, seat.id]
    );
  };

  const updateComboQty = (combo: StaffComboOption, delta: number) => {
    const maxAllowed = Math.min(combo.stock, MAX_COMBO_QUANTITY);
    setComboQty((prev) => {
      const current = prev[combo.id] || 0;
      const next = Math.max(0, Math.min(maxAllowed, current + delta));
      return { ...prev, [combo.id]: next };
    });
  };

  const handleQuickCreateCustomer = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!quickCustForm.fullName.trim() || !quickCustForm.email.trim()) {
      message.warning("Vui lòng nhập họ tên và email");
      return;
    }
    setQuickCustSaving(true);
    try {
      const created = await StaffApis.createCustomer(quickCustForm);
      message.success(`Đã tạo khách hàng ${created.fullName}`);
      setCustomers((prev) => [created, ...prev]);
      setSelectedCustomerId(created.id);
      setCustomerMode("MEMBER");
      setQuickCustOpen(false);
      setQuickCustForm({ fullName: "", email: "", phone: "" });
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Tạo khách hàng thất bại"));
    } finally {
      setQuickCustSaving(false);
    }
  };

  const cancelPendingBookingBestEffort = async (bookingId: number | null) => {
    if (!bookingId) return;
    try {
      await StaffApis.updateBookingStatus(bookingId, "CANCELLED");
    } catch {
      // best-effort cleanup; scheduler expires unpaid bookings otherwise
    }
  };

  const createPendingBookingWithCombos = async (): Promise<StaffBookingItem> => {
    // Re-check local stock and backend max quantity bounds before creating booking (AW-5)
    for (const combo of combos) {
      const qty = comboQty[combo.id] || 0;
      if (qty > MAX_COMBO_QUANTITY) {
        throw new Error(`Mỗi combo tối đa ${MAX_COMBO_QUANTITY} phần trên một đơn.`);
      }
      if (qty > combo.stock) {
        throw new Error(`Combo "${combo.name}" chỉ còn ${combo.stock} phần trong kho.`);
      }
    }
    const created = await StaffApis.createBooking({
      userId: customerMode === "MEMBER" ? selectedCustomerId : null,
      showtimeId: selectedShowtimeId,
      seatIds: selectedSeatIds,
    });
    try {
      for (const combo of combos) {
        const qty = comboQty[combo.id] || 0;
        if (qty > 0) {
          await StaffApis.addComboToBooking(created.id, combo.id, qty);
        }
      }
      return await StaffApis.getBookingById(created.id);
    } catch (err) {
      await cancelPendingBookingBestEffort(created.id);
      throw err;
    }
  };

  const finalizeReceipt = useCallback(async (bookingId: number, cashInfo?: { given: number; change: number }) => {
    const finalized = await StaffApis.getBookingById(bookingId);
    setCashSummary(cashInfo ?? null);
    setCompletedBooking(finalized);
    message.success(`Xuất vé thành công #${finalized.bookingCode}`);
    setSelectedSeatIds([]);
    setComboQty({});
    await Promise.all([loadSeats(selectedShowtimeId), refreshCombos()]);
  }, [loadSeats, refreshCombos, selectedShowtimeId]);

  const handleCheckout = async () => {
    if (!selectedShowtimeId) {
      message.warning("Vui lòng chọn suất chiếu");
      return;
    }
    if (selectedSeatIds.length === 0) {
      message.warning("Vui lòng chọn ít nhất 1 ghế");
      return;
    }
    if (!gapValidation.valid) {
      message.warning(gapValidation.message || "Không được để trống 1 ghế lẻ");
      return;
    }
    if (customerMode === "MEMBER" && !selectedCustomerId) {
      message.warning("Vui lòng chọn khách hàng thành viên hoặc chuyển sang Khách vãng lai");
      return;
    }

    if (paymentMethod === "CASH") {
      setCashGivenInput(String(grandTotal));
      setCashModalOpen(true);
      return;
    }

    setSubmitting(true);
    let createdBookingId: number | null = null;
    try {
      const pendingBooking = await createPendingBookingWithCombos();
      createdBookingId = pendingBooking.id;
      const qr = await StaffApis.createSePayQr(pendingBooking.id);
      sepayFinalizedRef.current = false;
      setSepayStatus("PENDING");
      setSepaySession({
        bookingId: pendingBooking.id,
        orderCode: qr.orderCode,
        qrUrl: qr.qrUrl,
        amount: qr.amount,
        transferContent: qr.transferContent,
      });
    } catch (err: unknown) {
      await cancelPendingBookingBestEffort(createdBookingId);
      const status = getErrorStatus(err);
      const errMsg = getErrorMessage(err, "Không thể khởi tạo thanh toán chuyển khoản");
      if (status === 409 || /not available|hết hàng|ghế/i.test(errMsg)) {
        message.error(`Xung đột giữ ghế / tồn kho: ${errMsg}. Sơ đồ đã được làm mới.`);
      } else {
        message.error(errMsg);
      }
      await Promise.all([loadSeats(selectedShowtimeId), refreshCombos()]);
    } finally {
      setSubmitting(false);
    }
  };

  const handleConfirmCashPayment = async () => {
    const parsedGiven = parseStrictCashVnd(cashGivenInput);
    if (parsedGiven === null) {
      message.warning("Vui lòng chỉ nhập số tiền nguyên không âm (không chứa dấu chấm, phẩy hoặc dấu trừ)");
      return;
    }
    if (parsedGiven < grandTotal) {
      message.warning(`Số tiền khách đưa phải ít nhất ${grandTotal.toLocaleString("vi-VN")}đ`);
      return;
    }
    setSubmitting(true);
    let createdBookingId: number | null = null;
    let paymentCommitted = false;
    try {
      const refreshedBeforePay = await createPendingBookingWithCombos();
      createdBookingId = refreshedBeforePay.id;
      const due = refreshedBeforePay.finalAmount || grandTotal;
      if (parsedGiven < due) {
        await cancelPendingBookingBestEffort(createdBookingId);
        createdBookingId = null;
        message.warning(`Tổng thực tế là ${due.toLocaleString("vi-VN")}đ, vui lòng nhập đủ tiền khách đưa`);
        return;
      }
      await StaffApis.recordCounterPayment({
        bookingId: refreshedBeforePay.id,
        amount: due,
        provider: "CASH",
      });
      paymentCommitted = true;
      setCashModalOpen(false);
      await finalizeReceipt(refreshedBeforePay.id, { given: parsedGiven, change: parsedGiven - due });
    } catch (err: unknown) {
      if (paymentCommitted) {
        // Payment already committed — never cancel or ask cashier to double-charge (AW-6)
        setSelectedSeatIds([]);
        setComboQty({});
        message.warning(
          `Đã ghi nhận thu tiền cho đơn #${createdBookingId ?? ""} nhưng chưa tải được biên nhận. Vui lòng kiểm tra mục Đơn đặt vé, KHÔNG thu tiền lại.`
        );
        await Promise.all([loadSeats(selectedShowtimeId), refreshCombos()]);
        return;
      }
      await cancelPendingBookingBestEffort(createdBookingId);
      const status = getErrorStatus(err);
      const errMsg = getErrorMessage(err, "Đặt vé tại quầy thất bại");
      if (status === 409 || /not available|hết hàng|ghế/i.test(errMsg)) {
        message.error(`Xung đột giữ ghế / tồn kho: ${errMsg}. Sơ đồ đã được làm mới.`);
      } else {
        message.error(errMsg);
      }
      await Promise.all([loadSeats(selectedShowtimeId), refreshCombos()]);
    } finally {
      setSubmitting(false);
    }
  };

  // Auto-poll SePay while POS QR modal is open; auto-close & show receipt on SUCCESS.
  useEffect(() => {
    if (!sepaySession || sepayStatus !== "PENDING") return;
    let active = true;
    const poll = async () => {
      if (sepayFinalizedRef.current) return;
      try {
        const st = await StaffApis.checkSePayStatus(sepaySession.orderCode);
        if (!active || sepayFinalizedRef.current) return;
        if (st === "SUCCESS" || st === "PAID") {
          sepayFinalizedRef.current = true;
          setSepayStatus("SUCCESS");
          const bkId = sepaySession.bookingId;
          setSepaySession(null);
          await finalizeReceipt(bkId);
        } else if (st === "FAILED" || st === "CANCELLED" || st === "EXPIRED") {
          setSepayStatus("FAILED");
          message.error("Giao dịch chuyển khoản đã hết hạn hoặc thất bại.");
        }
      } catch {
        // transient poll error; keep polling until success or cancel
      }
    };
    const timer = window.setInterval(poll, 3500);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, [sepaySession, sepayStatus, finalizeReceipt]);

  const parsedCashGiven = parseStrictCashVnd(cashGivenInput) ?? 0;
  const cashChange = parsedCashGiven - grandTotal;

  const handleDownloadPdf = async () => {
    if (!completedBooking) return;
    setPdfBusy(true);
    try {
      await downloadBookingTicketPdf(completedBooking);
      message.success("Đã tải xuống vé PDF");
    } catch {
      message.error("Xuất vé PDF thất bại");
    } finally {
      setPdfBusy(false);
    }
  };

  const handlePrint = async () => {
    if (!completedBooking) return;
    setPdfBusy(true);
    try {
      await printBookingTicket(completedBooking);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể mở hộp thoại in"));
    } finally {
      setPdfBusy(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
            <Ticket className="text-red-500" size={26} />
            Bán vé tại quầy (POS Realtime)
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            Chọn suất chiếu, giữ ghế đồng bộ realtime SSE, bán kèm combo và xuất vé PDF trực tiếp.
          </p>
        </div>
        {selectedShowtimeId > 0 && (
          <Button
            icon={<RefreshCw size={14} />}
            onClick={() => loadSeats(selectedShowtimeId)}
            loading={loadingSeats}
          >
            Đồng bộ sơ đồ ghế
          </Button>
        )}
      </div>

      {/* Showtime Picker */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 rounded-xl border border-dark-100 bg-[#13161c] p-4">
        <div>
          <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">Rạp chiếu</label>
          <select
            value={selectedCinemaId}
            onChange={(e) => setSelectedCinemaId(Number(e.target.value))}
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
          >
            {cinemas.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </div>
        <div>
          <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">Ngày chiếu</label>
          <input
            type="date"
            value={selectedDate}
            onChange={(e) => setSelectedDate(e.target.value)}
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
          />
        </div>
        <div>
          <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
            Suất chiếu {loadingShowtimes ? "(đang tải...)" : ""}
          </label>
          <select
            value={selectedShowtimeId}
            onChange={(e) => setSelectedShowtimeId(Number(e.target.value))}
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
          >
            {showtimes.length === 0 ? (
              <option value={0}>Không có suất chiếu trong ngày</option>
            ) : (
              showtimes.map((st) => {
                const time = st.startTime
                  ? new Date(st.startTime).toLocaleTimeString("vi-VN", {
                      hour: "2-digit",
                      minute: "2-digit",
                    })
                  : "--:--";
                return (
                  <option key={st.id} value={st.id}>
                    {time} • {st.movieTitle} ({st.roomName})
                  </option>
                );
              })
            )}
          </select>
        </div>
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
        {/* Left: Seat Map + Combos */}
        <div className="xl:col-span-2 space-y-6">
          <div className="rounded-xl border border-dark-100 bg-[#13161c] p-5">
            <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
              <div className="flex items-center gap-2 text-sm font-semibold text-white">
                <Monitor size={17} className="text-red-400" />
                <span>Sơ đồ ghế phòng chiếu</span>
              </div>
              <div className="flex flex-wrap items-center gap-3 text-xs text-gray-400">
                <span className="inline-flex items-center gap-1.5">
                  <span className="h-3 w-3 rounded bg-[#1f2430] border border-gray-600" /> Trống
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <span className="h-3 w-3 rounded bg-red-600" /> Đang chọn
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <span className="h-3 w-3 rounded bg-amber-600/60" /> Đang giữ
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <span className="h-3 w-3 rounded bg-slate-700" /> Đã bán
                </span>
              </div>
            </div>

            <div className="mx-auto mb-5 max-w-md rounded-full bg-gradient-to-r from-transparent via-red-500/40 to-transparent py-1 text-center text-[11px] uppercase tracking-[0.3em] text-gray-300">
              MÀN HÌNH
            </div>

            {loadingSeats ? (
              <div className="py-12 text-center text-sm text-gray-400">Đang tải sơ đồ ghế...</div>
            ) : groupedRows.length === 0 ? (
              <div className="py-12 text-center text-sm text-gray-500">
                Chọn suất chiếu có sẵn để hiển thị sơ đồ ghế.
              </div>
            ) : (
              <div className="space-y-2 overflow-x-auto pb-2">
                {groupedRows.map(([row, rowSeats]) => (
                  <div key={row} className="flex items-center justify-center gap-1.5 min-w-max">
                    <span className="w-6 text-xs font-bold text-gray-500 text-right pr-1">{row}</span>
                    {rowSeats.map((seat) => {
                      const isSelected = selectedSeatIds.includes(seat.id);
                      const isBooked = seat.status === "BOOKED" || seat.status === "MAINTENANCE";
                      const isHeld = seat.status === "HELD";
                      const isVip = seat.seatType === "VIP";
                      const isCouple = seat.seatType === "COUPLE";

                      let btnCls =
                        "bg-[#1a1f2b] border-dark-100 text-gray-200 hover:border-red-400 cursor-pointer";
                      if (isVip && seat.status === "AVAILABLE") {
                        btnCls =
                          "bg-[#251f18] border-amber-500/40 text-amber-200 hover:border-amber-400 cursor-pointer";
                      }
                      if (isSelected) {
                        btnCls = "bg-red-600 border-red-400 text-white shadow shadow-red-600/30 cursor-pointer";
                      } else if (isHeld) {
                        btnCls = "bg-amber-900/40 border-amber-600/40 text-amber-400/60 cursor-not-allowed";
                      } else if (isBooked) {
                        btnCls = "bg-slate-800/80 border-slate-700 text-slate-500 cursor-not-allowed";
                      }

                      return (
                        <button
                          key={seat.id}
                          type="button"
                          disabled={seat.status !== "AVAILABLE"}
                          onClick={() => toggleSeat(seat)}
                          title={`${seat.seatNumber} • ${seat.seatType} • ${seat.price.toLocaleString("vi-VN")}đ`}
                          className={`h-8 ${isCouple ? "w-14" : "w-9"} rounded-md border text-[11px] font-semibold transition ${btnCls}`}
                        >
                          {seat.seatNumber}
                        </button>
                      );
                    })}
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* Combo Add-ons */}
          <div className="rounded-xl border border-dark-100 bg-[#13161c] p-5">
            <h2 className="text-sm font-semibold text-white flex items-center gap-2 mb-4">
              <Coffee size={17} className="text-red-400" />
              Bắp nước bán kèm (Tùy chọn)
            </h2>
            {combos.length === 0 ? (
              <p className="text-xs text-gray-500">Không có combo khả dụng.</p>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                {combos.map((combo) => {
                  const q = comboQty[combo.id] || 0;
                  return (
                    <div
                      key={combo.id}
                      className="flex items-center justify-between rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2.5"
                    >
                      <div className="min-w-0 pr-2">
                        <p className="text-xs font-semibold text-white truncate">{combo.name}</p>
                        <p className="text-[11px] text-gray-400">
                          {combo.price.toLocaleString("vi-VN")}đ • Còn {combo.stock}
                        </p>
                      </div>
                      <div className="flex items-center gap-1.5 shrink-0">
                        <button
                          type="button"
                          onClick={() => updateComboQty(combo, -1)}
                          disabled={q === 0}
                          className="h-6 w-6 rounded border border-dark-100 text-xs text-gray-300 disabled:opacity-40"
                        >
                          -
                        </button>
                        <span className="w-6 text-center text-xs font-bold text-white tabular-nums">
                          {q}
                        </span>
                        <button
                          type="button"
                          onClick={() => updateComboQty(combo, 1)}
                          disabled={q >= Math.min(combo.stock, MAX_COMBO_QUANTITY)}
                          className="h-6 w-6 rounded border border-dark-100 text-xs text-gray-300 disabled:opacity-40"
                        >
                          +
                        </button>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>

        {/* Right: Customer & Payment Summary */}
        <div className="rounded-xl border border-dark-100 bg-[#13161c] p-5 space-y-5 h-fit">
          <div>
            <h2 className="text-sm font-semibold text-white flex items-center gap-2 mb-3">
              <Users size={16} className="text-red-400" />
              Thông tin khách hàng
            </h2>
            <div className="grid grid-cols-2 gap-2 mb-3">
              <button
                type="button"
                onClick={() => setCustomerMode("WALK_IN")}
                className={`rounded-lg border py-2 text-xs font-semibold transition ${
                  customerMode === "WALK_IN"
                    ? "border-red-500 bg-red-600/20 text-white"
                    : "border-dark-100 bg-[#0f1115] text-gray-400"
                }`}
              >
                Khách vãng lai
              </button>
              <button
                type="button"
                onClick={() => setCustomerMode("MEMBER")}
                className={`rounded-lg border py-2 text-xs font-semibold transition ${
                  customerMode === "MEMBER"
                    ? "border-red-500 bg-red-600/20 text-white"
                    : "border-dark-100 bg-[#0f1115] text-gray-400"
                }`}
              >
                Khách thành viên
              </button>
            </div>

            {customerMode === "MEMBER" && (
              <div className="space-y-2">
                <div className="flex gap-1.5">
                  <input
                    type="text"
                    value={customerSearch}
                    onChange={(e) => setCustomerSearch(e.target.value)}
                    placeholder="Tên, email hoặc SĐT..."
                    className="flex-1 rounded-lg border border-dark-100 bg-[#0f1115] px-2.5 py-1.5 text-xs text-white focus:border-red-500 focus:outline-none"
                  />
                  <Button size="small" onClick={handleSearchCustomers}>
                    Tìm
                  </Button>
                  <Button
                    size="small"
                    icon={<UserPlus size={13} />}
                    onClick={() => setQuickCustOpen(true)}
                  />
                </div>
                <select
                  value={selectedCustomerId ?? ""}
                  onChange={(e) => setSelectedCustomerId(Number(e.target.value))}
                  className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-2.5 py-2 text-xs text-white focus:border-red-500 focus:outline-none"
                >
                  <option value="">-- Chọn khách hàng --</option>
                  {customers.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.fullName} ({c.phone || c.email})
                    </option>
                  ))}
                </select>
              </div>
            )}
          </div>

          <div className="border-t border-dark-100 pt-4 space-y-2 text-sm">
            <div className="flex justify-between text-gray-400">
              <span>Ghế đã chọn ({selectedSeats.length})</span>
              <span className="text-white font-semibold">
                {selectedSeats.map((s) => s.seatNumber).join(", ") || "--"}
              </span>
            </div>
            <div className="flex justify-between text-gray-400">
              <span>Tiền vé</span>
              <span className="text-white tabular-nums">{ticketTotal.toLocaleString("vi-VN")}đ</span>
            </div>
            <div className="flex justify-between text-gray-400">
              <span>Bắp &amp; Nước</span>
              <span className="text-white tabular-nums">{comboTotal.toLocaleString("vi-VN")}đ</span>
            </div>
            <div className="flex justify-between border-t border-dark-100 pt-2 text-base font-bold text-white">
              <span>Tổng thanh toán</span>
              <span className="text-red-400 tabular-nums">{grandTotal.toLocaleString("vi-VN")}đ</span>
            </div>
          </div>

          {!gapValidation.valid && (
            <div className="rounded-lg border border-amber-500/40 bg-amber-950/30 p-3 flex items-start gap-2 text-xs text-amber-200">
              <AlertTriangle size={15} className="text-amber-400 shrink-0 mt-0.5" />
              <span>{gapValidation.message}</span>
            </div>
          )}

          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-2">
              Phương thức thu tiền
            </label>
            <div className="grid grid-cols-2 gap-2">
              <button
                type="button"
                onClick={() => setPaymentMethod("CASH")}
                className={`flex items-center justify-center gap-1.5 rounded-lg border py-2 text-xs font-semibold transition ${
                  paymentMethod === "CASH"
                    ? "border-red-500 bg-red-600/20 text-white"
                    : "border-dark-100 bg-[#0f1115] text-gray-400"
                }`}
              >
                <Banknote size={14} /> Tiền mặt
              </button>
              <button
                type="button"
                onClick={() => setPaymentMethod("SEPAY")}
                className={`flex items-center justify-center gap-1.5 rounded-lg border py-2 text-xs font-semibold transition ${
                  paymentMethod === "SEPAY"
                    ? "border-red-500 bg-red-600/20 text-white"
                    : "border-dark-100 bg-[#0f1115] text-gray-400"
                }`}
              >
                <QrCode size={14} /> Chuyển khoản
              </button>
            </div>
          </div>

          <Button
            type="primary"
            danger
            block
            size="large"
            loading={submitting}
            disabled={selectedSeatIds.length === 0 || !gapValidation.valid}
            onClick={handleCheckout}
            icon={<ShoppingBag size={16} />}
          >
            {submitting ? "Đang xuất vé..." : "Thu tiền & Xuất vé"}
          </Button>
        </div>
      </div>

      {/* Quick Create Customer Modal */}
      <Modal
        open={quickCustOpen}
        onCancel={() => !quickCustSaving && setQuickCustOpen(false)}
        footer={null}
        title="Tạo nhanh khách hàng"
        destroyOnClose
      >
        <form onSubmit={handleQuickCreateCustomer} className="space-y-3 mt-3">
          <input
            type="text"
            required
            placeholder="Họ và tên *"
            value={quickCustForm.fullName}
            onChange={(e) => setQuickCustForm({ ...quickCustForm, fullName: e.target.value })}
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white"
          />
          <input
            type="email"
            required
            placeholder="Email *"
            value={quickCustForm.email}
            onChange={(e) => setQuickCustForm({ ...quickCustForm, email: e.target.value })}
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white"
          />
          <input
            type="tel"
            placeholder="Số điện thoại"
            value={quickCustForm.phone}
            onChange={(e) => setQuickCustForm({ ...quickCustForm, phone: e.target.value })}
            className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white"
          />
          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setQuickCustOpen(false)}>Hủy</Button>
            <Button type="primary" danger htmlType="submit" loading={quickCustSaving}>
              Tạo &amp; Chọn
            </Button>
          </div>
        </form>
      </Modal>

      {/* Cash Calculator Modal */}
      <Modal
        open={cashModalOpen}
        onCancel={() => !submitting && setCashModalOpen(false)}
        footer={null}
        title="Thu tiền mặt & Đối soát tại quầy"
        destroyOnClose
      >
        <div className="space-y-4 mt-3 text-sm">
          <div className="rounded-xl border border-dark-100 bg-[#0f1115] p-4 flex items-center justify-between">
            <span className="text-gray-400">Tổng tiền phải thu</span>
            <span className="text-xl font-extrabold text-red-400 tabular-nums">
              {grandTotal.toLocaleString("vi-VN")}đ
            </span>
          </div>

          <div>
            <label className="block text-xs font-semibold uppercase text-gray-400 mb-1.5">
              Tiền khách đưa (VND)
            </label>
            <input
              type="text"
              inputMode="numeric"
              value={cashGivenInput}
              onChange={(e) => {
                const raw = e.target.value;
                if (raw === "" || /^\d+$/.test(raw)) {
                  setCashGivenInput(raw);
                } else {
                  message.warning("Tiền mặt chỉ chấp nhận số nguyên không âm");
                }
              }}
              placeholder="Nhập số tiền khách đưa..."
              className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2.5 text-lg font-bold text-white tabular-nums focus:border-red-500 focus:outline-none"
            />
            <div className="flex flex-wrap gap-2 mt-2">
              {[
                { label: "Đủ tiền", value: grandTotal },
                { label: "100.000đ", value: 100000 },
                { label: "200.000đ", value: 200000 },
                { label: "500.000đ", value: 500000 },
                { label: "1.000.000đ", value: 1000000 },
              ].map((preset) => (
                <button
                  key={preset.label}
                  type="button"
                  onClick={() => setCashGivenInput(String(preset.value))}
                  className="rounded-lg border border-dark-100 bg-[#1a1d24] px-3 py-1.5 text-xs font-semibold text-gray-200 hover:border-red-500/60 hover:text-white transition"
                >
                  {preset.label}
                </button>
              ))}
            </div>
          </div>

          <div
            className={`rounded-xl border p-4 flex items-center justify-between ${
              cashChange >= 0
                ? "border-emerald-500/40 bg-emerald-950/20 text-emerald-300"
                : "border-red-500/40 bg-red-950/20 text-red-300"
            }`}
          >
            <span className="font-medium">
              {cashChange >= 0 ? "Tiền thối lại cho khách" : "Còn thiếu"}
            </span>
            <span className="text-xl font-extrabold tabular-nums">
              {Math.abs(cashChange).toLocaleString("vi-VN")}đ
            </span>
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setCashModalOpen(false)} disabled={submitting}>
              Quay lại
            </Button>
            <Button
              type="primary"
              danger
              loading={submitting}
              disabled={cashChange < 0}
              onClick={handleConfirmCashPayment}
            >
              Xác nhận đã thu &amp; Xuất vé
            </Button>
          </div>
        </div>
      </Modal>

      {/* SePay Transfer QR Modal */}
      <Modal
        open={Boolean(sepaySession)}
        maskClosable={false}
        onCancel={() => {
          if (sepayCancelling) return;
          Modal.confirm({
            title: "Đóng cửa sổ QR SePay?",
            content: "Đơn chờ thanh toán vẫn được giữ trong hệ thống và giỏ hiện tại sẽ được xóa để tránh bán trùng ghế.",
            okText: "Giữ đơn & đóng",
            cancelText: "Ở lại",
            onOk: () => {
              setSepaySession(null);
              setSepayStatus("PENDING");
              setSelectedSeatIds([]);
              setComboQty({});
              void Promise.all([loadSeats(selectedShowtimeId), refreshCombos()]);
            },
          });
        }}
        footer={null}
        title="Khách hàng quét QR chuyển khoản (SePay)"
        destroyOnClose
      >
        {sepaySession && (
          <div className="space-y-4 mt-3 text-center text-sm">
            <div className="inline-flex rounded-2xl bg-white p-3 border border-gray-200">
              <img
                src={sepaySession.qrUrl}
                alt={`QR thanh toán ${sepaySession.orderCode}`}
                className="w-60 h-60 object-contain"
              />
            </div>

            <div className="rounded-xl border border-dark-100 bg-[#0f1115] p-4 text-left space-y-1.5">
              <div className="flex justify-between">
                <span className="text-gray-400">Số tiền</span>
                <span className="text-red-400 font-extrabold text-base tabular-nums">
                  {sepaySession.amount.toLocaleString("vi-VN")}đ
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Nội dung CK</span>
                <span className="font-mono font-bold text-white">{sepaySession.transferContent}</span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Mã đơn</span>
                <span className="font-mono text-gray-200">#{sepaySession.orderCode}</span>
              </div>
            </div>

            <div className="flex items-center justify-center gap-2 text-xs text-amber-300">
              <RefreshCw size={14} className="animate-spin" />
              <span>Đang tự động kiểm tra giao dịch... Cửa sổ sẽ tự đóng khi nhận đủ tiền.</span>
            </div>

            <div className="flex flex-wrap justify-end gap-2 pt-1">
              <Button
                loading={sepayChecking}
                disabled={sepayChecking || sepayCancelling}
                onClick={async () => {
                  if (sepayChecking || sepayFinalizedRef.current) return;
                  setSepayChecking(true);
                  try {
                    const st = await StaffApis.checkSePayStatus(sepaySession.orderCode);
                    if (sepayFinalizedRef.current) return;
                    if (st === "SUCCESS" || st === "PAID") {
                      sepayFinalizedRef.current = true;
                      const bkId = sepaySession.bookingId;
                      setSepayStatus("SUCCESS");
                      setSepaySession(null);
                      await finalizeReceipt(bkId);
                    } else {
                      message.info(`Trạng thái hiện tại: ${st}`);
                    }
                  } catch {
                    message.error("Không thể kiểm tra giao dịch lúc này");
                  } finally {
                    setSepayChecking(false);
                  }
                }}
              >
                Kiểm tra ngay
              </Button>
              <Button
                danger
                loading={sepayCancelling}
                disabled={sepayCancelling || sepayChecking}
                onClick={async () => {
                  if (sepayCancelling) return;
                  setSepayCancelling(true);
                  const bkId = sepaySession.bookingId;
                  try {
                    await StaffApis.updateBookingStatus(bkId, "CANCELLED");
                    message.success("Đã hủy đơn chờ và nhả ghế");
                  } catch (err: unknown) {
                    message.error(getErrorMessage(err, "Không thể hủy đơn lúc này"));
                    return;
                  } finally {
                    setSepayCancelling(false);
                  }
                  setSepaySession(null);
                  setSepayStatus("PENDING");
                  setSelectedSeatIds([]);
                  setComboQty({});
                  await Promise.all([loadSeats(selectedShowtimeId), refreshCombos()]);
                }}
              >
                Hủy đơn &amp; nhả ghế
              </Button>
              <Button
                disabled={sepayCancelling}
                onClick={() => {
                  message.info("Đã giữ đơn ở trạng thái chờ thanh toán.");
                  setSepaySession(null);
                  setSepayStatus("PENDING");
                  setSelectedSeatIds([]);
                  setComboQty({});
                  void Promise.all([loadSeats(selectedShowtimeId), refreshCombos()]);
                }}
              >
                Giữ đơn chờ thanh toán
              </Button>
            </div>
          </div>
        )}
      </Modal>

      {/* Ticket Issued Receipt Modal */}
      <Modal
        open={Boolean(completedBooking)}
        onCancel={() => { setCompletedBooking(null); setCashSummary(null); }}
        footer={null}
        title="Xuất vé thành công"
        destroyOnClose
      >
        {completedBooking && (
          <div className="space-y-4 mt-3 text-sm">
            <div className="rounded-xl border border-emerald-500/30 bg-emerald-950/20 p-4 space-y-1.5">
              <p className="font-bold text-emerald-300 text-base">
                Mã đơn: #{completedBooking.bookingCode}
              </p>
              <p className="text-white font-semibold">{completedBooking.movieTitle}</p>
              <p className="text-gray-300">
                {completedBooking.cinemaName} • {completedBooking.roomName}
              </p>
              <p className="text-gray-300">
                Ghế: <span className="font-bold text-white">{completedBooking.seatCodes}</span>
              </p>
              <p className="text-white font-bold pt-1">
                Tổng thu: {completedBooking.finalAmount.toLocaleString("vi-VN")}đ
              </p>
              {cashSummary && (
                <div className="border-t border-emerald-500/20 pt-2 mt-2 text-xs text-emerald-200 space-y-1">
                  <p>Khách đưa: <span className="font-bold tabular-nums">{cashSummary.given.toLocaleString("vi-VN")}đ</span></p>
                  <p>Tiền thối lại: <span className="font-bold tabular-nums">{cashSummary.change.toLocaleString("vi-VN")}đ</span></p>
                </div>
              )}
            </div>

            <div className="flex flex-wrap gap-2 justify-end">
              <Button
                icon={<Download size={15} />}
                loading={pdfBusy}
                onClick={handleDownloadPdf}
              >
                Tải Vé PDF
              </Button>
              <Button
                type="primary"
                danger
                icon={<Printer size={15} />}
                loading={pdfBusy}
                onClick={handlePrint}
              >
                In Vé Tại Quầy
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
