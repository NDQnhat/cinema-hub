import React from "react";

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
  if (!isOpen) return null;
  return (
    <div className="fixed inset-0 bg-black/75 flex justify-center items-center z-50" onClick={onClose}>
      <div className="bg-white rounded-lg p-6 max-w-md w-full relative" onClick={e => e.stopPropagation()}>
        <form onSubmit={e => { e.preventDefault(); onConfirm(); }}>
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{marginLeft: 12}}>
              Tên rạp <span className="text-red-500">*</span>
            </legend>
            <input
              type="text"
              className="w-full bg-transparent outline-none text-gray-900 placeholder-transparent"
              placeholder="Tên rạp"
              name="name"
              value={value.name}
              onChange={onChange}
              required
            />
          </fieldset>
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{marginLeft: 12}}>
              Địa chỉ <span className="text-red-500">*</span>
            </legend>
            <input
              type="text"
              className="w-full bg-transparent outline-none text-gray-900 placeholder-transparent"
              placeholder="Địa chỉ"
              name="address"
              value={value.address}
              onChange={onChange}
              required
            />
          </fieldset>
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{marginLeft: 12}}>
              Số phòng <span className="text-red-500">*</span>
            </legend>
            <input
              type="number"
              className="w-full bg-transparent outline-none text-gray-900 placeholder-transparent"
              placeholder="Số phòng"
              name="screens"
              value={value.screens}
              onChange={onChange}
              min={1}
              required
            />
          </fieldset>
          <fieldset className="relative border border-gray-300 rounded px-3 pt-4 pb-2 mb-4 focus-within:border-primary transition-all">
            <legend className="px-2 text-sm font-medium text-gray-700" style={{marginLeft: 12}}>
              Số điện thoại <span className="text-red-500">*</span>
            </legend>
            <input
              type="text"
              className="w-full bg-transparent outline-none text-gray-900 placeholder-transparent"
              placeholder="Số điện thoại"
              name="phone"
              value={value.phone}
              onChange={onChange}
              required
            />
          </fieldset>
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
              Xác nhận
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default TheaterModal;
