import React from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import {
    LayoutDashboard, Film, Tag, MapPin, Monitor, Calendar,
    DollarSign, Users, CreditCard, BarChart3,
    Package,
    Gift,
} from 'lucide-react';
import { ConfigProvider } from 'antd';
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
import ShowtimesPage from './pages/ShowtimesPage';
import PricesPage from './pages/PricesPage';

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
            case 'genres': return <GenresPage />;
            case 'theaters': return <TheatersPage />;
            case 'screens': return <ScreensSeatsPage />;
            case 'seats': return <SeatsPage />;
            case 'users': return <UsersPage />
            case 'promotions': return <PromotionPage />
            case 'bookings': return <BookingPage />
            case 'payments': return <PaymentPage />
            case 'showtimes': return <ShowtimesPage />
            case 'prices': return <PricesPage />

            default:
                return <DevelopingPage />;
        }
    };

    const handleNavigate = (path: string) => {
        navigate(path);
    };

    const getPageTitle = () => {
        // Check if viewing genre detail
        if (currentPage === 'genres' && pathParts.length > 2) {
            return 'Chi tiết thể loại';
        }

        for (const section of menuSections) {
            const item = section.items.find(i => i.id === currentPage);
            if (item) return item.label;
        }
        return 'Dashboard';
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
                </aside>

                {/* Main Content */}
                <main className="flex-1 flex flex-col h-screen overflow-hidden">
                    {/* Header */}
                    <header className="bg-dark-300 border-b border-dark-100 shrink-0">
                        <div className="flex items-center justify-between px-8 py-4">
                            <h1 className="text-2xl font-bold text-white">
                                {getPageTitle()}
                            </h1>
                        </div>
                    </header>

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
