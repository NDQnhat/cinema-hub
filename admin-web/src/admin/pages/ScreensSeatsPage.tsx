
import axios from 'axios';
import { useState, useEffect } from 'react';
import { asRecord } from '../apis/cores/types';
import { Plus, Edit, Trash2, Search, ChevronDown, ChevronRight } from 'lucide-react';
import ScreenModal from '../../components/ScreenModal';
import { SoftDeleteBlockedModal, SoftDeleteConfirmModal } from '../../components/SoftDeleteModals';
import { AdminApis } from '../apis';
import type { RoomType } from '../../types/enum_type/RoomType';
import type { CinemaResponseDTO } from '../../types/response_type/CinemaResponseDto';
import type { ScreenRoomResponseDTO } from '../../types/response_type/ScreenRoomResponseDto';
import type { SoftDeletePreviewDTO } from '../../types/response_type/SoftDeletePreviewDto';
import { message } from 'antd';

const ROOM_TYPE_LABELS: Record<RoomType, string> = {
    TWO_D: '2D',
    THREE_D: '3D',
    IMAX: 'IMAX',
    FOUR_DX: '4DX',
    GOLD_CLASS: 'Gold Class',
};

interface Theater {
    id: number;
    name: string;
    address: string;
    screens: number;
    phone: string;
}
interface Screen {
    id: number;
    theaterId: number;
    name: string;
    seats: number;
    roomType: RoomType;
    isActive: boolean;
}

type ApiError = {
    response?: {
        data?: {
            errors?: string[];
            message?: string;
        };
    };
};

const emptyModalValue = {
    name: '',
    theaterId: '',
    roomType: 'TWO_D' as RoomType,
    capacity: '165',
    isActive: true
};

