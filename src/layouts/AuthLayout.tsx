import React from 'react';
import { Outlet, Link } from 'react-router-dom';
import { Clapperboard } from 'lucide-react';
import Toast from '../components/common/Toast';

const AuthLayout: React.FC = () => (
  <div className="min-h-screen bg-dark-950 flex flex-col">
    <div className="absolute inset-0 bg-gradient-to-br from-primary-900/20 via-dark-950 to-dark-900 pointer-events-none" />
    <header className="relative z-10 py-6 px-8">
      <Link to="/" className="flex items-center gap-2 w-fit">
        <div className="w-8 h-8 bg-primary-600 rounded-lg flex items-center justify-center">
          <Clapperboard size={20} className="text-white" aria-hidden="true" />
        </div>
        <span className="text-white font-bold text-lg">Cinema <span className="text-primary-400">Hub</span></span>
      </Link>
    </header>
    <div className="relative z-10 flex-1 flex items-center justify-center px-4 py-12">
      <div className="w-full max-w-md">
        <Outlet />
      </div>
    </div>
    <Toast />
  </div>
);

export default AuthLayout;
