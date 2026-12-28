import { createContext } from "react";

export type NotifyFn = (msg: string, type?: "success" | "error" | "info") => void;

export const NotificationContext = createContext<{ notify: NotifyFn } | null>(null);
