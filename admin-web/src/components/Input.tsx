import React from "react";

interface InputProps {
  icon: React.ReactNode;
  placeholder: string;
  value?: string;
  onChange?: (e: React.ChangeEvent<HTMLInputElement>) => void;
}

export const Input = ({ icon, placeholder, value, onChange }: InputProps) => (
  <div className="relative w-full md:max-w-md">
    <span className="absolute left-3 top-1/2 -translate-y-1/2 text-[#e50914]">
      {icon}
    </span>
    <input
      placeholder={placeholder}
      value={value}
      onChange={onChange}
      className="w-full pl-10 pr-3 py-2 bg-[#0f1115] border border-[#2a2f3a] rounded text-sm text-white placeholder-slate-500 focus:outline-none focus:border-[#e50914]"
    />
  </div>
);
