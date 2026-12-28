import { describe, expect, it } from 'vitest';
import { defaultPortalHome, isAdminUser, isPortalUser, isStaffUser, normalizePortalRole } from './roles';
import type { User } from '../types/response_type/LoginResponseDto';

const makeUser = (overrides: Partial<User>): User => ({
  id: 1,
  email: 'u@test.vn',
  fullName: 'Test User',
  avatarUrl: null,
  isActive: true,
  lastLoginAt: '',
  roleId: null,
  role: null,
  ...overrides,
});

describe('roles RBAC helpers (fail-closed)', () => {
  it('denies null, undefined, and regular USER accounts', () => {
    expect(isPortalUser(null)).toBe(false);
    expect(isPortalUser(undefined)).toBe(false);
    expect(isPortalUser(makeUser({ role: 'USER' }))).toBe(false);
    expect(isPortalUser(makeUser({ role: 'ROLE_USER', roleId: 3 }))).toBe(false);
    expect(normalizePortalRole(makeUser({ role: 'UNKNOWN' }))).toBeNull();
  });

  it('recognizes ADMIN / ROLE_ADMIN and roleId 1', () => {
    const admin = makeUser({ role: 'ROLE_ADMIN' });
    expect(isAdminUser(admin)).toBe(true);
    expect(isStaffUser(admin)).toBe(false);
    expect(isPortalUser(admin)).toBe(true);
    expect(defaultPortalHome(admin)).toBe('/admin/dashboard');
    expect(isAdminUser(makeUser({ roleId: 1 }))).toBe(true);
  });

  it('recognizes STAFF / ROLE_STAFF and defaults to /staff/pos', () => {
    const staff = makeUser({ role: 'staff' });
    expect(isStaffUser(staff)).toBe(true);
    expect(isAdminUser(staff)).toBe(false);
    expect(isPortalUser(staff)).toBe(true);
    expect(defaultPortalHome(staff)).toBe('/staff/pos');
  });
});
