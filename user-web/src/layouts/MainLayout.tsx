import React from 'react';
import { Outlet, Link, NavLink, useNavigate } from 'react-router-dom';
import {
  ChevronDown,
  Clapperboard,
  Crown,
  Film,
  Gift,
  Globe,
  Home,
  LogIn,
  LogOut,
  Mail,
  MapPin,
  Menu,
  MessageCircle,
  Newspaper,
  Phone,
  Send,
  Ticket,
  User,
  X,
} from 'lucide-react';
import useAuthStore from '../stores/authStore';
import useUIStore from '../stores/uiStore';
import Toast from '../components/common/Toast';
import NotificationBell from '../components/common/NotificationBell';
import authService from '../services/authService';
import useNotificationStore from '../stores/notificationStore';
import useBookingStore from '../stores/bookingStore';
import usePaymentStore from '../stores/paymentStore';

const NAV_ITEMS = [
  { to: '/', label: 'Trang chủ', icon: Home },
  { to: '/movies', label: 'Phim', icon: Film },
  { to: '/cinemas', label: 'Rạp', icon: MapPin },
  { to: '/showtimes', label: 'Lịch chiếu', icon: Ticket },
  { to: '/news', label: 'Tin tức', icon: Newspaper },
];

const Header: React.FC = () => {
  const { user, isAuthenticated, clearAuth } = useAuthStore();
  const { showSuccess } = useUIStore();
  const navigate = useNavigate();
  const [menuOpen, setMenuOpen] = React.useState(false);
  const [userMenuOpen, setUserMenuOpen] = React.useState(false);

  const handleLogout = async () => {
    // refreshToken được gửi tự động qua HttpOnly Cookie — không cần lấy từ localStorage
    await authService.logout();
    useNotificationStore.getState().reset();
    useBookingStore.getState().resetBooking();
    usePaymentStore.getState().resetPayment();
    clearAuth();
    showSuccess('Đăng xuất thành công');
    navigate('/');
    setUserMenuOpen(false);
  };

  return (
    <header className="fixed top-0 left-0 right-0 z-40 bg-dark-950/90 backdrop-blur-md border-b border-white/10">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          <Link to="/" className="flex items-center gap-2 flex-shrink-0 group">
            <div className="w-9 h-9 bg-primary-600 rounded-xl flex items-center justify-center shadow-lg shadow-primary-950/30 transition-transform duration-200 group-hover:-translate-y-0.5">
              <Clapperboard size={21} className="text-white" aria-hidden="true" />
            </div>
            <span className="text-white font-bold text-lg tracking-normal">
              Cinema <span className="text-primary-400">Hub</span>
            </span>
          </Link>

          <nav className="hidden md:flex items-center gap-1">
            {NAV_ITEMS.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.to === '/'}
                className={({ isActive }) =>
                  `inline-flex items-center gap-2 px-3 py-2 text-sm font-medium rounded-xl transition-all duration-200 ${
                    isActive
                      ? 'text-white bg-white/10'
                      : 'text-dark-300 hover:text-white hover:bg-white/5'
                  }`
                }
              >
                <item.icon size={16} aria-hidden="true" />
                {item.label}
              </NavLink>
            ))}
          </nav>

          <div className="flex items-center gap-2">
            {!isAuthenticated ? (
              <>
                <Link to="/login" className="btn-ghost text-sm hidden sm:inline-flex items-center gap-2">
                  <LogIn size={16} aria-hidden="true" />
                  Đăng nhập
                </Link>
                <Link to="/register" className="btn-primary text-sm px-4 py-2 font-semibold inline-flex items-center gap-2">
                  <User size={16} aria-hidden="true" />
                  Đăng ký
                </Link>
              </>
            ) : (
              <div className="flex items-center gap-1.5">
                <NotificationBell />
                <div className="relative">
                  <button
                    onClick={() => setUserMenuOpen(!userMenuOpen)}
                    className="flex items-center gap-2 px-3 py-1.5 rounded-xl hover:bg-white/10 transition-all duration-200"
                  >
                    <div className="w-8 h-8 rounded-full bg-primary-600 flex items-center justify-center text-xs font-bold text-white shadow-lg shadow-primary-950/20">
                      {user?.fullName?.charAt(0).toUpperCase() || 'U'}
                    </div>
                    <span className="text-sm text-white hidden sm:block max-w-[120px] truncate">{user?.fullName}</span>
                    <ChevronDown size={16} className="text-dark-400" aria-hidden="true" />
                  </button>
                  {userMenuOpen && (
                    <>
                      <div className="fixed inset-0 z-10" onClick={() => setUserMenuOpen(false)} />
                      <div className="absolute right-0 top-full mt-2 w-52 bg-dark-900/95 border border-white/10 rounded-2xl shadow-2xl shadow-black/30 z-20 overflow-hidden backdrop-blur-md">
                        <Link to="/profile" onClick={() => setUserMenuOpen(false)} className="flex items-center gap-2 px-4 py-2.5 text-sm text-dark-200 hover:bg-white/5 hover:text-white transition-colors">
                          <User size={16} aria-hidden="true" />
                          Tài khoản
                        </Link>
                        <Link to="/my-bookings" onClick={() => setUserMenuOpen(false)} className="flex items-center gap-2 px-4 py-2.5 text-sm text-dark-200 hover:bg-white/5 hover:text-white transition-colors">
                          <Ticket size={16} aria-hidden="true" />
                          Vé của tôi
                        </Link>
                        <Link to="/my-promotions" onClick={() => setUserMenuOpen(false)} className="flex items-center gap-2 px-4 py-2.5 text-sm text-dark-200 hover:bg-white/5 hover:text-white transition-colors">
                          <Gift size={16} aria-hidden="true" />
                          Voucher của tôi
                        </Link>
                        <Link to="/membership" onClick={() => setUserMenuOpen(false)} className="flex items-center gap-2 px-4 py-2.5 text-sm text-dark-200 hover:bg-white/5 hover:text-white transition-colors">
                          <Crown size={16} aria-hidden="true" />
                          Hạng thành viên
                        </Link>
                        <hr className="border-dark-700 my-1" />
                        <button onClick={handleLogout} className="w-full flex items-center gap-2 px-4 py-2.5 text-sm text-red-400 hover:bg-red-900/20 transition-colors">
                          <LogOut size={16} aria-hidden="true" />
                          Đăng xuất
                        </button>
                      </div>
                    </>
                  )}
                </div>
              </div>
            )}

            <button
              className="md:hidden p-2 rounded-xl hover:bg-white/10 text-dark-300 hover:text-white transition-all duration-200"
              onClick={() => setMenuOpen(!menuOpen)}
              aria-label="Menu"
            >
              {menuOpen ? <X size={20} aria-hidden="true" /> : <Menu size={20} aria-hidden="true" />}
            </button>
          </div>
        </div>

        {menuOpen && (
          <nav className="md:hidden border-t border-white/10 py-3 flex flex-col gap-1 animate-fade-in">
            {NAV_ITEMS.map((item) => (
              <Link
                key={item.to}
                to={item.to}
                onClick={() => setMenuOpen(false)}
                className="flex items-center gap-2 px-3 py-2.5 text-sm font-medium text-dark-300 hover:text-white hover:bg-white/5 rounded-xl transition-all"
              >
                <item.icon size={16} aria-hidden="true" />
                {item.label}
              </Link>
            ))}
            {!isAuthenticated && (
              <>
                <Link to="/login" onClick={() => setMenuOpen(false)} className="flex items-center gap-2 px-3 py-2.5 text-sm text-dark-300 hover:text-white">
                  <LogIn size={16} aria-hidden="true" />
                  Đăng nhập
                </Link>
                <Link to="/register" onClick={() => setMenuOpen(false)} className="flex items-center gap-2 px-3 py-2.5 text-sm text-primary-400 hover:text-primary-300">
                  <User size={16} aria-hidden="true" />
                  Đăng ký
                </Link>
              </>
            )}
          </nav>
        )}
      </div>
    </header>
  );
};

