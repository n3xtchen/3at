import { useState } from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import Navbar from './../Navbar/Navbar';
import Footer from './../Footer/Footer';
import GuestBanner from './../GuestBanner/GuestBanner';
import CartDrawer from './../CartDrawer/CartDrawer';
import type { SessionUser } from '../../types/api';

interface LayoutProps {
  userData: SessionUser | null;
  deleteUserData: (callBackend?: boolean) => void | Promise<void>;
  hash: string | null;
}

export default function Layout({ userData, deleteUserData, hash }: LayoutProps) {
  const [cartDrawerOpen, setCartDrawerOpen] = useState(false);
  const location = useLocation();
  const isMenuHome = location.pathname === '/' || location.pathname === '';

  return (
    <div className="flex min-h-screen flex-col bg-[var(--bg-canvas)] text-[var(--text-primary)]">
      <Navbar
        hash={hash}
        userData={userData}
        deleteUserData={deleteUserData}
        onOpenCart={() => setCartDrawerOpen(true)}
      />

      {isMenuHome ? (
        <main className="w-full flex-1">
          <div className="mx-auto max-w-[1320px] px-4 pt-2 sm:px-6">
            <GuestBanner userData={userData} />
          </div>
          <Outlet />
        </main>
      ) : (
        <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-6 sm:px-6 lg:px-8">
          <GuestBanner userData={userData} />
          <Outlet />
        </main>
      )}

      {!isMenuHome && <Footer />}
      <CartDrawer isOpen={cartDrawerOpen} onClose={() => setCartDrawerOpen(false)} />
    </div>
  );
}
