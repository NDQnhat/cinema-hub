import React, { useEffect, useState } from "react";
import { StatCard } from "../../components/StatCard";
import { CreditCard } from "lucide-react";
import { AdminApis } from "../apis";
import { asRecord } from "../apis/cores/types";
import type { BookingStatus } from "../../types/enum_type/BookingStatus";

const normalizeBookingStatus = (status: string): BookingStatus => {
    if (status === "CANCELED") return "CANCELLED";
    if (status === "CHECKED_IN") return "COMPLETED";
    return status as BookingStatus;
};

export interface Booking {
    id: string;
    userId: string;
    showtimeId: string;
    totalSeats: number;
    totalPrice: number;
    status: BookingStatus;
    bookingCode: string;
    qrCode: string;
    createdAt: string;
    updatedAt: string;
}

interface EnrichedBooking {
    id: string;
    movie: string;
    format: string;
    cinema: string;
    hall: string;
    date: string;
    time: string;
    customer: string;
    seats: string;
    total: number;
    status: BookingStatus;
}

const statusBadge = (status: BookingStatus) => {
    switch (status) {
        case "PAID":
        case "COMPLETED":
            return (
                <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-medium bg-green-900/20 text-green-400 border border-green-900/30">
                    <span className="w-1.5 h-1.5 rounded-full bg-green-500" />
                    Đã thanh toán
                </span>
            );
        case "CONFIRMED":
            return (
                <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-medium bg-blue-900/20 text-blue-400 border border-blue-900/30">
                    <span className="w-1.5 h-1.5 rounded-full bg-blue-400" />
                    Đã xác nhận (chưa TT)
                </span>
            );
        case "PENDING":
            return (
                <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-medium bg-yellow-900/20 text-yellow-500 border border-yellow-900/30">
                    <span className="w-1.5 h-1.5 rounded-full bg-yellow-500" />
                    Chờ thanh toán
                </span>
            );
        case "CANCELLED":
            return (
                <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-medium bg-gray-800 text-gray-400 border border-gray-700">
                    <span className="w-1.5 h-1.5 rounded-full bg-gray-500" />
                    Đã hủy
                </span>
            );
        case "REFUNDED":
            return (
                <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-medium bg-purple-900/20 text-purple-300 border border-purple-700/40">
                    <span className="w-1.5 h-1.5 rounded-full bg-purple-400" />
                    Đã hoàn tiền
                </span>
            );
        case "EXPIRED":
            return (
                <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-medium bg-slate-800 text-slate-400 border border-slate-700">
                    <span className="w-1.5 h-1.5 rounded-full bg-slate-500" />
                    Hết hạn
                </span>
            );
        default:
            return (
                <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-medium bg-gray-800 text-gray-300 border border-gray-700">
                    <span className="w-1.5 h-1.5 rounded-full bg-gray-400" />
                    {status}
                </span>
            );
    }
};

const formatVnd = (value: number) =>
    value.toLocaleString("vi-VN") + "đ";

