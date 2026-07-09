import React from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import {
    LayoutDashboard, Film, Tag, MapPin, Monitor, Calendar,
    DollarSign, Users, CreditCard, BarChart3,
    Package,
    Gift,
    LogOut,
    UserCircle,
} from 'lucide-react';
import { ConfigProvider } from 'antd';
import { useAuth } from '../contexts/AuthContext';
import { useNotify } from '../contexts/NotificationContext';
import DashboardOverview from './pages/DashboardOverview';
import MoviesPage from './pages/MoviesPage';
import GenresPage from './pages/GenresPage';
import GenreDetailPage from './pages/GenreDetailPage';
import TheatersPage from './pages/TheatersPage';
import DevelopingPage from './pages/DevelopingPage';
import UsersPage from './pages/UsersPage';
import PromotionPage from './pages/PromotionPage';
import ScreensSeatsPage from './pages/ScreensSeatsPage';
import SeatsPage from './pages/SeatsPage';
import BookingPage from './pages/BookingPage';
import PaymentPage from './pages/PaymentPage';
import RevenuePage from './pages/RevenuePage';
import ShowtimesPage from './pages/ShowtimesPage';
import PricesPage from './pages/PricesPage';
import { ActorsPage, DirectorsPage } from './pages/PeoplePage';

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

const AdminDashboard = () => {
    const navigate = useNavigate();
    const location = useLocation();
    const { user, logout } = useAuth();
    const notify = useNotify();

    // Get current page from URL or default to dashboard
    // Remove /admin/ prefix and get the page name
    const pathParts = location.pathname.split('/').filter(Boolean);
    const currentPage = pathParts[1] || 'dashboard';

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
                { id: 'promotions', label: 'Khuyến mãi', icon: <Gift size={18} />, path: '/admin/promotions' }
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
                { id: 'users', label: 'Người dùng', icon: <Users size={18} />, path: '/admin/users' }
            ]
        },
        {
            title: 'Báo cáo',
            items: [
                { id: 'revenue', label: 'Doanh thu', icon: <BarChart3 size={18} />, path: '/admin/revenue' }
            ]
        }
    ];

    const renderContent = () => {
        // Check if viewing genre detail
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
            case 'users': return <UsersPage />
            case 'promotions': return <PromotionPage />
            case 'bookings': return <BookingPage />
            case 'payments': return <PaymentPage />
            case 'revenue': return <RevenuePage />
            case 'showtimes': return <ShowtimesPage />
            case 'prices': return <PricesPage />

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
                        {menuSections.map((section, idx) => (
                            <div key={idx} className="mb-6">
                                <h3 className="text-gray-500 text-xs uppercase font-semibold mb-3 px-3">{section.title}</h3>
                                {section.items.map((item) => (
                                    <button
                                        key={item.id}
                                        onClick={() => handleNavigate(item.path)}
                                        className={`w-full flex items-center px-4 py-3 rounded-lg transition-all mb-1 font-medium ${currentPage === item.id
                                            ? 'bg-red-500 text-white shadow-lg shadow-red-500/30'
                                            : 'text-gray-300 hover:bg-dark-100 hover:text-white'
                                            }`}
                                    >
                                        <span className="mr-3">{item.icon}</span>
                                        <span>{item.label}</span>
                                    </button>
                                ))}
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
                                    Administrator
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
                    {/* Page Content */}
                    <div key={location.pathname} className="flex-1 overflow-y-auto custom-scrollbar p-8">
                        {renderContent()}
                    </div>
                </main>
            </div>
        </ConfigProvider>
    );
};

export default AdminDashboard;
