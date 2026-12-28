import React, { useState, useEffect } from 'react';
import { getErrorMessage } from '../apis/cores/types';
import { Plus, Search, Edit, Trash2, DollarSign, X, AlertTriangle } from 'lucide-react';
import { createPortal } from 'react-dom';
import { AdminApis } from '../apis';
import type { PriceTicketResponseDTO } from '../../types/response_type/PriceTicketResponseDto';
import type { SeatTypeResponse } from '../../types/response_type/SeatTypeResponse';
import type { PriceConfigFormData, PriceTicketRequestDTO } from '../../types/request_type/PriceTicketRequestDto';
import { message } from 'antd';

const DAY_TYPE_LABELS: Record<string, string> = {
  WEEKDAY:  'Ngày thường',
  WEEKEND:  'Cuối tuần',
  HOLIDAY:  'Ngày lễ',
};

const TIME_SLOT_LABELS: Record<string, string> = {
  MORNING:    'Sáng (06-12)',
  AFTERNOON:  'Trưa (12-18)',
  EVENING:    'Tối (18-23)',
  NIGHT:      'Khuya (23-06)',
};

const HALL_TYPE_LABELS: Record<string, string> = {
  TWO_D: '2D',
  THREE_D: '3D',
  IMAX: 'IMAX',
  FOUR_DX: '4DX',
  GOLD_CLASS: 'Gold Class',
};

const HALL_TYPE_OPTIONS = [
  { value: 'TWO_D', label: '2D' },
  { value: 'THREE_D', label: '3D' },
  { value: 'IMAX', label: 'IMAX' },
  { value: 'FOUR_DX', label: '4DX' },
  { value: 'GOLD_CLASS', label: 'Gold Class' },
];

const TIME_SLOT_OPTIONS = [
  { value: 'MORNING',    label: 'Suất sáng (06:00 - 12:00)' },
  { value: 'AFTERNOON',  label: 'Suất trưa (12:00 - 18:00)' },
  { value: 'EVENING',    label: 'Suất tối (18:00 - 23:00)' },
  { value: 'NIGHT',      label: 'Suất khuya (23:00 - 06:00)' },
];

const DAY_TYPE_OPTIONS = [
  { value: 'WEEKDAY',    label: 'Ngày thường' },
  { value: 'WEEKEND',    label: 'Cuối tuần' },
  { value: 'HOLIDAY',    label: 'Ngày lễ' },
];

interface AddPriceModalProps {
    isOpen: boolean;
    isEditMode: boolean;
    formData: PriceConfigFormData;
    errors: Record<string, string>;
    seatTypes: SeatTypeResponse[];
    submitting: boolean;
    onClose: () => void;
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => void;
    onSubmit: (e: React.FormEvent) => void;
}

