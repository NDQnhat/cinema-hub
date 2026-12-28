import React, { Suspense, lazy, useEffect, useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import {
    LayoutDashboard, Film, Tag, MapPin, Monitor, Calendar,
    DollarSign, Users, CreditCard, BarChart3,
    Package,
    Gift,
    LogOut,
    UserCircle,
    Coffee,
    QrCode,
    Ticket,
    RotateCcw,
    Crown,
    Newspaper,
    Sparkles,
    Bell,
} from 'lucide-react';
import { ConfigProvider } from 'antd';
import { useAuth } from '../contexts/useAuth';
import { useNotify } from '../contexts/useNotify';
import { isAdminUser } from '../utils/roles';
import { RefundsApis } from './apis/cores/refunds.apis';

const DashboardOverview = lazy(() => import('./pages/DashboardOverview'));
const MoviesPage = lazy(() => import('./pages/MoviesPage'));
const GenresPage = lazy(() => import('./pages/GenresPage'));
const GenreDetailPage = lazy(() => import('./pages/GenreDetailPage'));
const TheatersPage = lazy(() => import('./pages/TheatersPage'));
const DevelopingPage = lazy(() => import('./pages/DevelopingPage'));
const UsersPage = lazy(() => import('./pages/UsersPage'));
const PromotionPage = lazy(() => import('./pages/PromotionPage'));
const ScreensSeatsPage = lazy(() => import('./pages/ScreensSeatsPage'));
const SeatsPage = lazy(() => import('./pages/SeatsPage'));
const BookingPage = lazy(() => import('./pages/BookingPage'));
const PaymentPage = lazy(() => import('./pages/PaymentPage'));
const RevenuePage = lazy(() => import('./pages/RevenuePage'));
const ShowtimesPage = lazy(() => import('./pages/ShowtimesPage'));
const PricesPage = lazy(() => import('./pages/PricesPage'));
const ActorsPage = lazy(() => import('./pages/PeoplePage').then((m) => ({ default: m.ActorsPage })));
const DirectorsPage = lazy(() => import('./pages/PeoplePage').then((m) => ({ default: m.DirectorsPage })));
const CombosPage = lazy(() => import('./pages/CombosPage'));
const RefundsPage = lazy(() => import('./pages/RefundsPage'));
const LoyaltyPage = lazy(() => import('./pages/LoyaltyPage'));
const NewsPage = lazy(() => import('./pages/NewsPage'));
const FestivalPage = lazy(() => import('./pages/FestivalPage'));
const StaffCheckInPage = lazy(() => import('./pages/staff/StaffCheckInPage'));
const StaffPosPage = lazy(() => import('./pages/staff/StaffPosPage'));
const StaffBookingsPage = lazy(() => import('./pages/staff/StaffBookingsPage'));
const StaffCustomersPage = lazy(() => import('./pages/staff/StaffCustomersPage'));

// Types
type MenuItem = {
    id: string;
    label: string;
    icon: React.ReactNode;
    path: string;
};

type MenuSection = {
    title: string;
    items: MenuItem[];
};

const AdminDashboard = ({ mode }: { mode?: 'admin' | 'staff' }) => {
    const navigate = useNavigate();
    const location = useLocation();
    const { user, logout } = useAuth();
    const notify = useNotify();
    const userIsAdmin = isAdminUser(user);
    const activeScope = mode || (location.pathname.startsWith('/staff') ? 'staff' : 'admin');
    const [pendingRefundCount, setPendingRefundCount] = useState(0);

    useEffect(() => {
        if (!userIsAdmin) {
            const clearTimer = window.setTimeout(() => setPendingRefundCount(0), 0);
            return () => window.clearTimeout(clearTimer);
        }
        let active = true;
        const refreshPendingRefunds = async () => {
            try {
                const pending = await RefundsApis.getAll('PENDING');
                if (active) setPendingRefundCount(pending.length);
            } catch {
                // Keep previous badge count on transient errors.
            }
        };
        void refreshPendingRefunds();
        const timer = window.setInterval(refreshPendingRefunds, 30000);
        return () => {
            active = false;
            window.clearInterval(timer);
        };
    }, [userIsAdmin, location.pathname]);

    // Get current page from URL or default to dashboard/pos
    const pathParts = location.pathname.split('/').filter(Boolean);
    const currentPage = pathParts[1] || (activeScope === 'staff' ? 'pos' : 'dashboard');

    // Custom scrollbar styles
    const scrollbarStyles = `
    .custom-scrollbar::-webkit-scrollbar {
      width: 6px;
      height: 6px;
    }
    
    .custom-scrollbar::-webkit-scrollbar-track {
      background: transparent;
    }
    
    .custom-scrollbar::-webkit-scrollbar-thumb {
      background: #2a2f3a;
      border-radius: 10px;
    }
    
    .custom-scrollbar::-webkit-scrollbar-thumb:hover {
      background: #e50914;
    }
  `;

    // Menu Configuration
    const menuSections: MenuSection[] = [
        {
            title: 'Tổng quan',
            items: [
                { id: 'dashboard', label: 'Dashboard', icon: <LayoutDashboard size={18} />, path: '/admin/dashboard' }
            ]
        },
        {
            title: 'Nội dung',
            items: [
                { id: 'movies', label: 'Quản lý phim', icon: <Film size={18} />, path: '/admin/movies' },
                { id: 'directors', label: 'Đạo diễn', icon: <UserCircle size={18} />, path: '/admin/directors' },
                { id: 'actors', label: 'Diễn viên', icon: <Users size={18} />, path: '/admin/actors' },
                { id: 'genres', label: 'Thể loại', icon: <Tag size={18} />, path: '/admin/genres' },
                { id: 'promotions', label: 'Khuyến mãi', icon: <Gift size={18} />, path: '/admin/promotions' },
                { id: 'combos', label: 'Bắp & Nước', icon: <Coffee size={18} />, path: '/admin/combos' },
                { id: 'news', label: 'Tin tức', icon: <Newspaper size={18} />, path: '/admin/news' },
                { id: 'festivals', label: 'Sự kiện / Festival', icon: <Sparkles size={18} />, path: '/admin/festivals' }
            ]
        },
        {
            title: 'Rạp chiếu',
            items: [
                { id: 'theaters', label: 'Rạp chiếu', icon: <MapPin size={18} />, path: '/admin/theaters' },
                { id: 'screens', label: 'Phòng chiếu', icon: <Monitor size={18} />, path: '/admin/screens' },
                { id: 'seats', label: 'Ghế ngồi', icon: <Package size={18} />, path: '/admin/seats' }
            ]
        },
        {
            title: 'Lịch & Giá',
            items: [
                { id: 'showtimes', label: 'Lịch chiếu', icon: <Calendar size={18} />, path: '/admin/showtimes' },
                { id: 'prices', label: 'Giá vé', icon: <DollarSign size={18} />, path: '/admin/prices' }
            ]
        },
        {
            title: 'Giao dịch',
            items: [
                { id: 'bookings', label: 'Đặt vé', icon: <CreditCard size={18} />, path: '/admin/bookings' },
                { id: 'payments', label: 'Thanh toán', icon: <CreditCard size={18} />, path: '/admin/payments' },
                { id: 'refunds', label: 'Hoàn tiền', icon: <RotateCcw size={18} />, path: '/admin/refunds' },
                { id: 'users', label: 'Người dùng', icon: <Users size={18} />, path: '/admin/users' },
                { id: 'loyalty', label: 'Hội viên & Điểm', icon: <Crown size={18} />, path: '/admin/loyalty' }
            ]
        },
        {
            title: 'Báo cáo',
            items: [
                { id: 'revenue', label: 'Doanh thu', icon: <BarChart3 size={18} />, path: '/admin/revenue' }
            ]
        }
    ];

    const staffSections: MenuSection[] = [
        {
            title: 'Quầy vé & Soát vé',
            items: [
                { id: 'pos', label: 'Bán vé tại quầy', icon: <Ticket size={18} />, path: '/staff/pos' },
                { id: 'checkin', label: 'Quét QR Check-in', icon: <QrCode size={18} />, path: '/staff/checkin' },
                { id: 'bookings', label: 'Đơn đặt vé & In vé', icon: <CreditCard size={18} />, path: '/staff/bookings' },
                { id: 'customers', label: 'Khách hàng', icon: <Users size={18} />, path: '/staff/customers' },
            ]
        }
    ];

    const visibleMenuSections: MenuSection[] = userIsAdmin
        ? [...menuSections, ...staffSections]
        : staffSections;

    const renderContent = () => {
        if (activeScope === 'staff') {
            switch (currentPage) {
                case 'pos': return <StaffPosPage />;
                case 'checkin': return <StaffCheckInPage />;
                case 'bookings': return <StaffBookingsPage />;
                case 'customers': return <StaffCustomersPage />;
                default: return <StaffPosPage />;
            }
        }

        if (!userIsAdmin) {
            return <StaffPosPage />;
        }

        if (currentPage === 'genres' && pathParts.length > 2) {
            return <GenreDetailPage genreId={pathParts[2]} />;
        }

        switch (currentPage) {
            case 'dashboard': return <DashboardOverview />;
            case 'movies': return <MoviesPage />;
            case 'directors': return <DirectorsPage />;
            case 'actors': return <ActorsPage />;
            case 'genres': return <GenresPage />;
            case 'theaters': return <TheatersPage />;
            case 'screens': return <ScreensSeatsPage />;
            case 'seats': return <SeatsPage />;
            case 'users': return <UsersPage />;
            case 'promotions': return <PromotionPage />;
            case 'bookings': return <BookingPage />;
            case 'payments': return <PaymentPage />;
            case 'refunds': return <RefundsPage />;
            case 'loyalty': return <LoyaltyPage />;
            case 'revenue': return <RevenuePage />;
            case 'showtimes': return <ShowtimesPage />;
            case 'prices': return <PricesPage />;
            case 'combos': return <CombosPage />;
            case 'news': return <NewsPage />;
            case 'festivals': return <FestivalPage />;

            default:
                return <DevelopingPage />;
        }
    };

    const handleNavigate = (path: string) => {
        navigate(path);
    };

    const handleLogout = async () => {
        await logout();
        notify('Đăng xuất thành công!', 'success');
        navigate('/login');
    };

    return (
        <ConfigProvider
            theme={{
                token: {
                    colorBgContainer: '#0f1115',
                    colorBorder: '#2a2f3a',
                    colorText: '#ffffff',
                    colorTextSecondary: '#9ca3af',
                    colorBgElevated: '#1a1d23',
                },
            }}
        >
            <style>{scrollbarStyles}</style>
            <div className="flex h-screen bg-linear-to-br from-dark-300 to-dark-200 overflow-hidden">
                {/* Sidebar */}
                <aside className="w-64 bg-dark-300 border-r border-dark-100 flex flex-col h-screen">
                    <nav className="p-4 flex-1 overflow-y-auto custom-scrollbar">
                        {visibleMenuSections.map((section, idx) => (
                            <div key={idx} className="mb-6">
                                <h3 className="text-gray-500 text-xs uppercase font-semibold mb-3 px-3">{section.title}</h3>
                                {section.items.map((item) => {
                                    const isActive = location.pathname === item.path ||
                                        (activeScope === 'admin' && item.path.startsWith('/admin/') && currentPage === item.id) ||
                                        (activeScope === 'staff' && item.path.startsWith('/staff/') && currentPage === item.id);
                                    return (
                                    <button
                                        key={item.path}
                                        onClick={() => handleNavigate(item.path)}
                                        className={`w-full flex items-center px-4 py-3 rounded-lg transition-all mb-1 font-medium ${isActive
                                            ? 'bg-red-500 text-white shadow-lg shadow-red-500/30'
                                            : 'text-gray-300 hover:bg-dark-100 hover:text-white'
                                            }`}
                                    >
                                        <span className="mr-3">{item.icon}</span>
                                        <span className="flex-1 text-left">{item.label}</span>
                                        {item.id === 'refunds' && pendingRefundCount > 0 && (
                                            <span className="ml-2 inline-flex min-w-[20px] h-5 px-1.5 items-center justify-center rounded-full bg-amber-400 text-[#111] text-[11px] font-extrabold">
                                                {pendingRefundCount}
                                            </span>
                                        )}
                                    </button>
                                    );
                                })}
                            </div>
                        ))}
                    </nav>
                    <div className="border-t border-dark-100 p-4">
                        <div className="flex items-center gap-3 rounded-lg bg-dark-200 px-3 py-3">
                            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-red-500/15 text-red-400">
                                <UserCircle size={24} />
                            </div>
                            <div className="min-w-0 flex-1">
                                <p className="truncate text-sm font-semibold text-white">
                                    {user?.fullName || user?.email || 'Admin'}
                                </p>
                                <p className="truncate text-xs text-gray-400">
                                    {userIsAdmin ? 'Administrator' : 'Staff (Nhân viên)'}
                                </p>
                            </div>
                        </div>
                        <button
                            type="button"
                            onClick={handleLogout}
                            className="mt-3 flex w-full items-center justify-center gap-2 rounded-lg border border-dark-100 px-4 py-2.5 text-sm font-semibold text-gray-300 transition-all hover:border-red-500/50 hover:bg-red-500/10 hover:text-red-300"
                        >
                            <LogOut size={16} />
                            <span>Đăng xuất</span>
                        </button>
                    </div>
                </aside>

                {/* Main Content */}
                <main className="flex-1 flex flex-col h-screen overflow-hidden">
                    {userIsAdmin && pendingRefundCount > 0 && location.pathname !== '/admin/refunds' && (
                        <button
                            type="button"
                            onClick={() => handleNavigate('/admin/refunds')}
                            className="w-full flex items-center justify-between gap-3 bg-amber-500/15 border-b border-amber-500/40 px-8 py-2.5 text-left text-sm text-amber-200 hover:bg-amber-500/20 transition"
                        >
                            <span className="inline-flex items-center gap-2 font-medium">
                                <Bell size={16} className="text-amber-400 shrink-0" />
                                Có <strong className="text-white">{pendingRefundCount}</strong> yêu cầu hoàn tiền đang chờ Admin xét duyệt.
                            </span>
                            <span className="text-xs font-bold uppercase tracking-wide text-amber-300 underline shrink-0">
                                Xem ngay
                            </span>
                        </button>
                    )}
                    <div key={location.pathname} className="flex-1 overflow-y-auto custom-scrollbar p-8">
                        <Suspense
                            fallback={
                                <div className="flex h-64 items-center justify-center">
                                    <div className="h-8 w-8 animate-spin rounded-full border-2 border-red-500 border-t-transparent" />
                                </div>
                            }
                        >
                            {renderContent()}
                        </Suspense>
                    </div>
                </main>
            </div>
        </ConfigProvider>
    );
};

export default AdminDashboard;
