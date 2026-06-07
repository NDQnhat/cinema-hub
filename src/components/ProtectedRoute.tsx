import React, { type ReactElement } from 'react'
import { Navigate, useLocation } from 'react-router-dom';
import Header from './Header';
import Footer from './Footer';
import Forbidden403 from './Forbidden403';

type PropsType = {
    children: ReactElement,
    requireAdmin: Boolean
}

export default function ProtectedRoute({ children, requireAdmin }: PropsType) {
    const location = useLocation()
    const isAuthed = !!localStorage.getItem("authToken");
    if (!isAuthed) {
        return <Navigate to="/login" replace state={{ from: location }} />
    }
    if (requireAdmin && JSON.parse(localStorage.getItem("currentRole") || '"USER"') == "USER") {
        return (
            <>
                <Header />
                <Forbidden403 />
                <Footer />
            </>
        );
    }

    return children;
}
