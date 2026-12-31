import React from 'react';
import { Outlet, Link, useLocation } from 'react-router-dom';
import { Check, Clapperboard } from 'lucide-react';
import Toast from '../components/common/Toast';

const steps = [
  { label: 'Chọn ghế', pattern: /\/seats$/ },
  { label: 'Combo', pattern: /\/combos$/ },
  { label: 'Thanh toán', pattern: /\/checkout$/ },
  { label: 'Hoàn tất', pattern: /\/payment\/result/ },
];

const isDemoMode = import.meta.env.VITE_MOCK_PAYMENT === 'true';

const BookingLayout: React.FC = () => {
  const location = useLocation();
  const currentStep = steps.findIndex((s) => s.pattern.test(location.pathname));

  return (
    <div className="min-h-screen flex flex-col bg-dark-950">
      {/* Mini Header */}
      <header className="fixed top-0 left-0 right-0 z-40 bg-dark-900 border-b border-white/5">
        <div className="max-w-7xl mx-auto px-4 h-14 flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2">
            <div className="w-7 h-7 bg-primary-600 rounded-lg flex items-center justify-center">
              <Clapperboard size={16} className="text-white" aria-hidden="true" />
            </div>
            <span className="text-white font-semibold text-sm">Cinema Hub</span>
            {isDemoMode && (
              <span className="rounded-md border border-amber-500/30 bg-amber-500/10 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-amber-300">
                Demo
              </span>
            )}
          </Link>

          {/* Stepper */}
          <div className="hidden sm:flex items-center gap-1">
            {steps.map((step, i) => (
              <React.Fragment key={step.label}>
                {i > 0 && (
                  <div className={`w-8 h-0.5 ${i <= currentStep ? 'bg-primary-500' : 'bg-dark-700'}`} />
                )}
                <div className="flex items-center gap-1.5">
                  <div
                    className={`w-6 h-6 rounded-full flex items-center justify-center text-xs font-bold transition-all ${
                      i < currentStep
                        ? 'bg-primary-600 text-white'
                        : i === currentStep
                        ? 'bg-primary-500 text-white ring-2 ring-primary-300/50'
                        : 'bg-dark-700 text-dark-400'
                    }`}
                  >
                    {i < currentStep ? (
                      <Check size={12} strokeWidth={3} aria-hidden="true" />
                    ) : (
                      i + 1
                    )}
                  </div>
                  <span
                    className={`text-xs font-medium hidden md:block ${
                      i === currentStep ? 'text-white' : i < currentStep ? 'text-primary-400' : 'text-dark-500'
                    }`}
                  >
                    {step.label}
                  </span>
                </div>
              </React.Fragment>
            ))}
          </div>

          <div className="w-24" />
        </div>
      </header>

      <main className="flex-1 pt-14">
        <Outlet />
      </main>
      <Toast />
    </div>
  );
};

export default BookingLayout;
