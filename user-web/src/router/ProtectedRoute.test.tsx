import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { beforeEach, describe, expect, it } from 'vitest';
import ProtectedRoute from './ProtectedRoute';
import useAuthStore from '../stores/authStore';

const LoginProbe = () => {
  const location = useLocation();
  const from = (location.state as { from?: { pathname?: string } } | null)?.from?.pathname;
  return <div>LOGIN_PAGE from={from ?? 'none'}</div>;
};

describe('ProtectedRoute (user-web)', () => {
  beforeEach(() => {
    localStorage.clear();
    useAuthStore.getState().clearAuth();
  });

  it('redirects unauthenticated visitors to /login preserving state.from', () => {
    render(
      <MemoryRouter initialEntries={['/my-bookings']}>
        <Routes>
          <Route path="/login" element={<LoginProbe />} />
          <Route
            path="/my-bookings"
            element={
              <ProtectedRoute>
                <div>SECRET_BOOKINGS</div>
              </ProtectedRoute>
            }
          />
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByText('LOGIN_PAGE from=/my-bookings')).toBeInTheDocument();
    expect(screen.queryByText('SECRET_BOOKINGS')).not.toBeInTheDocument();
  });

  it('renders protected content when authenticated', () => {
    useAuthStore.getState().setAuth(
      { id: 1, fullName: 'Khách A', email: 'a@cinema.vn', role: 'USER' },
      'valid-access-token'
    );

    render(
      <MemoryRouter initialEntries={['/my-bookings']}>
        <Routes>
          <Route path="/login" element={<LoginProbe />} />
          <Route
            path="/my-bookings"
            element={
              <ProtectedRoute>
                <div>SECRET_BOOKINGS</div>
              </ProtectedRoute>
            }
          />
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByText('SECRET_BOOKINGS')).toBeInTheDocument();
  });
});