const AddPriceModal = ({
    isOpen,
    isEditMode,
    formData,
    errors,
    seatTypes,
    submitting,
    onClose,
    onChange,
    onSubmit,
}: AddPriceModalProps) => {
    if (!isOpen) return null;

    const formatCurrency = (val: number) => {
        return new Intl.NumberFormat('vi-VN', { style: 'currency', currency: 'VND' }).format(val);
    };

    return createPortal(
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
            <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-2xl mx-4 max-h-[90vh] overflow-y-auto custom-scrollbar">
                {/* Header */}
                <div className="flex items-center justify-between p-6 border-b border-dark-100">
                    <h2 className="text-2xl font-bold text-white flex items-center gap-2">
                        <DollarSign className="text-[#e50914]" size={24} />
                        {isEditMode ? 'Sửa cấu hình giá vé' : 'Thêm cấu hình giá vé mới'}
                    </h2>
                    <button
                        onClick={onClose}
                        className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-gray-400 hover:text-white cursor-pointer"
                    >
                        <X size={20} />
                    </button>
                </div>

                {/* Form */}
                <form onSubmit={onSubmit} className="p-6 space-y-6">
                    {/* Loại ghế và Loại phòng */}
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label className="block text-white font-medium mb-2">
                                Loại ghế <span className="text-red-500">*</span>
                            </label>
                            <select
                                name="seatTypeId"
                                value={formData.seatTypeId?.toString() ?? ''}
                                onChange={onChange}
                                className={`w-full bg-white border ${
                                    errors.seatTypeId ? 'border-red-500' : 'border-gray-300'
                                } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
                            >
                                <option value="">-- Chọn loại ghế --</option>
                                {seatTypes.map(st => (
                                    <option key={st.id} value={st.id} className="text-black">
                                        {st.name} {st.extraPrice > 0 ? `(+${formatCurrency(st.extraPrice)})` : ''}
                                    </option>
                                ))}
                            </select>
                            {errors.seatTypeId && (
                                <p className="mt-1 text-sm text-red-500">{errors.seatTypeId}</p>
                            )}
                        </div>
                        <div>
                            <label className="block text-white font-medium mb-2">
                                Loại phòng <span className="text-red-500">*</span>
                            </label>
                            <select
                                name="hallType"
                                value={formData.hallType}
                                onChange={onChange}
                                className={`w-full bg-white border ${
                                    errors.hallType ? 'border-red-500' : 'border-gray-300'
                                } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
                            >
                                {HALL_TYPE_OPTIONS.map(opt => (
                                    <option key={opt.value} value={opt.value} className="text-black">
                                        {opt.label}
                                    </option>
                                ))}
                            </select>
                            {errors.hallType && (
                                <p className="mt-1 text-sm text-red-500">{errors.hallType}</p>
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
                            {DAY_TYPE_OPTIONS.map(opt => (
                                <option key={opt.value} value={opt.value} className="text-black">
                                    {opt.label}
                                </option>
                            ))}
                        </select>
                        {errors.dayType && (
                            <p className="mt-1 text-sm text-red-500">{errors.dayType}</p>
                        )}
                    </div>

                    {/* Khung giờ */}
                    <div>
                        <label className="block text-white font-medium mb-2">
                            Khung giờ <span className="text-red-500">*</span>
                        </label>
                        <select
                            name="timeSlot"
                            value={formData.timeSlot}
                            onChange={onChange}
                            className={`w-full bg-white border ${
                                errors.timeSlot ? 'border-red-500' : 'border-gray-300'
                            } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
                        >
                            {TIME_SLOT_OPTIONS.map(opt => (
                                <option key={opt.value} value={opt.value} className="text-black">
                                    {opt.label}
                                </option>
                            ))}
                        </select>
                        {errors.timeSlot && (
                            <p className="mt-1 text-sm text-red-500">{errors.timeSlot}</p>
                        )}
                    </div>

                    {/* Phụ thu */}
                    <div>
                        <label className="block text-white font-medium mb-2">
                            Phụ thu (VNĐ) <span className="text-red-500">*</span>
                        </label>
                        <input
                            type="number"
                            name="surchargeAmount"
                            value={Number.isFinite(formData.surchargeAmount) ? formData.surchargeAmount : ''}
                            onChange={onChange}
                            min="0"
                            step="1000"
                            className={`w-full bg-dark-200 border ${
                                errors.surchargeAmount ? 'border-red-500' : 'border-dark-100'
                            } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
                            placeholder="Nhập số tiền phụ thu"
                        />
                        {errors.surchargeAmount && (
                            <p className="mt-1 text-sm text-red-500">{errors.surchargeAmount}</p>
                        )}
                    </div>

                    {/* Buttons */}
                    <div className="flex gap-4 pt-4 border-t border-dark-100">
                        <button
                            type="button"
                            onClick={onClose}
                            disabled={submitting}
                            className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                        >
                            Hủy
                        </button>
                        <button
                            type="submit"
                            disabled={seatTypes.length === 0 || submitting}
                            className="flex-1 bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                        >
                            {submitting ? 'Đang lưu...' : isEditMode ? 'Cập nhật giá vé' : 'Thêm giá vé'}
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
    const [editingPriceId, setEditingPriceId] = useState<number | null>(null);
    const [prices, setPrices] = useState<PriceTicketResponseDTO[]>([]);
    const [seatTypes, setSeatTypes] = useState<SeatTypeResponse[]>([]);
    const [loading, setLoading] = useState(true);
    
    const defaultFormData: PriceConfigFormData = {
        dayType: 'WEEKDAY',
        timeSlot: 'MORNING',
        seatTypeId: null,
        hallType: 'TWO_D',
        surchargeAmount: 0,
    };
    
    const [formData, setFormData] = useState<PriceConfigFormData>(defaultFormData);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);
    const [submitting, setSubmitting] = useState(false);
    const [deletingId, setDeletingId] = useState<number | null>(null);
    const [currentPage, setCurrentPage] = useState(1);
    const ITEMS_PER_PAGE = 10;

    const fetchPricesAndSeatTypes = async () => {
        setLoading(true);
        try {
            const [seats, configs] = await Promise.all([
                AdminApis.priceTickets.getSeatTypes(),
                AdminApis.priceTickets.getAll(),
            ]);
            setSeatTypes(seats);
            setPrices(configs);
        } catch (error) {
            console.error('Lỗi khi tải dữ liệu giá vé:', error);
            message.error('Không thể tải cấu hình giá vé từ hệ thống!');
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        const timer = window.setTimeout(() => {
            void fetchPricesAndSeatTypes();
        }, 0);
        return () => window.clearTimeout(timer);
    }, []);

    const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
        const { name, value } = e.target;
        setFormData({
            ...formData,
            [name]: name === 'seatTypeId' ? (value ? Number(value) : null) : name === 'surchargeAmount' ? (value === '' ? NaN : Number(value)) : value,
        });
        if (errors[name]) {
            setErrors({ ...errors, [name]: '' });
        }
    };

    const validate = (form: PriceConfigFormData): string | null => {
        if (seatTypes.length === 0) return 'Không có dữ liệu loại ghế từ server';
        if (!form.seatTypeId) return 'Vui lòng chọn loại ghế';
        if (!seatTypes.some((seatType) => seatType.id === form.seatTypeId)) return 'Loại ghế không hợp lệ';
        if (!Number.isFinite(form.surchargeAmount)) return 'Phụ thu phải là số hợp lệ';
        if (form.surchargeAmount < 0) return 'Phụ thu phải lớn hơn hoặc bằng 0';
        return null;
    };

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (submitting) return;
        
        // Custom validations and map errors
        const validationErr = validate(formData);
        if (validationErr) {
            const newErrors: Record<string, string> = {};
            if (!formData.seatTypeId) newErrors.seatTypeId = 'Vui lòng chọn loại ghế';
            if (formData.seatTypeId && !seatTypes.some((seatType) => seatType.id === formData.seatTypeId)) {
                newErrors.seatTypeId = 'Loại ghế không hợp lệ';
            }
            if (!Number.isFinite(formData.surchargeAmount)) newErrors.surchargeAmount = 'Phụ thu phải là số hợp lệ';
            else if (formData.surchargeAmount < 0) newErrors.surchargeAmount = 'Phụ thu phải lớn hơn hoặc bằng 0';
            setErrors(newErrors);
            message.error(validationErr);
            return;
        }

        setSubmitting(true);
        try {
            const payload: PriceTicketRequestDTO = {
                dayType: formData.dayType,
                timeSlot: formData.timeSlot,
                seatTypeId: formData.seatTypeId!,
                hallType: formData.hallType,
                surchargeAmount: formData.surchargeAmount,
            };

            if (editingPriceId !== null) {
                // Update
                await AdminApis.priceTickets.update(editingPriceId, payload);
                message.success('Cập nhật cấu hình giá vé thành công!');
            } else {
                // Create
                await AdminApis.priceTickets.create(payload);
                message.success('Tạo cấu hình giá vé thành công!');
            }
            
            await fetchPricesAndSeatTypes();
            handleClose();
        } catch (error: unknown) {
            console.error('Lỗi khi lưu cấu hình:', error);
            message.error(getErrorMessage(error, 'Không thể lưu cấu hình giá vé. Vui lòng kiểm tra lại!'));
        } finally {
            setSubmitting(false);
        }
    };

    const handleEdit = (price: PriceTicketResponseDTO) => {
        setFormData({
            dayType: price.dayType,
            timeSlot: price.timeSlot,
            seatTypeId: price.seatTypeId,
            hallType: price.hallType,
            surchargeAmount: price.surchargeAmount,
        });
        setEditingPriceId(price.id);
        setIsModalOpen(true);
    };

    const handleDelete = async (id: number) => {
        if (deletingId !== null) return;
        setDeletingId(id);
        try {
            await AdminApis.priceTickets.delete(id);
            message.success('Xóa cấu hình giá vé thành công!');
            setDeleteConfirmId(null);
            await fetchPricesAndSeatTypes();
        } catch (error: unknown) {
            console.error('Error deleting price config:', error);
            message.error(getErrorMessage(error, 'Có lỗi xảy ra khi xóa cấu hình giá vé!'));
        } finally {
            setDeletingId(null);
        }
    };

    const handleClose = () => {
        setIsModalOpen(false);
        setEditingPriceId(null);
        setFormData(defaultFormData);
        setErrors({});
    };

    const formatPrice = (price: number) => {
        return new Intl.NumberFormat('vi-VN').format(price);
    };

    const filteredPrices = prices.filter((price) => {
        const seatTypeName = seatTypes.find(s => s.id === price.seatTypeId)?.name || String(price.seatTypeId);
        const searchLower = searchQuery.toLowerCase();
        return (
            seatTypeName.toLowerCase().includes(searchLower) ||
            (HALL_TYPE_LABELS[price.hallType] || '').toLowerCase().includes(searchLower) ||
            (DAY_TYPE_LABELS[price.dayType] || '').toLowerCase().includes(searchLower) ||
            (TIME_SLOT_LABELS[price.timeSlot] || '').toLowerCase().includes(searchLower) ||
            formatPrice(price.surchargeAmount).includes(searchLower)
        );
    });

    const totalPages = Math.ceil(filteredPrices.length / ITEMS_PER_PAGE);
    const paginatedPrices = filteredPrices.slice(
        (currentPage - 1) * ITEMS_PER_PAGE,
        currentPage * ITEMS_PER_PAGE
    );

    return (
        <>
            <div className="space-y-6">
                {/* Actions Bar */}
                <div className="flex flex-col sm:flex-row gap-4 items-start sm:items-center">
                    <button
                        onClick={() => setIsModalOpen(true)}
                        className="bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-red-900/30 cursor-pointer"
                    >
                        <Plus size={18} />
                        Thêm cấu hình giá vé
                    </button>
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
                <div className="bg-dark-300 border border-dark-100 rounded-lg overflow-x-auto">
                    {loading ? (
                        <div className="px-6 py-12 text-center text-gray-400 flex items-center justify-center gap-3">
                            <div className="w-6 h-6 border-2 border-gray-400 border-t-transparent rounded-full animate-spin"></div>
                            <span>Đang tải danh sách giá vé...</span>
                        </div>
                    ) : (
                        <table className="w-full">
                            <thead className="bg-dark-200 border-b border-dark-100">
                                <tr>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Loại ghế</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Loại phòng</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Loại ngày</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Khung giờ</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Phụ thu (VNĐ)</th>
                                    <th className="text-center px-6 py-4 text-gray-400 font-semibold text-sm">Thao tác</th>
                                </tr>
                            </thead>
                            <tbody>
                                {filteredPrices.length === 0 ? (
                                    <tr>
                                        <td colSpan={6} className="px-6 py-8 text-center text-gray-400">
                                            Không tìm thấy giá vé nào
                                        </td>
                                    </tr>
                                ) : (
                                    paginatedPrices.map((price) => (
                                        <tr key={price.id} className="border-b border-dark-100 hover:bg-dark-200/50 transition-colors">
                                            <td className="px-6 py-4 text-white font-medium">
                                                {seatTypes.find(s => s.id === price.seatTypeId)?.name || price.seatTypeId}
                                            </td>
                                            <td className="px-6 py-4 text-white font-medium">
                                                {HALL_TYPE_LABELS[price.hallType] || price.hallType}
                                            </td>
                                            <td className="px-6 py-4 text-gray-300">
                                                {DAY_TYPE_LABELS[price.dayType] || price.dayType}
                                            </td>
                                            <td className="px-6 py-4 text-gray-300">
                                                {TIME_SLOT_LABELS[price.timeSlot] || price.timeSlot}
                                            </td>
                                            <td className="px-6 py-4 text-white font-semibold">
                                                +{formatPrice(price.surchargeAmount)} ₫
                                            </td>
                                            <td className="px-6 py-4">
                                                <div className="flex items-center justify-center gap-2">
                                                    <button 
                                                        onClick={() => handleEdit(price)}
                                                        className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-yellow-500 cursor-pointer"
                                                    >
                                                        <Edit size={16} />
                                                    </button>
                                                    <button 
                                                        onClick={() => setDeleteConfirmId(price.id)}
                                                        className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-red-500 cursor-pointer"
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
                    )}
                </div>

                {totalPages > 1 && (
                    <div className="flex items-center justify-center gap-2 mt-4">
                        <button
                            onClick={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
                            disabled={currentPage === 1}
                            className="px-4 py-2 rounded-lg bg-dark-200 text-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-dark-100 transition-all cursor-pointer"
                        >
                            Trước
                        </button>
                        {Array.from({ length: totalPages }, (_, i) => i + 1).map(page => (
                            <button
                                key={page}
                                onClick={() => setCurrentPage(page)}
                                className={`px-4 py-2 rounded-lg transition-all cursor-pointer ${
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
                            className="px-4 py-2 rounded-lg bg-dark-200 text-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-dark-100 transition-all cursor-pointer"
                        >
                            Sau
                        </button>
                    </div>
                )}
            </div>
            <AddPriceModal
                isOpen={isModalOpen}
                isEditMode={editingPriceId !== null}
                formData={formData}
                errors={errors}
                seatTypes={seatTypes}
                submitting={submitting}
                onClose={handleClose}
                onChange={handleChange}
                onSubmit={handleSubmit}
            />
            {/* Delete Confirm Dialog */}
            {deleteConfirmId !== null && createPortal(
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md mx-4 p-6">
                        <div className="flex items-center gap-3 mb-4">
                            <AlertTriangle className="text-red-500" size={24} />
                            <h3 className="text-xl font-bold text-white">Xác nhận xóa</h3>
                        </div>
                        <p className="text-gray-300 mb-6">
                            Bạn có chắc chắn muốn xóa cấu hình giá vé này? Hành động này không thể hoàn tác.
                        </p>
                        <div className="flex gap-4">
                            <button
                                onClick={() => setDeleteConfirmId(null)}
                                disabled={deletingId !== null}
                                className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all cursor-pointer disabled:opacity-50"
                            >
                                Hủy
                            </button>
                            <button
                                onClick={() => handleDelete(deleteConfirmId)}
                                disabled={deletingId !== null}
                                className="flex-1 bg-red-600 hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all cursor-pointer disabled:opacity-50"
                            >
                                {deletingId !== null ? 'Đang xóa...' : 'Xóa'}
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
