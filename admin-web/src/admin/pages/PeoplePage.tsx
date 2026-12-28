import { useCallback, useEffect, useMemo, useState } from 'react';
import { AlertTriangle, Edit, Plus, Search, Trash2, UserCircle, X } from 'lucide-react';
import { message } from 'antd';
import { AdminApis } from '../apis';

interface Person {
  id: number;
  name: string;
  fullName?: string;
  avatarUrl?: string;
  bio?: string;
  movieCount?: number;
}

interface PersonFormData {
  fullName: string;
  avatarUrl: string;
  bio: string;
}

type PersonKind = 'actors' | 'directors';

type ApiError = {
  response?: {
    data?: {
      message?: string;
      errors?: string[];
    };
  };
};

const defaultFormData: PersonFormData = {
  fullName: '',
  avatarUrl: '',
  bio: '',
};

const getApiErrorMessage = (error: unknown, fallback: string) => {
  const data = (error as ApiError).response?.data;
  return data?.errors?.join(', ') || data?.message || fallback;
};

const PersonManagementPage = ({
  kind,
  title,
  addLabel,
  searchPlaceholder,
  emptyText,
}: {
  kind: PersonKind;
  title: string;
  addLabel: string;
  searchPlaceholder: string;
  emptyText: string;
}) => {
  const [items, setItems] = useState<Person[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<Person | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Person | null>(null);
  const [formData, setFormData] = useState<PersonFormData>(defaultFormData);

  const api = kind === 'actors' ? AdminApis.actors : AdminApis.directors;
  const supportsBio = kind === 'actors';

  const filteredItems = useMemo(() => {
    const keyword = searchQuery.trim().toLowerCase();
    if (!keyword) return items;
    return items.filter((item) => (item.fullName || item.name || '').toLowerCase().includes(keyword));
  }, [items, searchQuery]);

  const fetchItems = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.getAll();
      setItems(data);
    } catch (error) {
      message.error(getApiErrorMessage(error, `Khong the tai danh sach ${title.toLowerCase()}`));
      setItems([]);
    } finally {
      setLoading(false);
    }
  }, [api, title]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void fetchItems();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [kind, fetchItems]);

  const openCreateModal = () => {
    setEditingItem(null);
    setFormData(defaultFormData);
    setModalOpen(true);
  };

  const openEditModal = (item: Person) => {
    setEditingItem(item);
    setFormData({
      fullName: item.fullName || item.name || '',
      avatarUrl: item.avatarUrl || '',
      bio: item.bio || '',
    });
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditingItem(null);
    setFormData(defaultFormData);
  };

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    const fullName = formData.fullName.trim();
    if (!fullName) {
      message.warning('fullName is required');
      return;
    }

    const payload = {
      fullName,
      avatarUrl: formData.avatarUrl.trim() || undefined,
      ...(supportsBio ? { bio: formData.bio.trim() || undefined } : {}),
    };

    try {
      if (editingItem) {
        await api.update(editingItem.id, payload);
        message.success('Cap nhat thanh cong');
      } else {
        await api.create(payload);
        message.success('Tao moi thanh cong');
      }
      closeModal();
      await fetchItems();
    } catch (error) {
      message.error(getApiErrorMessage(error, 'Khong the luu thong tin'));
    }
  };

  const handleDelete = async () => {
    if (!deleteTarget) return;

    try {
      await api.delete(deleteTarget.id);
      message.success('Xoa thanh cong');
      setDeleteTarget(null);
      await fetchItems();
    } catch (error) {
      message.error(getApiErrorMessage(error, 'Khong the xoa ban ghi'));
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white">{title}</h1>
          <p className="mt-1 text-sm text-gray-400">Quan ly danh sach su dung khi tao va cap nhat phim</p>
        </div>
        <button
          onClick={openCreateModal}
          className="flex items-center gap-2 rounded-lg bg-[#e50914] px-6 py-2.5 font-semibold text-white shadow-lg shadow-red-900/30 transition-all hover:bg-red-700"
        >
          <Plus size={18} />
          {addLabel}
        </button>
      </div>

      <div className="relative max-w-md">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={18} />
        <input
          type="text"
          placeholder={searchPlaceholder}
          value={searchQuery}
          onChange={(event) => setSearchQuery(event.target.value)}
          className="w-full rounded-lg border border-dark-100 bg-dark-300 py-2.5 pl-10 pr-4 text-white placeholder-gray-500 focus:border-primary focus:outline-none"
        />
      </div>

      <div className="overflow-hidden rounded-lg border border-dark-100 bg-dark-300">
        {loading ? (
          <div className="p-6 text-center text-gray-400">Dang tai du lieu...</div>
        ) : filteredItems.length === 0 ? (
          <div className="p-6 text-center text-gray-400">{emptyText}</div>
        ) : (
          <table className="w-full">
            <thead className="border-b border-dark-100 bg-dark-200">
              <tr>
                <th className="px-6 py-4 text-left text-sm font-semibold text-gray-400">Ho ten</th>
                <th className="px-6 py-4 text-left text-sm font-semibold text-gray-400">Avatar</th>
                {supportsBio && <th className="px-6 py-4 text-left text-sm font-semibold text-gray-400">Tieu su</th>}
                <th className="px-6 py-4 text-left text-sm font-semibold text-gray-400">So phim</th>
                <th className="px-6 py-4 text-center text-sm font-semibold text-gray-400">Thao tac</th>
              </tr>
            </thead>
            <tbody>
              {filteredItems.map((item) => (
                <tr key={item.id} className="border-b border-dark-100 transition-colors hover:bg-dark-200/50">
                  <td className="px-6 py-4 font-medium text-white">{item.fullName || item.name}</td>
                  <td className="px-6 py-4">
                    {item.avatarUrl ? (
                      <img src={item.avatarUrl} alt={item.fullName || item.name} className="h-12 w-12 rounded-full object-cover" />
                    ) : (
                      <div className="flex h-12 w-12 items-center justify-center rounded-full bg-dark-100 text-gray-400">
                        <UserCircle size={24} />
                      </div>
                    )}
                  </td>
                  {supportsBio && <td className="max-w-md px-6 py-4 text-sm text-gray-300">{item.bio || '-'}</td>}
                  <td className="px-6 py-4 text-gray-300">{item.movieCount || 0}</td>
                  <td className="px-6 py-4">
                    <div className="flex items-center justify-center gap-2">
                      <button onClick={() => openEditModal(item)} className="rounded-lg p-2 text-yellow-500 transition-colors hover:bg-dark-100" title="Sua">
                        <Edit size={16} />
                      </button>
                      <button onClick={() => setDeleteTarget(item)} className="rounded-lg p-2 text-red-500 transition-colors hover:bg-dark-100" title="Xoa">
                        <Trash2 size={16} />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {modalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115]/90 p-4">
          <div className="w-full max-w-2xl rounded-lg border border-dark-100 bg-gray-800">
            <div className="flex items-center justify-between border-b border-dark-100 p-6">
              <h2 className="text-xl font-bold text-white">{editingItem ? 'Sua thong tin' : addLabel}</h2>
              <button onClick={closeModal} className="rounded-lg p-2 text-gray-400 transition-colors hover:bg-dark-200 hover:text-white">
                <X size={20} />
              </button>
            </div>
            <form onSubmit={handleSubmit} className="space-y-4 p-6">
              <FormInput
                label="Ho ten"
                value={formData.fullName}
                required
                onChange={(value) => setFormData((prev) => ({ ...prev, fullName: value }))}
              />
              <FormInput
                label="Avatar URL"
                value={formData.avatarUrl}
                onChange={(value) => setFormData((prev) => ({ ...prev, avatarUrl: value }))}
              />
              {supportsBio && (
                <div>
                  <label className="mb-2 block font-medium text-white">Tieu su</label>
                  <textarea
                    value={formData.bio}
                    onChange={(event) => setFormData((prev) => ({ ...prev, bio: event.target.value }))}
                    rows={4}
                    className="w-full resize-none rounded-lg border border-dark-100 bg-dark-200 px-4 py-2.5 text-white focus:border-[#e50914] focus:outline-none"
                  />
                </div>
              )}
              <div className="flex gap-4 border-t border-dark-100 pt-4">
                <button type="button" onClick={closeModal} className="flex-1 rounded-lg bg-dark-200 px-6 py-2.5 font-semibold text-white transition-all hover:bg-dark-100">
                  Huy
                </button>
                <button type="submit" className="flex-1 rounded-lg bg-[#e50914] px-6 py-2.5 font-semibold text-white transition-all hover:bg-red-700">
                  {editingItem ? 'Cap nhat' : 'Tao moi'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {deleteTarget && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115]/90 p-4">
          <div className="w-full max-w-md rounded-lg border border-dark-100 bg-gray-800 p-6">
            <div className="mb-4 flex items-center gap-3">
              <AlertTriangle className="text-red-500" size={24} />
              <h3 className="text-xl font-bold text-white">Xac nhan xoa</h3>
            </div>
            <p className="mb-6 text-gray-300">
              Ban co chac chan muon xoa "{deleteTarget.fullName || deleteTarget.name}"?
            </p>
            {(deleteTarget.movieCount || 0) > 0 && (
              <p className="mb-6 rounded-lg border border-yellow-500/30 bg-yellow-500/10 px-4 py-3 text-sm text-yellow-200">
                Ban ghi nay dang duoc gan voi {deleteTarget.movieCount} phim, backend se chan thao tac xoa.
              </p>
            )}
            <div className="flex gap-4">
              <button onClick={() => setDeleteTarget(null)} className="flex-1 rounded-lg bg-dark-200 px-6 py-2.5 font-semibold text-white transition-all hover:bg-dark-100">
                Huy
              </button>
              <button onClick={handleDelete} className="flex-1 rounded-lg bg-red-600 px-6 py-2.5 font-semibold text-white transition-all hover:bg-red-700">
                Xoa
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

const FormInput = ({
  label,
  value,
  onChange,
  required = false,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  required?: boolean;
}) => (
  <div>
    <label className="mb-2 block font-medium text-white">
      {label} {required && <span className="text-red-500">*</span>}
    </label>
    <input
      value={value}
      required={required}
      onChange={(event) => onChange(event.target.value)}
      className="w-full rounded-lg border border-dark-100 bg-dark-200 px-4 py-2.5 text-white focus:border-[#e50914] focus:outline-none"
    />
  </div>
);

export const ActorsPage = () => (
  <PersonManagementPage
    kind="actors"
    title="Quan ly dien vien"
    addLabel="Them dien vien"
    searchPlaceholder="Tim kiem dien vien..."
    emptyText="Khong tim thay dien vien nao"
  />
);

export const DirectorsPage = () => (
  <PersonManagementPage
    kind="directors"
    title="Quan ly dao dien"
    addLabel="Them dao dien"
    searchPlaceholder="Tim kiem dao dien..."
    emptyText="Khong tim thay dao dien nao"
  />
);
