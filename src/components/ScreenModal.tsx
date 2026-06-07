import React from "react";
import { X } from "lucide-react";
import type { RoomType } from "../types/enum_type/RoomType";

interface Theater {
  id: number;
  name: string;
}

interface ScreenFormValue {
  name: string;
  theaterId: string;
  roomType: RoomType;
  capacity: string;
  isActive: boolean;
}

interface ScreenModalProps {
  isOpen: boolean;
  onClose: () => void;
  onConfirm: () => void;
  onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => void;
  value: ScreenFormValue;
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
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{ marginLeft: 12 }}>
              Loại phòng <span className="text-red-500">*</span>
            </legend>
            <select
              className="w-full bg-transparent outline-none text-gray-900"
              name="roomType"
              value={value.roomType}
              onChange={onChange}
              required
            >
              <option value="2D">2D</option>
              <option value="3D">3D</option>
              <option value="IMAX">IMAX</option>
            </select>
          </fieldset>
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{ marginLeft: 12 }}>
              Sức chứa <span className="text-red-500">*</span>
            </legend>
            <input
              type="number"
              min={1}
              className="w-full bg-transparent outline-none text-gray-900 placeholder-transparent"
              placeholder="Sức chứa"
              name="capacity"
              value={value.capacity}
              onChange={onChange}
              required
            />
          </fieldset>
          <label className="flex items-center justify-between text-gray-700 font-medium mb-4">
            Phòng đang hoạt động
            <input
              type="checkbox"
              name="isActive"
              checked={value.isActive}
              onChange={onChange}
              className="h-5 w-5 accent-red-600"
            />
          </label>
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
