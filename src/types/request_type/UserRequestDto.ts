import type { Gender } from "../enum_type/Gender";

export interface UserRequestDTO {
  email: string;
  phone: string;
  password: string;
  fullName: string;
  avatarUrl: string;
  dateOfBirth: string;
  gender: Gender;
  roleId: number;
  isActive: boolean;
}
