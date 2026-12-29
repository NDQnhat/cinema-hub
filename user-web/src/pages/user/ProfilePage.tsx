import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { User } from 'lucide-react';
import useAuthStore from '../../stores/authStore';
import useUIStore from '../../stores/uiStore';
import authService from '../../services/authService';
import Input from '../../components/common/Input';
import Button from '../../components/common/Button';
import { extractError } from '../../utils/cn';

const ProfilePage: React.FC = () => {
  const navigate = useNavigate();
  const { user, setUser, clearAuth } = useAuthStore();
  const { showSuccess, showError } = useUIStore();
  const [form, setForm] = useState({
    fullName: user?.fullName || '',
    phone: user?.phone || '',
    email: user?.email || '',
  });
  const [loading, setLoading] = useState(false);
  const [pwForm, setPwForm] = useState({ oldPassword: '', newPassword: '', confirmPassword: '' });
  const [pwLoading, setPwLoading] = useState(false);
  const [pwError, setPwError] = useState('');

  const set = (field: string) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => ({ ...f, [field]: e.target.value }));

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmedName = form.fullName.trim();
    if (!trimmedName) {
      showError('Họ và tên không được để trống');
      return;
    }
    setLoading(true);
    try {
      const updated = await authService.updateProfile({
        fullName: trimmedName,
        phone: form.phone.trim(),
      });
      setUser(updated);
      showSuccess('Cập nhật thông tin thành công');
    } catch (err) {
      showError(extractError(err));
    } finally {
      setLoading(false);
    }
  };

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setPwError('');
    if (!pwForm.oldPassword) { setPwError('Vui lòng nhập mật khẩu cũ'); return; }
    if (pwForm.newPassword.length < 8) { setPwError('Mật khẩu mới phải có ít nhất 8 ký tự'); return; }
    if (pwForm.newPassword !== pwForm.confirmPassword) { setPwError('Mật khẩu không khớp'); return; }
    setPwLoading(true);
    try {
      // POST /auth/change-password (proposed endpoint)
      const { default: axiosClient } = await import('../../api/axiosClient');
      await axiosClient.post('/auth/change-password', {
        old_password: pwForm.oldPassword,
        new_password: pwForm.newPassword,
      });
      showSuccess('Đổi mật khẩu thành công. Vui lòng đăng nhập lại!');
      setPwForm({ oldPassword: '', newPassword: '', confirmPassword: '' });
      const [{ default: useBookingStore }, { default: usePaymentStore }] = await Promise.all([
        import('../../stores/bookingStore'),
        import('../../stores/paymentStore'),
      ]);
      useBookingStore.getState().resetBooking();
      usePaymentStore.getState().resetPayment();
      clearAuth();
      navigate('/login', { replace: true });
    } catch (err) {
      showError(extractError(err));
    } finally {
      setPwLoading(false);
    }
  };

  const avatar = user?.fullName?.charAt(0).toUpperCase() || 'U';

  return (
    <div className="max-w-2xl mx-auto px-4 sm:px-6 py-8">
      <h1 className="text-3xl font-bold text-white mb-8 inline-flex items-center gap-3"><User size={30} className="text-primary-400" aria-hidden="true" />Tài khoản của tôi</h1>

      {/* Avatar */}
      <div className="flex items-center gap-5 mb-8">
        <div className="w-20 h-20 rounded-full bg-gradient-to-br from-primary-500 to-primary-700 flex items-center justify-center text-3xl font-black text-white shadow-lg">
          {avatar}
        </div>
        <div>
          <p className="text-white font-bold text-xl">{user?.fullName}</p>
          <p className="text-dark-400 text-sm">{user?.email}</p>
          <span className="text-xs px-2 py-0.5 rounded-full bg-primary-600/20 text-primary-400 border border-primary-500/30 mt-1 inline-block">
            {user?.role === 'ADMIN' ? 'Quản trị viên' : user?.role === 'STAFF' ? 'Nhân viên' : 'Thành viên'}
          </span>
        </div>
      </div>

      {/* Edit profile */}
      <div className="glass-card p-6 mb-6">
        <h2 className="text-white font-bold text-lg mb-5">Thông tin cá nhân</h2>
        <form onSubmit={handleSave} className="space-y-4" id="profile-form">
          <Input label="Họ và tên" id="profile-name" value={form.fullName} onChange={set('fullName')} placeholder="Nguyễn Văn A" />
          <Input label="Email" id="profile-email" value={form.email} disabled className="opacity-60" />
          <Input label="Số điện thoại" id="profile-phone" value={form.phone} onChange={set('phone')} placeholder="0901234567" type="tel" />
          <Button type="submit" variant="primary" loading={loading} size="md">
            Lưu thay đổi
          </Button>
        </form>
      </div>

      {/* Change password */}
      <div className="glass-card p-6">
        <h2 className="text-white font-bold text-lg mb-5">Đổi mật khẩu</h2>
        <form onSubmit={handleChangePassword} className="space-y-4" id="change-password-form">
          <Input label="Mật khẩu hiện tại" id="old-password" type="password" value={pwForm.oldPassword} onChange={(e) => setPwForm((f) => ({ ...f, oldPassword: e.target.value }))} placeholder="••••••••" />
          <Input label="Mật khẩu mới" id="new-password" type="password" value={pwForm.newPassword} onChange={(e) => setPwForm((f) => ({ ...f, newPassword: e.target.value }))} placeholder="Tối thiểu 8 ký tự" />
          <Input label="Xác nhận mật khẩu mới" id="confirm-password" type="password" value={pwForm.confirmPassword} onChange={(e) => setPwForm((f) => ({ ...f, confirmPassword: e.target.value }))} placeholder="Nhập lại mật khẩu mới" />
          {pwError && <p className="text-red-400 text-sm">{pwError}</p>}
          <Button type="submit" variant="secondary" loading={pwLoading} size="md">
            Đổi mật khẩu
          </Button>
        </form>
      </div>
    </div>
  );
};

export default ProfilePage;
