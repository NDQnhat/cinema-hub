import React, { useState } from "react";
import { Building2, X } from "lucide-react";

interface TheaterModalProps {
  isOpen: boolean;
  onClose: () => void;
  onConfirm: () => void;
  onChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  value: {
    name: string;
    address: string;
    screens: string;
    phone: string;
  };
}

const TheaterModal: React.FC<TheaterModalProps> = ({ isOpen, onClose, onConfirm, onChange, value }) => {
  const [error, setError] = useState("");

  if (!isOpen) return null;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const screens = Number(value.screens);
    if (!Number.isInteger(screens) || screens <= 0) {
      setError("Số phòng phải là số nguyên dương");
      return;
    }
    setError("");
    onConfirm();
  };

  return (
    <div className="fixed inset-0 bg-[#0f1115]/90 flex justify-center items-center z-50 p-4" onClick={onClose}>
      <div className="bg-gray-800 border border-dark-100 rounded-lg max-w-md w-full relative shadow-2xl" onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center justify-between p-6 border-b border-dark-100">
          <h2 className="text-xl font-bold text-white flex items-center gap-2">
            <Building2 className="text-[#e50914]" size={22} />
            Thông tin rạp
          </h2>
          <button onClick={onClose} className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-gray-400 hover:text-white">
            <X size={20} />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          <TheaterInput label="Tên rạp" name="name" value={value.name} onChange={onChange} required />
          <TheaterInput label="Địa chỉ" name="address" value={value.address} onChange={onChange} required />
          <TheaterInput label="Số phòng" name="screens" value={value.screens} onChange={onChange} type="number" min={1} required />
          <TheaterInput label="Số điện thoại" name="phone" value={value.phone} onChange={onChange} required />
          {error && <p className="text-sm text-red-500">{error}</p>}

          <div className="flex gap-4 pt-4 border-t border-dark-100">
            <button
              className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
              onClick={onClose}
              type="button"
            >
              Hủy
            </button>
            <button
              className="flex-1 bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
              type="submit"
            >
              Xác nhận
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

const TheaterInput = ({
  label,
  name,
  value,
  onChange,
  type = "text",
  min,
  required = false,
}: {
  label: string;
  name: string;
  value: string;
  onChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  type?: string;
  min?: number;
  required?: boolean;
}) => (
  <div>
    <label className="block text-white font-medium mb-2">
      {label} {required && <span className="text-red-500">*</span>}
    </label>
    <input
      type={type}
      className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-[#e50914]"
      placeholder={label}
      name={name}
      value={value}
      onChange={onChange}
      min={min}
      required={required}
    />
  </div>
);

export default TheaterModal;
