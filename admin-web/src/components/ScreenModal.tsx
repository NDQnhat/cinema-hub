import React, { useState } from "react";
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

const fieldClass =
  "w-full bg-transparent outline-none text-white placeholder-gray-500";
const fieldsetClass =
  "relative border border-dark-100 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-[#e50914] transition-all";
const legendClass = "px-2 text-sm font-medium text-gray-300 bg-gray-800";

const ScreenModal: React.FC<ScreenModalProps> = ({
  isOpen,
  onClose,
  onConfirm,
  onChange,
  value,
  isEdit,
  theaterList,
}) => {
  const [error, setError] = useState("");

  if (!isOpen) return null;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const cinemaId = Number(value.theaterId);
    const capacity = Number(value.capacity);
    if (!Number.isInteger(cinemaId) || cinemaId <= 0) {
      setError("Vui lòng chọn rạp chiếu hợp lệ");
      return;
    }
    if (!Number.isInteger(capacity) || capacity <= 0) {
      setError("Sức chứa phải là số nguyên dương");
      return;
    }
    setError("");
    onConfirm();
  };

  return (
    <div className="fixed inset-0 bg-[#0f1115]/90 flex justify-center items-center z-50 p-4">
      <div className="bg-gray-800 border border-dark-100 rounded-lg p-6 max-w-md w-full relative shadow-2xl">
        <button
          className="absolute top-3 right-3 text-gray-400 hover:text-white"
          onClick={onClose}
          type="button"
          aria-label="Đóng"
        >
          <X size={22} />
        </button>

        <form onSubmit={handleSubmit}>
          <fieldset className={fieldsetClass}>
            <legend className={legendClass} style={{ marginLeft: 12 }}>
              Rạp chiếu <span className="text-red-500">*</span>
            </legend>
            <select
              className={fieldClass}
              name="theaterId"
              value={value.theaterId}
              onChange={onChange}
              required
            >
              <option className="text-black" value="" disabled>Chọn rạp chiếu</option>
              {theaterList.map((theater) => (
                <option className="text-black" key={theater.id} value={theater.id}>{theater.name}</option>
              ))}
            </select>
          </fieldset>

          <fieldset className={fieldsetClass}>
            <legend className={legendClass} style={{ marginLeft: 12 }}>
              Tên phòng chiếu <span className="text-red-500">*</span>
            </legend>
            <input
              type="text"
              className={fieldClass}
              placeholder="Tên phòng chiếu"
              name="name"
              value={value.name}
              onChange={onChange}
              required
            />
          </fieldset>

          <fieldset className={fieldsetClass}>
            <legend className={legendClass} style={{ marginLeft: 12 }}>
              Loại phòng <span className="text-red-500">*</span>
            </legend>
            <select
              className={fieldClass}
              name="roomType"
              value={value.roomType}
              onChange={onChange}
              required
            >
              <option className="text-black" value="TWO_D">2D</option>
              <option className="text-black" value="THREE_D">3D</option>
              <option className="text-black" value="IMAX">IMAX</option>
              <option className="text-black" value="FOUR_DX">4DX</option>
              <option className="text-black" value="GOLD_CLASS">Gold Class</option>
            </select>
          </fieldset>

          <fieldset className={fieldsetClass}>
            <legend className={legendClass} style={{ marginLeft: 12 }}>
              Sức chứa <span className="text-red-500">*</span>
            </legend>
            <input
              type="number"
              min={1}
              className={fieldClass}
              placeholder="Sức chứa"
              name="capacity"
              value={value.capacity}
              onChange={onChange}
              required
            />
          </fieldset>

          <label className="flex items-center justify-between text-gray-300 font-medium mb-4">
            Phòng đang hoạt động
            <input
              type="checkbox"
              name="isActive"
              checked={value.isActive}
              onChange={onChange}
              className="h-5 w-5 accent-red-600"
            />
          </label>

          {error && <p className="mb-4 text-sm text-red-500">{error}</p>}

          <div className="flex justify-end gap-2 mt-8">
            <button
              className="px-5 py-2 rounded bg-dark-200 text-white font-semibold hover:bg-dark-100 transition"
              onClick={(e) => { e.preventDefault(); onClose(); }}
              type="button"
            >
              Hủy
            </button>
            <button
              className="px-5 py-2 rounded bg-[#e50914] text-white font-semibold hover:bg-red-700 transition"
              type="submit"
            >
              {isEdit ? "Cập nhật" : "Xác nhận"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default ScreenModal;
