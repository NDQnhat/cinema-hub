import React, { useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import { Film, Lock, Mail, Loader2 } from 'lucide-react';
import { message } from 'antd';

const LoginPage = () => {
    const { login } = useAuth();
    const navigate = useNavigate();
    const location = useLocation();
    
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [isLoading, setIsLoading] = useState(false);

    // Get redirect path or default to admin dashboard
    const from = (location.state as any)?.from?.pathname || '/admin';

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        
        if (!email.trim() || !password.trim()) {
            message.warning('Vui lòng nhập đầy đủ Email và Mật khẩu!');
            return;
        }

        setIsLoading(true);
        try {
            await login(email, password);
            message.success('Đăng nhập thành công!');
            navigate(from, { replace: true });
        } catch (err: any) {
            console.error(err);
            const errMsg = err.response?.data?.message || 'Email hoặc mật khẩu không chính xác!';
            message.error(errMsg);
        } finally {
            setIsLoading(false);
        }
    };

    return (
        <div 
            className="min-h-screen w-full flex items-center justify-center bg-[#090b0e] relative overflow-hidden"
            style={{
                backgroundImage: 'radial-gradient(circle at 50% 50%, #1e1015 0%, #090b0e 100%)'
            }}
        >
            {/* Ambient Background Glows */}
            <div className="absolute top-[-10%] left-[-10%] w-[500px] h-[500px] rounded-full bg-red-600/10 blur-[120px] pointer-events-none" />
            <div className="absolute bottom-[-10%] right-[-10%] w-[500px] h-[500px] rounded-full bg-red-600/5 blur-[120px] pointer-events-none" />

            {/* Login Card */}
            <div className="w-full max-w-md mx-4 z-10">
                <div className="bg-[#11141a]/60 backdrop-blur-xl border border-white/5 rounded-2xl p-8 shadow-[0_0_50px_rgba(229,9,20,0.15)] hover:shadow-[0_0_60px_rgba(229,9,20,0.25)] transition-all duration-500">
                    
                    {/* Brand/Logo */}
                    <div className="flex flex-col items-center mb-8">
                        <div className="w-16 h-16 bg-red-600/10 border border-red-500/20 rounded-2xl flex items-center justify-center mb-4 shadow-[0_0_20px_rgba(229,9,20,0.2)] animate-pulse">
                            <Film className="text-[#e50914]" size={32} />
                        </div>
                        <h2 className="text-3xl font-extrabold text-white tracking-tight">NCC CINEMA</h2>
                        <p className="text-gray-400 text-sm mt-1">Hệ thống quản trị rạp chiếu phim</p>
                    </div>

                    {/* Form */}
                    <form onSubmit={handleSubmit} className="space-y-6">
                        {/* Email Input */}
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
                                    placeholder="admin@ncc.com"
                                    value={email}
                                    onChange={(e) => setEmail(e.target.value)}
                                    className="w-full bg-[#181d26]/80 border border-white/5 rounded-xl pl-10 pr-4 py-3 text-white placeholder-gray-500 focus:outline-none focus:border-red-500/50 focus:ring-2 focus:ring-red-500/10 transition-all duration-300 font-medium"
                                    required
                                />
                            </div>
                        </div>

                        {/* Password Input */}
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

                        {/* Remember Me */}
                        <div className="flex items-center justify-between text-sm text-gray-400">
                            <label className="flex items-center cursor-pointer select-none">
                                <input 
                                    type="checkbox" 
                                    className="mr-2 rounded border-white/10 bg-[#181d26] text-red-500 focus:ring-0 cursor-pointer"
                                    defaultChecked
                                />
                                Ghi nhớ đăng nhập
                            </label>
                        </div>

                        {/* Submit Button */}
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
                                <span>ĐĂNG NHẬP</span>
                            )}
                        </button>
                    </form>
                </div>
            </div>
        </div>
    );
};

export default LoginPage;
