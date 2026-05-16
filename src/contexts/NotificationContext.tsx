import { createContext, useContext } from "react";
import type { ReactNode } from "react";
import { Toaster, toast } from "react-hot-toast";

type NotifyFn = (msg: string, type?: "success" | "error" | "info") => void;

const NotificationContext = createContext<{ notify: NotifyFn } | null>(null);

export function NotificationProvider({ children }: { children: ReactNode }) {
  const notify: NotifyFn = (msg, type = "info") => {
    if (type === "success") toast.success(msg);
    else if (type === "error") toast.error(msg);
    else toast(msg);
  };

  return (
    <NotificationContext.Provider value={{ notify }}>
      {children}
      <Toaster position="top-right" />
    </NotificationContext.Provider>
  );
}

export function useNotify() {
  const ctx = useContext(NotificationContext);
  if (!ctx)
    throw new Error("useNotify must be used inside NotificationProvider");
  return ctx.notify;
}
