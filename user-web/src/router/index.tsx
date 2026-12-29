import React, { lazy, Suspense } from 'react';
import { createBrowserRouter } from 'react-router-dom';
import MainLayout from '../layouts/MainLayout';
import AuthLayout from '../layouts/AuthLayout';
import BookingLayout from '../layouts/BookingLayout';
import ProtectedRoute from './ProtectedRoute';
import { PageLoading } from '../components/common/Loading';

// Lazy-loaded pages
const HomePage = lazy(() => import('../pages/public/HomePage'));
const MoviesPage = lazy(() => import('../pages/public/MoviesPage'));
const MovieDetailPage = lazy(() => import('../pages/public/MovieDetailPage'));
const ComingSoonPage = lazy(() => import('../pages/public/ComingSoonPage'));
const SearchPage = lazy(() => import('../pages/public/SearchPage'));
const CinemasPage = lazy(() => import('../pages/public/CinemasPage'));
const CinemaDetailPage = lazy(() => import('../pages/public/CinemaDetailPage'));
const ShowtimesPage = lazy(() => import('../pages/public/ShowtimesPage'));
const NewsPage = lazy(() => import('../pages/public/NewsPage'));
const NewsCategoryPage = lazy(() => import('../pages/public/NewsCategoryPage'));
const NewsDetailPage = lazy(() => import('../pages/public/NewsDetailPage'));

const LoginPage = lazy(() => import('../pages/auth/LoginPage'));
const RegisterPage = lazy(() => import('../pages/auth/RegisterPage'));
const ForgotPasswordPage = lazy(() => import('../pages/auth/ForgotPasswordPage'));

const SeatSelectionPage = lazy(() => import('../pages/booking/SeatSelectionPage'));
const ComboPage = lazy(() => import('../pages/booking/ComboPage'));
const CheckoutPage = lazy(() => import('../pages/booking/CheckoutPage'));
const PaymentResultPage = lazy(() => import('../pages/payment/PaymentResultPage'));

const MyBookingsPage = lazy(() => import('../pages/user/MyBookingsPage'));
const BookingDetailPage = lazy(() => import('../pages/user/BookingDetailPage'));
const MyPromotionsPage = lazy(() => import('../pages/user/MyPromotionsPage'));
const CreateReviewPage = lazy(() => import('../pages/user/CreateReviewPage'));
const ProfilePage = lazy(() => import('../pages/user/ProfilePage'));
const NotificationsPage = lazy(() => import('../pages/user/NotificationsPage'));
const MembershipPage = lazy(() => import('../pages/user/MembershipPage'));

const wrap = (el: React.ReactNode) => (
  <Suspense fallback={<PageLoading />}>{el}</Suspense>
);

const router = createBrowserRouter([
  {
    path: '/',
    element: <MainLayout />,
    children: [
      { index: true, element: wrap(<HomePage />) },
      { path: 'movies', element: wrap(<MoviesPage />) },
      { path: 'movies/coming-soon', element: wrap(<ComingSoonPage />) },
      { path: 'movies/search', element: wrap(<SearchPage />) },
      { path: 'movies/:id', element: wrap(<MovieDetailPage />) },
      { path: 'cinemas', element: wrap(<CinemasPage />) },
      { path: 'cinemas/:id', element: wrap(<CinemaDetailPage />) },
      { path: 'cinemas/city/:city', element: wrap(<CinemasPage />) },
      { path: 'showtimes', element: wrap(<ShowtimesPage />) },
      { path: 'news', element: wrap(<NewsPage />) },
      { path: 'news/category/:category', element: wrap(<NewsCategoryPage />) },
      { path: 'news/:id', element: wrap(<NewsDetailPage />) },
      // User protected routes
      {
        path: 'my-bookings',
        element: <ProtectedRoute>{wrap(<MyBookingsPage />)}</ProtectedRoute>,
      },
      {
        path: 'my-bookings/:id',
        element: <ProtectedRoute>{wrap(<BookingDetailPage />)}</ProtectedRoute>,
      },
      {
        path: 'my-promotions',
        element: <ProtectedRoute>{wrap(<MyPromotionsPage />)}</ProtectedRoute>,
      },
      {
        path: 'reviews/create/:movieId',
        element: <ProtectedRoute>{wrap(<CreateReviewPage />)}</ProtectedRoute>,
      },
      {
        path: 'profile',
        element: <ProtectedRoute>{wrap(<ProfilePage />)}</ProtectedRoute>,
      },
      {
        path: 'notifications',
        element: <ProtectedRoute>{wrap(<NotificationsPage />)}</ProtectedRoute>,
      },
      {
        path: 'membership',
        element: <ProtectedRoute>{wrap(<MembershipPage />)}</ProtectedRoute>,
      },
      {
        path: '*',
        element: (
          <div className="max-w-xl mx-auto px-4 py-20 text-center space-y-4">
            <h1 className="text-4xl font-black text-white">404</h1>
            <p className="text-dark-400">Trang bạn tìm kiếm không tồn tại.</p>
            <a href="/" className="btn-primary inline-flex items-center px-6 py-2.5 rounded-xl text-sm font-semibold">
              Về trang chủ
            </a>
          </div>
        ),
      },
    ],
  },
  {
    path: '/',
    element: <AuthLayout />,
    children: [
      { path: 'login', element: wrap(<LoginPage />) },
      { path: 'register', element: wrap(<RegisterPage />) },
      { path: 'forgot-password', element: wrap(<ForgotPasswordPage />) },
    ],
  },
  {
    path: '/booking',
    element: <BookingLayout />,
    children: [
      {
        path: ':showtimeId/seats',
        element: <ProtectedRoute>{wrap(<SeatSelectionPage />)}</ProtectedRoute>,
      },
      {
        path: ':bookingId/combos',
        element: <ProtectedRoute>{wrap(<ComboPage />)}</ProtectedRoute>,
      },
      {
        path: ':bookingId/checkout',
        element: <ProtectedRoute>{wrap(<CheckoutPage />)}</ProtectedRoute>,
      },
    ],
  },
  {
    path: '/payment',
    element: <BookingLayout />,
    children: [
      {
        path: 'result',
        element: <ProtectedRoute>{wrap(<PaymentResultPage />)}</ProtectedRoute>,
      },
    ],
  },
]);

export default router;
