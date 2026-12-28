import React, { useState, useEffect, useRef } from 'react';
import { Plus, Trash2, Settings, Grid, AlertTriangle, Monitor, X, Play } from 'lucide-react';
import { createPortal } from 'react-dom';
import { AdminApis } from '../apis';
import type { ScreenSeatResponseDTO } from '../../types/response_type/ScreenSeatResponseDto';
import type { SeatType } from '../../types/enum_type/SeatType';
import { message } from 'antd';

interface Theater {
    id: number;
    name: string;
    screensCount?: number;
}

interface Screen {
    id: number;
    cinemaId: number;
    name: string;
    capacity: number;
}

const SEAT_TYPE_COLORS: Record<string, { bg: string, text: string, border: string, label: string }> = {
    STANDARD: {
        bg: 'bg-slate-700/80',
        text: 'text-slate-200',
        border: 'border-slate-600/30',
        label: 'Thường'
    },
    VIP: {
        bg: 'bg-amber-600/95',
        text: 'text-white',
        border: 'border-amber-500/20',
        label: 'VIP'
    },
    SWEETBOX: {
        bg: 'bg-pink-600/95',
        text: 'text-white',
        border: 'border-pink-500/20',
        label: 'Sweetbox (Đôi)'
    },
    COUPLE: {
        bg: 'bg-pink-600/95',
        text: 'text-white',
        border: 'border-pink-500/20',
        label: 'Ghế đôi'
    }
};

