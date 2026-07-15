import type { PropsWithChildren } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';

export function UnderwriterProtectedRoute({ children }: PropsWithChildren) {
  const location = useLocation();
  const { isAuthenticated, role } = useAuth();

  if (!isAuthenticated || role !== 'underwriter') {
    return <Navigate to="/underwriter/login" replace state={{ from: location }} />;
  }

  return <>{children}</>;
}