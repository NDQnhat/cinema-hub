import { useEffect, useState } from 'react';
import { CreditCard, DollarSign, Film, TrendingUp, Users } from 'lucide-react';
import { AdminApis } from '../apis';

interface DashboardData {
  totalRevenue: number;
  ticketsSold: number;
  nowPlayingCount: number;
  totalUsers: number;
  weeklyRevenue: number[];
  topMovies: { name: string; tickets: number; revenue: string }[];
}

const formatCurrency = (value: number) => `${value.toLocaleString('vi-VN')}đ`;

const getDateKey = (date: Date) => date.toISOString().slice(0, 10);

const getPaymentDate = (payment: any) =>
  payment.paymentTime || payment.createdAt || payment.created_at || payment.updatedAt || payment.updated_at || '';

const DashboardOverview = () => {
  const [data, setData] = useState<DashboardData | null>(null);

  useEffect(() => {
    const load = async () => {
      const [moviesRes, users, bookings, payments] = await Promise.all([
        AdminApis.movies.getAll(1),
        AdminApis.user.getAll(),
        AdminApis.bookings.getAll(),
        AdminApis.payments.getAll(),
      ]);

      const nowPlaying = moviesRes.movies.filter((movie: any) => movie.status === 'NOW_SHOWING').length;
      const completedPayments = payments.filter((payment: any) => payment.status === 'COMPLETED');
      const totalRevenue = completedPayments.reduce((sum: number, payment: any) => sum + (payment.amount || 0), 0);
      const confirmedBookings = bookings.filter((booking: any) => booking.status === 'CONFIRMED');

      const revenueByDate = new Map<string, number>();
      const today = new Date();
      const weekDates = Array.from({ length: 7 }, (_, index) => {
        const date = new Date(today);
        date.setDate(today.getDate() - (6 - index));
        return getDateKey(date);
      });

      completedPayments.forEach((payment: any) => {
        const rawDate = getPaymentDate(payment);
        if (!rawDate) return;
        const key = getDateKey(new Date(rawDate));
        revenueByDate.set(key, (revenueByDate.get(key) || 0) + (payment.amount || 0));
      });

      const movieTicketCount: Record<string, { name: string; tickets: number }> = {};
      confirmedBookings.forEach((booking: any) => {
        const title = booking.movie?.title || booking.movieTitle || 'Không rõ phim';
        if (!movieTicketCount[title]) movieTicketCount[title] = { name: title, tickets: 0 };
        movieTicketCount[title].tickets += booking.totalSeats || booking.seatCount || 0;
      });

      setData({
        totalRevenue,
        ticketsSold: confirmedBookings.length,
        nowPlayingCount: nowPlaying,
        totalUsers: users.length,
        weeklyRevenue: weekDates.map((date) => revenueByDate.get(date) || 0),
        topMovies: Object.values(movieTicketCount)
          .sort((a, b) => b.tickets - a.tickets)
          .slice(0, 4)
          .map((movie) => ({ ...movie, revenue: formatCurrency(movie.tickets * 75000) })),
      });
    };

    load();
  }, []);

  if (!data) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="w-8 h-8 border-2 border-primary border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  const stats = [
    { label: 'Tổng doanh thu', value: formatCurrency(data.totalRevenue), icon: <DollarSign className="text-green-500" /> },
    { label: 'Vé đã bán', value: String(data.ticketsSold), icon: <CreditCard className="text-green-500" /> },
    { label: 'Phim đang chiếu', value: String(data.nowPlayingCount), icon: <Film className="text-blue-500" /> },
    { label: 'Người dùng', value: String(data.totalUsers), icon: <Users className="text-purple-500" /> },
  ];

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {stats.map((stat) => (
          <div key={stat.label} className="bg-dark-300 border border-dark-100 rounded-lg p-6 hover:border-primary/50 transition-all">
            <div className="flex items-start justify-between mb-4">
              <div className="w-12 h-12 bg-dark-200 rounded-lg flex items-center justify-center">
                {stat.icon}
              </div>
              <h3 className="text-gray-300 text-lg mb-1">{stat.label}</h3>
            </div>
            <p className="text-2xl font-bold text-white">{stat.value}</p>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-dark-300 border border-dark-100 rounded-lg p-6">
          <h3 className="text-lg font-semibold mb-4 flex items-center text-white">
            <TrendingUp className="mr-2 text-primary" size={20} />
            Doanh thu 7 ngày qua
          </h3>
          <div className="h-64 flex items-end justify-around gap-2">
            {data.weeklyRevenue.map((value, index) => {
              const maxValue = Math.max(...data.weeklyRevenue, 1);
              const heightPct = value > 0 ? Math.max((value / maxValue) * 85, 6) : 2;
              return (
                <div
                  key={index}
                  className="flex-1 bg-red-500 hover:bg-red-600 transition-all rounded-t-lg relative"
                  style={{ height: `${heightPct}%` }}
                >
                  <div className="absolute -top-6 left-1/2 transform -translate-x-1/2 text-xs text-gray-200">
                    {(value / 1000000).toFixed(0)}M
                  </div>
                </div>
              );
            })}
          </div>
          <div className="flex justify-around mt-4 text-xs text-gray-200">
            {['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((day) => (
              <span key={day}>{day}</span>
            ))}
          </div>
        </div>

        <div className="bg-dark-300 border border-dark-100 rounded-lg p-6">
          <h3 className="text-lg font-semibold mb-4 flex items-center text-white">
            <Film className="mr-2 text-primary" size={20} />
            Top phim bán chạy
          </h3>
          {data.topMovies.length === 0 ? (
            <div className="h-48 flex items-center justify-center text-gray-400 text-sm">
              Chưa có dữ liệu vé đã xác nhận
            </div>
          ) : (
            <div className="space-y-4">
              {data.topMovies.map((movie, index) => (
                <div key={movie.name} className="flex items-center justify-between">
                  <div className="flex items-center gap-3">
                    <div className="text-white w-8 h-8 bg-primary/20 rounded flex items-center justify-center text-primary font-bold text-sm">
                      {index + 1}
                    </div>
                    <div>
                      <p className="text-white font-medium">{movie.name}</p>
                      <p className="text-gray-400 text-sm">{movie.tickets} vé</p>
                    </div>
                  </div>
                  <span className="text-emerald-400 font-semibold">{movie.revenue}</span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default DashboardOverview;
