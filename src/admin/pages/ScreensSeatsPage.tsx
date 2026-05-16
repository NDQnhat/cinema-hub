
import { useState } from 'react';
import { Plus, Edit, Trash2, Search, ChevronDown, ChevronRight } from 'lucide-react';
import ScreenModal from '../../components/ScreenModal';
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
}

const initialTheaters: Theater[] = [
    { id: 1, name: 'NCC Hà Nội', address: '123 Phố Huế, Hai Bà Trưng, Hà Nội', screens: 8, phone: '024 1234 5678' },
    { id: 2, name: 'NCC Hồ Chí Minh', address: '456 Nguyễn Huệ, Q1, TP.HCM', screens: 10, phone: '028 1234 5678' },
    { id: 3, name: 'NCC Đà Nẵng', address: '789 Trần Phú, Hải Châu, Đà Nẵng', screens: 6, phone: '0236 1234 567' }
];

// Generate screens for each theater based on its 'screens' property, each with 15x11=165 seats
const initialScreens: Screen[] = initialTheaters.flatMap(theater =>
    Array.from({ length: theater.screens }, (_, i) => ({
        id: Number(`${theater.id}${i+1}`),
        theaterId: theater.id,
        name: `Phòng ${i + 1}`,
        seats: 165
    }))
);

const ScreensSeatsPage = () => {
    const [theaters] = useState<Theater[]>(initialTheaters);
    const [screens, setScreens] = useState<Screen[]>(initialScreens);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editId, setEditId] = useState<number | null>(null);
    const [modalValue, setModalValue] = useState({ name: '', theaterId: '' });
    const [search, setSearch] = useState('');
    const [expanded, setExpanded] = useState<number[]>((theaters as Theater[]).map((t: Theater) => t.id));

    const handleToggleExpand = (theaterId: number) => {
        setExpanded((expanded: number[]) =>
            expanded.includes(theaterId)
                ? expanded.filter((id: number) => id !== theaterId)
                : [...expanded, theaterId]
        );
    };

    const handleAddScreen = (theaterId: number) => {
        setModalValue({ name: '', theaterId: String(theaterId) });
        setEditId(null);
        setIsModalOpen(true);
    };

    const handleEditScreen = (screen: Screen) => {
        setModalValue({ name: screen.name, theaterId: String(screen.theaterId) });
        setEditId(screen.id);
        setIsModalOpen(true);
    };

    const handleDeleteScreen = (id: number) => {
        if (window.confirm('Bạn có chắc chắn muốn xóa phòng này?')) {
            setScreens(screens.filter(screen => screen.id !== id));
        }
    };

    const handleModalConfirm = () => {
        if (!modalValue.name.trim() || !modalValue.theaterId.trim()) return;
        if (editId !== null) {
            setScreens(screens.map(screen =>
                screen.id === editId
                    ? { ...screen, name: modalValue.name, theaterId: Number(modalValue.theaterId) }
                    : screen
            ));
        } else {
            setScreens([
                ...screens,
                {
                    id: Date.now(),
                    name: modalValue.name,
                    seats: 165,
                    theaterId: Number(modalValue.theaterId)
                }
            ]);
        }
        setIsModalOpen(false);
        setModalValue({ name: '', theaterId: '' });
        setEditId(null);
    };

    const handleModalClose = () => {
        setIsModalOpen(false);
        setModalValue({ name: '', theaterId: '' });
        setEditId(null);
    };

    const handleModalChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
        setModalValue({ ...modalValue, [e.target.name]: e.target.value });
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
                                    className="bg-primary hover:bg-red-600 text-white px-4 py-1.5 rounded-lg font-semibold transition-all flex items-center gap-2"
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
                                                        <p className="text-gray-400 text-sm">Số ghế: 165</p>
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
        </div>
    );
};

export default ScreensSeatsPage;