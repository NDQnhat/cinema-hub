import React, { useState } from "react";
import { useNavigate, useLocation } from "react-router-dom";
import { useAuth } from "../../contexts/useAuth";
import { getErrorMessage } from "../apis/cores/types";
import { defaultPortalHome, isAdminUser } from "../../utils/roles";
import { Film, Lock, Mail, Loader2 } from "lucide-react";
import { message } from "antd";

const LoginPage = () => {
  const { login } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [isLoading, setIsLoading] = useState(false);

  const from = (location.state as { from?: { pathname?: string } } | null)?.from?.pathname;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!email.trim() || !password.trim()) {
      message.warning("Vui lòng nhập đầy đủ email và mật khẩu!");
      return;
    }

    setIsLoading(true);
    try {
      const loggedUser = await login(email, password);
      message.success("Đăng nhập thành công!");
      const fallbackHome = defaultPortalHome(loggedUser);
      const safeTarget =
        from &&
        (isAdminUser(loggedUser) ? from.startsWith("/admin") : from.startsWith("/staff"))
          ? from
          : fallbackHome;
      navigate(safeTarget, { replace: true });
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Email hoặc mật khẩu không chính xác!"));
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div
      className="min-h-screen w-full flex items-center justify-center bg-[#090b0e] relative overflow-hidden"
      style={{
        backgroundImage: "radial-gradient(circle at 50% 50%, #1e1015 0%, #090b0e 100%)",
      }}
    >
      <div className="absolute top-[-10%] left-[-10%] w-[500px] h-[500px] rounded-full bg-red-600/10 blur-[120px] pointer-events-none" />
      <div className="absolute bottom-[-10%] right-[-10%] w-[500px] h-[500px] rounded-full bg-red-600/5 blur-[120px] pointer-events-none" />

      <div className="w-full max-w-md mx-4 z-10">
        <div className="bg-[#11141a]/60 backdrop-blur-xl border border-white/5 rounded-2xl p-8 shadow-[0_0_50px_rgba(229,9,20,0.15)] hover:shadow-[0_0_60px_rgba(229,9,20,0.25)] transition-all duration-500">
          <div className="flex flex-col items-center mb-8">
            <div className="w-16 h-16 bg-red-600/10 border border-red-500/20 rounded-2xl flex items-center justify-center mb-4 shadow-[0_0_20px_rgba(229,9,20,0.2)] animate-pulse">
              <Film className="text-[#e50914]" size={32} />
            </div>
            <h2 className="text-3xl font-extrabold text-white tracking-tight">NCC CINEMA</h2>
            <p className="text-gray-400 text-sm mt-1">Hệ thống quản trị rạp chiếu phim</p>
          </div>

          <form onSubmit={handleSubmit} className="space-y-6">
            <div>
              <label className="block text-gray-300 text-sm font-semibold mb-2" htmlFor="email">
                Email đăng nhập
              </label>
              <div className="relative group">
                <div className="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-gray-400 group-focus-within:text-red-500 transition-colors">
                  <Mail size={18} />
                </div>
                <input
                  type="email"
                  id="email"
                  placeholder="user@gmail.com"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className="w-full bg-[#181d26]/80 border border-white/5 rounded-xl pl-10 pr-4 py-3 text-white placeholder-gray-500 focus:outline-none focus:border-red-500/50 focus:ring-2 focus:ring-red-500/10 transition-all duration-300 font-medium"
                  required
                />
              </div>
            </div>

            <div>
              <label className="block text-gray-300 text-sm font-semibold mb-2" htmlFor="password">
                Mật khẩu
              </label>
              <div className="relative group">
                <div className="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-gray-400 group-focus-within:text-red-500 transition-colors">
                  <Lock size={18} />
                </div>
                <input
                  type="password"
                  id="password"
                  placeholder="••••••••"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="w-full bg-[#181d26]/80 border border-white/5 rounded-xl pl-10 pr-4 py-3 text-white placeholder-gray-500 focus:outline-none focus:border-red-500/50 focus:ring-2 focus:ring-red-500/10 transition-all duration-300 font-medium"
                  required
                />
              </div>
            </div>

            <button
              type="submit"
              disabled={isLoading}
              className="w-full bg-[#e50914] hover:bg-red-700 disabled:bg-gray-600 text-white font-bold py-3.5 px-4 rounded-xl transition-all duration-300 shadow-[0_4px_20px_rgba(229,9,20,0.3)] hover:shadow-[0_4px_30px_rgba(229,9,20,0.5)] transform hover:-translate-y-[1px] active:translate-y-0 flex items-center justify-center gap-2 cursor-pointer"
            >
              {isLoading ? (
                <>
                  <Loader2 className="animate-spin" size={20} />
                  <span>Đang xác thực...</span>
                </>
              ) : (
                <span>Đăng nhập</span>
              )}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
};

export default LoginPage;
