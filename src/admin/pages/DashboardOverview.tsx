import { useEffect, useState } from 'react';
import { CreditCard, DollarSign, Film, TrendingUp, Users } from 'lucide-react';
import { AdminApis } from '../apis';

interface DashboardData {
  totalRevenue: number;
  ticketsSold: number;
  nowPlayingCount: number;
  totalUsers: number;
  weeklyRevenue: { date: string; revenue: number }[];
  topMovies: { name: string; tickets: number; revenue: number }[];
}

const formatCurrency = (value: number) => `${value.toLocaleString('vi-VN')}đ`;

const DashboardOverview = () => {
  const [data, setData] = useState<DashboardData | null>(null);

  useEffect(() => {
    const load = async () => {
      const [moviesResult, usersResult, bookingsResult, paymentsResult, revenueResult, topMoviesResult] = await Promise.allSettled([
        AdminApis.movies.getAll(1),
        AdminApis.user.getAll(),
        AdminApis.bookings.getAll(),
        AdminApis.payments.getAll(),
        AdminApis.dashboard.getRevenueLast7Days(),
        AdminApis.dashboard.getTopMovies(5),
      ]);

      const moviesRes = moviesResult.status === 'fulfilled' ? moviesResult.value : { movies: [] };
      const users = usersResult.status === 'fulfilled' ? usersResult.value : [];
      const bookings = bookingsResult.status === 'fulfilled' ? bookingsResult.value : [];
      const payments = paymentsResult.status === 'fulfilled' ? paymentsResult.value : [];
      const revenue7Days = revenueResult.status === 'fulfilled' ? revenueResult.value : [];
      const topMovies = topMoviesResult.status === 'fulfilled' ? topMoviesResult.value : [];

      const nowPlaying = moviesRes.movies.filter((movie: any) => movie.status === 'NOW_SHOWING').length;
      const paidBookings = bookings.filter((booking: any) => booking.status === 'PAID' || booking.status === 'CONFIRMED');
      const normalizedRevenue = revenue7Days.map((item: any) => ({
        date: item.date,
        revenue: Number(item.revenue || 0),
      }));
      const totalRevenue = paymentsResult.status === 'fulfilled'
        ? payments
          .filter((payment: any) => payment.status === 'COMPLETED' || payment.status === 'SUCCESS')
          .reduce((sum: number, payment: any) => sum + Number(payment.amount || 0), 0)
        : normalizedRevenue.reduce((sum, item) => sum + item.revenue, 0);

      setData({
        totalRevenue,
        ticketsSold: topMovies.reduce((sum, movie: any) => sum + Number(movie.ticketCount || 0), 0) || paidBookings.length,
        nowPlayingCount: nowPlaying,
        totalUsers: users.length,
        weeklyRevenue: normalizedRevenue,
        topMovies: topMovies.slice(0, 5).map((movie: any) => ({
          name: movie.title || 'Không rõ phim',
          tickets: Number(movie.ticketCount || 0),
          revenue: Number(movie.revenue || 0),
        })),
      });
    };

    load();
    const intervalId = window.setInterval(load, 30000);
    return () => window.clearInterval(intervalId);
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
            Doanh thu 7 ngày gần nhất
          </h3>
          <div className="h-64 flex items-end justify-around gap-2">
            {data.weeklyRevenue.map((item) => {
              const maxValue = Math.max(...data.weeklyRevenue.map((point) => point.revenue), 1);
              const value = item.revenue;
              const heightPct = value > 0 ? Math.max((value / maxValue) * 85, 6) : 2;
              return (
                <div
                  key={item.date}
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
            {data.weeklyRevenue.map((item) => (
              <span key={item.date}>{new Date(item.date).toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit' })}</span>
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
                  <span className="text-emerald-400 font-semibold">{formatCurrency(movie.revenue)}</span>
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
