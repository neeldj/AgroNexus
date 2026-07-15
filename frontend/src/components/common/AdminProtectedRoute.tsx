import type { PropsWithChildren } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';

export function AdminProtectedRoute({ children }: PropsWithChildren) {
  const location = useLocation();
  const { isAuthenticated, role } = useAuth();

  if (!isAuthenticated || role !== 'admin') {
    return <Navigate to="/login" replace state={{ from: location }} />;
  }

  return <>{children}</>;
}