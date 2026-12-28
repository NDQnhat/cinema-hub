import type { ReactNode } from "react";
import { Toaster, toast } from "react-hot-toast";
import { NotificationContext, type NotifyFn } from "./notificationContextObject";

export function NotificationProvider({ children }: { children: ReactNode }) {
  const notify: NotifyFn = (msg, type = "info") => {
    const options = { duration: 4000 };
    if (type === "success") toast.success(msg, options);
    else if (type === "error") toast.error(msg, options);
    else toast(msg, options);
  };

  return (
    <NotificationContext.Provider value={{ notify }}>
      {children}
      <Toaster position="top-right" toastOptions={{ duration: 4000 }} />
    </NotificationContext.Provider>
  );
}
