import { Link } from "react-router-dom";
import { Home, Film } from "lucide-react";

const NotFoundPage = () => {
  return (
    <div className="min-h-screen flex items-center justify-center bg-linear-to-b from-gray-900 via-gray-800 to-gray-900 px-4">
      <div className="max-w-2xl w-full text-center">
        {/* 404 Number with gradient */}
        <div className="mb-8">
          <h1 className="text-9xl md:text-[12rem] font-bold bg-linear-to-r from-blue-500 via-purple-500 to-pink-500 bg-clip-text text-transparent drop-shadow-2xl">
            404
          </h1>
        </div>

        {/* Film icon decoration */}
        <div className="flex justify-center mb-6">
          <div className="relative">
            <Film className="w-20 h-20 text-purple-400 opacity-30 animate-pulse" />
            <div className="absolute inset-0 blur-xl bg-purple-500 opacity-20"></div>
          </div>
        </div>

        {/* Main message */}
        <h2 className="text-3xl md:text-4xl font-bold text-white mb-4">
          Không tìm thấy trang
        </h2>

        <p className="text-gray-400 text-lg md:text-xl mb-8 leading-relaxed max-w-lg mx-auto">
          Rất tiếc, trang bạn đang tìm kiếm không tồn tại hoặc đã được di
          chuyển. Đừng lo lắng, hãy quay về trang chủ để khám phá các bộ phim
          tuyệt vời!
        </p>

        {/* Action buttons */}
        <div className="flex flex-col sm:flex-row gap-4 justify-center items-center">
          <Link
            to="/"
            className="group flex items-center gap-2 px-8 py-4 bg-linear-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 text-white font-semibold rounded-lg transition-all duration-300 transform hover:scale-105 hover:shadow-xl shadow-lg"
          >
            <Home className="w-5 h-5 group-hover:animate-bounce" />
            Về trang chủ
          </Link>

          <Link
            to="/calendar"
            className="flex items-center gap-2 px-8 py-4 bg-gray-800 hover:bg-gray-700 text-white font-semibold rounded-lg transition-all duration-300 border border-gray-700 hover:border-gray-600"
          >
            <Film className="w-5 h-5" />
            Xem lịch chiếu
          </Link>
        </div>

        {/* Decorative elements */}
        <div className="mt-12 flex justify-center gap-2">
          {[...Array(5)].map((_, i) => (
            <div
              key={i}
              className="w-2 h-2 rounded-full bg-purple-500 opacity-50"
              style={{
                animation: `pulse 2s infinite ${i * 0.2}s`,
              }}
            ></div>
          ))}
        </div>
      </div>

      {/* Background decorative circles */}
      <div className="fixed inset-0 overflow-hidden pointer-events-none -z-10">
        <div className="absolute top-1/4 left-1/4 w-96 h-96 bg-blue-500 rounded-full opacity-10 blur-3xl"></div>
        <div className="absolute bottom-1/4 right-1/4 w-96 h-96 bg-purple-500 rounded-full opacity-10 blur-3xl"></div>
      </div>
    </div>
  );
};

export default NotFoundPage;
