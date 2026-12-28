import axios from "axios";

export type ApiRecord = Record<string, unknown>;

export const asRecord = (value: unknown): ApiRecord =>
  value && typeof value === "object" && !Array.isArray(value)
    ? (value as ApiRecord)
    : {};

export const getErrorMessage = (error: unknown, fallback: string): string => {
  if (axios.isAxiosError(error)) {
    const data = asRecord(error.response?.data);
    const msg = data.message ?? data.error;
    if (typeof msg === "string" && msg.trim() !== "") return msg;
    if (Array.isArray(data.errors) && typeof data.errors[0] === "string") {
      return data.errors[0];
    }
    if (error.message) return error.message;
  }
  if (error instanceof Error && error.message.trim() !== "") {
    return error.message;
  }
  if (typeof error === "string" && error.trim() !== "") {
    return error;
  }
  return fallback;
};

export const getErrorStatus = (error: unknown): number | undefined => {
  if (axios.isAxiosError(error)) return error.response?.status;
  return undefined;
};
