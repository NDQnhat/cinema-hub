import React from 'react';

const CATEGORIES = [
  { value: '', label: 'Tất cả' },
  { value: 'NEWS', label: 'Tin tức' },
  { value: 'REVIEW', label: 'Đánh giá' },
  { value: 'CELEBRITY', label: 'Nghệ sĩ' },
  { value: 'GUIDE', label: 'Hướng dẫn' },
  { value: 'EVENT', label: 'Sự kiện' },
];

interface NewsCategoryTabsProps {
  selected: string;
  onChange: (category: string) => void;
}

const NewsCategoryTabs: React.FC<NewsCategoryTabsProps> = ({ selected, onChange }) => (
  <div className="flex gap-2 overflow-x-auto pb-1">
    {CATEGORIES.map((cat) => (
      <button
        key={cat.value}
        onClick={() => onChange(cat.value)}
        className={`flex-shrink-0 px-4 py-2 rounded-full text-sm font-medium transition-all ${
          selected === cat.value
            ? 'bg-primary-600 text-white'
            : 'bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white border border-dark-700'
        }`}
      >
        {cat.label}
      </button>
    ))}
  </div>
);

export default NewsCategoryTabs;
