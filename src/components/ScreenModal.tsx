import React from "react";
import { X } from "lucide-react";

interface Theater {
  id: number;
  name: string;
}
interface ScreenModalProps {
  isOpen: boolean;
  onClose: () => void;
  onConfirm: () => void;
  onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => void;
  value: { name: string; theaterId: string };
  isEdit: boolean;
  theaterList: Theater[];
}

const ScreenModal: React.FC<ScreenModalProps> = ({ isOpen, onClose, onConfirm, onChange, value, isEdit, theaterList }) => {
  if (!isOpen) return null;
  return (
    <div className="fixed inset-0 bg-black/75 flex justify-center items-center z-50">
      <div className="bg-white rounded-lg p-6 max-w-md w-full relative">
        <button
          className="absolute top-3 right-3 text-gray-500 hover:text-gray-800"
          onClick={onClose}
          type="button"
          aria-label="Đóng"
        >
          <X size={22} />
        </button>
        <form onSubmit={e => { e.preventDefault(); onConfirm(); }}>
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{marginLeft: 12}}>
              Rạp chiếu <span className="text-red-500">*</span>
            </legend>
            <select
              className="w-full bg-transparent outline-none text-gray-900 placeholder-transparent"
              name="theaterId"
              value={value.theaterId}
              onChange={onChange}
              required
            >
              <option value="" disabled>Chọn rạp chiếu</option>
              {theaterList.map(theater => (
                <option key={theater.id} value={theater.id}>{theater.name}</option>
              ))}
            </select>
          </fieldset>
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{marginLeft: 12}}>
              Tên phòng chiếu <span className="text-red-500">*</span>
            </legend>
            <input
              type="text"
              className="w-full bg-transparent outline-none text-gray-900 placeholder-transparent"
              placeholder="Tên phòng chiếu"
              name="name"
              value={value.name}
              onChange={onChange}
              required
            />
          </fieldset>
          {/* Số ghế cố định, không cho nhập */}
          <div className="flex justify-end gap-2 mt-8">
            <button
              className="px-5 py-2 rounded bg-gray-300 text-gray-800 font-semibold hover:bg-gray-400 transition"
              onClick={e => { e.preventDefault(); onClose(); }}
              type="button"
            >
              Hủy
            </button>
            <button
              className="px-5 py-2 rounded bg-primary text-white font-semibold hover:bg-red-600 transition"
              type="submit"
            >
              {isEdit ? 'Cập nhật' : 'Xác nhận'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default ScreenModal;
