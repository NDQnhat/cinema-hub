import { useState } from 'react';
import { Plus, Search, Edit, Trash2, MapPin } from 'lucide-react';
import TheaterModal from '../../components/TheaterModal';

interface Theater {
    id: number;
    name: string;
    address: string;
    screens: number;
    phone: string;
}

const TheatersPage = () => {
    const [theaters, setTheaters] = useState<Theater[]>([
        { id: 1, name: 'NCC Hà Nội', address: '123 Phố Huế, Hai Bà Trưng, Hà Nội', screens: 8, phone: '024 1234 5678' },
        { id: 2, name: 'NCC Hồ Chí Minh', address: '456 Nguyễn Huệ, Q1, TP.HCM', screens: 10, phone: '028 1234 5678' },
        { id: 3, name: 'NCC Đà Nẵng', address: '789 Trần Phú, Hải Châu, Đà Nẵng', screens: 6, phone: '0236 1234 567' }
    ]);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editId, setEditId] = useState<number | null>(null);
    const [modalValue, setModalValue] = useState({ name: '', address: '', screens: '', phone: '' });

    const handleAddTheater = () => {
        setModalValue({ name: '', address: '', screens: '', phone: '' });
        setEditId(null);
        setIsModalOpen(true);
    };

    const handleEditTheater = (theater: Theater) => {
        setModalValue({
            name: theater.name,
            address: theater.address,
            screens: String(theater.screens),
            phone: theater.phone
        });
        setEditId(theater.id);
        setIsModalOpen(true);
    };

    const handleDeleteTheater = (id: number) => {
        if (window.confirm('Bạn có chắc chắn muốn xóa rạp này?')) {
            setTheaters(theaters.filter(theater => theater.id !== id));
        }
    };

    const handleModalConfirm = () => {
        if (!modalValue.name.trim() || !modalValue.address.trim() || !modalValue.screens.trim() || !modalValue.phone.trim()) return;
        if (editId !== null) {
            setTheaters(theaters.map(theater => theater.id === editId ? {
                ...theater,
                ...modalValue,
                screens: Number(modalValue.screens)
            } : theater));
        } else {
            setTheaters([...theaters, {
                id: Date.now(),
                name: modalValue.name,
                address: modalValue.address,
                screens: Number(modalValue.screens),
                phone: modalValue.phone
            }]);
        }
        setIsModalOpen(false);
        setModalValue({ name: '', address: '', screens: '', phone: '' });
        setEditId(null);
    };

    const handleModalClose = () => {
        setIsModalOpen(false);
        setModalValue({ name: '', address: '', screens: '', phone: '' });
        setEditId(null);
    };

    const handleModalChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        setModalValue({ ...modalValue, [e.target.name]: e.target.value });
    };
    return (
        <div className="space-y-6">
            <div className="flex justify-between items-center">
                <div className="relative flex-1 max-w-md">
                    <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" size={18} />
                    <input
                        type="text"
                        placeholder="Tìm kiếm rạp..."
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
                {theaters.map((theater) => (
                    <div key={theater.id} className="bg-dark-300 border border-dark-100 rounded-lg p-6 hover:border-primary/50 transition-all">
                        <div className="flex items-start justify-between mb-4">
                            <div className="flex items-start gap-4">
                                <div className="w-14 h-14 bg-primary/20 rounded-lg flex items-center justify-center flex-shrink-0">
                                    <MapPin className="text-primary" size={24} />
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
        </div>
    );
};

export default TheatersPage;