const ScreensSeatsPage = () => {
    const [theaters, setTheaters] = useState<Theater[]>([]);
    const [screens, setScreens] = useState<Screen[]>([]);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editId, setEditId] = useState<number | null>(null);
    const [modalValue, setModalValue] = useState(emptyModalValue);
    const [search, setSearch] = useState('');
    const [expanded, setExpanded] = useState<number[]>([]);
    const [blockedPreview, setBlockedPreview] = useState<SoftDeletePreviewDTO | null>(null);
    const [deletePreview, setDeletePreview] = useState<SoftDeletePreviewDTO | null>(null);
    const [deleteConfirmText, setDeleteConfirmText] = useState('');
    const [deleteLoading, setDeleteLoading] = useState(false);

    const fetchData = async () => {
        try {
            const theaterData = await AdminApis.theaters.getAll();
            const screenData = await AdminApis.screens.getAll();
            
            const loadedTheaters = theaterData.map((t: CinemaResponseDTO) => ({
                id: Number(t.id),
                name: t.name,
                address: t.address,
                screens: t.roomCount || 0,
                phone: t.phone
            }));
            setTheaters(loadedTheaters);
            setExpanded(loadedTheaters.map((t) => t.id));

            setScreens(screenData.map((s: ScreenRoomResponseDTO) => ({
                id: Number(s.id),
                theaterId: Number(s.cinemaId),
                name: s.name,
                seats: s.capacity || 0,
                roomType: s.roomType || 'TWO_D',
                isActive: s.isActive ?? true
            })));
        } catch (err) {
            console.error('Lỗi khi tải dữ liệu rạp/phòng:', err);
        }
    };

    useEffect(() => {
        const timeoutId = window.setTimeout(() => {
            void fetchData();
        }, 0);

        return () => window.clearTimeout(timeoutId);
    }, []);

    const handleToggleExpand = (theaterId: number) => {
        setExpanded((expanded: number[]) =>
            expanded.includes(theaterId)
                ? expanded.filter((id: number) => id !== theaterId)
                : [...expanded, theaterId]
        );
    };

    const handleAddScreen = (theaterId: number) => {
        setModalValue({ ...emptyModalValue, theaterId: String(theaterId) });
        setEditId(null);
        setIsModalOpen(true);
    };

    const handleEditScreen = (screen: Screen) => {
        setModalValue({
            name: screen.name,
            theaterId: String(screen.theaterId),
            roomType: screen.roomType,
            capacity: String(screen.seats || 1),
            isActive: screen.isActive
        });
        setEditId(screen.id);
        setIsModalOpen(true);
    };

    const handleDeleteScreen = async (id: number) => {
        if (!Number.isFinite(id) || id <= 0) {
            message.error('Khong tim thay id phong chieu can xoa');
            return;
        }
        try {
            const preview = await AdminApis.screens.previewDelete(id);
            if (preview.showtimes.length > 0 || preview.tickets.length > 0) {
                setBlockedPreview(preview);
                return;
            }
            setDeleteConfirmText('');
            setDeletePreview(preview);
        } catch (err: unknown) {
            if (axios.isAxiosError(err)) {
                const body = asRecord(err.response?.data);
                const preview = body.data as SoftDeletePreviewDTO | undefined;
                if (body.code === 'SOFT_DELETE_BLOCKED' && preview) {
                    setBlockedPreview(preview);
                    return;
                }
            }
            console.error('Loi khi kiem tra xoa phong chieu:', err);
            message.error('Khong the kiem tra rang buoc xoa phong chieu');
        }
    };

    const handleConfirmDeleteScreen = async () => {
        if (!deletePreview) return;
        setDeleteLoading(true);
        try {
            await AdminApis.screens.delete(deletePreview.targetId);
            message.success('Xoa mem phong chieu thanh cong');
            setDeletePreview(null);
            setDeleteConfirmText('');
            await fetchData();
        } catch (err: unknown) {
            if (axios.isAxiosError(err)) {
                const body = asRecord(err.response?.data);
                const preview = body.data as SoftDeletePreviewDTO | undefined;
                if (body.code === 'SOFT_DELETE_BLOCKED' && preview) {
                    setDeletePreview(null);
                    setBlockedPreview(preview);
                    return;
                }
            }
            console.error('Loi khi xoa phong chieu:', err);
            message.error('Khong the xoa phong chieu');
        } finally {
            setDeleteLoading(false);
        }
    };
    const handleModalConfirm = async () => {
        if (!modalValue.name.trim() || !modalValue.theaterId.trim() || !modalValue.capacity.trim()) return;
        const cinemaId = Number(modalValue.theaterId);
        const capacity = Number(modalValue.capacity);
        if (!Number.isInteger(cinemaId) || cinemaId <= 0 || !Number.isInteger(capacity) || capacity <= 0) {
            message.warning('Vui long nhap thong tin phong chieu hop le');
            return;
        }
        
        const payload = {
            cinemaId,
            name: modalValue.name,
            roomType: modalValue.roomType || 'TWO_D',
            capacity,
            isActive: Boolean(modalValue.isActive)
        };

        try {
            if (editId !== null) {
                await AdminApis.screens.update(editId, payload);
                message.success('Cap nhat phong chieu thanh cong');
            } else {
                await AdminApis.screens.create(payload);
                message.success('Tao phong chieu thanh cong');
            }
            await fetchData();
            setIsModalOpen(false);
            setModalValue(emptyModalValue);
            setEditId(null);
        } catch (err) {
            console.error('Lỗi khi lưu phòng chiếu:', err);
            const apiError = err as ApiError;
            const backendMessage =
                apiError.response?.data?.errors?.join(', ') ||
                apiError.response?.data?.message ||
                'Không thể lưu phòng chiếu. Vui lòng kiểm tra lại!';
            message.error(backendMessage);
        }

    };

    const handleModalClose = () => {
        setIsModalOpen(false);
        setModalValue(emptyModalValue);
        setEditId(null);
    };

    const handleModalChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
        const { name, value, type } = e.target;
        setModalValue({
            ...modalValue,
            [name]: type === 'checkbox' ? (e.target as HTMLInputElement).checked : value
        });
    };

    return (
        <div className="space-y-6">
            <div className="flex justify-between items-center">
                <div className="relative flex-1 max-w-md">
                    <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" size={18} />
                    <input
                        type="text"
                        placeholder="Tìm kiếm phòng chiếu..."
                        value={search}
                        onChange={e => setSearch(e.target.value)}
                        className="w-full bg-dark-300 border border-dark-100 rounded-lg pl-10 pr-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-primary"
                    />
                </div>
            </div>

            <div className="space-y-4">
                {theaters.map((theater: Theater) => {
                    const theaterScreens = screens.filter(
                        (s: Screen) => s.theaterId === theater.id && s.name.toLowerCase().includes(search.toLowerCase())
                    );
                    return (
                        <div key={theater.id} className="bg-dark-300 border border-dark-100 rounded-lg">
                            <div className="w-full flex items-center justify-between px-6 py-4 cursor-pointer hover:bg-dark-200 transition-all" onClick={() => handleToggleExpand(theater.id)}>
                                <div className="flex items-center gap-3">
                                    {expanded.includes(theater.id) ? <ChevronDown size={18} /> : <ChevronRight size={18} />}
                                    <h3 className="text-white font-semibold text-lg">{theater.name}</h3>
                                    <span className="text-gray-400 text-sm">({theater.screens} phòng)</span>
                                </div>
                                <button
                                    onClick={e => { e.stopPropagation(); handleAddScreen(theater.id); }}
                                    className="bg-[#e50914] hover:bg-red-700 text-white px-4 py-1.5 rounded-lg font-semibold transition-all flex items-center gap-2"
                                >
                                    <Plus size={16} /> Thêm phòng
                                </button>
                            </div>
                            {expanded.includes(theater.id) && (
                                <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 px-6 pb-6">
                                    {theaterScreens.length === 0 ? (
                                        <div className="text-gray-400 italic">Chưa có phòng chiếu nào.</div>
                                    ) : (
                                        theaterScreens.map((screen: Screen) => (
                                            <div key={screen.id} className="bg-dark-200 border border-dark-100 rounded-lg p-6 hover:border-primary/50 transition-all">
                                                <div className="flex items-start justify-between mb-4">
                                                    <div>
                                                        <h4 className="text-white font-semibold text-lg mb-1">{screen.name}</h4>
                                                        <p className="text-gray-400 text-sm">Số ghế: {screen.seats}</p>
                                                        <p className="text-gray-400 text-sm">Loại phòng: {ROOM_TYPE_LABELS[screen.roomType] || screen.roomType}</p>
                                                    </div>
                                                    <div className="flex gap-2">
                                                        <button
                                                            onClick={() => handleEditScreen(screen)}
                                                            className="p-2 hover:bg-dark-300 rounded-lg transition-colors text-yellow-500"
                                                        >
                                                            <Edit size={16} />
                                                        </button>
                                                        <button
                                                            onClick={() => handleDeleteScreen(screen.id)}
                                                            className="p-2 hover:bg-dark-300 rounded-lg transition-colors text-red-500"
                                                        >
                                                            <Trash2 size={16} />
                                                        </button>
                                                    </div>
                                                </div>
                                            </div>
                                        ))
                                    )}
                                </div>
                            )}
                        </div>
                    );
                })}
            </div>

            <ScreenModal
                isOpen={isModalOpen}
                onClose={handleModalClose}
                onConfirm={handleModalConfirm}
                onChange={handleModalChange}
                value={modalValue}
                isEdit={editId !== null}
                theaterList={theaters}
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
                onConfirm={handleConfirmDeleteScreen}
            />
        </div>
    );
};

export default ScreensSeatsPage;
