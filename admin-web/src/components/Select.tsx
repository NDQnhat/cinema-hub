import React from "react";

interface SelectProps {
  icon: React.ReactNode;
  options: string[];
  value?: string;
  onChange?: (e: React.ChangeEvent<HTMLSelectElement>) => void;
}

export const Select = ({ icon, options, value, onChange }: SelectProps) => (
  <div className="relative w-full md:max-w-xs">
    <span className="absolute left-3 top-1/2 -translate-y-1/2 text-[#e50914]">
      {icon}
    </span>
    <select
      value={value}
      onChange={onChange}
      className="w-full h-10 pl-10 pr-3 bg-[#0f1115] border border-[#2a2f3a] rounded text-sm text-white focus:outline-none focus:border-[#e50914]"
    >
      {options.map((o) => (
        <option key={o} value={o}>
          {o}
        </option>
      ))}
    </select>
  </div>
);
