import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import useUIStore from '../../stores/uiStore';
import authService from '../../services/authService';
import { extractError, extractFieldErrors } from '../../utils/cn';
import Input from '../../components/common/Input';
import Button from '../../components/common/Button';

interface FormState {
  fullName: string;
  email: string;
  phone: string;
  password: string;
  confirmPassword: string;
}

const RegisterPage: React.FC = () => {
  const navigate = useNavigate();
  const { showSuccess, showError } = useUIStore();
  const [form, setForm] = useState<FormState>({
    fullName: '', email: '', phone: '', password: '', confirmPassword: '',
  });
  const [errors, setErrors] = useState<Partial<FormState>>({});
  const [loading, setLoading] = useState(false);

  const set = (field: keyof FormState) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => ({ ...f, [field]: e.target.value }));

  const validate = (): boolean => {
    const errs: Partial<FormState> = {};
    if (!form.fullName.trim()) errs.fullName = 'Vui lòng nhập họ tên';
    if (!form.email.trim()) errs.email = 'Vui lòng nhập email';
    else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) errs.email = 'Email không hợp lệ';
    if (!form.phone.trim()) errs.phone = 'Vui lòng nhập số điện thoại';
    else if (!/^(0|\+84)[0-9]{8,10}$/.test(form.phone.replace(/\s/g, ''))) errs.phone = 'Số điện thoại không hợp lệ';
    if (!form.password) errs.password = 'Vui lòng nhập mật khẩu';
    else if (form.password.length < 8) errs.password = 'Mật khẩu phải có ít nhất 8 ký tự';
    if (!form.confirmPassword) errs.confirmPassword = 'Vui lòng xác nhận mật khẩu';
    else if (form.password !== form.confirmPassword) errs.confirmPassword = 'Mật khẩu không khớp';
    setErrors(errs);
    return Object.keys(errs).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validate()) return;
    setLoading(true);
    try {
      await authService.register(form);
      showSuccess('Đăng ký thành công! Vui lòng đăng nhập.');
      navigate('/login');
    } catch (err) {
      const backendFieldErrors = extractFieldErrors(err) as Partial<FormState>;
      if (Object.keys(backendFieldErrors).length) {
        setErrors(backendFieldErrors);
      }
      showError(extractError(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="animate-fade-in">
      <div className="text-center mb-8">
        <h1 className="text-3xl font-bold text-white mb-2">Đăng ký</h1>
        <p className="text-dark-400">Tạo tài khoản Cinema Hub miễn phí</p>
      </div>

      <div className="glass-card p-8">
        <form onSubmit={handleSubmit} className="space-y-4" noValidate id="register-form">
          <Input label="Họ và tên" id="reg-name" value={form.fullName} onChange={set('fullName')} error={errors.fullName} placeholder="Nguyễn Văn A" required />
          <Input label="Email" type="email" id="reg-email" value={form.email} onChange={set('email')} error={errors.email} placeholder="you@example.com" required />
          <Input label="Số điện thoại" type="tel" id="reg-phone" value={form.phone} onChange={set('phone')} error={errors.phone} placeholder="0901234567" required />
          <Input label="Mật khẩu" type="password" id="reg-password" value={form.password} onChange={set('password')} error={errors.password} placeholder="Tối thiểu 8 ký tự" required />
          <Input label="Xác nhận mật khẩu" type="password" id="reg-confirm" value={form.confirmPassword} onChange={set('confirmPassword')} error={errors.confirmPassword} placeholder="Nhập lại mật khẩu" required />
          <Button type="submit" variant="primary" fullWidth loading={loading} size="lg" className="mt-2">
            Đăng ký
          </Button>
        </form>

        <p className="text-center text-dark-400 text-sm mt-6">
          Đã có tài khoản?{' '}
          <Link to="/login" className="text-primary-400 hover:text-primary-300 font-semibold">
            Đăng nhập
          </Link>
        </p>
      </div>
    </div>
  );
};

export default RegisterPage;
