import React, { useState, useEffect } from 'react';
import { Plus, Search, Edit, Trash2, DollarSign, X, AlertTriangle } from 'lucide-react';
import type { TicketPrice } from '../../types/models';
import { createPortal } from 'react-dom';

interface AddPriceModalProps {
    isOpen: boolean;
    isEditMode: boolean;
    formData: {
        seatType: 'STANDARD' | 'VIP' | 'SWEETBOX' | '';
        movieType: '2D' | '3D' | '';
        dayType: 'WEEKDAY' | 'WEEKEND' | 'HOLIDAY' | '';
        startTime: string;
        endTime: string;
        price: string;
    };
    errors: Record<string, string>;
    onClose: () => void;
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => void;
    onSubmit: (e: React.FormEvent) => void;
}

const AddPriceModal = ({
    isOpen,
    isEditMode,
    formData,
    errors,
    onClose,
    onChange,
    onSubmit,
}: AddPriceModalProps) => {
    if (!isOpen) return null;

    return createPortal(
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
            <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-2xl mx-4 max-h-[90vh] overflow-y-auto">
                {/* Header */}
                <div className="flex items-center justify-between p-6 border-b border-dark-100">
                    <h2 className="text-2xl font-bold text-white flex items-center gap-2">
                        <DollarSign className="text-[#e50914]" size={24} />
                        {isEditMode ? 'Sửa giá vé' : 'Thêm giá vé mới'}
                    </h2>
                    <button
                        onClick={onClose}
                        className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-gray-400 hover:text-white"
                    >
                        <X size={20} />
                    </button>
                </div>

                {/* Form */}
                <form onSubmit={onSubmit} className="p-6 space-y-6">
                    {/* Loại ghế và Loại phim */}
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label className="block text-white font-medium mb-2">
                                Loại ghế <span className="text-red-500">*</span>
                            </label>
                            <select
                                name="seatType"
                                value={formData.seatType}
                                onChange={onChange}
                                className={`w-full bg-white border ${
                                    errors.seatType ? 'border-red-500' : 'border-gray-300'
                                } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
                            >
                                <option value="">-- Chọn loại ghế --</option>
                                <option value="STANDARD" className="text-black">STANDARD</option>
                                <option value="VIP" className="text-black">VIP</option>
                                <option value="SWEETBOX" className="text-black">SWEETBOX</option>
                            </select>
                            {errors.seatType && (
                                <p className="mt-1 text-sm text-red-500">{errors.seatType}</p>
                            )}
                        </div>
                        <div>
                            <label className="block text-white font-medium mb-2">
                                Loại phim <span className="text-red-500">*</span>
                            </label>
                            <select
                                name="movieType"
                                value={formData.movieType}
                                onChange={onChange}
                                className={`w-full bg-white border ${
                                    errors.movieType ? 'border-red-500' : 'border-gray-300'
                                } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
                            >
                                <option value="">-- Chọn loại phim --</option>
                                <option value="2D" className="text-black">2D</option>
                                <option value="3D" className="text-black">3D</option>
                            </select>
                            {errors.movieType && (
                                <p className="mt-1 text-sm text-red-500">{errors.movieType}</p>
                            )}
                        </div>
                    </div>

                    {/* Loại ngày */}
                    <div>
                        <label className="block text-white font-medium mb-2">
                            Loại ngày <span className="text-red-500">*</span>
                        </label>
                        <select
                            name="dayType"
                            value={formData.dayType}
                            onChange={onChange}
                            className={`w-full bg-white border ${
                                errors.dayType ? 'border-red-500' : 'border-gray-300'
                            } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
                        >
                            <option value="">-- Chọn loại ngày --</option>
                            <option value="WEEKDAY" className="text-black">Ngày thường (Thứ 2 - Thứ 5)</option>
                            <option value="WEEKEND" className="text-black">Cuối tuần (Thứ 6 - Chủ nhật)</option>
                            <option value="HOLIDAY" className="text-black">Ngày lễ</option>
                        </select>
                        {errors.dayType && (
                            <p className="mt-1 text-sm text-red-500">{errors.dayType}</p>
                        )}
                    </div>

                    {/* Thời gian */}
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label className="block text-white font-medium mb-2">
                                Giờ bắt đầu <span className="text-red-500">*</span>
                            </label>
                            <input
                                type="time"
                                name="startTime"
                                value={formData.startTime}
                                onChange={onChange}
                                className={`w-full bg-dark-200 border ${
                                    errors.startTime ? 'border-red-500' : 'border-dark-100'
                                } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
                            />
                            {errors.startTime && (
                                <p className="mt-1 text-sm text-red-500">{errors.startTime}</p>
                            )}
                        </div>
                        <div>
                            <label className="block text-white font-medium mb-2">
                                Giờ kết thúc <span className="text-red-500">*</span>
                            </label>
                            <input
                                type="time"
                                name="endTime"
                                value={formData.endTime}
                                onChange={onChange}
                                className={`w-full bg-dark-200 border ${
                                    errors.endTime ? 'border-red-500' : 'border-dark-100'
                                } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
                            />
                            {errors.endTime && (
                                <p className="mt-1 text-sm text-red-500">{errors.endTime}</p>
                            )}
                        </div>
                    </div>

                    {/* Giá */}
                    <div>
                        <label className="block text-white font-medium mb-2">
                            Giá (VNĐ) <span className="text-red-500">*</span>
                        </label>
                        <input
                            type="number"
                            name="price"
                            value={formData.price}
                            onChange={onChange}
                            min="0"
                            step="1000"
                            className={`w-full bg-dark-200 border ${
                                errors.price ? 'border-red-500' : 'border-dark-100'
                            } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
                            placeholder="Nhập giá vé"
                        />
                        {errors.price && (
                            <p className="mt-1 text-sm text-red-500">{errors.price}</p>
                        )}
                    </div>

                    {/* Buttons */}
                    <div className="flex gap-4 pt-4 border-t border-dark-100">
                        <button
                            type="button"
                            onClick={onClose}
                            className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
                        >
                            Hủy
                        </button>
                        <button
                            type="submit"
                            className="flex-1 bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
                        >
                            {isEditMode ? 'Cập nhật giá vé' : 'Thêm giá vé'}
                        </button>
                    </div>
                </form>
            </div>
        </div>,
        document.body
    );
};

const PricesPage = () => {
    const [searchQuery, setSearchQuery] = useState('');
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editingPriceId, setEditingPriceId] = useState<string | null>(null);
    const [prices, setPrices] = useState<TicketPrice[]>([]);
    const [formData, setFormData] = useState({
        seatType: '' as 'STANDARD' | 'VIP' | 'SWEETBOX' | '',
        movieType: '' as '2D' | '3D' | '',
        dayType: '' as 'WEEKDAY' | 'WEEKEND' | 'HOLIDAY' | '',
        startTime: '',
        endTime: '',
        price: '',
    });
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);
    const [currentPage, setCurrentPage] = useState(1);
    const ITEMS_PER_PAGE = 10;

    // Seed default prices data
    const seedDefaultPrices = (): TicketPrice[] => {
        const now = new Date().toISOString();
        return [
            // 2D - WEEKDAY - STANDARD
            { id: '1', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKDAY', startTime: '00:00', endTime: '11:59', price: 55000, createdAt: now, updatedAt: now },
            { id: '2', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKDAY', startTime: '12:00', endTime: '16:59', price: 70000, createdAt: now, updatedAt: now },
            { id: '3', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKDAY', startTime: '17:00', endTime: '22:59', price: 80000, createdAt: now, updatedAt: now },
            { id: '4', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKDAY', startTime: '23:00', endTime: '23:59', price: 65000, createdAt: now, updatedAt: now },
            
            // 2D - WEEKDAY - VIP
            { id: '5', seatType: 'VIP', movieType: '2D', dayType: 'WEEKDAY', startTime: '00:00', endTime: '11:59', price: 65000, createdAt: now, updatedAt: now },
            { id: '6', seatType: 'VIP', movieType: '2D', dayType: 'WEEKDAY', startTime: '12:00', endTime: '16:59', price: 75000, createdAt: now, updatedAt: now },
            { id: '7', seatType: 'VIP', movieType: '2D', dayType: 'WEEKDAY', startTime: '17:00', endTime: '22:59', price: 85000, createdAt: now, updatedAt: now },
            { id: '8', seatType: 'VIP', movieType: '2D', dayType: 'WEEKDAY', startTime: '23:00', endTime: '23:59', price: 70000, createdAt: now, updatedAt: now },
            
            // 2D - WEEKDAY - SWEETBOX
            { id: '9', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKDAY', startTime: '00:00', endTime: '11:59', price: 140000, createdAt: now, updatedAt: now },
            { id: '10', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKDAY', startTime: '12:00', endTime: '16:59', price: 160000, createdAt: now, updatedAt: now },
            { id: '11', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKDAY', startTime: '17:00', endTime: '22:59', price: 180000, createdAt: now, updatedAt: now },
            { id: '12', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKDAY', startTime: '23:00', endTime: '23:59', price: 150000, createdAt: now, updatedAt: now },
            
            // 2D - WEEKEND - STANDARD
            { id: '13', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKEND', startTime: '00:00', endTime: '11:59', price: 70000, createdAt: now, updatedAt: now },
            { id: '14', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKEND', startTime: '12:00', endTime: '16:59', price: 80000, createdAt: now, updatedAt: now },
            { id: '15', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKEND', startTime: '17:00', endTime: '22:59', price: 90000, createdAt: now, updatedAt: now },
            { id: '16', seatType: 'STANDARD', movieType: '2D', dayType: 'WEEKEND', startTime: '23:00', endTime: '23:59', price: 75000, createdAt: now, updatedAt: now },
            
            // 2D - WEEKEND - VIP
            { id: '17', seatType: 'VIP', movieType: '2D', dayType: 'WEEKEND', startTime: '00:00', endTime: '11:59', price: 80000, createdAt: now, updatedAt: now },
            { id: '18', seatType: 'VIP', movieType: '2D', dayType: 'WEEKEND', startTime: '12:00', endTime: '16:59', price: 85000, createdAt: now, updatedAt: now },
            { id: '19', seatType: 'VIP', movieType: '2D', dayType: 'WEEKEND', startTime: '17:00', endTime: '22:59', price: 95000, createdAt: now, updatedAt: now },
            { id: '20', seatType: 'VIP', movieType: '2D', dayType: 'WEEKEND', startTime: '23:00', endTime: '23:59', price: 80000, createdAt: now, updatedAt: now },
            
            // 2D - WEEKEND - SWEETBOX
            { id: '21', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKEND', startTime: '00:00', endTime: '11:59', price: 170000, createdAt: now, updatedAt: now },
            { id: '22', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKEND', startTime: '12:00', endTime: '16:59', price: 180000, createdAt: now, updatedAt: now },
            { id: '23', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKEND', startTime: '17:00', endTime: '22:59', price: 200000, createdAt: now, updatedAt: now },
            { id: '24', seatType: 'SWEETBOX', movieType: '2D', dayType: 'WEEKEND', startTime: '23:00', endTime: '23:59', price: 170000, createdAt: now, updatedAt: now },
            
            // 3D - WEEKDAY - STANDARD
            { id: '25', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKDAY', startTime: '00:00', endTime: '11:59', price: 60000, createdAt: now, updatedAt: now },
            { id: '26', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKDAY', startTime: '12:00', endTime: '16:59', price: 80000, createdAt: now, updatedAt: now },
            { id: '27', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKDAY', startTime: '17:00', endTime: '22:59', price: 100000, createdAt: now, updatedAt: now },
            { id: '28', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKDAY', startTime: '23:00', endTime: '23:59', price: 100000, createdAt: now, updatedAt: now },
            
            // 3D - WEEKDAY - VIP
            { id: '29', seatType: 'VIP', movieType: '3D', dayType: 'WEEKDAY', startTime: '00:00', endTime: '11:59', price: 80000, createdAt: now, updatedAt: now },
            { id: '30', seatType: 'VIP', movieType: '3D', dayType: 'WEEKDAY', startTime: '12:00', endTime: '16:59', price: 90000, createdAt: now, updatedAt: now },
            { id: '31', seatType: 'VIP', movieType: '3D', dayType: 'WEEKDAY', startTime: '17:00', endTime: '22:59', price: 110000, createdAt: now, updatedAt: now },
            { id: '32', seatType: 'VIP', movieType: '3D', dayType: 'WEEKDAY', startTime: '23:00', endTime: '23:59', price: 110000, createdAt: now, updatedAt: now },
            
            // 3D - WEEKDAY - SWEETBOX
            { id: '33', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKDAY', startTime: '00:00', endTime: '11:59', price: 160000, createdAt: now, updatedAt: now },
            { id: '34', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKDAY', startTime: '12:00', endTime: '16:59', price: 180000, createdAt: now, updatedAt: now },
            { id: '35', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKDAY', startTime: '17:00', endTime: '22:59', price: 220000, createdAt: now, updatedAt: now },
            { id: '36', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKDAY', startTime: '23:00', endTime: '23:59', price: 220000, createdAt: now, updatedAt: now },
            
            // 3D - WEEKEND - STANDARD
            { id: '37', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKEND', startTime: '00:00', endTime: '11:59', price: 80000, createdAt: now, updatedAt: now },
            { id: '38', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKEND', startTime: '12:00', endTime: '16:59', price: 100000, createdAt: now, updatedAt: now },
            { id: '39', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKEND', startTime: '17:00', endTime: '22:59', price: 130000, createdAt: now, updatedAt: now },
            { id: '40', seatType: 'STANDARD', movieType: '3D', dayType: 'WEEKEND', startTime: '23:00', endTime: '23:59', price: 120000, createdAt: now, updatedAt: now },
            
            // 3D - WEEKEND - VIP
            { id: '41', seatType: 'VIP', movieType: '3D', dayType: 'WEEKEND', startTime: '00:00', endTime: '11:59', price: 100000, createdAt: now, updatedAt: now },
            { id: '42', seatType: 'VIP', movieType: '3D', dayType: 'WEEKEND', startTime: '12:00', endTime: '16:59', price: 110000, createdAt: now, updatedAt: now },
            { id: '43', seatType: 'VIP', movieType: '3D', dayType: 'WEEKEND', startTime: '17:00', endTime: '22:59', price: 140000, createdAt: now, updatedAt: now },
            { id: '44', seatType: 'VIP', movieType: '3D', dayType: 'WEEKEND', startTime: '23:00', endTime: '23:59', price: 130000, createdAt: now, updatedAt: now },
            
            // 3D - WEEKEND - SWEETBOX
            { id: '45', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKEND', startTime: '00:00', endTime: '11:59', price: 200000, createdAt: now, updatedAt: now },
            { id: '46', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKEND', startTime: '12:00', endTime: '16:59', price: 220000, createdAt: now, updatedAt: now },
            { id: '47', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKEND', startTime: '17:00', endTime: '22:59', price: 280000, createdAt: now, updatedAt: now },
            { id: '48', seatType: 'SWEETBOX', movieType: '3D', dayType: 'WEEKEND', startTime: '23:00', endTime: '23:59', price: 260000, createdAt: now, updatedAt: now },
        ];
    };

    // Load prices from localStorage
    const loadPricesFromStorage = () => {
        try {
            const stored = localStorage.getItem('ticketPrices');
            if (stored) {
                const parsedPrices = JSON.parse(stored);
                setPrices(parsedPrices);
            } else {
                // Initialize with default seed data if no data exists
                const defaultPrices = seedDefaultPrices();
                setPrices(defaultPrices);
                savePricesToStorage(defaultPrices);
            }
        } catch (error) {
            console.error('Error loading prices from localStorage:', error);
            setPrices([]);
        }
    };

    // Save prices to localStorage
    const savePricesToStorage = (pricesToSave: TicketPrice[]) => {
        try {
            localStorage.setItem('ticketPrices', JSON.stringify(pricesToSave));
        } catch (error) {
            console.error('Error saving prices to localStorage:', error);
        }
    };

    useEffect(() => {
        loadPricesFromStorage();
    }, []);

    const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
        setFormData({
            ...formData,
            [e.target.name]: e.target.value,
        });
        if (errors[e.target.name]) {
            setErrors({ ...errors, [e.target.name]: '' });
        }
    };

    const validate = () => {
        const newErrors: Record<string, string> = {};

        if (!formData.seatType) {
            newErrors.seatType = 'Vui lòng chọn loại ghế';
        }
        if (!formData.movieType) {
            newErrors.movieType = 'Vui lòng chọn loại phim';
        }
        if (!formData.dayType) {
            newErrors.dayType = 'Vui lòng chọn loại ngày';
        }
        if (!formData.startTime.trim()) {
            newErrors.startTime = 'Vui lòng nhập giờ bắt đầu';
        }
        if (!formData.endTime.trim()) {
            newErrors.endTime = 'Vui lòng nhập giờ kết thúc';
        }
        if (formData.startTime && formData.endTime && formData.startTime >= formData.endTime) {
            newErrors.endTime = 'Giờ kết thúc phải sau giờ bắt đầu';
        }
        if (!formData.price.trim() || parseFloat(formData.price) <= 0) {
            newErrors.price = 'Vui lòng nhập giá hợp lệ (lớn hơn 0)';
        }

        setErrors(newErrors);
        return Object.keys(newErrors).length === 0;
    };

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        if (!validate()) {
            return;
        }

        try {
            const priceData = {
                seatType: formData.seatType as 'STANDARD' | 'VIP' | 'SWEETBOX',
                movieType: formData.movieType as '2D' | '3D',
                dayType: formData.dayType as 'WEEKDAY' | 'WEEKEND' | 'HOLIDAY',
                startTime: formData.startTime,
                endTime: formData.endTime,
                price: parseFloat(formData.price),
            };

            let updatedPrices: TicketPrice[];
            if (editingPriceId) {
                // Update existing price
                updatedPrices = prices.map(p => 
                    p.id === editingPriceId 
                        ? { ...p, ...priceData, updatedAt: new Date().toISOString() }
                        : p
                );
            } else {
                // Create new price
                const newPrice: TicketPrice = {
                    id: Date.now().toString(),
                    ...priceData,
                    createdAt: new Date().toISOString(),
                    updatedAt: new Date().toISOString(),
                };
                updatedPrices = [...prices, newPrice];
            }

            setPrices(updatedPrices);
            savePricesToStorage(updatedPrices);
            handleClose();
        } catch (error) {
            console.error('Error saving price:', error);
            alert('Có lỗi xảy ra khi lưu giá vé');
        }
    };

    const handleEdit = (price: TicketPrice) => {
        setFormData({
            seatType: price.seatType,
            movieType: price.movieType,
            dayType: price.dayType,
            startTime: price.startTime,
            endTime: price.endTime,
            price: price.price.toString(),
        });
        setEditingPriceId(price.id);
        setIsModalOpen(true);
    };

    const handleDelete = (id: string) => {
        try {
            const updatedPrices = prices.filter(p => p.id !== id);
            setPrices(updatedPrices);
            savePricesToStorage(updatedPrices);
            setDeleteConfirmId(null);
        } catch (error) {
            console.error('Error deleting price:', error);
            alert('Có lỗi xảy ra khi xóa giá vé');
        }
    };

    const handleClose = () => {
        setIsModalOpen(false);
        setEditingPriceId(null);
        setFormData({
            seatType: '',
            movieType: '',
            dayType: '',
            startTime: '',
            endTime: '',
            price: '',
        });
        setErrors({});
    };

    const formatPrice = (price: number) => {
        return new Intl.NumberFormat('vi-VN').format(price);
    };

    const getSeatTypeLabel = (seatType: string) => {
        const labels: Record<string, string> = {
            'STANDARD': 'Thường',
            'VIP': 'VIP',
            'SWEETBOX': 'Đôi',
        };
        return labels[seatType] || seatType;
    };

    const getDayTypeLabel = (dayType: string) => {
        const labels: Record<string, string> = {
            'WEEKDAY': 'Ngày thường (Thứ 2 - Thứ 5)',
            'WEEKEND': 'Cuối tuần (Thứ 6 - CN)',
            'HOLIDAY': 'Ngày lễ',
        };
        return labels[dayType] || dayType;
    };

    const filteredPrices = prices.filter((price) => {
        const searchLower = searchQuery.toLowerCase();
        return (
            getSeatTypeLabel(price.seatType).toLowerCase().includes(searchLower) ||
            price.movieType.toLowerCase().includes(searchLower) ||
            getDayTypeLabel(price.dayType).toLowerCase().includes(searchLower) ||
            formatPrice(price.price).includes(searchLower)
        );
    });

    const totalPages = Math.ceil(filteredPrices.length / ITEMS_PER_PAGE);
    const paginatedPrices = filteredPrices.slice(
        (currentPage - 1) * ITEMS_PER_PAGE,
        currentPage * ITEMS_PER_PAGE
    );

    // Button to seed default data (only show if prices array is empty)
    const handleSeedData = () => {
        if (window.confirm('Bạn có chắc chắn muốn khởi tạo dữ liệu mặc định? Hành động này sẽ thay thế toàn bộ dữ liệu hiện tại.')) {
            const defaultPrices = seedDefaultPrices();
            setPrices(defaultPrices);
            savePricesToStorage(defaultPrices);
        }
    };

    return (
        <>
            <div className="space-y-6">
                {/* Actions Bar */}
                <div className="flex flex-col sm:flex-row gap-4 items-start sm:items-center">
                    <button
                        onClick={() => setIsModalOpen(true)}
                        className="bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-red-900/30"
                    >
                        <Plus size={18} />
                        Thêm giá vé
                    </button>
                    {prices.length === 0 && (
                        <button
                            onClick={handleSeedData}
                            className="bg-green-600 hover:bg-green-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2"
                        >
                            Khởi tạo dữ liệu mặc định
                        </button>
                    )}
                    <div className="relative flex-1 max-w-md">
                        <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" size={18} />
                        <input
                            type="text"
                            placeholder="Tìm kiếm giá vé..."
                            value={searchQuery}
                            onChange={(e) => { setSearchQuery(e.target.value); setCurrentPage(1); }}
                            className="w-full bg-dark-300 border border-dark-100 rounded-lg pl-10 pr-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-[#e50914]"
                        />
                    </div>
                </div>

                {/* Prices Table */}
                <div className="bg-dark-300 border border-dark-100 rounded-lg overflow-hidden">
                    <table className="w-full">
                        <thead className="bg-dark-200 border-b border-dark-100">
                            <tr>
                                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Loại ghế</th>
                                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Loại phim</th>
                                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Loại ngày</th>
                                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Giờ bắt đầu</th>
                                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Giờ kết thúc</th>
                                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Giá (VNĐ)</th>
                                <th className="text-center px-6 py-4 text-gray-400 font-semibold text-sm">Thao tác</th>
                            </tr>
                        </thead>
                        <tbody>
                            {filteredPrices.length === 0 ? (
                                <tr>
                                    <td colSpan={7} className="px-6 py-8 text-center text-gray-400">
                                        Không tìm thấy giá vé nào
                                    </td>
                                </tr>
                            ) : (
                                paginatedPrices.map((price) => (
                                    <tr key={price.id} className="border-b border-dark-100 hover:bg-dark-200/50 transition-colors">
                                        <td className="px-6 py-4 text-white font-medium">{getSeatTypeLabel(price.seatType)}</td>
                                        <td className="px-6 py-4 text-white font-medium">{price.movieType}</td>
                                        <td className="px-6 py-4 text-gray-300">{getDayTypeLabel(price.dayType)}</td>
                                        <td className="px-6 py-4 text-gray-300">{price.startTime}</td>
                                        <td className="px-6 py-4 text-gray-300">{price.endTime}</td>
                                        <td className="px-6 py-4 text-white font-semibold">{formatPrice(price.price)} ₫</td>
                                        <td className="px-6 py-4">
                                            <div className="flex items-center justify-center gap-2">
                                                <button 
                                                    onClick={() => handleEdit(price)}
                                                    className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-yellow-500"
                                                >
                                                    <Edit size={16} />
                                                </button>
                                                <button 
                                                    onClick={() => setDeleteConfirmId(price.id)}
                                                    className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-red-500"
                                                >
                                                    <Trash2 size={16} />
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>

                {totalPages > 1 && (
                    <div className="flex items-center justify-center gap-2 mt-4">
                        <button
                            onClick={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
                            disabled={currentPage === 1}
                            className="px-4 py-2 rounded-lg bg-dark-200 text-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-dark-100 transition-all"
                        >
                            Trước
                        </button>
                        {Array.from({ length: totalPages }, (_, i) => i + 1).map(page => (
                            <button
                                key={page}
                                onClick={() => setCurrentPage(page)}
                                className={`px-4 py-2 rounded-lg transition-all ${
                                    currentPage === page
                                        ? 'bg-[#e50914] text-white'
                                        : 'bg-dark-200 text-gray-300 hover:bg-dark-100'
                                }`}
                            >
                                {page}
                            </button>
                        ))}
                        <button
                            onClick={() => setCurrentPage(prev => Math.min(prev + 1, totalPages))}
                            disabled={currentPage === totalPages}
                            className="px-4 py-2 rounded-lg bg-dark-200 text-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-dark-100 transition-all"
                        >
                            Sau
                        </button>
                    </div>
                )}
            </div>
            <AddPriceModal
                isOpen={isModalOpen}
                isEditMode={!!editingPriceId}
                formData={formData}
                errors={errors}
                onClose={handleClose}
                onChange={handleChange}
                onSubmit={handleSubmit}
            />
            {/* Delete Confirm Dialog */}
            {deleteConfirmId && createPortal(
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md mx-4 p-6">
                        <div className="flex items-center gap-3 mb-4">
                            <AlertTriangle className="text-red-500" size={24} />
                            <h3 className="text-xl font-bold text-white">Xác nhận xóa</h3>
                        </div>
                        <p className="text-gray-300 mb-6">
                            Bạn có chắc chắn muốn xóa giá vé này? Hành động này không thể hoàn tác.
                        </p>
                        <div className="flex gap-4">
                            <button
                                onClick={() => setDeleteConfirmId(null)}
                                className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
                            >
                                Hủy
                            </button>
                            <button
                                onClick={() => handleDelete(deleteConfirmId)}
                                className="flex-1 bg-red-600 hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
                            >
                                Xóa
                            </button>
                        </div>
                    </div>
                </div>,
                document.body
            )}
        </>
    );
};

export default PricesPage;

