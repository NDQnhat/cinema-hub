import { AxiosError, AxiosHeaders } from 'axios';
import { describe, expect, it } from 'vitest';
import { asRecord, getErrorMessage, getErrorStatus } from './types';

describe('admin API error helpers', () => {
  it('safely coerces non-objects with asRecord', () => {
    expect(asRecord(null)).toEqual({});
    expect(asRecord(['a'])).toEqual({});
    expect(asRecord({ id: 5 })).toEqual({ id: 5 });
  });

  it('extracts message and status from AxiosError', () => {
    const err = new AxiosError('Request failed', 'ERR_BAD_REQUEST', undefined, undefined, {
      status: 403,
      statusText: 'Forbidden',
      headers: {},
      config: { headers: new AxiosHeaders() },
      data: { message: 'Không có quyền truy cập' },
    });
    expect(getErrorMessage(err, 'Fallback')).toBe('Không có quyền truy cập');
    expect(getErrorStatus(err)).toBe(403);
  });

  it('falls back cleanly for unknown non-Error values', () => {
    expect(getErrorMessage(undefined, 'Có lỗi xảy ra')).toBe('Có lỗi xảy ra');
    expect(getErrorStatus(new Error('boom'))).toBeUndefined();
  });
});
