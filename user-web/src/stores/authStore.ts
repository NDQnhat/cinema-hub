import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { User } from '../types';

interface AuthState {
  user: User | null;
  accessToken: string | null;
  // refreshToken đã được chuyển sang HttpOnly Cookie — không lưu trong localStorage
  isAuthenticated: boolean;
  isLoading: boolean;

  setAuth: (user: User, accessToken: string) => void;
  setUser: (user: User) => void;
  clearAuth: () => void;
  setLoading: (loading: boolean) => void;
}

const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      accessToken: null,
      isAuthenticated: false,
      isLoading: false,

      setAuth: (user, accessToken) => {
        localStorage.setItem('accessToken', accessToken);
        localStorage.setItem('user', JSON.stringify(user));
        // refreshToken KHÔNG được lưu vào localStorage — nằm trong HttpOnly Cookie
        set({ user, accessToken, isAuthenticated: true });
      },

      setUser: (user) => {
        localStorage.setItem('user', JSON.stringify(user));
        set({ user });
      },

      clearAuth: () => {
        localStorage.removeItem('accessToken');
        localStorage.removeItem('user');
        try {
          const keysToRemove: string[] = [];
          for (let i = 0; i < sessionStorage.length; i++) {
            const k = sessionStorage.key(i);
            if (k && k.startsWith('cinemahub_sepay_session_')) keysToRemove.push(k);
          }
          keysToRemove.forEach((k) => sessionStorage.removeItem(k));
        } catch {
          // ignore storage errors
        }
        // refreshToken cookie sẽ bị xóa bởi server khi gọi /auth/logout
        set({ user: null, accessToken: null, isAuthenticated: false });
      },

      setLoading: (loading) => set({ isLoading: loading }),
    }),
    {
      name: 'auth-storage',
      // Không persist refreshToken — nó nằm trong HttpOnly Cookie
      partialize: (state) => ({
        user: state.user,
        accessToken: state.accessToken,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )
);

export default useAuthStore;