const BookingPage: React.FC = () => {
    const [bookings, setBookings] = useState<EnrichedBooking[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);

    const fetchBookings = async () => {
        try {
            setLoading(true);
            const data = await AdminApis.bookings.getAll();
            const enrichedBookings: EnrichedBooking[] = (data || []).map((rawBooking) => {
                const booking = asRecord(rawBooking);
                const movie = asRecord(booking.movie);
                const theater = asRecord(booking.theater);
                const screenroom = asRecord(booking.screenroom);
                const showtime = asRecord(booking.showtime);
                const user = asRecord(booking.user);
                const movieTitle = String(booking.movieTitle || movie.title || `Phim ${String(booking.id ?? "")}`);
                const format = String(movie.type || movie.format || "2D");
                const cinemaName = String(booking.cinemaName || theater.name || "N/A");
                const hallName = String(booking.roomName || screenroom.name || "N/A");
                const showtimeStartTime = booking.showtimeStartTime || showtime.startTime;
                const fallbackTime = booking.createdAt || new Date().toISOString();
                const dateSource = String(showtimeStartTime || fallbackTime);
                const customerName = String(booking.userFullName || booking.userEmail || (
                    booking.user
                        ? `${String(user.firstName || "")} ${String(user.lastName || "")}`.trim() || user.email || booking.userId
                        : booking.userId
                ));
                return {
                    id: String(booking.id ?? ""),
                    movie: movieTitle,
                    format,
                    cinema: cinemaName,
                    hall: hallName,
                    date: Number.isNaN(new Date(dateSource).getTime()) ? "Chưa xác định" : new Date(dateSource).toLocaleDateString("vi-VN"),
                    time: Number.isNaN(new Date(dateSource).getTime()) ? "--:--" : new Date(dateSource).toLocaleTimeString("vi-VN", {
                        hour: "2-digit",
                        minute: "2-digit",
                    }),
                    customer: customerName,
                    seats: String(booking.seatCodes || booking.totalSeats || ""),
                    total: Number(booking.totalPrice ?? 0),
                    status: normalizeBookingStatus(String(booking.status ?? "")),
                };
            });
            setBookings(enrichedBookings);
            setError(null);
        } catch (err) {
            setError("Không thể tải dữ liệu đặt vé");
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        const timer = window.setTimeout(() => {
            void fetchBookings();
        }, 0);
        return () => window.clearTimeout(timer);
    }, []);

    const totalBookings = bookings.length;
    const paidBookings = bookings.filter(b => b.status === "PAID" || b.status === "COMPLETED").length;
    const cancelledBookings = bookings.filter(b => b.status === "CANCELLED" || b.status === "REFUNDED" || b.status === "EXPIRED").length;

    return (
        <main className="max-w-[1440px] mx-auto px-6 py-8 flex flex-col gap-8">

            {/* ===== PAGE HEADER ===== */}
            <header>
                <div className="flex items-center gap-3">
                    <CreditCard size={30} color="red" />
                    <h2 className="text-3xl font-bold text-white">
                        Quản lý đặt vé
                    </h2>
                </div>
                <p className="text-gray-400 mt-1">
                    Theo dõi và quản lý tất cả vé đã đặt trong hệ thống
                </p>
            </header>

            {/* ===== STATISTICS ===== */}
            <section className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <StatCard title="Tổng vé" value={totalBookings.toLocaleString("vi-VN")} valueColor="text-[#e50914]" icon="TV" />
                <StatCard title="Đã thanh toán" value={paidBookings.toLocaleString("vi-VN")} valueColor="text-gray-100" icon="TT" />
                <StatCard title="Đã hủy" value={cancelledBookings.toLocaleString("vi-VN")} valueColor="text-gray-100" icon="DH" />
            </section>

            {/* ===== TABLE ===== */}
            <section className="overflow-x-auto rounded-lg border border-ncc-border bg-ncc-surface">
                {loading ? (
                    <div className="p-8 text-center text-gray-400">
                        Đang tải dữ liệu...
                    </div>
                ) : error ? (
                    <div className="p-8 text-center text-red-400">
                        {error}
                    </div>
                ) : (
                    <table className="w-full text-left border-collapse">
                        <thead className="bg-ncc-darker text-xs uppercase tracking-wider text-gray-400">
                            <tr>
                                <th className="px-6 py-4">Booking ID</th>
                                <th className="px-6 py-4">Tên phim</th>
                                <th className="px-6 py-4">Rạp / Phòng</th>
                                <th className="px-6 py-4">Suất chiếu</th>
                                <th className="px-6 py-4">Người đặt</th>
                                <th className="px-6 py-4 text-center">Ghế</th>
                                <th className="px-6 py-4 text-right">Tổng tiền</th>
                                <th className="px-6 py-4">Trạng thái</th>
                            </tr>
                        </thead>

                        <tbody className="divide-y divide-ncc-border text-sm text-gray-300">
                            {bookings.length > 0 ? (
                                bookings.map((b) => (
                                    <tr key={b.id} className="hover:bg-white/5">
                                        <td className="px-6 py-4 font-mono text-white">
                                            #{b.id}
                                        </td>

                                        <td className="px-6 py-4">
                                            <div className="text-white font-medium">{b.movie}</div>
                                            <div className="text-xs text-gray-500">{b.format}</div>
                                        </td>

                                        <td className="px-6 py-4">
                                            <div className="text-white">{b.cinema}</div>
                                            <div className="text-xs text-gray-500">{b.hall}</div>
                                        </td>

                                        <td className="px-6 py-4">
                                            <div className="text-white">{b.date}</div>
                                            <div className="text-xs text-gray-500">{b.time}</div>
                                        </td>

                                        <td className="px-6 py-4">{b.customer}</td>

                                        <td className="px-6 py-4 text-center">{b.seats}</td>

                                        <td className="px-6 py-4 text-right font-medium text-white tabular-nums">
                                            {formatVnd(b.total)}
                                        </td>

                                        <td className="px-6 py-4 text-center">
                                            {statusBadge(b.status)}
                                        </td>
                                    </tr>
                                ))
                            ) : (
                                <tr>
                                    <td colSpan={8} className="px-6 py-8 text-center text-gray-400">
                                        Không có dữ liệu
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                )}
            </section>
        </main>
    );
};

export default BookingPage;
