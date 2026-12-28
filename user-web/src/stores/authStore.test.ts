import { beforeEach, describe, expect, it } from 'vitest';
import useAuthStore from './authStore';
import type { User } from '../types';

const sampleUser: User = {
  id: 42,
  fullName: 'Nguyen Van B',
  email: 'b@cinema.vn',
  role: 'USER',
};

describe('useAuthStore', () => {
  beforeEach(() => {
    localStorage.clear();
    useAuthStore.getState().clearAuth();
  });

  it('persists accessToken and user without ever storing refreshToken in localStorage', () => {
    useAuthStore.getState().setAuth(sampleUser, 'jwt-access-123');
    const state = useAuthStore.getState();
    expect(state.isAuthenticated).toBe(true);
    expect(state.accessToken).toBe('jwt-access-123');
    expect(localStorage.getItem('accessToken')).toBe('jwt-access-123');
    expect(localStorage.getItem('refreshToken')).toBeNull();
    expect(JSON.parse(localStorage.getItem('user') || '{}').email).toBe('b@cinema.vn');
  });

  it('updates user profile without clearing accessToken', () => {
    useAuthStore.getState().setAuth(sampleUser, 'jwt-access-123');
    useAuthStore.getState().setUser({ ...sampleUser, fullName: 'Updated Name' });
    expect(useAuthStore.getState().user?.fullName).toBe('Updated Name');
    expect(useAuthStore.getState().accessToken).toBe('jwt-access-123');
  });

  it('clears both Zustand state and localStorage on clearAuth', () => {
    useAuthStore.getState().setAuth(sampleUser, 'jwt-access-123');
    useAuthStore.getState().clearAuth();
    expect(useAuthStore.getState().isAuthenticated).toBe(false);
    expect(useAuthStore.getState().user).toBeNull();
    expect(useAuthStore.getState().accessToken).toBeNull();
    expect(localStorage.getItem('accessToken')).toBeNull();
    expect(localStorage.getItem('user')).toBeNull();
  });
});
