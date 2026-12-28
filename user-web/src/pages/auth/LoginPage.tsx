import React, { useState } from 'react';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import { Eye, EyeOff } from 'lucide-react';
import useAuthStore from '../../stores/authStore';
import useUIStore from '../../stores/uiStore';
import authService from '../../services/authService';
import { extractError, extractFieldErrors } from '../../utils/cn';
import Input from '../../components/common/Input';
import Button from '../../components/common/Button';
import GoogleLoginButton from '../../components/auth/GoogleLoginButton';

const LoginPage: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const { setAuth } = useAuthStore();
  const { showSuccess, showError } = useUIStore();

  const rawFrom = (location.state as { from?: { pathname?: string; search?: string; hash?: string } })?.from;
  const candidate = rawFrom?.pathname
    ? `${rawFrom.pathname}${rawFrom.search || ''}${rawFrom.hash || ''}`
    : '/';
  const from = candidate.startsWith('/') && !candidate.startsWith('//') && !candidate.startsWith('/\\') ? candidate : '/';

  const [form, setForm] = useState({ email: '', password: '' });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);

  const validate = () => {
    const errs: Record<string, string> = {};
    if (!form.email.trim()) errs.email = 'Vui lòng nhập email';
    else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) errs.email = 'Email không hợp lệ';
    if (!form.password) errs.password = 'Vui lòng nhập mật khẩu';
    return errs;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const errs = validate();
    if (Object.keys(errs).length) { setErrors(errs); return; }
    setErrors({});
    setLoading(true);
    try {
      const res = await authService.login({ email: form.email, password: form.password });
      setAuth(res.user, res.accessToken);
      showSuccess('Đăng nhập thành công!');
      navigate(from, { replace: true });
    } catch (err) {
      const backendFieldErrors = extractFieldErrors(err);
      if (Object.keys(backendFieldErrors).length) {
        setErrors(backendFieldErrors);
      }
      showError(extractError(err));
    } finally {
      setLoading(false);
    }
  };

  const handleGoogleLogin = async (idToken: string) => {
    setLoading(true);
    try {
      const res = await authService.loginWithGoogle(idToken);
      setAuth(res.user, res.accessToken);
      showSuccess('Đăng nhập Google thành công!');
      navigate(from, { replace: true });
    } catch (err) {
      showError(extractError(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="animate-fade-in">
      <div className="text-center mb-8">
        <h1 className="text-3xl font-bold text-white mb-2">Đăng nhập</h1>
        <p className="text-dark-400">Chào mừng bạn trở lại Cinema Hub</p>
      </div>

      <div className="glass-card p-8">
        <form onSubmit={handleSubmit} className="space-y-5" noValidate id="login-form">
          <Input
            label="Email"
            type="email"
            id="login-email"
            value={form.email}
            onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
            error={errors.email}
            placeholder="you@example.com"
            autoComplete="email"
            required
          />
          <Input
            label="Mật khẩu"
            type={showPassword ? 'text' : 'password'}
            id="login-password"
            value={form.password}
            onChange={(e) => setForm((f) => ({ ...f, password: e.target.value }))}
            error={errors.password}
            placeholder="••••••••"
            autoComplete="current-password"
            required
            rightIcon={
              <button type="button" onClick={() => setShowPassword(!showPassword)} className="hover:text-white transition-colors">
                {showPassword ? (
                  <EyeOff size={16} aria-hidden="true" />
                ) : (
                  <Eye size={16} aria-hidden="true" />
                )}
              </button>
            }
          />

          <div className="flex justify-end">
            <Link to="/forgot-password" className="text-xs text-primary-400 hover:text-primary-300 font-medium">
              Quên mật khẩu?
            </Link>
          </div>

          <Button type="submit" variant="primary" fullWidth loading={loading} size="lg">
            Đăng nhập
          </Button>
        </form>

        <div className="my-5 flex items-center gap-3">
          <div className="h-px flex-1 bg-white/10" />
          <span className="text-xs uppercase tracking-wider text-dark-400">Hoặc</span>
          <div className="h-px flex-1 bg-white/10" />
        </div>

        <GoogleLoginButton onCredential={handleGoogleLogin} text="signin_with" disabled={loading} />

        <p className="text-center text-dark-400 text-sm mt-6">
          Chưa có tài khoản?{' '}
          <Link to="/register" className="text-primary-400 hover:text-primary-300 font-semibold">
            Đăng ký ngay
          </Link>
        </p>
      </div>
    </div>
  );
};

export default LoginPage;
