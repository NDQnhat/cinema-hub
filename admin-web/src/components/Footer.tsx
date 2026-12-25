// import { Facebook, Youtube } from 'lucide-react';
import Youtube from "../assets/Youtube.png";
import Zalo from "../assets/Zalo.png";
import Facebook from "../assets/Facebook.png";
import Copyright from "../assets/Copyright.png";

const Footer = () => {
  return (
    <footer className="bg-[#0a0e27] text-white py-8 md:py-10 xl:py-12 px-4">
      <div className="max-w-360 mx-auto">
        {/* Navigation Links - Responsive wrapping */}
        <nav className="flex flex-wrap justify-center items-center gap-4 md:gap-8 xl:gap-12 mb-8 md:mb-10">
          <a
            href="/policy"
            className="text-xs md:text-sm hover:text-blue-400 transition-colors font-medium"
          >
            Chính sách
          </a>
          <a
            href="/calendar"
            className="text-xs md:text-sm hover:text-blue-400 transition-colors font-medium"
          >
            Lịch chiếu
          </a>
          <a
            href="/news"
            className="text-xs md:text-sm hover:text-blue-400 transition-colors font-medium"
          >
            Tin tức
          </a>
          <a
            href="/prices"
            className="text-xs md:text-sm hover:text-blue-400 transition-colors font-medium"
          >
            Giá vé
          </a>
          <a
            href="/qanda"
            className="text-xs md:text-sm hover:text-blue-400 transition-colors font-medium"
          >
            Hỏi đáp
          </a>
          <a
            href="/contact"
            className="text-xs md:text-sm hover:text-blue-400 transition-colors font-medium"
          >
            Liên hệ
          </a>
        </nav>

        {/* Social Media and App Download Section - Stack on mobile */}
        <div className="flex flex-col md:flex-row justify-center items-center gap-6 md:gap-8 mb-8 md:mb-10">
          {/* Social Media Icons */}
          <div className="flex gap-3 md:gap-4">
            <a
              href="https://Facebook.com"
              target="_blank"
              rel="noopener noreferrer"
              aria-label="Facebook"
              className="hover:opacity-80 transition-opacity"
            >
              <img
                src={Facebook}
                alt="Facebook"
                className="w-8 h-8 md:w-10 md:h-10 object-contain"
              />
            </a>
            <a
              href="https://chat.zalo.me/"
              target="_blank"
              rel="noopener noreferrer"
              aria-label="Zalo"
              className="hover:opacity-80 transition-opacity"
            >
              <img
                src={Zalo}
                alt="Zalo"
                className="w-8 h-8 md:w-10 md:h-10 object-contain"
              />
            </a>
            <a
              href="https://Youtu.be"
              target="_blank"
              rel="noopener noreferrer"
              aria-label="YouTube"
              className="hover:opacity-80 transition-opacity"
            >
              <img
                src={Youtube}
                alt="YouTube"
                className="w-8 h-8 md:w-10 md:h-10 object-contain"
              />
            </a>
          </div>

          {/* App Store Buttons */}
          <div className="flex gap-3 md:gap-4">
            <a
              href="https://play.google.com/store/"
              className="hover:opacity-80 transition-opacity"
              target="_blank"
              rel="noopener noreferrer"
            >
              <img
                src="https://upload.wikimedia.org/wikipedia/commons/7/78/Google_Play_Store_badge_EN.svg"
                alt="Get it on Google Play"
                className="h-8 md:h-10"
              />
            </a>
            <a
              href="https://apps.apple.com/"
              className="hover:opacity-80 transition-opacity"
              target="_blank"
              rel="noopener noreferrer"
            >
              <img
                src="https://upload.wikimedia.org/wikipedia/commons/3/3c/Download_on_the_App_Store_Badge.svg"
                alt="Download on App Store"
                className="h-8 md:h-10"
              />
            </a>
          </div>

          {/* Certification Badge */}
          <a
            href="http://online.gov.vn/"
            aria-label="Copyright"
            target="_blank"
            rel="noopener noreferrer"
            className="hover:opacity-80 transition-opacity"
          >
            <img
              src={Copyright}
              alt="Certification"
              className="w-12 h-12 md:w-16 md:h-16 object-contain"
            />
          </a>
        </div>

        {/* Company Information - Responsive text sizing */}
        <div className="text-center space-y-1.5 md:space-y-2 text-xs md:text-sm text-gray-300 px-4">
          <p className="font-semibold text-white text-sm md:text-base">
            Cơ quan chủ quản: BỘ VĂN HÓA, THỂ THAO VÀ DU LỊCH
          </p>
          <p>Bản quyền thuộc Trung tâm Chiếu phim Quốc gia.</p>
          <p className="leading-relaxed">
            Giấy phép số: 224/GP- TTĐT ngày 31/8/2010 - Chịu trách nhiệm: Vũ Đức
            Tùng – Giám đốc.
          </p>
          <p className="leading-relaxed">
            Địa chỉ: 87 Láng Hạ, Quận Ba Đình, Tp. Hà Nội - Điện thoại:
            024.35141791
          </p>
          <p className="text-gray-400 text-xs mt-3 md:mt-4">
            © 2023 By NCC - All rights reserved.
          </p>
        </div>
      </div>
    </footer>
  );
};

export default Footer;
