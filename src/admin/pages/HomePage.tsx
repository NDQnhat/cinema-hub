import React, { useEffect } from 'react';
import { useNavigate } from 'react-router-dom';

export default function HomePage() {
    const navigate = useNavigate();

    useEffect(() => {
        navigate('/admin/dashboard', { replace: true });
    }, [navigate]);

    return (
        <div>Đang chuyển hướng...</div>
    );
}