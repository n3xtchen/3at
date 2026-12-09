import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';

interface ProtectedRouteProps {
  children: ReactNode;
  isAuthenticated: boolean;
  isChecking: boolean;
}

export default function ProtectedRoute({ children, isAuthenticated, isChecking }: ProtectedRouteProps) {
  if (isChecking) {
    return <div className="w-100 vh-100 d-flex justify-content-center align-items-center text-main fa-3x">
      <i className="fas fa-spinner fa-spin" />
    </div>;
  }
  return isAuthenticated ? children : <Navigate to="/login" replace />;
}
