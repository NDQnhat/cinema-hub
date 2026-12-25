import { useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { defaultPortalHome, isPortalUser } from '../utils/roles';

export default function Forbidden403() {
    const navigate = useNavigate();
    const { user, logout } = useAuth();

    const handleRelogin = async () => {
        await logout();
        navigate('/login', { replace: true });
    };

    const handleBackToWork = () => {
        navigate(defaultPortalHome(user), { replace: true });
    };

    return (
        <div className="min-h-screen flex items-center justify-center bg-gradient-to-b from-[#0f1115] to-[#161a22] px-4">
            <div className="max-w-lg w-full bg-[#11141b] border border-[#2a2f3a] rounded-lg p-8 text-center">

                <div className="text-[#e50914] text-7xl font-bold tracking-wide mb-4">
                    403
                </div>

                <h2 className="text-2xl font-semibold text-white mb-2">
                    Không có quyền truy cập
                </h2>

                <p className="text-[#b0b3b8] text-sm leading-relaxed mb-6">
                    Tài khoản của bạn không được cấp quyền truy cập vào khu vực này.
                    Vui lòng quay lại trang làm việc được phân quyền hoặc đăng nhập bằng tài khoản khác.
                </p>

                <div className="flex flex-wrap justify-center gap-3">
                    {isPortalUser(user) && (
                        <button
                            type="button"
                            onClick={handleBackToWork}
                            className="px-5 py-2 rounded-md border border-[#2a2f3a] text-gray-200 text-sm hover:bg-white/5 transition cursor-pointer"
                        >
                            Quay về trang làm việc
                        </button>
                    )}
                    <button
                        type="button"
                        onClick={handleRelogin}
                        className="px-6 py-2 rounded-md bg-[#e50914] text-white text-sm hover:bg-red-600 transition cursor-pointer"
                    >
                        Đăng xuất &amp; Đăng nhập lại
                    </button>
                </div>

                <p className="mt-6 text-xs text-[#6b7280]">
                    Mã lỗi: 403 — Access Denied
                </p>
            </div>
        </div>
    );
}
