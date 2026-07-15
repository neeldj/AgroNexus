import type { PropsWithChildren } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';

// export function ProtectedRoute({ children }: PropsWithChildren) {
//   const location = useLocation();
//   const { isAuthenticated, user } = useAuth();

//   if (!isAuthenticated) {
//     return <Navigate to="/login" replace state={{ from: location }} />;
//   }

//   // if (location.pathname.startsWith('/customer') && user?.role !== 'farmer') {
//   //   return <Navigate to="/dashboard" replace />;
//   // }
//   if (location.pathname.startsWith('/customer') && user?.role !== 'customer') {
//     return <Navigate to="/dashboard" replace />;
// }

//   if (location.pathname === '/dashboard' && user?.role === 'customer') {
//     return <Navigate to="/customer/dashboard" replace />;
//   }

//   return <>{children}</>;
// }
export function ProtectedRoute({ children }: PropsWithChildren) {
  const location = useLocation();
  const { isAuthenticated, user } = useAuth();

  if (!isAuthenticated) {
    return <Navigate to="/login" replace state={{ from: location }} />;
  }

  if (
    location.pathname.startsWith("/customer") &&
    user?.role !== "customer"
  ) {
    return <Navigate to="/dashboard" replace />;
  }

  if (
    location.pathname.startsWith("/underwriter") &&
    user?.role !== "underwriter"
  ) {
    return <Navigate to="/dashboard" replace />;
  }

  if (location.pathname === "/dashboard") {
    if (user?.role === "customer") {
      return <Navigate to="/customer/dashboard" replace />;
    }

    if (user?.role === "underwriter") {
      return <Navigate to="/underwriter/dashboard" replace />;
    }
  }

  return <>{children}</>;
}