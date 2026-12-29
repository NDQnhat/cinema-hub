import axios, { AxiosError, AxiosHeaders, type AxiosAdapter, type InternalAxiosRequestConfig } from 'axios';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { axiosClient } from './axios-client';

const make401 = (config: InternalAxiosRequestConfig) =>
  new AxiosError('Unauthorized', 'ERR_BAD_REQUEST', config, undefined, {
    status: 401,
    statusText: 'Unauthorized',
    headers: {},
    config,
    data: { message: 'expired' },
  });

describe('axiosClient interceptors (admin-web)', () => {
  const originalAdapter = axiosClient.defaults.adapter;

  beforeEach(() => {
    localStorage.clear();
  });

  afterEach(() => {
    axiosClient.defaults.adapter = originalAdapter;
    vi.restoreAllMocks();
  });

  it('injects Bearer token, no-cache headers, and cache-busting _t param on GET', async () => {
    localStorage.setItem('accessToken', 'admin-tok');
    let seenConfig: InternalAxiosRequestConfig | null = null;
    const adapter: AxiosAdapter = async (config) => {
      seenConfig = config;
      return { data: { data: [] }, status: 200, statusText: 'OK', headers: {}, config };
    };
    axiosClient.defaults.adapter = adapter;

    await axiosClient.get('/admin/movies', { params: { page: 0 } });
    expect(seenConfig).not.toBeNull();
    expect(seenConfig!.headers.Authorization).toBe('Bearer admin-tok');
    expect(seenConfig!.headers['Cache-Control']).toContain('no-cache');
    expect(seenConfig!.params._t).toBeDefined();
    expect(seenConfig!.params.page).toBe(0);
  });

  it('shares a single /auth/refresh request across concurrent 401 failures', async () => {
    localStorage.setItem('accessToken', 'old-token');
    const refreshSpy = vi.spyOn(axios, 'post').mockImplementation(async () => {
      await new Promise((r) => setTimeout(r, 20));
      return {
        data: {
          data: {
            access_token: 'new-admin-token',
            user: { id: 1, email: 'admin@cinema.local', full_name: 'Admin', role: 'ADMIN', is_active: true },
          },
        },
      };
    });

    const adapter: AxiosAdapter = async (config) => {
      if (config.headers?.Authorization === 'Bearer new-admin-token') {
        return { data: { data: 'ok' }, status: 200, statusText: 'OK', headers: new AxiosHeaders(), config };
      }
      throw make401(config);
    };
    axiosClient.defaults.adapter = adapter;

    const [r1, r2] = await Promise.all([
      axiosClient.get('/admin/refunds'),
      axiosClient.get('/admin/bookings'),
    ]);

    expect(refreshSpy).toHaveBeenCalledTimes(1);
    expect(r1.status).toBe(200);
    expect(r2.status).toBe(200);
    expect(localStorage.getItem('accessToken')).toBe('new-admin-token');
  });

  it('clears auth storage and emits admin:auth-cleared when refresh fails', async () => {
    localStorage.setItem('accessToken', 'expired-token');
    localStorage.setItem('userData', '{"id":1}');
    const clearedSpy = vi.fn();
    window.addEventListener('admin:auth-cleared', clearedSpy);

    vi.spyOn(axios, 'post').mockRejectedValue(new Error('Refresh failed'));
    axiosClient.defaults.adapter = async (config) => {
      throw make401(config);
    };

    try {
      await expect(axiosClient.get('/admin/users')).rejects.toThrow('Refresh failed');
      expect(localStorage.getItem('accessToken')).toBeNull();
      expect(localStorage.getItem('userData')).toBeNull();
      expect(clearedSpy).toHaveBeenCalledTimes(1);
    } finally {
      window.removeEventListener('admin:auth-cleared', clearedSpy);
    }
  });

  it('rejects refreshed session belonging to a non-portal USER role and clears auth (AW-14)', async () => {
    localStorage.setItem('accessToken', 'old-admin-token');
    const clearedSpy = vi.fn();
    window.addEventListener('admin:auth-cleared', clearedSpy);

    vi.spyOn(axios, 'post').mockResolvedValue({
      data: {
        data: {
          access_token: 'user-token',
          user: { id: 9, email: 'user@cinema.local', full_name: 'Customer', role: 'USER', is_active: true },
        },
      },
    });
    axiosClient.defaults.adapter = async (config) => {
      throw make401(config);
    };

    try {
      await expect(axiosClient.get('/admin/users')).rejects.toThrow('portal access');
      expect(localStorage.getItem('accessToken')).toBeNull();
      expect(clearedSpy).toHaveBeenCalledTimes(1);
    } finally {
      window.removeEventListener('admin:auth-cleared', clearedSpy);
    }
  });
});
