import { useEffect, useState } from 'react';
import { CreditCard, DollarSign, Film, TrendingUp, Users } from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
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

const formatCompactCurrency = (value: number) => {
  if (value >= 1_000_000_000) {
    return `${(value / 1_000_000_000).toLocaleString('vi-VN', { maximumFractionDigits: 1 })}B`;
  }
  if (value >= 1_000_000) {
    return `${(value / 1_000_000).toLocaleString('vi-VN', { maximumFractionDigits: 1 })}M`;
  }
  if (value >= 1_000) {
    return `${Math.round(value / 1_000).toLocaleString('vi-VN')}K`;
  }
  return value > 0 ? `${value.toLocaleString('vi-VN')}đ` : '0đ';
};

const formatShortDate = (date: string) =>
  new Date(date).toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit' });

interface TooltipPayloadItem {
  value?: number | string;
}

const RevenueTooltip = ({ active, payload, label }: { active?: boolean; payload?: TooltipPayloadItem[]; label?: string | number }) => {
  if (!active || !payload?.length) {
    return null;
  }

  const value = Number(payload[0].value || 0);
  return (
    <div className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2 shadow-xl">
      <p className="text-xs text-gray-400">{label}</p>
      <p className="text-sm font-semibold text-white">{formatCurrency(value)}</p>
    </div>
  );
};

const DashboardOverview = () => {
  const [data, setData] = useState<DashboardData | null>(null);
  const [loadError, setLoadError] = useState(false);

  useEffect(() => {
    let isMounted = true;

    const load = async () => {
      if (document.hidden) return;
      const results = await Promise.allSettled([
        AdminApis.movies.search(''),
        AdminApis.user.getAll(),
        AdminApis.bookings.getAll(),
        AdminApis.payments.getAll(),
        AdminApis.dashboard.getRevenueLast7Days(),
        AdminApis.dashboard.getTopMovies(5),
      ]);
      if (!isMounted) return;

      if (results.every((r) => r.status === 'rejected')) {
        setLoadError(true);
        setData((prev) => prev ?? {
          totalRevenue: 0,
          ticketsSold: 0,
          nowPlayingCount: 0,
          totalUsers: 0,
          weeklyRevenue: [],
          topMovies: [],
        });
        return;
      }

      setLoadError(results.some((r) => r.status === 'rejected'));
      const [moviesResult, usersResult, bookingsResult, paymentsResult, revenueResult, topMoviesResult] = results;

      const moviesRes = moviesResult.status === 'fulfilled' ? moviesResult.value : { movies: [] };
      const users = usersResult.status === 'fulfilled' ? usersResult.value : [];
      const bookings = bookingsResult.status === 'fulfilled' ? bookingsResult.value : [];
      const payments = paymentsResult.status === 'fulfilled' ? paymentsResult.value : [];
      const revenue7Days = revenueResult.status === 'fulfilled' ? revenueResult.value : [];
      const topMovies = topMoviesResult.status === 'fulfilled' ? topMoviesResult.value : [];

      const nowPlaying = moviesRes.movies.filter((movie) => movie?.status === 'NOW_SHOWING').length;
      const paidBookings = bookings.filter((booking) =>
        booking && (booking.status === 'PAID' || booking.status === 'CHECKED_IN' || booking.status === 'COMPLETED')
      );
      const paidSeatsCount = paidBookings.reduce(
        (sum: number, booking) => sum + Number(booking?.totalSeats ?? 0),
        0
      );
      const normalizedRevenue = revenue7Days.map((item) => ({
        date: item.date,
        revenue: Number(item.revenue || 0),
      }));
      // Do not substitute 7-day revenue into the "Tổng doanh thu" all-time KPI (AW-11)
      const totalRevenue = paymentsResult.status === 'fulfilled'
        ? payments
          .filter((payment) => payment.status === 'SUCCESS')
          .reduce((sum: number, payment) => sum + Number(payment.amount || 0), 0)
        : 0;

      setData({
        totalRevenue,
        ticketsSold: paidSeatsCount || topMovies.reduce((sum: number, movie) => sum + Number(movie.ticketCount || 0), 0),
        nowPlayingCount: nowPlaying,
        totalUsers: users.length,
        weeklyRevenue: normalizedRevenue,
        topMovies: topMovies.slice(0, 5).map((movie) => ({
          name: movie.title || 'Không rõ phim',
          tickets: Number(movie.ticketCount || 0),
          revenue: Number(movie.revenue || 0),
        })),
      });
    };

    load();
    const intervalId = window.setInterval(load, 30000);
    return () => {
      isMounted = false;
      window.clearInterval(intervalId);
    };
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
      {loadError && (
        <div className="rounded-lg border border-red-500/40 bg-red-500/10 px-4 py-3 text-sm text-red-300">
          Không thể tải dữ liệu thống kê từ máy chủ. Đang thử làm mới tự động...
        </div>
      )}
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
          <div className="h-72">
            {data.weeklyRevenue.length === 0 ? (
              <div className="flex h-full items-center justify-center text-sm text-gray-400">
                Chưa có dữ liệu doanh thu
              </div>
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart
                  data={data.weeklyRevenue.map((item) => ({
                    ...item,
                    label: formatShortDate(item.date),
                  }))}
                  margin={{ top: 18, right: 8, bottom: 0, left: 0 }}
                >
                  <CartesianGrid stroke="#2a2f3a" strokeDasharray="3 3" vertical={false} />
                  <XAxis
                    dataKey="label"
                    tick={{ fill: '#d1d5db', fontSize: 12 }}
                    axisLine={{ stroke: '#2a2f3a' }}
                    tickLine={false}
                  />
                  <YAxis
                    width={48}
                    tickFormatter={formatCompactCurrency}
                    tick={{ fill: '#d1d5db', fontSize: 12 }}
                    axisLine={false}
                    tickLine={false}
                  />
                  <Tooltip cursor={{ fill: 'rgba(239, 68, 68, 0.08)' }} content={<RevenueTooltip />} />
                  <Bar
                    dataKey="revenue"
                    fill="#ef4444"
                    radius={[6, 6, 0, 0]}
                    maxBarSize={48}
                    label={{
                      position: 'top',
                      fill: '#e5e7eb',
                      fontSize: 12,
                      formatter: (value: unknown) => formatCompactCurrency(Number(value || 0)),
                    }}
                  />
                </BarChart>
              </ResponsiveContainer>
            )}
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
                <div key={`${movie.name}-${index}`} className="flex items-center justify-between">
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
