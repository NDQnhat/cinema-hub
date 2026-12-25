import React, { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { ArrowLeft, MailCheck, RefreshCw } from 'lucide-react';
import useUIStore from '../../stores/uiStore';
import useAuthStore from '../../stores/authStore';
import authService from '../../services/authService';
import { extractError, extractFieldErrors } from '../../utils/cn';
import Input from '../../components/common/Input';
import Button from '../../components/common/Button';
import GoogleLoginButton from '../../components/auth/GoogleLoginButton';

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
  const { setAuth } = useAuthStore();
  const [step, setStep] = useState<'form' | 'otp'>('form');
  const [form, setForm] = useState<FormState>({
    fullName: '', email: '', phone: '', password: '', confirmPassword: '',
  });
  const [otp, setOtp] = useState('');
  const [otpError, setOtpError] = useState('');
  const [cooldown, setCooldown] = useState(0);
  const [errors, setErrors] = useState<Partial<FormState>>({});
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = window.setInterval(() => {
      setCooldown((prev) => (prev > 0 ? prev - 1 : 0));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [cooldown]);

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

  const handleSendOtp = async (e?: React.FormEvent) => {
    e?.preventDefault();
    if (!validate()) return;
    setLoading(true);
    setOtpError('');
    try {
      const res = await authService.sendRegisterOtp(form);
      showSuccess(res.message);
      setStep('otp');
      setCooldown(60);
    } catch (err) {
      const backendFieldErrors = extractFieldErrors(err) as Partial<FormState>;
      if (Object.keys(backendFieldErrors).length) {
        setErrors(backendFieldErrors);
      }
      const msg = extractError(err);
      setOtpError(msg);
      showError(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyOtp = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!/^[0-9]{6}$/.test(otp.trim())) {
      setOtpError('Vui lòng nhập đúng mã OTP gồm 6 chữ số');
      return;
    }
    setLoading(true);
    setOtpError('');
    try {
      await authService.verifyRegisterOtp({ ...form, otp: otp.trim() });
      showSuccess('Xác thực email & đăng ký thành công! Vui lòng đăng nhập.');
      navigate('/login');
    } catch (err) {
      const msg = extractError(err);
      setOtpError(msg);
      showError(msg);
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
      navigate('/', { replace: true });
    } catch (err) {
      showError(extractError(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="animate-fade-in">
      <div className="text-center mb-8">
        <h1 className="text-3xl font-bold text-white mb-2">
          {step === 'form' ? 'Đăng ký' : 'Xác thực Email'}
        </h1>
        <p className="text-dark-400">
          {step === 'form'
            ? 'Tạo tài khoản Cinema Hub miễn phí'
            : `Nhập mã OTP 6 chữ số đã gửi tới ${form.email}`}
        </p>
      </div>

      <div className="glass-card p-8">
        {step === 'form' ? (
          <>
            <form onSubmit={handleSendOtp} className="space-y-4" noValidate id="register-form">
              <Input label="Họ và tên" id="reg-name" value={form.fullName} onChange={set('fullName')} error={errors.fullName} placeholder="Nguyễn Văn A" required />
              <Input label="Email" type="email" id="reg-email" value={form.email} onChange={set('email')} error={errors.email} placeholder="you@example.com" required />
              <Input label="Số điện thoại" type="tel" id="reg-phone" value={form.phone} onChange={set('phone')} error={errors.phone} placeholder="0901234567" required />
              <Input label="Mật khẩu" type="password" id="reg-password" value={form.password} onChange={set('password')} error={errors.password} placeholder="Tối thiểu 8 ký tự" required />
              <Input label="Xác nhận mật khẩu" type="password" id="reg-confirm" value={form.confirmPassword} onChange={set('confirmPassword')} error={errors.confirmPassword} placeholder="Nhập lại mật khẩu" required />
              <Button type="submit" variant="primary" fullWidth loading={loading} size="lg" className="mt-2">
                Tiếp tục — Nhận mã OTP
              </Button>
            </form>

            <div className="my-5 flex items-center gap-3">
              <div className="h-px flex-1 bg-white/10" />
              <span className="text-xs uppercase tracking-wider text-dark-400">Hoặc</span>
              <div className="h-px flex-1 bg-white/10" />
            </div>

            <GoogleLoginButton onCredential={handleGoogleLogin} text="signup_with" disabled={loading} />
          </>
        ) : (
          <form onSubmit={handleVerifyOtp} className="space-y-5" id="register-otp-form">
            <div className="rounded-xl border border-primary-500/30 bg-primary-500/10 p-4 flex items-start gap-3">
              <MailCheck size={20} className="text-primary-400 shrink-0 mt-0.5" aria-hidden="true" />
              <p className="text-xs text-dark-200 leading-relaxed">
                Mã xác thực có hiệu lực trong <strong>5 phút</strong>. Lưu ý: nếu nhập sai quá <strong>5 lần</strong>, email sẽ bị tạm khóa xác thực trong <strong>15 phút</strong>.
              </p>
            </div>

            <Input
              label="Mã xác thực OTP (6 chữ số)"
              id="reg-otp"
              value={otp}
              onChange={(e) => setOtp(e.target.value.replace(/\D/g, '').slice(0, 6))}
              error={otpError}
              placeholder="••••••"
              inputMode="numeric"
              maxLength={6}
              className="text-center font-mono text-2xl tracking-[0.5em]"
              required
            />

            <Button type="submit" variant="primary" fullWidth loading={loading} size="lg">
              Xác thực & Hoàn tất đăng ký
            </Button>

            <div className="flex items-center justify-between text-sm pt-2">
              <button
                type="button"
                onClick={() => { setStep('form'); setOtp(''); setOtpError(''); }}
                className="text-dark-400 hover:text-white inline-flex items-center gap-1 transition-colors"
              >
                <ArrowLeft size={15} aria-hidden="true" /> Sửa thông tin
              </button>
              <button
                type="button"
                disabled={cooldown > 0 || loading}
                onClick={() => void handleSendOtp()}
                className="text-primary-400 hover:text-primary-300 disabled:text-dark-500 disabled:cursor-not-allowed inline-flex items-center gap-1 font-medium transition-colors"
              >
                <RefreshCw size={14} aria-hidden="true" />
                {cooldown > 0 ? `Gửi lại (${cooldown}s)` : 'Gửi lại OTP'}
              </button>
            </div>
          </form>
        )}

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
