import { Outlet } from "react-router-dom";

export const AdminLayout = () => {
    return (
        <div className="flex flex-col min-h-screen bg-gray-900">
            <main className="grow">
                <Outlet />
            </main>
        </div>
    );
};
