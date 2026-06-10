import { useState } from 'react';
import { Plus, Edit, Trash2 } from 'lucide-react';
import ScreenModal from '../../components/ScreenModal';

interface Screen {
    id: number;
    name: string;
    seats: number;
}

const emptyModalValue = {
    name: '',
    theaterId: '',
    roomType: 'TWO_D' as const,
    capacity: '165',
    isActive: true
};

const ScreensPage = () => {
    const [screens, setScreens] = useState<Screen[]>([
        { id: 1, name: 'Screen 1', seats: 100 },
        { id: 2, name: 'Screen 2', seats: 120 },
        { id: 3, name: 'Screen 3', seats: 150 }
    ]);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editId, setEditId] = useState<number | null>(null);
    const [modalValue, setModalValue] = useState(emptyModalValue);

    const handleAddScreen = () => {
        setModalValue(emptyModalValue);
        setEditId(null);
        setIsModalOpen(true);
    };

    const handleEditScreen = (id: number) => {
        const screen = screens.find(s => s.id === id);
        if (screen) {
            setModalValue({ ...emptyModalValue, name: screen.name, capacity: String(screen.seats || 165) });
            setEditId(id);
            setIsModalOpen(true);
        }
    };

    const handleDeleteScreen = (id: number) => {
        if (window.confirm('Bạn có chắc chắn muốn xóa phòng này?')) {
            setScreens(screens.filter(screen => screen.id !== id));
        }
    };

    const handleModalConfirm = () => {
        if (!modalValue.name.trim()) return;
        if (editId !== null) {
            setScreens(screens.map(screen => screen.id === editId ? {
                ...screen,
                name: modalValue.name
            } : screen));
        } else {
            setScreens([...screens, {
                id: Date.now(),
                name: modalValue.name,
                seats: 165 // fixed seat count
            }]);
        }
        setIsModalOpen(false);
        setModalValue(emptyModalValue);
        setEditId(null);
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
                <h2 className="text-white text-2xl font-semibold">Quản lý phòng chiếu</h2>
                <button
                    onClick={handleAddScreen}
                    className="bg-primary hover:bg-red-600 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2"
                >
                    <Plus size={18} />
                    Thêm phòng chiếu
                </button>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                {screens.map((screen) => (
                    <div key={screen.id} className="bg-dark-300 border border-dark-100 rounded-lg p-6 hover:border-primary/50 transition-all">
                        <div className="flex items-start justify-between mb-4">
                            <div>
                                <h3 className="text-white font-semibold text-lg mb-1">{screen.name}</h3>
                                <p className="text-gray-400 text-sm">Số ghế: {screen.seats}</p>
                            </div>
                            <div className="flex gap-2">
                                <button
                                    onClick={() => handleEditScreen(screen.id)}
                                    className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-yellow-500"
                                >
                                    <Edit size={16} />
                                </button>
                                <button
                                    onClick={() => handleDeleteScreen(screen.id)}
                                    className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-red-500"
                                >
                                    <Trash2 size={16} />
                                </button>
                            </div>
                        </div>
                    </div>
                ))}
            </div>

            <ScreenModal
                isOpen={isModalOpen}
                onClose={handleModalClose}
                onConfirm={handleModalConfirm}
                onChange={handleModalChange}
                value={modalValue}
                isEdit={editId !== null}
                theaterList={[]}
            />
        </div>
    );
};

export default ScreensPage;
