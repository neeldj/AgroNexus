import type { PropsWithChildren } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';

export function CustomerProtectedRoute({ children }: PropsWithChildren) {
  const location = useLocation();
  const { isAuthenticated, role } = useAuth();

  if (!isAuthenticated || role !== 'customer') {
    return <Navigate to="/customer/login" replace state={{ from: location }} />;
  }

  return <>{children}</>;
}