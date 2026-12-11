import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';

interface ProtectedRouteProps {
  children: ReactNode;
  isAuthenticated: boolean;
  isChecking: boolean;
}

export default function ProtectedRoute({ children, isAuthenticated, isChecking }: ProtectedRouteProps) {
  if (isChecking) {
    return <div className="flex min-h-screen w-full items-center justify-center text-4xl text-emerald-600">
      <i className="fas fa-spinner fa-spin" />
    </div>;
  }
  return isAuthenticated ? children : <Navigate to="/login" replace />;
}
