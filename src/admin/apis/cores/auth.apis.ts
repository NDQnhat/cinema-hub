import type { LoginRequest } from "../../../types/request_type/LoginRequest";
import type { LoginResponse, LoginData } from "../../../types/response_type/LoginResponseDto";
import { axiosClient } from "./axios-client"

export const AuthApis = {
    login: async (data: LoginRequest): Promise<LoginData> => {
        const res = await axiosClient.post("/auth/login", data);
        return res.data?.data;
    },

    logout: async (refresh_token: string) => {
        const res = await axiosClient.post("/auth/logout", refresh_token);
        return res.data?.data;
    }
}