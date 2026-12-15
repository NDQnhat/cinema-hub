import React, { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { ArrowLeft, KeyRound, MailCheck, RefreshCw } from 'lucide-react';
import authService from '../../services/authService';
import useUIStore from '../../stores/uiStore';
import { extractError } from '../../utils/cn';
import Input from '../../components/common/Input';
import Button from '../../components/common/Button';

const ForgotPasswordPage: React.FC = () => {
  const navigate = useNavigate();
  const { showSuccess, showError } = useUIStore();

  const [step, setStep] = useState<'email' | 'otp' | 'reset'>('email');
  const [email, setEmail] = useState('');
  const [otp, setOtp] = useState('');
  const [resetToken, setResetToken] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [cooldown, setCooldown] = useState(0);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = window.setInterval(() => {
      setCooldown((prev) => (prev > 0 ? prev - 1 : 0));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [cooldown]);

  const handleSendOtp = async (e?: React.FormEvent) => {
    e?.preventDefault();
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
      setErrorMsg('Vui lòng nhập email hợp lệ');
      return;
    }
    setLoading(true);
    setErrorMsg('');
    try {
      const res = await authService.forgotPassword(email.trim());
      showSuccess(res.message);
      setStep('otp');
      setCooldown(60);
    } catch (err) {
      const msg = extractError(err);
      setErrorMsg(msg);
      showError(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyOtp = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!/^[0-9]{6}$/.test(otp.trim())) {
      setErrorMsg('Vui lòng nhập mã OTP gồm 6 chữ số');
      return;
    }
    setLoading(true);
    setErrorMsg('');
    try {
      const res = await authService.verifyResetOtp(email.trim(), otp.trim());
      if (!res.resetToken) {
        throw new Error('Không nhận được mã phiên đặt lại mật khẩu');
      }
      setResetToken(res.resetToken);
      showSuccess('Xác thực OTP thành công. Hãy đặt mật khẩu mới.');
      setStep('reset');
    } catch (err) {
      const msg = extractError(err);
      setErrorMsg(msg);
      showError(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleResetPassword = async (e: React.FormEvent) => {
    e.preventDefault();
    if (newPassword.length < 8) {
      setErrorMsg('Mật khẩu mới phải có ít nhất 8 ký tự');
      return;
    }
    if (newPassword !== confirmPassword) {
      setErrorMsg('Xác nhận mật khẩu không khớp');
      return;
    }
    setLoading(true);
    setErrorMsg('');
    try {
      const res = await authService.resetPassword({
        email: email.trim(),
        resetToken,
        newPassword,
      });
      showSuccess(res.message);
      navigate('/login');
    } catch (err) {
      const msg = extractError(err);
      setErrorMsg(msg);
      showError(msg);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="animate-fade-in">
      <div className="text-center mb-8">
        <h1 className="text-3xl font-bold text-white mb-2">Quên mật khẩu</h1>
        <p className="text-dark-400">
          {step === 'email' && 'Nhập email đăng ký để nhận mã OTP đặt lại mật khẩu'}
          {step === 'otp' && `Nhập mã OTP 6 chữ số đã gửi tới ${email}`}
          {step === 'reset' && 'Thiết lập mật khẩu mới bảo mật cho tài khoản của bạn'}
        </p>
      </div>

      <div className="glass-card p-8">
        {step === 'email' && (
          <form onSubmit={handleSendOtp} className="space-y-5">
            <Input
              label="Email đã đăng ký"
              type="email"
              id="forgot-email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              error={errorMsg}
              placeholder="you@example.com"
              required
            />
            <Button type="submit" variant="primary" fullWidth loading={loading} size="lg">
              Gửi mã OTP
            </Button>
          </form>
        )}

        {step === 'otp' && (
          <form onSubmit={handleVerifyOtp} className="space-y-5">
            <div className="rounded-xl border border-primary-500/30 bg-primary-500/10 p-4 flex items-start gap-3">
              <MailCheck size={20} className="text-primary-400 shrink-0 mt-0.5" aria-hidden="true" />
              <p className="text-xs text-dark-200 leading-relaxed">
                Mã OTP có hiệu lực <strong>5 phút</strong>. Nhập sai quá <strong>5 lần</strong> sẽ tạm khóa xác thực <strong>15 phút</strong>.
              </p>
            </div>

            <Input
              label="Mã OTP (6 chữ số)"
              id="forgot-otp"
              value={otp}
              onChange={(e) => setOtp(e.target.value.replace(/\D/g, '').slice(0, 6))}
              error={errorMsg}
              placeholder="••••••"
              inputMode="numeric"
              maxLength={6}
              className="text-center font-mono text-2xl tracking-[0.5em]"
              required
            />

            <Button type="submit" variant="primary" fullWidth loading={loading} size="lg">
              Xác nhận mã OTP
            </Button>

            <div className="flex items-center justify-between text-sm pt-2">
              <button
                type="button"
                onClick={() => { setStep('email'); setOtp(''); setErrorMsg(''); }}
                className="text-dark-400 hover:text-white inline-flex items-center gap-1 transition-colors"
              >
                <ArrowLeft size={15} aria-hidden="true" /> Đổi email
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

        {step === 'reset' && (
          <form onSubmit={handleResetPassword} className="space-y-4">
            <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-3 flex items-center gap-2 text-xs text-emerald-300">
              <KeyRound size={16} aria-hidden="true" />
              OTP hợp lệ. Hãy nhập mật khẩu mới của bạn (tối thiểu 8 ký tự).
            </div>
            <Input
              label="Mật khẩu mới"
              type="password"
              id="reset-new-password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder="Tối thiểu 8 ký tự"
              required
            />
            <Input
              label="Xác nhận mật khẩu mới"
              type="password"
              id="reset-confirm-password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              error={errorMsg}
              placeholder="Nhập lại mật khẩu mới"
              required
            />
            <Button type="submit" variant="primary" fullWidth loading={loading} size="lg">
              Đặt lại mật khẩu
            </Button>
          </form>
        )}

        <p className="text-center text-dark-400 text-sm mt-6">
          <Link to="/login" className="text-primary-400 hover:text-primary-300 font-semibold inline-flex items-center gap-1">
            <ArrowLeft size={14} aria-hidden="true" /> Quay lại đăng nhập
          </Link>
        </p>
      </div>
    </div>
  );
};

export default ForgotPasswordPage;