const Footer: React.FC = () => (
  <footer className="bg-dark-900 border-t border-white/10 mt-auto">
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
      <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
        <div className="md:col-span-2">
          <div className="flex items-center gap-2 mb-4">
            <div className="w-9 h-9 bg-primary-600 rounded-xl flex items-center justify-center">
              <Clapperboard size={21} className="text-white" aria-hidden="true" />
            </div>
            <span className="text-white font-bold text-lg">Cinema <span className="text-primary-400">Hub</span></span>
          </div>
          <p className="text-dark-400 text-sm leading-relaxed max-w-sm">
            Hệ thống đặt vé xem phim trực tuyến hàng đầu Việt Nam. Trải nghiệm mượt mà, tiện lợi và nhanh chóng.
          </p>
          <div className="flex gap-3 mt-5">
            {[
              { icon: Globe, label: 'Website' },
              { icon: MessageCircle, label: 'Chat' },
              { icon: Send, label: 'Gửi tin nhắn' },
              { icon: Mail, label: 'Email' },
            ].map((item) => (
              <a key={item.label} href="#" aria-label={item.label} className="w-9 h-9 rounded-xl bg-dark-800 flex items-center justify-center text-dark-400 hover:text-white hover:bg-dark-700 hover:-translate-y-0.5 transition-all duration-200">
                <item.icon size={17} aria-hidden="true" />
              </a>
            ))}
          </div>
        </div>
        <div>
          <h4 className="text-white font-semibold mb-4">Dịch vụ</h4>
          <ul className="space-y-2 text-sm">
            {['Đặt vé online', 'Lịch chiếu phim', 'Danh sách rạp', 'Khuyến mãi'].map((t) => (
              <li key={t}><a href="#" className="text-dark-400 hover:text-white transition-colors">{t}</a></li>
            ))}
          </ul>
        </div>
        <div>
          <h4 className="text-white font-semibold mb-4">Hỗ trợ</h4>
          <ul className="space-y-2 text-sm">
            <li><a href="#" className="text-dark-400 hover:text-white transition-colors">Giới thiệu</a></li>
            <li><a href="#" className="text-dark-400 hover:text-white transition-colors">Liên hệ</a></li>
            <li><a href="#" className="text-dark-400 hover:text-white transition-colors">Điều khoản sử dụng</a></li>
            <li><a href="#" className="text-dark-400 hover:text-white transition-colors">Chính sách bảo mật</a></li>
            <li className="flex items-center gap-2 text-dark-400">
              <Phone size={15} aria-hidden="true" />
              Hotline: <span className="text-white">1900 6017</span>
            </li>
          </ul>
        </div>
      </div>
      <div className="border-t border-white/10 mt-8 pt-6 text-center space-y-2">
        <p className="text-amber-200/80 text-xs max-w-2xl mx-auto leading-relaxed">
          Dự án cá nhân (Portfolio / Live Demo) phục vụ mục đích học tập và trình diễn kỹ thuật. Website không kinh doanh bán vé thật và không thu tiền thật.
        </p>
        <p className="text-dark-500 text-sm">
          © 2024 Cinema Hub. All rights reserved.
        </p>
      </div>
    </div>
  </footer>
);

const isDemoMode = import.meta.env.VITE_MOCK_PAYMENT === 'true';

const DemoBanner: React.FC = () => {
  if (!isDemoMode) return null;
  return (
    <div
      role="note"
      className="bg-amber-500/10 border-b border-amber-500/20 px-4 py-1.5 text-center text-xs text-amber-100/90"
    >
      <span className="font-semibold text-amber-300 mr-1.5">LIVE DEMO</span>
      Dự án cá nhân (Portfolio) — không bán vé thật, không phát sinh giao dịch tiền thật.
    </div>
  );
};

const MainLayout: React.FC = () => (
  <div className="min-h-screen flex flex-col">
    <Header />
    <main className="flex-1 pt-16">
      <DemoBanner />
      <Outlet />
    </main>
    <Footer />
    <Toast />
  </div>
);

export default MainLayout;
