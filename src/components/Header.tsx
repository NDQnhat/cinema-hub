import { useState } from "react";
import { Link, NavLink, useLocation } from "react-router-dom";
import { Menu, X, LogOut, User } from "lucide-react";
import Logo from "../assets/Logo.png";
import { useAuth } from "../contexts/AuthContext";
import { useNotify } from "../contexts/NotificationContext";

const Header = () => {
  const { user, logout, isAuthenticated } = useAuth();
  const notify = useNotify();
  const location = useLocation();
  const [isMenuOpen, setIsMenuOpen] = useState(false);

  const isMovieDetailPage = location.pathname.startsWith("/movie/");

  const navLinkClass = ({ isActive }: { isActive: boolean }) =>
    `hover:text-red-500 transition font-medium ${
      isActive ? "text-red-500" : ""
    }`;

  const handleLogout = () => {
    logout();
    notify("Đăng xuất thành công!", "success");
  };

  return (
    <header
      className={`text-white sticky top-0 z-50 ${
        isMovieDetailPage ? "" : "bg-gray-900 shadow-lg"
      }`}
      style={
        isMovieDetailPage
          ? {
              background: "rgba(16, 20, 27, 0.3)",
              backdropFilter: "blur(4px)",
              WebkitBackdropFilter: "blur(4px)",
            }
          : {}
      }
    >
      <div className="mx-auto px-4 md:px-8 xl:px-20 py-3 md:py-4">
        <div className="flex items-center justify-between h-14 md:h-16">
          <Link
            to="/"
            className="flex items-center space-x-2 cursor-pointer group"
          >
            <img src={Logo} alt="Logo" className="object-contain" />
          </Link>

          <nav className="hidden xl:flex items-center space-x-8">
            <NavLink to="/" className={navLinkClass}>Trang chủ</NavLink>
            <NavLink to="/calendar" className={navLinkClass}>Lịch chiếu</NavLink>
            <NavLink to="/news" className={navLinkClass}>Tin tức</NavLink>
            <NavLink to="/promotions" className={navLinkClass}>Khuyến mãi</NavLink>
            <NavLink to="/prices" className={navLinkClass}>Giá vé</NavLink>
            <NavLink to="/festival" className={navLinkClass}>Liên hoan phim</NavLink>
          </nav>

          <nav className="hidden md:flex xl:hidden items-center space-x-4">
            <NavLink to="/" className={navLinkClass}>Trang chủ</NavLink>
            <NavLink to="/calendar" className={navLinkClass}>Lịch chiếu</NavLink>
            <NavLink to="/news" className={navLinkClass}>Tin tức</NavLink>
            <NavLink to="/promotions" className={navLinkClass}>Khuyến mãi</NavLink>
            <NavLink to="/prices" className={navLinkClass}>Giá vé</NavLink>
            <NavLink to="/festival" className={navLinkClass}>Liên hoan phim</NavLink>
          </nav>

          <div className="hidden md:flex items-center space-x-2 xl:space-x-4">
            {isAuthenticated ? (
              <>
                <Link
                  to={(() => {
                    try {
                      const role = localStorage.getItem("currentRole");
                      return role && JSON.parse(role) === "ADMIN"
                        ? "/admin"
                        : "/profile";
                    } catch {
                      return "/profile";
                    }
                  })()}
                  className="px-4 xl:px-6 py-2 bg-[#0d1e36] rounded-full hover:bg-white hover:text-gray-900 transition font-medium flex items-center space-x-2 cursor-pointer"
                >
                  <User size={18} />
                  <span className="text-xs xl:text-sm">
                    {user?.firstName} {user?.lastName}
                  </span>
                </Link>
                <button
                  onClick={handleLogout}
                  className="cursor-pointer px-4 xl:px-6 py-2 border border-white rounded-full hover:bg-white hover:text-gray-900 transition font-medium flex items-center space-x-2"
                >
                  <LogOut size={18} />
                  <span className="hidden xl:inline">Đăng xuất</span>
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="cursor-pointer px-4 xl:px-6 py-2 border border-white rounded-full hover:bg-white hover:text-gray-900 transition font-medium text-xs xl:text-sm">
                  Đăng ký
                </Link>
                <Link to="/login" className="cursor-pointer px-4 xl:px-6 py-2 bg-red-600 rounded-full hover:bg-red-700 transition font-medium text-xs xl:text-sm">
                  Đăng nhập
                </Link>
              </>
            )}
          </div>

          <button
            className="md:hidden text-white"
            onClick={() => setIsMenuOpen(!isMenuOpen)}
            aria-label="Toggle menu"
          >
            {isMenuOpen ? <X size={24} /> : <Menu size={24} />}
          </button>
        </div>

        {isMenuOpen && (
          <div className="md:hidden py-4 border-t border-gray-800">
            <nav className="flex flex-col space-y-3">
              <NavLink to="/" className={navLinkClass} onClick={() => setIsMenuOpen(false)}>Trang chủ</NavLink>
              <NavLink to="/calendar" className={navLinkClass} onClick={() => setIsMenuOpen(false)}>Lịch chiếu</NavLink>
              <NavLink to="/news" className={navLinkClass} onClick={() => setIsMenuOpen(false)}>Tin tức</NavLink>
              <NavLink to="/promotions" className={navLinkClass} onClick={() => setIsMenuOpen(false)}>Khuyến mãi</NavLink>
              <NavLink to="/prices" className={navLinkClass} onClick={() => setIsMenuOpen(false)}>Giá vé</NavLink>
              <NavLink to="/festival" className={navLinkClass} onClick={() => setIsMenuOpen(false)}>Liên hoan phim</NavLink>
            </nav>

            <div className="space-y-2 pt-4 border-t border-gray-800">
              {isAuthenticated ? (
                <>
                  <Link to="/profile" className="block px-6 py-2 bg-[#0d1e36] rounded-full text-center text-sm hover:bg-white hover:text-gray-900 transition" onClick={() => setIsMenuOpen(false)}>
                    {user?.firstName} {user?.lastName}
                  </Link>
                  <button
                    onClick={() => { handleLogout(); setIsMenuOpen(false); }}
                    className="w-full px-6 py-2 border border-white rounded-full hover:bg-white hover:text-gray-900 transition flex items-center justify-center space-x-2"
                  >
                    <LogOut size={18} />
                    <span>Đăng xuất</span>
                  </button>
                </>
              ) : (
                <>
                  <Link to="/login" className="block px-6 py-2 border border-white rounded-full text-center text-sm hover:bg-white hover:text-gray-900 transition" onClick={() => setIsMenuOpen(false)}>Đăng ký</Link>
                  <Link to="/login" className="block px-6 py-2 bg-red-600 rounded-full text-center text-sm hover:bg-red-700 transition" onClick={() => setIsMenuOpen(false)}>Đăng nhập</Link>
                </>
              )}
            </div>
          </div>
        )}
      </div>
    </header>
  );
};

export default Header;
