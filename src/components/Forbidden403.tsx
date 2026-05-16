import React from 'react'
import { Link } from 'react-router-dom'

export default function Forbidden403() {
    return (
        <div className="min-h-screen flex items-center justify-center bg-gradient-to-b from-[#0f1115] to-[#161a22] px-4">
            <div className="max-w-lg w-full bg-[#11141b] border border-[#2a2f3a] rounded-lg p-8 text-center">

                {/* Code */}
                <div className="text-[#e50914] text-7xl font-bold tracking-wide mb-4">
                    403
                </div>

                {/* Title */}
                <h2 className="text-2xl font-semibold text-white mb-2">
                    Không có quyền truy cập
                </h2>

                {/* Description */}
                <p className="text-[#b0b3b8] text-sm leading-relaxed mb-6">
                    Tài khoản của bạn không được cấp quyền truy cập vào trang này.
                    Vui lòng kiểm tra lại quyền người dùng hoặc liên hệ quản trị viên
                    để được hỗ trợ.
                </p>

                {/* Actions */}
                <div className="flex justify-center gap-4">
                    <Link
                        to="/"
                        className="px-6 py-2 rounded-md bg-[#2a2f3a] text-white text-sm hover:bg-[#3a3f4a] transition"
                    >
                        Trang chủ
                    </Link>

                    <Link
                        to="/"
                        className="px-6 py-2 rounded-md bg-[#e50914] text-white text-sm hover:bg-red-600 transition"
                    >
                        Đăng nhập lại
                    </Link>
                </div>

                {/* Footer note */}
                <p className="mt-6 text-xs text-[#6b7280]">
                    Mã lỗi: 403 — Access Denied
                </p>
            </div>
        </div>
    )
}
