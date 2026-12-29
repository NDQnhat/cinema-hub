import { useEffect, useMemo, useState } from 'react';
import { Bar, CartesianGrid, Cell, ComposedChart, Line, Pie, PieChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { BarChart3, CalendarDays, CreditCard, Download, ReceiptText, RotateCcw, Search, Ticket, Wallet } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { AdminApis } from '../apis';

type TimePreset = 'TODAY' | 'LAST_7_DAYS' | 'LAST_30_DAYS' | 'THIS_MONTH' | 'THIS_YEAR' | 'CUSTOM';

type RevenueTransaction = {
  id: string;
  bookingId?: string;
  bookingCode?: string;
  customerName?: string;
  movieTitle?: string;
  cinemaName?: string;
  roomName?: string;
  provider?: string;
  status: string;
  amount: number;
  ticketCount: number;
  transactionId?: string;
  paidAt?: string;
  createdAt?: string;
};

type TopMovieRow = {
  name: string;
  tickets: number;
  revenue: number;
};

const PAGE_SIZE = 10;
const PROVIDER_COLORS = ['#ef4444', '#22c55e', '#38bdf8', '#f59e0b', '#a855f7', '#14b8a6', '#f97316'];

const timePresets: { value: TimePreset; label: string }[] = [
  { value: 'TODAY', label: 'Hôm nay' },
  { value: 'LAST_7_DAYS', label: '7 ngày' },
  { value: 'LAST_30_DAYS', label: '30 ngày' },
  { value: 'THIS_MONTH', label: 'Tháng này' },
  { value: 'THIS_YEAR', label: 'Năm nay' },
];

const formatVnd = (value: number): string => `${Math.round(value || 0).toLocaleString('vi-VN')}đ`;

const compactNumber = (value: number, unit: number, decimals = 1) => {
  const factor = 10 ** decimals;
  return Math.floor((value / unit) * factor) / factor;
};

const formatCompactVnd = (value: number): string => {
  const amount = Math.abs(Number(value || 0));
  const sign = Number(value || 0) < 0 ? '-' : '';

  if (amount >= 1_000_000_000) {
    return `${sign}${compactNumber(amount, 1_000_000_000).toLocaleString('vi-VN', { maximumFractionDigits: 1 })}B`;
  }
  if (amount >= 1_000_000) {
    return `${sign}${compactNumber(amount, 1_000_000).toLocaleString('vi-VN', { maximumFractionDigits: 1 })}M`;
  }
  if (amount >= 1_000) {
    return `${sign}${Math.floor(amount / 1_000).toLocaleString('vi-VN')}K`;
  }
  return `${sign}${amount.toLocaleString('vi-VN')}đ`;
};

const dateInputValue = (date: Date): string => {
  const localDate = new Date(date.getTime() - date.getTimezoneOffset() * 60_000);
  return localDate.toISOString().slice(0, 10);
};

const toDateKey = (date: string | Date): string => {
  const parsed = date instanceof Date ? date : new Date(date);
  return Number.isNaN(parsed.getTime()) ? '' : dateInputValue(parsed);
};

const toMonthKey = (date: string | Date): string => toDateKey(date).slice(0, 7);

const parseDateBound = (value: string, endOfDay = false) => {
  if (!value) return null;
  const date = new Date(`${value}T${endOfDay ? '23:59:59.999' : '00:00:00.000'}`);
  return Number.isNaN(date.getTime()) ? null : date;
};

const isInDateRange = (date: string | undefined, from: string, to: string): boolean => {
  const parsed = date ? new Date(date) : null;
  const fromDate = parseDateBound(from);
  const toDate = parseDateBound(to, true);

  if (!parsed || Number.isNaN(parsed.getTime())) return false;
  if (fromDate && toDate && fromDate > toDate) return false;
  if (fromDate && parsed < fromDate) return false;
  if (toDate && parsed > toDate) return false;
  return true;
};

const getPresetRange = (preset: TimePreset) => {
  const today = new Date();
  const start = new Date(today);

  if (preset === 'TODAY') {
    return { from: dateInputValue(today), to: dateInputValue(today) };
  }
  if (preset === 'LAST_7_DAYS') {
    start.setDate(today.getDate() - 6);
    return { from: dateInputValue(start), to: dateInputValue(today) };
  }
  if (preset === 'LAST_30_DAYS') {
    start.setDate(today.getDate() - 29);
    return { from: dateInputValue(start), to: dateInputValue(today) };
  }
  if (preset === 'THIS_MONTH') {
    start.setDate(1);
    return { from: dateInputValue(start), to: dateInputValue(today) };
  }
  if (preset === 'THIS_YEAR') {
    start.setMonth(0, 1);
    return { from: dateInputValue(start), to: dateInputValue(today) };
  }
  return { from: '', to: '' };
};

const getDateRangeLength = (from: string, to: string) => {
  const fromDate = parseDateBound(from);
  const toDate = parseDateBound(to);
  if (!fromDate || !toDate || fromDate > toDate) return 0;
  return Math.floor((toDate.getTime() - fromDate.getTime()) / 86_400_000) + 1;
};

const formatDateTime = (value?: string) => {
  if (!value) return 'Chưa có';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? 'Không hợp lệ' : date.toLocaleString('vi-VN');
};

const formatChartLabel = (key: string, groupBy: 'day' | 'month') => {
  if (groupBy === 'month') {
    const [year, month] = key.split('-');
    return month && year ? `${month}/${year}` : key;
  }
  const date = new Date(`${key}T00:00:00`);
  return Number.isNaN(date.getTime()) ? key : date.toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit' });
};

const csvEscape = (value: string | number | undefined) => {
  const raw = String(value ?? '');
  // Neutralize CSV/Excel formula injection including leading-whitespace variants (OWASP / AW-11)
  const safe = /^[=+\-@\t\r]/.test(raw.trimStart()) || /^[\t\r]/.test(raw) ? `'${raw}` : raw;
  return `"${safe.replace(/"/g, '""')}"`;
};

const downloadCsv = (rows: RevenueTransaction[]) => {
  const headers = ['bookingCode', 'customerName', 'provider', 'status', 'amount', 'paidAt', 'createdAt'];
  const body = rows.map((row) => [
    row.bookingCode || row.bookingId || '',
    row.customerName || '',
    row.provider || '',
    row.status,
    row.amount,
    row.paidAt || '',
    row.createdAt || '',
  ]);
  const csv = [headers, ...body].map((row) => row.map(csvEscape).join(',')).join('\r\n');
  const blob = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8;' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = `revenue-report-${dateInputValue(new Date())}.csv`;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
};

const normalizeStatus = (status: string | undefined) => (status || 'UNKNOWN').toUpperCase();
const normalizeProvider = (provider: string | undefined) => (provider || 'UNKNOWN').toUpperCase();

import { asRecord, type ApiRecord } from '../apis/cores/types';

const getBookingCustomer = (rawBooking: unknown) => {
  if (!rawBooking || typeof rawBooking !== 'object') return '';
  const booking = asRecord(rawBooking);
  const user = asRecord(booking.user);
  return String(
    booking.userFullName ||
    booking.userEmail ||
    user.fullName ||
    `${String(user.firstName || '')} ${String(user.lastName || '')}`.trim() ||
    user.email ||
    ''
  );
};

const buildTransaction = (rawPayment: unknown, rawBooking: unknown): RevenueTransaction => {
  const payment = asRecord(rawPayment);
  const booking = asRecord(rawBooking);
  const pUser = asRecord(payment.user);
  const pMovie = asRecord(payment.movie);
  const bMovie = asRecord(booking.movie);
  const pTheater = asRecord(payment.theater);
  const bTheater = asRecord(booking.theater);
  const pRoom = asRecord(payment.screenroom);
  const bRoom = asRecord(booking.screenroom);
  return {
    id: String(payment.id ?? payment.paymentId ?? payment.transactionId ?? `${String(payment.bookingId || booking.id || 'payment')}-${String(payment.createdAt || Date.now())}`),
    bookingId: String(payment.bookingId || booking.id || ''),
    bookingCode: String(payment.bookingCode || booking.bookingCode || payment.bookingId || booking.id || ''),
    customerName: String(payment.userFullName || payment.userEmail || pUser.fullName || `${String(pUser.firstName || '')} ${String(pUser.lastName || '')}`.trim() || pUser.email || getBookingCustomer(booking)),
    movieTitle: String(payment.movieTitle || pMovie.title || booking.movieTitle || bMovie.title || ''),
    cinemaName: String(payment.cinemaName || pTheater.name || booking.cinemaName || bTheater.name || ''),
    roomName: String(payment.roomName || pRoom.name || booking.roomName || bRoom.name || ''),
    provider: normalizeProvider(String(payment.paymentMethod || payment.provider || payment.payment_provider || '') || undefined),
    status: normalizeStatus(typeof payment.status === 'string' ? payment.status : undefined),
    amount: Number(payment.amount ?? booking.totalPrice ?? booking.finalAmount ?? 0),
    ticketCount: Number(booking.totalSeats || payment.totalSeats || payment.ticketCount || 0),
    transactionId: String(payment.transactionId || payment.transactionCode || payment.transaction_code || payment.id || ''),
    paidAt: (payment.paymentTime || payment.paidAt || payment.paid_at || undefined) as string | undefined,
    createdAt: (payment.createdAt || payment.created_at || booking.createdAt || undefined) as string | undefined,
  };
};

const statusBadgeClass = (status: string) => {
  switch (normalizeStatus(status)) {
    case 'SUCCESS':
      return 'bg-green-900/20 text-green-400 border-green-900/30';
    case 'PENDING':
      return 'bg-yellow-900/20 text-yellow-400 border-yellow-900/30';
    case 'FAILED':
    case 'CANCELLED':
    case 'CANCELED':
      return 'bg-red-900/20 text-red-400 border-red-900/30';
    case 'REFUNDED':
      return 'bg-cyan-900/20 text-cyan-300 border-cyan-900/30';
    default:
      return 'bg-gray-800 text-gray-300 border-gray-700';
  }
};

interface ChartTooltipPayload {
  name?: string;
  value?: number | string;
}

const RevenueTooltip = ({ active, payload, label }: { active?: boolean; payload?: ChartTooltipPayload[]; label?: string | number }) => {
  if (!active || !payload?.length) return null;
  const value = Number(payload[0].value || 0);

  return (
    <div className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2 shadow-xl">
      <p className="text-xs text-gray-400">{label}</p>
      <p className="text-sm font-semibold text-white">{formatVnd(value)}</p>
    </div>
  );
};

const ProviderTooltip = ({ active, payload }: { active?: boolean; payload?: ChartTooltipPayload[] }) => {
  if (!active || !payload?.length) return null;
  const item = payload[0];

  return (
    <div className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2 shadow-xl">
      <p className="text-xs text-gray-400">{item.name}</p>
      <p className="text-sm font-semibold text-white">{formatVnd(Number(item.value || 0))}</p>
    </div>
  );
};

const RevenuePage = () => {
  const navigate = useNavigate();
  const initialRange = useMemo(() => getPresetRange('LAST_30_DAYS'), []);
  const [transactions, setTransactions] = useState<RevenueTransaction[]>([]);
  const [apiTopMovies, setApiTopMovies] = useState<TopMovieRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadErrors, setLoadErrors] = useState<string[]>([]);
  const [preset, setPreset] = useState<TimePreset>('LAST_30_DAYS');
  const [fromDate, setFromDate] = useState(initialRange.from);
  const [toDate, setToDate] = useState(initialRange.to);
  const [providerFilter, setProviderFilter] = useState('ALL');
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [movieFilter, setMovieFilter] = useState('ALL');
  const [cinemaFilter, setCinemaFilter] = useState('ALL');
  const [searchText, setSearchText] = useState('');
  const [currentPage, setCurrentPage] = useState(1);

  useEffect(() => {
    const loadRevenueData = async () => {
      setLoading(true);
      const [paymentsResult, bookingsResult, topMoviesResult] = await Promise.allSettled([
        AdminApis.payments.getAll(),
        AdminApis.bookings.getAll(),
        AdminApis.dashboard.getTopMovies(10),
      ]);

      const nextErrors: string[] = [];
      const payments: ApiRecord[] = paymentsResult.status === 'fulfilled' ? paymentsResult.value || [] : [];
      const bookings: ApiRecord[] = bookingsResult.status === 'fulfilled' ? (bookingsResult.value || []).filter((b): b is ApiRecord => b !== null) : [];

      if (paymentsResult.status === 'rejected') nextErrors.push('Không tải được danh sách thanh toán.');
      if (bookingsResult.status === 'rejected') nextErrors.push('Không tải được thông tin booking.');
      if (topMoviesResult.status === 'rejected') nextErrors.push('Không tải được top phim từ dashboard.');

      const bookingMap = new Map<string, ApiRecord>();
      bookings.forEach((booking) => {
        if (booking.id) bookingMap.set(String(booking.id), booking);
        if (booking.bookingCode) bookingMap.set(String(booking.bookingCode), booking);
      });

      const seenPaymentIds = new Set<string>();
      const normalizedPayments: RevenueTransaction[] = payments.map((payment) => {
        const booking = bookingMap.get(String(payment.bookingId)) || bookingMap.get(String(payment.bookingCode));
        const transaction = buildTransaction(payment, booking);
        seenPaymentIds.add(transaction.id);
        return transaction;
      });

      const embeddedPayments: RevenueTransaction[] = bookings
        .filter((booking) => booking.payment)
        .map((booking) => buildTransaction(booking.payment, booking))
        .filter((transaction: RevenueTransaction) => {
          if (seenPaymentIds.has(transaction.id)) return false;
          seenPaymentIds.add(transaction.id);
          return true;
        });

      const normalizedTopMovies = topMoviesResult.status === 'fulfilled'
        ? (topMoviesResult.value || []).map((movie) => ({
          name: movie.title || 'Không rõ phim',
          tickets: Number(movie.ticketCount || 0),
          revenue: Number(movie.revenue || 0),
        }))
        : [];

      setTransactions([...normalizedPayments, ...embeddedPayments].sort((a, b) => {
        const left = new Date(a.paidAt || a.createdAt || '').getTime();
        const right = new Date(b.paidAt || b.createdAt || '').getTime();
        return (Number.isNaN(right) ? 0 : right) - (Number.isNaN(left) ? 0 : left);
      }));
      setApiTopMovies(normalizedTopMovies);
      setLoadErrors(nextErrors);
      setLoading(false);
    };

    loadRevenueData();
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => setCurrentPage(1), 0);
    return () => window.clearTimeout(timer);
  }, [fromDate, toDate, providerFilter, statusFilter, movieFilter, cinemaFilter, searchText]);

  const filterOptions = useMemo(() => {
    const providers = Array.from(new Set(transactions.map((item) => item.provider).filter(Boolean))).sort();
    const statuses = Array.from(new Set(transactions.map((item) => item.status).filter(Boolean))).sort();
    const movies = Array.from(new Set(transactions.map((item) => item.movieTitle).filter(Boolean))).sort();
    const cinemas = Array.from(new Set(transactions.map((item) => item.cinemaName).filter(Boolean))).sort();
    return { providers, statuses, movies, cinemas };
  }, [transactions]);

  const filteredTransactions = useMemo(() => {
    const query = searchText.trim().toLowerCase();

    return transactions.filter((transaction) => {
      const dateSource = transaction.paidAt || transaction.createdAt;
      const inRange = !fromDate && !toDate ? true : isInDateRange(dateSource, fromDate, toDate);
      const matchesProvider = providerFilter === 'ALL' || transaction.provider === providerFilter;
      const matchesStatus = statusFilter === 'ALL' || transaction.status === statusFilter;
      const matchesMovie = movieFilter === 'ALL' || transaction.movieTitle === movieFilter;
      const matchesCinema = cinemaFilter === 'ALL' || transaction.cinemaName === cinemaFilter;
      const matchesSearch = !query || [
        transaction.bookingCode,
        transaction.bookingId,
        transaction.customerName,
        transaction.transactionId,
      ].some((value) => String(value || '').toLowerCase().includes(query));

      return inRange && matchesProvider && matchesStatus && matchesMovie && matchesCinema && matchesSearch;
    });
  }, [transactions, fromDate, toDate, providerFilter, statusFilter, movieFilter, cinemaFilter, searchText]);

  const successfulPayments = useMemo(
    () => filteredTransactions.filter((transaction) => transaction.status === 'SUCCESS'),
    [filteredTransactions],
  );

  const refundedPayments = useMemo(
    () => filteredTransactions.filter((transaction) => transaction.status === 'REFUNDED'),
    [filteredTransactions],
  );

  const kpis = useMemo(() => {
    const totalRevenue = successfulPayments.reduce((sum, transaction) => sum + transaction.amount, 0);
    const paidBookingKeys = new Set(successfulPayments.map((transaction) => transaction.bookingCode || transaction.bookingId || transaction.id));
    const averageOrderValue = successfulPayments.length > 0 ? totalRevenue / successfulPayments.length : 0;

    return [
      { label: 'Tổng doanh thu', value: formatVnd(totalRevenue), icon: <Wallet className="text-green-500" size={22} />, highlight: true },
      { label: 'Tổng doanh thu (vé & combo)', value: formatVnd(totalRevenue), icon: <Ticket className="text-red-400" size={22} /> },
      { label: 'Giao dịch thành công', value: successfulPayments.length.toLocaleString('vi-VN'), icon: <CreditCard className="text-green-500" size={22} /> },
      { label: 'Booking đã thanh toán', value: paidBookingKeys.size.toLocaleString('vi-VN'), icon: <ReceiptText className="text-blue-400" size={22} /> },
      { label: 'Giao dịch hoàn tiền', value: refundedPayments.length.toLocaleString('vi-VN'), icon: <RotateCcw className="text-cyan-300" size={22} /> },
      { label: 'Giá trị TB', value: formatVnd(averageOrderValue), icon: <BarChart3 className="text-yellow-400" size={22} /> },
    ];
  }, [successfulPayments, refundedPayments]);

  const revenueTrend = useMemo(() => {
    const rangeLength = getDateRangeLength(fromDate, toDate);
    const groupBy: 'day' | 'month' = rangeLength > 60 ? 'month' : 'day';
    const grouped = new Map<string, number>();

    successfulPayments.forEach((transaction) => {
      const dateSource = transaction.paidAt || transaction.createdAt;
      if (!dateSource) return;
      const key = groupBy === 'month' ? toMonthKey(dateSource) : toDateKey(dateSource);
      if (!key) return;
      grouped.set(key, (grouped.get(key) || 0) + transaction.amount);
    });

    return Array.from(grouped.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([key, revenue]) => ({
        key,
        label: formatChartLabel(key, groupBy),
        revenue,
      }));
  }, [successfulPayments, fromDate, toDate]);

  const revenueByProvider = useMemo(() => {
    const grouped = new Map<string, number>();
    successfulPayments.forEach((transaction) => {
      const provider = transaction.provider || 'UNKNOWN';
      grouped.set(provider, (grouped.get(provider) || 0) + transaction.amount);
    });
    return Array.from(grouped.entries())
      .sort(([, a], [, b]) => b - a)
      .map(([provider, value]) => ({ provider, name: provider, value }));
  }, [successfulPayments]);

  const topMovies = useMemo(() => {
    const grouped = new Map<string, TopMovieRow>();
    successfulPayments.forEach((transaction) => {
      if (!transaction.movieTitle) return;
      const current = grouped.get(transaction.movieTitle) || { name: transaction.movieTitle, tickets: 0, revenue: 0 };
      current.tickets += transaction.ticketCount || 0;
      current.revenue += transaction.amount;
      grouped.set(transaction.movieTitle, current);
    });

    const localTop = Array.from(grouped.values()).sort((a, b) => b.revenue - a.revenue).slice(0, 5);
    return localTop.length > 0 ? localTop : apiTopMovies.slice(0, 5);
  }, [successfulPayments, apiTopMovies]);

  const totalPages = Math.max(1, Math.ceil(filteredTransactions.length / PAGE_SIZE));
  const visibleTransactions = filteredTransactions.slice((currentPage - 1) * PAGE_SIZE, currentPage * PAGE_SIZE);

  const handlePresetClick = (nextPreset: TimePreset) => {
    const range = getPresetRange(nextPreset);
    setPreset(nextPreset);
    setFromDate(range.from);
    setToDate(range.to);
  };

  const handleExport = () => {
    downloadCsv(filteredTransactions);
  };

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-primary border-t-transparent" />
      </div>
    );
  }

  return (
    <main className="mx-auto flex max-w-[1440px] flex-col gap-6">
      <header className="flex flex-col gap-4 border-b border-dark-100 pb-6 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <div className="flex items-center gap-3">
            <BarChart3 className="text-primary" size={30} />
            <h2 className="text-3xl font-bold text-white">Doanh thu</h2>
          </div>
          <p className="mt-1 text-sm text-gray-400">Phân tích, lọc và đối soát doanh thu thanh toán vé.</p>
        </div>
        <button
          type="button"
          onClick={handleExport}
          className="inline-flex items-center justify-center gap-2 rounded-lg bg-red-500 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-red-500/20 transition-all hover:bg-red-600"
        >
          <Download size={17} />
          Xuất CSV
        </button>
      </header>

      {loadErrors.length > 0 && (
        <div className="rounded-lg border border-yellow-500/30 bg-yellow-500/10 px-4 py-3 text-sm text-yellow-200">
          {loadErrors.join(' ')} Trang vẫn hiển thị các phần dữ liệu tải được.
        </div>
      )}

      <section className="rounded-lg border border-dark-100 bg-dark-300 p-5">
        <div className="mb-4 flex items-center gap-2 text-white">
          <CalendarDays className="text-primary" size={18} />
          <h3 className="font-semibold">Bộ lọc doanh thu</h3>
        </div>
        <div className="flex flex-wrap gap-2">
          {timePresets.map((item) => (
            <button
              key={item.value}
              type="button"
              onClick={() => handlePresetClick(item.value)}
              className={`rounded-lg px-4 py-2 text-sm font-semibold transition-all ${preset === item.value ? 'bg-red-500 text-white' : 'border border-dark-100 bg-dark-200 text-gray-300 hover:border-red-500/50 hover:text-white'}`}
            >
              {item.label}
            </button>
          ))}
        </div>

        <div className="mt-5 grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-6">
          <label className="flex flex-col gap-2 text-xs font-semibold uppercase text-gray-400">
            Từ ngày
            <input
              type="date"
              value={fromDate}
              onChange={(event) => {
                setPreset('CUSTOM');
                setFromDate(event.target.value);
              }}
              className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2.5 text-sm normal-case text-white outline-none focus:border-red-500"
            />
          </label>
          <label className="flex flex-col gap-2 text-xs font-semibold uppercase text-gray-400">
            Đến ngày
            <input
              type="date"
              value={toDate}
              onChange={(event) => {
                setPreset('CUSTOM');
                setToDate(event.target.value);
              }}
              className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2.5 text-sm normal-case text-white outline-none focus:border-red-500"
            />
          </label>
          <label className="flex flex-col gap-2 text-xs font-semibold uppercase text-gray-400">
            Phim
            <select value={movieFilter} onChange={(event) => setMovieFilter(event.target.value)} className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2.5 text-sm normal-case text-white outline-none focus:border-red-500">
              <option value="ALL">Tất cả phim</option>
              {filterOptions.movies.map((movie) => <option key={movie} value={movie}>{movie}</option>)}
            </select>
          </label>
          <label className="flex flex-col gap-2 text-xs font-semibold uppercase text-gray-400">
            Rạp
            <select value={cinemaFilter} onChange={(event) => setCinemaFilter(event.target.value)} className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2.5 text-sm normal-case text-white outline-none focus:border-red-500">
              <option value="ALL">Tất cả rạp</option>
              {filterOptions.cinemas.map((cinema) => <option key={cinema} value={cinema}>{cinema}</option>)}
            </select>
          </label>
          <label className="flex flex-col gap-2 text-xs font-semibold uppercase text-gray-400">
            Provider
            <select value={providerFilter} onChange={(event) => setProviderFilter(event.target.value)} className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2.5 text-sm normal-case text-white outline-none focus:border-red-500">
              <option value="ALL">Tất cả provider</option>
              {filterOptions.providers.map((provider) => <option key={provider} value={provider}>{provider}</option>)}
            </select>
          </label>
          <label className="flex flex-col gap-2 text-xs font-semibold uppercase text-gray-400">
            Trạng thái
            <select value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)} className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-2.5 text-sm normal-case text-white outline-none focus:border-red-500">
              <option value="ALL">Tất cả trạng thái</option>
              {filterOptions.statuses.map((status) => <option key={status} value={status}>{status}</option>)}
            </select>
          </label>
        </div>
      </section>

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-6">
        {kpis.map((kpi) => (
          <div key={kpi.label} className="rounded-lg border border-dark-100 bg-dark-300 p-5 transition-all hover:border-primary/50">
            <div className="mb-4 flex items-center justify-between gap-3">
              <div className="flex h-11 w-11 items-center justify-center rounded-lg bg-dark-200">{kpi.icon}</div>
              <span className="text-right text-sm text-gray-400">{kpi.label}</span>
            </div>
            <p className={`text-xl font-bold ${kpi.highlight ? 'text-red-400' : 'text-white'}`}>{kpi.value}</p>
          </div>
        ))}
      </section>

      <section className="grid grid-cols-1 gap-6 xl:grid-cols-3">
        <div className="rounded-lg border border-dark-100 bg-dark-300 p-6 xl:col-span-2">
          <div className="mb-5 flex items-center justify-between gap-3">
            <h3 className="flex items-center gap-2 text-lg font-semibold text-white">
              <BarChart3 className="text-primary" size={20} />
              Doanh thu theo thời gian
            </h3>
            <span className="text-sm text-gray-400">{successfulPayments.length.toLocaleString('vi-VN')} giao dịch thành công</span>
          </div>
          {revenueTrend.length === 0 ? (
            <div className="flex h-80 items-center justify-center rounded-lg border border-dashed border-dark-100 text-sm text-gray-400">
              Chưa có dữ liệu doanh thu trong bộ lọc hiện tại
            </div>
          ) : (
            <ResponsiveContainer width="100%" height={320}>
              <ComposedChart data={revenueTrend} margin={{ top: 12, right: 12, bottom: 0, left: 0 }}>
                <CartesianGrid stroke="#2a2f3a" strokeDasharray="3 3" vertical={false} />
                <XAxis dataKey="label" tick={{ fill: '#d1d5db', fontSize: 12 }} axisLine={{ stroke: '#2a2f3a' }} tickLine={false} />
                <YAxis width={54} tickFormatter={formatCompactVnd} tick={{ fill: '#d1d5db', fontSize: 12 }} axisLine={false} tickLine={false} />
                <Tooltip cursor={{ fill: 'rgba(239, 68, 68, 0.08)' }} content={<RevenueTooltip />} />
                <Bar dataKey="revenue" fill="#ef4444" radius={[6, 6, 0, 0]} maxBarSize={52} />
                <Line type="monotone" dataKey="revenue" stroke="#fca5a5" strokeWidth={2} dot={{ r: 3, fill: '#ef4444', stroke: '#111827' }} />
              </ComposedChart>
            </ResponsiveContainer>
          )}
        </div>

        <div className="rounded-lg border border-dark-100 bg-dark-300 p-6">
          <h3 className="mb-5 flex items-center gap-2 text-lg font-semibold text-white">
            <Wallet className="text-primary" size={20} />
            Cơ cấu provider
          </h3>
          {revenueByProvider.length === 0 ? (
            <div className="flex h-80 items-center justify-center rounded-lg border border-dashed border-dark-100 text-sm text-gray-400">
              Chưa có dữ liệu provider
            </div>
          ) : (
            <>
              <ResponsiveContainer width="100%" height={240}>
                <PieChart>
                  <Pie data={revenueByProvider} dataKey="value" nameKey="provider" innerRadius={58} outerRadius={88} paddingAngle={3}>
                    {revenueByProvider.map((item, index) => (
                      <Cell key={item.provider} fill={PROVIDER_COLORS[index % PROVIDER_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip content={<ProviderTooltip />} />
                </PieChart>
              </ResponsiveContainer>
              <div className="mt-4 space-y-3">
                {revenueByProvider.map((item, index) => (
                  <div key={item.provider} className="flex items-center justify-between gap-3 text-sm">
                    <div className="flex items-center gap-2 text-gray-300">
                      <span className="h-2.5 w-2.5 rounded-full" style={{ backgroundColor: PROVIDER_COLORS[index % PROVIDER_COLORS.length] }} />
                      {item.provider}
                    </div>
                    <span className="font-semibold text-white">{formatVnd(item.value)}</span>
                  </div>
                ))}
              </div>
            </>
          )}
        </div>
      </section>

      <section className="rounded-lg border border-dark-100 bg-dark-300 p-6">
        <h3 className="mb-5 flex items-center gap-2 text-lg font-semibold text-white">
          <Ticket className="text-primary" size={20} />
          Top phim theo doanh thu
        </h3>
        {topMovies.length === 0 ? (
          <div className="flex h-32 items-center justify-center rounded-lg border border-dashed border-dark-100 text-sm text-gray-400">
            Chưa có dữ liệu top phim
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-5">
            {topMovies.map((movie, index) => (
              <div key={`${movie.name}-${index}`} className="rounded-lg border border-dark-100 bg-dark-200 p-4">
                <div className="mb-3 flex items-center justify-between">
                  <span className="flex h-8 w-8 items-center justify-center rounded bg-red-500/15 text-sm font-bold text-red-400">#{index + 1}</span>
                  <span className="text-sm text-gray-400">{movie.tickets.toLocaleString('vi-VN')} vé</span>
                </div>
                <p className="line-clamp-2 min-h-10 font-semibold text-white">{movie.name}</p>
                <p className="mt-3 text-lg font-bold text-green-400">{formatVnd(movie.revenue)}</p>
              </div>
            ))}
          </div>
        )}
      </section>

      <section className="rounded-lg border border-dark-100 bg-dark-300">
        <div className="flex flex-col gap-4 border-b border-dark-100 p-5 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <h3 className="text-lg font-semibold text-white">Giao dịch chi tiết</h3>
            <p className="mt-1 text-sm text-gray-400">{filteredTransactions.length.toLocaleString('vi-VN')} giao dịch sau lọc</p>
          </div>
          <div className="relative w-full lg:w-96">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={18} />
            <input
              type="text"
              value={searchText}
              onChange={(event) => setSearchText(event.target.value)}
              placeholder="Tìm booking code, khách hàng..."
              className="w-full rounded-lg border border-dark-100 bg-dark-200 py-2.5 pl-10 pr-4 text-sm text-white placeholder-gray-500 outline-none focus:border-red-500"
            />
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full min-w-[1080px] border-collapse text-left">
            <thead className="border-b border-dark-100 bg-dark-200">
              <tr>
                <th className="px-5 py-4 text-sm font-semibold text-gray-400">Mã booking</th>
                <th className="px-5 py-4 text-sm font-semibold text-gray-400">Khách hàng</th>
                <th className="px-5 py-4 text-sm font-semibold text-gray-400">Phim</th>
                <th className="px-5 py-4 text-sm font-semibold text-gray-400">Rạp / Phòng</th>
                <th className="px-5 py-4 text-sm font-semibold text-gray-400">Provider</th>
                <th className="px-5 py-4 text-sm font-semibold text-gray-400">Trạng thái</th>
                <th className="px-5 py-4 text-right text-sm font-semibold text-gray-400">Số tiền</th>
                <th className="px-5 py-4 text-sm font-semibold text-gray-400">Thời gian</th>
                <th className="px-5 py-4 text-center text-sm font-semibold text-gray-400">Chi tiết</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-dark-100 text-sm text-gray-300">
              {visibleTransactions.length === 0 ? (
                <tr>
                  <td colSpan={9} className="px-5 py-10 text-center text-gray-400">Không có giao dịch phù hợp</td>
                </tr>
              ) : visibleTransactions.map((transaction) => (
                <tr key={transaction.id} className="transition-colors hover:bg-dark-200/60">
                  <td className="px-5 py-4 font-mono text-white">{transaction.bookingCode || transaction.bookingId || 'N/A'}</td>
                  <td className="px-5 py-4">
                    <div className="font-medium text-white">{transaction.customerName || 'N/A'}</div>
                    <div className="text-xs text-gray-500">{transaction.transactionId || transaction.id}</div>
                  </td>
                  <td className="px-5 py-4 text-white">{transaction.movieTitle || 'Không rõ phim'}</td>
                  <td className="px-5 py-4">
                    <div className="text-white">{transaction.cinemaName || 'N/A'}</div>
                    <div className="text-xs text-gray-500">{transaction.roomName || 'N/A'}</div>
                  </td>
                  <td className="px-5 py-4 font-semibold text-gray-200">{transaction.provider || 'UNKNOWN'}</td>
                  <td className="px-5 py-4">
                    <span className={`inline-flex rounded-full border px-3 py-1 text-xs font-semibold ${statusBadgeClass(transaction.status)}`}>
                      {transaction.status}
                    </span>
                  </td>
                  <td className="px-5 py-4 text-right font-mono font-semibold text-white">{formatVnd(transaction.amount)}</td>
                  <td className="px-5 py-4 text-gray-400">{formatDateTime(transaction.paidAt || transaction.createdAt)}</td>
                  <td className="px-5 py-4 text-center">
                    <button
                      type="button"
                      onClick={() => navigate('/admin/bookings')}
                      className="rounded-lg border border-dark-100 bg-dark-200 px-3 py-1.5 text-xs font-semibold text-gray-300 transition-all hover:border-red-500/50 hover:text-white"
                    >
                      Mở
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div className="flex flex-col gap-3 border-t border-dark-100 px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
          <span className="text-sm text-gray-400">
            Trang {currentPage} / {totalPages}
          </span>
          <div className="flex gap-2">
            <button
              type="button"
              disabled={currentPage === 1}
              onClick={() => setCurrentPage((page) => Math.max(1, page - 1))}
              className="rounded-lg bg-dark-200 px-4 py-2 text-sm font-semibold text-white transition-all hover:bg-dark-100 disabled:cursor-not-allowed disabled:opacity-40"
            >
              Trước
            </button>
            <button
              type="button"
              disabled={currentPage === totalPages}
              onClick={() => setCurrentPage((page) => Math.min(totalPages, page + 1))}
              className="rounded-lg bg-dark-200 px-4 py-2 text-sm font-semibold text-white transition-all hover:bg-dark-100 disabled:cursor-not-allowed disabled:opacity-40"
            >
              Sau
            </button>
          </div>
        </div>
      </section>
    </main>
  );
};

export default RevenuePage;
