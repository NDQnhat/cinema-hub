import { useState, useEffect } from 'react';
import { Plus, Search, Edit, Trash2, MapPin } from 'lucide-react';
import TheaterModal from '../../components/TheaterModal';
import { SoftDeleteBlockedModal, SoftDeleteConfirmModal } from '../../components/SoftDeleteModals';
import { AdminApis } from '../apis';
import type { CinemaResponseDTO } from '../../types/response_type/CinemaResponseDto';
import type { SoftDeletePreviewDTO } from '../../types/response_type/SoftDeletePreviewDto';
import { message } from 'antd';

interface Theater {
    id: number;
    name: string;
    address: string;
    screens: number;
    phone: string;
}

const TheatersPage = () => {
    const [theaters, setTheaters] = useState<Theater[]>([]);
    const [search, setSearch] = useState('');
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editId, setEditId] = useState<number | null>(null);
    const [modalValue, setModalValue] = useState({ name: '', address: '', phone: '' });
    const [blockedPreview, setBlockedPreview] = useState<SoftDeletePreviewDTO | null>(null);
    const [deletePreview, setDeletePreview] = useState<SoftDeletePreviewDTO | null>(null);
    const [deleteConfirmText, setDeleteConfirmText] = useState('');
    const [deleteLoading, setDeleteLoading] = useState(false);

    const fetchTheaters = async () => {
        try {
            const data = await AdminApis.theaters.getAll();
            setTheaters(data.map((t: CinemaResponseDTO) => ({
                id: t.id,
                name: t.name,
                address: t.address,
                screens: t.roomCount || 0,
                phone: t.phone
            })));
        } catch (err) {
            console.error('Lỗi khi tải danh sách rạp:', err);
        }
    };

    useEffect(() => {
        const timeoutId = window.setTimeout(() => {
            void fetchTheaters();
        }, 0);

        return () => window.clearTimeout(timeoutId);
    }, []);

    const handleAddTheater = () => {
        setModalValue({ name: '', address: '', phone: '' });
        setEditId(null);
        setIsModalOpen(true);
    };

    const handleEditTheater = (theater: Theater) => {
        setModalValue({
            name: theater.name,
            address: theater.address,
            phone: theater.phone
        });
        setEditId(theater.id);
        setIsModalOpen(true);
    };

    const handleDeleteTheater = async (id: number) => {
        if (!Number.isFinite(id) || id <= 0) {
            message.error('Khong tim thay id rap can xoa');
            return;
        }
        try {
            const preview = await AdminApis.theaters.previewDelete(id);
            if (preview.showtimes.length > 0 || preview.tickets.length > 0) {
                setBlockedPreview(preview);
                return;
            }
            setDeleteConfirmText('');
            setDeletePreview(preview);
        } catch (err: any) {
            const preview = err?.response?.data?.data as SoftDeletePreviewDTO | undefined;
            if (err?.response?.data?.code === 'SOFT_DELETE_BLOCKED' && preview) {
                setBlockedPreview(preview);
                return;
            }
            console.error('Loi khi kiem tra xoa rap:', err);
            message.error('Khong the kiem tra rang buoc xoa rap');
        }
    };

    const handleConfirmDeleteTheater = async () => {
        if (!deletePreview) return;
        setDeleteLoading(true);
        try {
            await AdminApis.theaters.delete(deletePreview.targetId);
            message.success('Xoa mem rap thanh cong');
            setDeletePreview(null);
            setDeleteConfirmText('');
            await fetchTheaters();
        } catch (err: any) {
            const preview = err?.response?.data?.data as SoftDeletePreviewDTO | undefined;
            if (err?.response?.data?.code === 'SOFT_DELETE_BLOCKED' && preview) {
                setDeletePreview(null);
                setBlockedPreview(preview);
                return;
            }
            console.error('Loi khi xoa rap:', err);
            message.error('Khong the xoa rap nay');
        } finally {
            setDeleteLoading(false);
        }
    };
    const handleModalConfirm = async () => {
        if (!modalValue.name.trim() || !modalValue.address.trim() || !modalValue.phone.trim()) return;
        
        const payload = {
            name: modalValue.name,
            address: modalValue.address,
            city: 'Hanoi', // default city
            phone: modalValue.phone,
            parkingInfo: 'Basement parking',
            latitude: 21.0278,
            longitude: 105.8342,
            isActive: true
        };

        try {
            if (editId !== null) {
                await AdminApis.theaters.update(editId, payload);
                message.success('Cap nhat rap thanh cong');
            } else {
                await AdminApis.theaters.create(payload);
                message.success('Tao rap thanh cong');
            }
            await fetchTheaters();
        } catch (err) {
            console.error('Lỗi khi lưu rạp:', err);
            message.error('Khong the luu rap');
        }

        setIsModalOpen(false);
        setModalValue({ name: '', address: '', phone: '' });
        setEditId(null);
    };

    const handleModalClose = () => {
        setIsModalOpen(false);
        setModalValue({ name: '', address: '', phone: '' });
        setEditId(null);
    };

    const handleModalChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        setModalValue({ ...modalValue, [e.target.name]: e.target.value });
    };

    const filteredTheaters = theaters.filter(t => 
        t.name.toLowerCase().includes(search.toLowerCase()) || 
        t.address.toLowerCase().includes(search.toLowerCase())
    );

    return (
        <div className="space-y-6">
            <div className="flex justify-between items-center">
                <div className="relative flex-1 max-w-md">
                    <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" size={18} />
                    <input
                        type="text"
                        placeholder="Tìm kiếm rạp..."
                        value={search}
                        onChange={e => setSearch(e.target.value)}
                        className="w-full bg-dark-300 border border-dark-100 rounded-lg pl-10 pr-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-primary"
                    />
                </div>
                <button
                    onClick={handleAddTheater}
                    className="bg-primary hover:bg-red-600 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2"
                >
                    <Plus size={18} />
                    Thêm rạp mới
                </button>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                {filteredTheaters.map((theater) => (
                    <div key={theater.id} className="bg-dark-300 border border-dark-100 rounded-lg p-6 hover:border-primary/50 transition-all">
                        <div className="flex items-start justify-between mb-4">
                            <div className="flex items-start gap-4">
                                <div className="w-14 h-14 bg-primary/20 rounded-lg flex items-center justify-center flex-shrink-0">
                                    <MapPin className="text-gray-400" size={24} />
                                </div>
                                <div>
                                    <h3 className="text-white font-semibold text-lg mb-1">{theater.name}</h3>
                                    <p className="text-gray-400 text-sm mb-2">{theater.address}</p>
                                    <div className="flex items-center gap-4 text-sm">
                                        <span className="text-gray-400">
                                            {theater.screens} phòng
                                        </span>
                                        <span className="text-gray-400">{theater.phone}</span>
                                    </div>
                                </div>
                            </div>
                            <div className="flex gap-2">
                                <button
                                    onClick={() => handleEditTheater(theater)}
                                    className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-yellow-500"
                                >
                                    <Edit size={16} />
                                </button>
                                <button
                                    onClick={() => handleDeleteTheater(theater.id)}
                                    className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-red-500"
                                >
                                    <Trash2 size={16} />
                                </button>
                            </div>
                        </div>
                    </div>
                ))}
            </div>

            <TheaterModal
                isOpen={isModalOpen}
                onClose={handleModalClose}
                onConfirm={handleModalConfirm}
                onChange={handleModalChange}
                value={modalValue}
            />
            <SoftDeleteBlockedModal
                preview={blockedPreview}
                onClose={() => setBlockedPreview(null)}
            />
            <SoftDeleteConfirmModal
                preview={deletePreview}
                confirmText={deleteConfirmText}
                loading={deleteLoading}
                onConfirmTextChange={setDeleteConfirmText}
                onClose={() => {
                    setDeletePreview(null);
                    setDeleteConfirmText('');
                }}
                onConfirm={handleConfirmDeleteTheater}
            />
        </div>
    );
};

export default TheatersPage;
