import axios, { AxiosError, AxiosHeaders, type AxiosAdapter, type InternalAxiosRequestConfig } from 'axios';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import axiosClient from './axiosClient';
import useAuthStore from '../stores/authStore';

const makeJwt = (sub: string, jti = '1'): string => {
  const header = btoa(JSON.stringify({ alg: 'HS256', typ: 'JWT' }));
  const payload = btoa(JSON.stringify({ sub, jti }));
  return `${header}.${payload}.signature`;
};

const make401 = (config: InternalAxiosRequestConfig) =>
  new AxiosError('Unauthorized', 'ERR_BAD_REQUEST', config, undefined, {
    status: 401,
    statusText: 'Unauthorized',
    headers: {},
    config,
    data: { message: 'expired' },
  });

describe('axiosClient interceptors (user-web)', () => {
  const originalAdapter = axiosClient.defaults.adapter;

  beforeEach(() => {
    localStorage.clear();
    useAuthStore.getState().clearAuth();
  });

  afterEach(() => {
    axiosClient.defaults.adapter = originalAdapter;
    vi.restoreAllMocks();
  });

  it('attaches Bearer token from localStorage on outgoing requests', async () => {
    localStorage.setItem('accessToken', 'token-abc');
    let seenAuth: unknown;
    const adapter: AxiosAdapter = async (config) => {
      seenAuth = config.headers?.Authorization;
      return { data: { ok: true }, status: 200, statusText: 'OK', headers: {}, config };
    };
    axiosClient.defaults.adapter = adapter;

    await axiosClient.get('/movies');
    expect(seenAuth).toBe('Bearer token-abc');
  });

  it('deduplicates concurrent 401 responses into a single /auth/refresh call', async () => {
    const user = { id: 1, fullName: 'A', email: 'a@cinema.vn', role: 'USER' as const };
    useAuthStore.getState().setAuth(user, makeJwt('a@cinema.vn', 'old'));
    const newToken = makeJwt('a@cinema.vn', 'new');

    const refreshSpy = vi.spyOn(axios, 'post').mockImplementation(async () => {
      await new Promise((r) => setTimeout(r, 20));
      return { data: { data: { access_token: newToken } } };
    });

    const adapter: AxiosAdapter = async (config) => {
      if (config.headers?.Authorization === `Bearer ${newToken}`) {
        return { data: { ok: true, url: config.url }, status: 200, statusText: 'OK', headers: new AxiosHeaders(), config };
      }
      throw make401(config);
    };
    axiosClient.defaults.adapter = adapter;

    const [r1, r2, r3] = await Promise.all([
      axiosClient.get('/bookings/my'),
      axiosClient.get('/notifications'),
      axiosClient.get('/loyalty/me'),
    ]);

    expect(refreshSpy).toHaveBeenCalledTimes(1);
    expect(r1.status).toBe(200);
    expect(r2.status).toBe(200);
    expect(r3.status).toBe(200);
  });

  it('rejects refresh response if JWT sub belongs to a different account and clears auth', async () => {
    const user = { id: 1, fullName: 'A', email: 'a@cinema.vn', role: 'USER' as const };
    useAuthStore.getState().setAuth(user, makeJwt('a@cinema.vn'));

    vi.spyOn(axios, 'post').mockResolvedValue({
      data: { data: { access_token: makeJwt('attacker@evil.test') } },
    });

    axiosClient.defaults.adapter = async (config) => {
      throw make401(config);
    };

    await expect(axiosClient.get('/bookings/my')).rejects.toThrow('different account');
    expect(useAuthStore.getState().isAuthenticated).toBe(false);
    expect(localStorage.getItem('accessToken')).toBeNull();
  });

  it('does not trigger /auth/refresh for auth bypass URLs like /auth/login', async () => {
    const refreshSpy = vi.spyOn(axios, 'post');
    axiosClient.defaults.adapter = async (config) => {
      throw make401(config);
    };

    await expect(axiosClient.post('/auth/login', { email: 'x', password: 'y' })).rejects.toThrow('Unauthorized');
    await expect(axiosClient.post('/auth/change-password', { old_password: 'a', new_password: 'b' })).rejects.toThrow('Unauthorized');
    await expect(axiosClient.post('/auth/google', { id_token: 't' })).rejects.toThrow('Unauthorized');
    expect(refreshSpy).not.toHaveBeenCalled();
  });

  it('passes timeout to /auth/refresh and marks queued requests with _retry', async () => {
    const user = { id: 1, fullName: 'A', email: 'a@cinema.vn', role: 'USER' as const };
    useAuthStore.getState().setAuth(user, makeJwt('a@cinema.vn', 'old'));
    const newToken = makeJwt('a@cinema.vn', 'new');
    const seenRetries: Array<boolean | undefined> = [];

    const refreshSpy = vi.spyOn(axios, 'post').mockImplementation(async () => {
      await new Promise((r) => setTimeout(r, 20));
      return { data: { data: { access_token: newToken } } };
    });

    axiosClient.defaults.adapter = async (config) => {
      if (config.headers?.Authorization === `Bearer ${newToken}`) {
        seenRetries.push((config as { _retry?: boolean })._retry);
        return { data: { ok: true }, status: 200, statusText: 'OK', headers: new AxiosHeaders(), config };
      }
      throw make401(config);
    };

    await Promise.all([
      axiosClient.get('/bookings/my'),
      axiosClient.get('/notifications'),
    ]);

    expect(refreshSpy).toHaveBeenCalledTimes(1);
    expect(refreshSpy).toHaveBeenCalledWith(
      expect.stringContaining('/auth/refresh'),
      {},
      expect.objectContaining({ withCredentials: true, timeout: 15000 })
    );
    expect(seenRetries).toEqual([true, true]);
  });

  it('does not trigger /auth/refresh on 401 when no accessToken is stored', async () => {
    const refreshSpy = vi.spyOn(axios, 'post');
    axiosClient.defaults.adapter = async (config) => {
      throw make401(config);
    };

    await expect(axiosClient.get('/bookings/my')).rejects.toThrow('Unauthorized');
    expect(refreshSpy).not.toHaveBeenCalled();
  });
});