const SeatsPage = () => {
    // Dropdown selection state
    const [theaters, setTheaters] = useState<Theater[]>([]);
    const [screens, setScreens] = useState<Screen[]>([]);
    const [selectedTheaterId, setSelectedTheaterId] = useState<number | null>(null);
    const [selectedScreenId, setSelectedScreenId] = useState<number | null>(null);

    // Seats state
    const [seats, setSeats] = useState<ScreenSeatResponseDTO[]>([]);
    const [allScreensCache, setAllScreensCache] = useState<Screen[] | null>(null);
    const [loading, setLoading] = useState(false);
    const seatsRequestId = useRef(0);

    // Modal state
    const [isEditModalOpen, setIsEditModalOpen] = useState(false);
    const [isAddModalOpen, setIsAddModalOpen] = useState(false);
    const [isBatchModalOpen, setIsBatchModalOpen] = useState(false);
    
    // Single seat edit/add states
    const [activeSeat, setActiveSeat] = useState<ScreenSeatResponseDTO | null>(null);
    const [seatForm, setSeatForm] = useState({
        row: 'A',
        seatNumber: 1,
        seatType: 'STANDARD' as SeatType,
        isActive: true
    });

    // Batch generator states
    const [batchForm, setBatchForm] = useState({
        rowsCount: 8, // A to H
        seatsPerRow: 12,
        vipStartRow: 'D', // Row D
        vipEndRow: 'G',   // Row G
        sweetboxRow: 'H', // Row H (usually last row)
    });
    
    const [batchProgress, setBatchProgress] = useState<{ current: number, total: number, active: boolean }>({
        current: 0,
        total: 0,
        active: false
    });

    const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);

    // Load cinemas/theaters on mount
    useEffect(() => {
        const fetchTheaters = async () => {
            try {
                const data = await AdminApis.theaters.getAll();
                const loaded = data.map((t: { id: number | string; name: string }) => ({
                    id: Number(t.id),
                    name: t.name,
                }));
                setTheaters(loaded);
                if (loaded.length > 0) {
                    setSelectedTheaterId(loaded[0].id);
                }
            } catch (err) {
                console.error(err);
                message.error('Không thể tải danh sách rạp chiếu!');
            }
        };
        fetchTheaters();
    }, []);

    // Load screens when theater changes
    useEffect(() => {
        if (selectedTheaterId === null) {
            const clearTimer = window.setTimeout(() => {
                setScreens([]);
                setSelectedScreenId(null);
                setSeats([]);
            }, 0);
            return () => window.clearTimeout(clearTimer);
        }
        const applyScreens = (all: Screen[]) => {
            const filtered = all.filter((s) => s.cinemaId === selectedTheaterId);
            setScreens(filtered);
            setSelectedScreenId((current) => {
                if (filtered.some((screen) => screen.id === current)) return current;
                return filtered.length > 0 ? filtered[0].id : null;
            });
            if (filtered.length === 0) setSeats([]);
        };
        if (allScreensCache !== null) {
            const cacheTimer = window.setTimeout(() => applyScreens(allScreensCache), 0);
            return () => window.clearTimeout(cacheTimer);
        }
        const fetchScreens = async () => {
            try {
                const data = await AdminApis.screens.getAll();
                const normalized = data.map((s: { id: number | string; cinemaId: number | string; name: string; capacity?: number }) => ({
                    id: Number(s.id),
                    cinemaId: Number(s.cinemaId),
                    name: s.name,
                    capacity: s.capacity || 0
                }));
                setAllScreensCache(normalized);
                applyScreens(normalized);
            } catch (err) {
                console.error(err);
                message.error('Không thể tải phòng chiếu!');
            }
        };
        fetchScreens();
    }, [selectedTheaterId, allScreensCache]);

    const fetchSeatsForScreen = async (screenId: number) => {
        const requestId = seatsRequestId.current + 1;
        seatsRequestId.current = requestId;
        setLoading(true);
        try {
            const data = await AdminApis.screenSeats.getByRoomId(screenId);
            if (requestId !== seatsRequestId.current) return;
            setSeats(data || []);
        } catch (err) {
            if (requestId !== seatsRequestId.current) return;
            console.error(err);
            message.error('Không thể tải sơ đồ ghế ngồi của phòng chiếu này!');
        } finally {
            if (requestId === seatsRequestId.current) {
                setLoading(false);
            }
        }
    };

    // Load seats when screen changes
    useEffect(() => {
        if (selectedScreenId === null) {
            const clearTimer = window.setTimeout(() => setSeats([]), 0);
            return () => window.clearTimeout(clearTimer);
        }
        const timer = window.setTimeout(() => {
            void fetchSeatsForScreen(selectedScreenId);
        }, 0);
        const ref = seatsRequestId;
        return () => {
            window.clearTimeout(timer);
            ref.current += 1;
        };
    }, [selectedScreenId]);

    // Group seats by row to render grid
    const getGroupedSeats = () => {
        const grouped: Record<string, ScreenSeatResponseDTO[]> = {};
        seats.forEach(seat => {
            if (!grouped[seat.row]) {
                grouped[seat.row] = [];
            }
            grouped[seat.row].push(seat);
        });
        
        // Sort keys (rows) alphabetically
        const sortedKeys = Object.keys(grouped).sort();
        
        // Sort seats in each row by seatNumber
        sortedKeys.forEach(row => {
            grouped[row].sort((a, b) => a.seatNumber - b.seatNumber);
        });

        return { sortedKeys, grouped };
    };

    const handleSeatClick = (seat: ScreenSeatResponseDTO) => {
        setActiveSeat(seat);
        setSeatForm({
            row: seat.row,
            seatNumber: seat.seatNumber,
            seatType: seat.seatType,
            isActive: seat.isActive
        });
        setIsEditModalOpen(true);
    };

    const handleUpdateSeat = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!activeSeat) return;

        try {
            const payload = {
                roomId: activeSeat.roomId,
                row: seatForm.row,
                seatNumber: seatForm.seatNumber,
                seatType: seatForm.seatType,
                isActive: seatForm.isActive
            };
            await AdminApis.screenSeats.update(activeSeat.id, payload);
            message.success('Cập nhật ghế thành công!');
            
            // Reload seats
            if (selectedScreenId) {
                await fetchSeatsForScreen(selectedScreenId);
            }
            setIsEditModalOpen(false);
            setActiveSeat(null);
        } catch (err) {
            console.error(err);
            message.error('Lỗi khi cập nhật thông tin ghế!');
        }
    };

    const handleDeleteSeat = async (id: number) => {
        try {
            await AdminApis.screenSeats.delete(id);
            message.success('Xóa ghế thành công!');
            if (selectedScreenId) {
                await fetchSeatsForScreen(selectedScreenId);
            }
            setDeleteConfirmId(null);
            setIsEditModalOpen(false);
            setActiveSeat(null);
        } catch (err) {
            console.error(err);
            message.error('Không thể xóa ghế ngồi này!');
        }
    };

    const handleCreateSeat = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!selectedScreenId) return;

        try {
            const payload = {
                roomId: selectedScreenId,
                row: seatForm.row.toUpperCase(),
                seatNumber: seatForm.seatNumber,
                seatType: seatForm.seatType,
                isActive: seatForm.isActive
            };
            await AdminApis.screenSeats.create(payload);
            message.success('Thêm ghế mới thành công!');
            
            await fetchSeatsForScreen(selectedScreenId);
            setIsAddModalOpen(false);
            setSeatForm({ row: 'A', seatNumber: 1, seatType: 'STANDARD', isActive: true });
        } catch (err) {
            console.error(err);
            message.error('Không thể tạo ghế ngồi mới. Ghế có thể đã tồn tại!');
        }
    };

    // Helper to generate Row letters from count (capped at 26 rows: A-Z)
    const generateRowLetters = (count: number): string[] => {
        const safeCount = Math.min(Math.max(1, Math.floor(count)), 26);
        const letters: string[] = [];
        for (let i = 0; i < safeCount; i++) {
            letters.push(String.fromCharCode(65 + i));
        }
        return letters;
    };

    // Auto-generate seat layout loop
    const handleBatchGenerate = async () => {
        if (!selectedScreenId) return;

        const rows = generateRowLetters(batchForm.rowsCount);
        const seatsPerRow = Math.max(1, Math.floor(batchForm.seatsPerRow));
        const total = rows.length * seatsPerRow;

        setIsBatchModalOpen(false);
        setBatchProgress({ current: 0, total, active: true });

        let createdCount = 0;
        let failedCount = 0;
        let processedCount = 0;
        let fatalError = false;

        for (const row of rows) {
            if (fatalError) break;
            for (let num = 1; num <= seatsPerRow; num++) {
                let seatType: SeatType = 'STANDARD';

                if (row === batchForm.sweetboxRow) {
                    seatType = 'COUPLE';
                } else if (row >= batchForm.vipStartRow && row <= batchForm.vipEndRow) {
                    seatType = 'VIP';
                }

                try {
                    await AdminApis.screenSeats.create({
                        roomId: selectedScreenId,
                        row,
                        seatNumber: num,
                        seatType,
                        isActive: true
                    });
                    createdCount++;
                } catch (err: unknown) {
                    failedCount++;
                    const status = (err && typeof err === 'object' && 'response' in err)
                        ? (err as { response?: { status?: number } }).response?.status
                        : undefined;
                    if (status === 401 || status === 403 || (status && status >= 500)) {
                        fatalError = true;
                        message.error('Khởi tạo hàng loạt bị dừng do lỗi xác thực hoặc máy chủ.');
                        break;
                    }
                }
                processedCount++;
                setBatchProgress(prev => ({ ...prev, current: processedCount }));
                await new Promise(r => setTimeout(r, 30));
            }
        }

        if (fatalError) {
            // already reported
        } else if (createdCount === 0 && failedCount > 0) {
            message.error(`Không tạo được ghế nào (${failedCount} ghế bị lỗi hoặc đã tồn tại).`);
        } else if (failedCount > 0) {
            message.warning(`Đã tạo ${createdCount}/${total} ghế (${failedCount} ghế bỏ qua do trùng hoặc vượt sức chứa).`);
        } else {
            message.success(`Đã khởi tạo thành công ${createdCount} ghế cho phòng chiếu!`);
        }
        setBatchProgress({ current: 0, total: 0, active: false });
        await fetchSeatsForScreen(selectedScreenId);
    };

    const { sortedKeys, grouped } = getGroupedSeats();

    return (
        <div className="space-y-6">
            
            {/* Action controls & selection */}
            <div className="bg-dark-300 border border-dark-100 rounded-lg p-6 flex flex-col md:flex-row gap-6 justify-between items-stretch md:items-center">
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 flex-1 max-w-2xl">
                    {/* Theater select */}
                    <div>
                        <label className="block text-gray-400 text-xs uppercase font-semibold mb-2">Chọn rạp chiếu</label>
                        <select
                            value={selectedTheaterId ?? ''}
                            onChange={(e) => setSelectedTheaterId(e.target.value ? Number(e.target.value) : null)}
                            className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-red-500 cursor-pointer"
                        >
                            <option value="">-- Chọn rạp chiếu --</option>
                            {theaters.map(t => (
                                <option key={t.id} value={t.id}>{t.name}</option>
                            ))}
                        </select>
                    </div>

                    {/* Screen select */}
                    <div>
                        <label className="block text-gray-400 text-xs uppercase font-semibold mb-2">Chọn phòng chiếu</label>
                        <select
                            value={selectedScreenId ?? ''}
                            onChange={(e) => setSelectedScreenId(e.target.value ? Number(e.target.value) : null)}
                            className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-red-500 cursor-pointer"
                            disabled={screens.length === 0}
                        >
                            <option value="">
                                {screens.length === 0 ? '-- Chưa có phòng nào --' : '-- Chọn phòng chiếu --'}
                            </option>
                            {screens.map(s => (
                                <option key={s.id} value={s.id}>{s.name} (Sức chứa: {s.capacity})</option>
                            ))}
                        </select>
                    </div>
                </div>

                <div className="flex gap-3 justify-end items-end">
                    <button
                        onClick={() => {
                            if (!selectedScreenId) {
                                message.warning('Vui lòng chọn phòng chiếu trước!');
                                return;
                            }
                            setSeatForm({ row: 'A', seatNumber: 1, seatType: 'STANDARD', isActive: true });
                            setIsAddModalOpen(true);
                        }}
                        className="bg-dark-200 hover:bg-dark-100 text-white px-5 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 border border-dark-100 cursor-pointer text-sm"
                    >
                        <Plus size={16} /> Thêm ghế thủ công
                    </button>
                    <button
                        onClick={() => {
                            if (!selectedScreenId) {
                                message.warning('Vui lòng chọn phòng chiếu trước!');
                                return;
                            }
                            setIsBatchModalOpen(true);
                        }}
                        className="bg-[#e50914] hover:bg-red-700 text-white px-5 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-red-900/30 cursor-pointer text-sm"
                    >
                        <Grid size={16} /> Tạo sơ đồ tự động
                    </button>
                </div>
            </div>

            {/* Layout representation */}
            <div className="bg-dark-300 border border-dark-100 rounded-lg p-8 relative min-h-[400px]">
                {loading ? (
                    <div className="absolute inset-0 bg-dark-300/80 flex flex-col items-center justify-center gap-3">
                        <div className="w-8 h-8 border-3 border-[#e50914] border-t-transparent rounded-full animate-spin" />
                        <span className="text-gray-400 text-sm font-medium">Đang tải sơ đồ ghế...</span>
                    </div>
                ) : !selectedScreenId ? (
                    <div className="flex flex-col items-center justify-center py-20 text-gray-500">
                        <Monitor size={48} className="mb-4 stroke-[1.5]" />
                        <p className="text-lg font-semibold">Vui lòng chọn Rạp và Phòng chiếu</p>
                        <p className="text-sm mt-1">Chọn thông tin ở trên để xem và quản lý sơ đồ ghế ngồi.</p>
                    </div>
                ) : seats.length === 0 ? (
                    <div className="flex flex-col items-center justify-center py-20 text-gray-500">
                        <Grid size={48} className="mb-4 stroke-[1.5] text-red-500/50" />
                        <p className="text-lg font-semibold text-white">Chưa có sơ đồ ghế ngồi</p>
                        <p className="text-sm mt-1 max-w-md text-center">
                            Phòng chiếu này chưa có bất kỳ ghế nào. Sử dụng tính năng "Tạo sơ đồ tự động" hoặc "Thêm ghế thủ công" để bắt đầu.
                        </p>
                        <button
                            onClick={() => setIsBatchModalOpen(true)}
                            className="bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-red-900/30 cursor-pointer mt-6 text-sm"
                        >
                            <Grid size={16} /> Tạo sơ đồ ghế tự động ngay
                        </button>
                    </div>
                ) : (
                    <div>
                        {/* Map screen projection */}
                        <div className="w-full max-w-xl mx-auto mb-16 text-center relative">
                            <div className="w-full h-2 bg-linear-to-r from-red-600/10 via-[#e50914] to-red-600/10 rounded-full shadow-[0_0_25px_rgba(229,9,20,0.6)] blur-[0.5px]" />
                            <div className="text-gray-400 text-[10px] tracking-[0.4em] uppercase mt-3 font-bold">MÀN HÌNH CHIẾU PHIM</div>
                        </div>

                        {/* Legend */}
                        <div className="flex flex-wrap items-center justify-center gap-6 mb-12 text-sm">
                            <div className="flex items-center gap-2">
                                <div className="w-5 h-5 rounded bg-slate-700 border border-slate-600/30" />
                                <span className="text-gray-300">Ghế Thường</span>
                            </div>
                            <div className="flex items-center gap-2">
                                <div className="w-5 h-5 rounded bg-amber-600" />
                                <span className="text-gray-300">Ghế VIP</span>
                            </div>
                            <div className="flex items-center gap-2">
                                <div className="w-5 h-5 rounded bg-pink-600" />
                                <span className="text-gray-300">Ghế Sweetbox</span>
                            </div>
                            <div className="flex items-center gap-2">
                                <div className="w-5 h-5 rounded bg-slate-700 opacity-30 border border-dashed border-white/20" />
                                <span className="text-gray-300">Tạm Khóa (Inactive)</span>
                            </div>
                        </div>

                        {/* Seat Grid Map */}
                        <div className="flex flex-col gap-3 items-center overflow-x-auto pb-6 custom-scrollbar">
                            {sortedKeys.map(row => {
                                const rowSeats = grouped[row];
                                return (
                                    <div key={row} className="flex items-center gap-3 min-w-max">
                                        {/* Row Label Left */}
                                        <div className="w-8 text-center text-gray-500 font-bold text-base select-none">{row}</div>
                                        
                                        {/* Seats */}
                                        <div className="flex gap-2">
                                            {rowSeats.map(seat => {
                                                const colors = SEAT_TYPE_COLORS[seat.seatType] || SEAT_TYPE_COLORS.STANDARD;
                                                const isActive = seat.isActive;
                                                return (
                                                    <button
                                                        key={seat.id}
                                                        onClick={() => handleSeatClick(seat)}
                                                        className={`w-9 h-9 rounded flex items-center justify-center text-xs font-bold transition-all duration-200 select-none cursor-pointer hover:scale-115 hover:shadow-[0_0_12px_rgba(255,255,255,0.2)] ${colors.bg} ${colors.text} ${colors.border} ${
                                                            !isActive ? 'opacity-30 line-through border-dashed border-red-500/50' : ''
                                                        }`}
                                                        title={`${colors.label} - ${seat.row}${seat.seatNumber} (${isActive ? 'Đang hoạt động' : 'Đang tạm khóa'})`}
                                                    >
                                                        {seat.seatNumber}
                                                    </button>
                                                );
                                            })}
                                        </div>

                                        {/* Row Label Right */}
                                        <div className="w-8 text-center text-gray-500 font-bold text-base select-none">{row}</div>
                                    </div>
                                );
                            })}
                        </div>
                    </div>
                )}
            </div>

            {/* Modal: Single Edit Seat */}
            {isEditModalOpen && activeSeat && createPortal(
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md mx-4 p-6">
                        <div className="flex items-center justify-between mb-6 border-b border-dark-100 pb-4">
                            <h3 className="text-xl font-bold text-white flex items-center gap-2">
                                <Settings className="text-yellow-500" size={20} />
                                Cấu hình ghế {activeSeat.row}{activeSeat.seatNumber}
                            </h3>
                            <button
                                onClick={() => setIsEditModalOpen(false)}
                                className="text-gray-400 hover:text-white cursor-pointer"
                            >
                                <X size={20} />
                            </button>
                        </div>

                        <form onSubmit={handleUpdateSeat} className="space-y-5">
                            <div>
                                <label className="block text-gray-300 font-medium mb-2">Loại ghế</label>
                                <select
                                    value={seatForm.seatType}
                                    onChange={(e) => setSeatForm({ ...seatForm, seatType: e.target.value as typeof seatForm.seatType })}
                                    className="w-full bg-white border border-gray-300 rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-red-500"
                                >
                                    <option value="STANDARD">Ghế Thường (STANDARD)</option>
                                    <option value="VIP">Ghế VIP (VIP)</option>
                                    <option value="COUPLE">Ghế đôi (COUPLE)</option>
                                </select>
                            </div>

                            <div className="flex items-center justify-between py-2">
                                <span className="text-gray-300 font-medium">Trạng thái hoạt động</span>
                                <label className="relative inline-flex items-center cursor-pointer select-none">
                                    <input
                                        type="checkbox"
                                        checked={seatForm.isActive}
                                        onChange={(e) => setSeatForm({ ...seatForm, isActive: e.target.checked })}
                                        className="sr-only peer"
                                    />
                                    <div className="w-11 h-6 bg-gray-700 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-green-600" />
                                </label>
                            </div>

                            <div className="flex gap-3 pt-4 border-t border-dark-100">
                                <button
                                    type="button"
                                    onClick={() => setDeleteConfirmId(activeSeat.id)}
                                    className="px-4 py-2.5 bg-red-900/30 hover:bg-red-800/50 text-red-400 rounded-lg border border-red-500/20 font-semibold flex items-center gap-1.5 transition-colors cursor-pointer"
                                >
                                    <Trash2 size={16} /> Xóa
                                </button>
                                <div className="flex-1 flex gap-2 justify-end">
                                    <button
                                        type="button"
                                        onClick={() => setIsEditModalOpen(false)}
                                        className="bg-dark-200 hover:bg-dark-100 text-white px-5 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm"
                                    >
                                        Hủy
                                    </button>
                                    <button
                                        type="submit"
                                        className="bg-[#e50914] hover:bg-red-700 text-white px-5 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm"
                                    >
                                        Lưu lại
                                    </button>
                                </div>
                            </div>
                        </form>
                    </div>
                </div>,
                document.body
            )}

            {/* Modal: Add Seat Manually */}
            {isAddModalOpen && createPortal(
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md mx-4 p-6">
                        <div className="flex items-center justify-between mb-6 border-b border-dark-100 pb-4">
                            <h3 className="text-xl font-bold text-white flex items-center gap-2">
                                <Plus className="text-red-500" size={20} />
                                Thêm ghế thủ công
                            </h3>
                            <button
                                onClick={() => setIsAddModalOpen(false)}
                                className="text-gray-400 hover:text-white cursor-pointer"
                            >
                                <X size={20} />
                            </button>
                        </div>

                        <form onSubmit={handleCreateSeat} className="space-y-5">
                            <div className="grid grid-cols-2 gap-4">
                                <div>
                                    <label className="block text-gray-300 font-medium mb-2">Hàng (Row)</label>
                                    <input
                                        type="text"
                                        maxLength={2}
                                        value={seatForm.row}
                                        onChange={(e) => setSeatForm({ ...seatForm, row: e.target.value.toUpperCase() })}
                                        className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-red-500"
                                        placeholder="VD: A, B..."
                                        required
                                    />
                                </div>
                                <div>
                                    <label className="block text-gray-300 font-medium mb-2">Số ghế (Seat No)</label>
                                    <input
                                        type="number"
                                        min={1}
                                        max={50}
                                        value={seatForm.seatNumber}
                                        onChange={(e) => setSeatForm({ ...seatForm, seatNumber: parseInt(e.target.value) || 1 })}
                                        className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-red-500"
                                        required
                                    />
                                </div>
                            </div>

                            <div>
                                <label className="block text-gray-300 font-medium mb-2">Loại ghế</label>
                                <select
                                    value={seatForm.seatType}
                                    onChange={(e) => setSeatForm({ ...seatForm, seatType: e.target.value as typeof seatForm.seatType })}
                                    className="w-full bg-white border border-gray-300 rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-red-500"
                                >
                                    <option value="STANDARD">Ghế Thường (STANDARD)</option>
                                    <option value="VIP">Ghế VIP (VIP)</option>
                                    <option value="COUPLE">Ghế đôi (COUPLE)</option>
                                </select>
                            </div>

                            <div className="flex gap-3 pt-6 border-t border-dark-100 justify-end">
                                <button
                                    type="button"
                                    onClick={() => setIsAddModalOpen(false)}
                                    className="bg-dark-200 hover:bg-dark-100 text-white px-5 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm"
                                >
                                    Hủy
                                </button>
                                <button
                                    type="submit"
                                    className="bg-[#e50914] hover:bg-red-700 text-white px-5 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm"
                                >
                                    Tạo ghế
                                </button>
                            </div>
                        </form>
                    </div>
                </div>,
                document.body
            )}

            {/* Modal: Batch Generate Layout */}
            {isBatchModalOpen && createPortal(
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-lg mx-4 p-6">
                        <div className="flex items-center justify-between mb-6 border-b border-dark-100 pb-4">
                            <h3 className="text-xl font-bold text-white flex items-center gap-2">
                                <Grid className="text-[#e50914]" size={20} />
                                Tạo sơ đồ ghế tự động
                            </h3>
                            <button
                                onClick={() => setIsBatchModalOpen(false)}
                                className="text-gray-400 hover:text-white cursor-pointer"
                            >
                                <X size={20} />
                            </button>
                        </div>

                        <div className="space-y-4">
                            <div className="grid grid-cols-2 gap-4">
                                <div>
                                    <label className="block text-gray-300 font-medium mb-1.5 text-sm">Số hàng ghế</label>
                                    <input
                                        type="number"
                                        min={1}
                                        max={20}
                                        value={batchForm.rowsCount}
                                        onChange={(e) => setBatchForm({ ...batchForm, rowsCount: parseInt(e.target.value) || 8 })}
                                        className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-red-500"
                                    />
                                    <span className="text-gray-500 text-xs mt-1 block">Tạo từ hàng A đến {String.fromCharCode(64 + batchForm.rowsCount)}</span>
                                </div>
                                <div>
                                    <label className="block text-gray-300 font-medium mb-1.5 text-sm">Số ghế mỗi hàng</label>
                                    <input
                                        type="number"
                                        min={1}
                                        max={30}
                                        value={batchForm.seatsPerRow}
                                        onChange={(e) => setBatchForm({ ...batchForm, seatsPerRow: parseInt(e.target.value) || 12 })}
                                        className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2 text-white focus:outline-none focus:border-red-500"
                                    />
                                    <span className="text-gray-500 text-xs mt-1 block">Tạo {batchForm.seatsPerRow} ghế một hàng</span>
                                </div>
                            </div>

                            <div className="bg-dark-200/50 p-4 rounded-lg space-y-3 border border-dark-100">
                                <h4 className="text-white font-bold text-xs uppercase tracking-wider text-gray-400">Quy tắc loại ghế:</h4>
                                
                                <div className="grid grid-cols-2 gap-3">
                                    <div>
                                        <label className="block text-gray-400 text-xs mb-1.5">Bắt đầu hàng VIP</label>
                                        <input
                                            type="text"
                                            maxLength={1}
                                            value={batchForm.vipStartRow}
                                            onChange={(e) => setBatchForm({ ...batchForm, vipStartRow: e.target.value.toUpperCase() })}
                                            className="w-full bg-dark-200 border border-dark-100 rounded-lg px-3 py-1.5 text-white focus:outline-none focus:border-red-500 text-center"
                                        />
                                    </div>
                                    <div>
                                        <label className="block text-gray-400 text-xs mb-1.5">Kết thúc hàng VIP</label>
                                        <input
                                            type="text"
                                            maxLength={1}
                                            value={batchForm.vipEndRow}
                                            onChange={(e) => setBatchForm({ ...batchForm, vipEndRow: e.target.value.toUpperCase() })}
                                            className="w-full bg-dark-200 border border-dark-100 rounded-lg px-3 py-1.5 text-white focus:outline-none focus:border-red-500 text-center"
                                        />
                                    </div>
                                </div>

                                <div>
                                    <label className="block text-gray-400 text-xs mb-1.5 font-medium">Hàng Sweetbox (Ghế đôi - thông thường hàng cuối)</label>
                                    <input
                                        type="text"
                                        maxLength={1}
                                        value={batchForm.sweetboxRow}
                                        onChange={(e) => setBatchForm({ ...batchForm, sweetboxRow: e.target.value.toUpperCase() })}
                                        className="w-full bg-dark-200 border border-dark-100 rounded-lg px-3 py-1.5 text-white focus:outline-none focus:border-red-500 text-center max-w-[120px]"
                                    />
                                </div>
                            </div>
                            
                            <div className="bg-red-500/10 border border-red-500/20 rounded-lg p-3 text-red-400 text-xs flex gap-2">
                                <AlertTriangle size={18} className="shrink-0" />
                                <span>
                                    <strong>Cảnh báo:</strong> Quá trình này sẽ sinh ra khoảng <strong>{batchForm.rowsCount * batchForm.seatsPerRow}</strong> ghế.
                                    Nếu ghế đã tồn tại trên hệ thống, nó sẽ được bỏ qua và không tạo đè.
                                </span>
                            </div>
                        </div>

                        <div className="flex gap-3 pt-6 border-t border-dark-100 justify-end">
                            <button
                                type="button"
                                onClick={() => setIsBatchModalOpen(false)}
                                className="bg-dark-200 hover:bg-dark-100 text-white px-5 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm"
                            >
                                Hủy
                            </button>
                            <button
                                onClick={handleBatchGenerate}
                                className="bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm flex items-center gap-1.5"
                            >
                                <Play size={14} /> Bắt đầu tạo
                            </button>
                        </div>
                    </div>
                </div>,
                document.body
            )}

            {/* Modal: Batch Progress Loader */}
            {batchProgress.active && createPortal(
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-95">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-sm mx-4 p-8 text-center space-y-6">
                        <div className="w-16 h-16 border-4 border-[#e50914] border-t-transparent rounded-full animate-spin mx-auto" />
                        
                        <div className="space-y-2">
                            <h3 className="text-lg font-bold text-white">Đang khởi tạo sơ đồ ghế...</h3>
                            <p className="text-gray-400 text-sm">Vui lòng không đóng cửa sổ hoặc tải lại trang</p>
                        </div>

                        <div className="w-full bg-dark-200 h-2.5 rounded-full overflow-hidden">
                            <div 
                                className="bg-gradient-to-r from-red-600 to-pink-500 h-full rounded-full transition-all duration-300"
                                style={{ width: `${(batchProgress.current / batchProgress.total) * 100}%` }}
                            />
                        </div>

                        <div className="text-gray-300 font-mono text-sm">
                            {batchProgress.current} / {batchProgress.total} Ghế ({Math.round((batchProgress.current / batchProgress.total) * 100)}%)
                        </div>
                    </div>
                </div>,
                document.body
            )}

            {/* Modal: Delete Seat Confirm */}
            {deleteConfirmId !== null && createPortal(
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-sm mx-4 p-6">
                        <div className="flex items-center gap-3 mb-4">
                            <AlertTriangle className="text-red-500" size={24} />
                            <h3 className="text-lg font-bold text-white">Xác nhận xóa ghế</h3>
                        </div>
                        <p className="text-gray-300 text-sm mb-6">
                            Bạn có chắc chắn muốn xóa ghế này khỏi phòng chiếu? Hành động này không thể hoàn tác.
                        </p>
                        <div className="flex gap-3 justify-end">
                            <button
                                onClick={() => setDeleteConfirmId(null)}
                                className="bg-dark-200 hover:bg-dark-100 text-white px-5 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm"
                            >
                                Hủy
                            </button>
                            <button
                                onClick={() => handleDeleteSeat(deleteConfirmId)}
                                className="bg-red-600 hover:bg-red-700 text-white px-5 py-2.5 rounded-lg font-semibold transition-all cursor-pointer text-sm"
                            >
                                Xóa
                            </button>
                        </div>
                    </div>
                </div>,
                document.body
            )}
        </div>
    );
};

export default SeatsPage;
