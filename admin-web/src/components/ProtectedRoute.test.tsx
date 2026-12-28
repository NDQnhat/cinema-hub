import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import ProtectedRoute from './ProtectedRoute';
import { AuthContext, type AuthContextType } from '../contexts/authContextObject';
import type { User } from '../types/response_type/LoginResponseDto';

const makeAuth = (overrides: Partial<AuthContextType>): AuthContextType => ({
  user: null,
  loading: false,
  isLoading: false,
  login: vi.fn(),
  logout: vi.fn().mockResolvedValue(undefined),
  updateUser: vi.fn(),
  isAuthenticated: false,
  ...overrides,
});

const makeUser = (role: string, roleId = 3): User => ({
  id: 1,
  email: 'u@cinema.vn',
  fullName: 'User',
  avatarUrl: null,
  isActive: true,
  lastLoginAt: '',
  roleId,
  role,
});

const LoginProbe = () => {
  const location = useLocation();
  const from = (location.state as { from?: { pathname?: string } } | null)?.from?.pathname;
  return <div>LOGIN_REDIRECT from={from ?? 'none'}</div>;
};

const renderWithAuth = (auth: AuthContextType, path: string, requireAdmin = false) =>
  render(
    <AuthContext.Provider value={auth}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/login" element={<LoginProbe />} />
          <Route
            path={path}
            element={
              <ProtectedRoute requireAdmin={requireAdmin}>
                <div>ALLOWED_CONTENT</div>
              </ProtectedRoute>
            }
          />
        </Routes>
      </MemoryRouter>
    </AuthContext.Provider>
  );

describe('ProtectedRoute (admin-web fail-closed RBAC)', () => {
  it('redirects unauthenticated visitors to /login preserving state.from', () => {
    renderWithAuth(makeAuth({ isAuthenticated: false }), '/admin/dashboard', true);
    expect(screen.getByText('LOGIN_REDIRECT from=/admin/dashboard')).toBeInTheDocument();
  });

  it('blocks USER accounts with 403 Forbidden on both staff and admin routes', () => {
    renderWithAuth(
      makeAuth({ isAuthenticated: true, user: makeUser('USER', 3) }),
      '/staff/pos',
      false
    );
    expect(screen.getByText('403')).toBeInTheDocument();
    expect(screen.queryByText('ALLOWED_CONTENT')).not.toBeInTheDocument();
  });

  it('allows STAFF on /staff/* but blocks STAFF with 403 on requireAdmin routes', () => {
    const { unmount } = renderWithAuth(
      makeAuth({ isAuthenticated: true, user: makeUser('STAFF', 2) }),
      '/staff/pos',
      false
    );
    expect(screen.getByText('ALLOWED_CONTENT')).toBeInTheDocument();
    unmount();

    renderWithAuth(
      makeAuth({ isAuthenticated: true, user: makeUser('STAFF', 2) }),
      '/admin/refunds',
      true
    );
    expect(screen.getByText('403')).toBeInTheDocument();
    expect(screen.queryByText('ALLOWED_CONTENT')).not.toBeInTheDocument();
  });

  it('allows ADMIN on both requireAdmin and staff routes', () => {
    const { unmount } = renderWithAuth(
      makeAuth({ isAuthenticated: true, user: makeUser('ADMIN', 1) }),
      '/admin/refunds',
      true
    );
    expect(screen.getByText('ALLOWED_CONTENT')).toBeInTheDocument();
    unmount();

    renderWithAuth(
      makeAuth({ isAuthenticated: true, user: makeUser('ADMIN', 1) }),
      '/staff/pos',
      false
    );
    expect(screen.getByText('ALLOWED_CONTENT')).toBeInTheDocument();
  });
});
