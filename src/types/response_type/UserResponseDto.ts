import type { Gender } from "../enum_type/Gender";

export interface UserResponseDTO {
  id: number;
  email: string;
  phone: string;
  fullName: string;
  avatarUrl: string;
  dateOfBirth: string;
  gender: Gender;
  roleId: number;
  isActive: boolean;
  emailVerifiedAt: string | null;
  lastLoginAt: string | null;
  createdAt: string;
  updatedAt: string;
}
