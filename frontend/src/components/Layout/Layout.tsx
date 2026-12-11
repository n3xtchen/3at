import { useState } from 'react';
import { Outlet } from 'react-router-dom';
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

  return (
    <div className="flex min-h-screen flex-col bg-slate-50">
      <Navbar
        hash={hash}
        userData={userData}
        deleteUserData={deleteUserData}
        onOpenCart={() => setCartDrawerOpen(true)}
      />
      <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-6 sm:px-6 lg:px-8">
        <GuestBanner userData={userData} />
        <Outlet />
      </main>
      <Footer />
      <CartDrawer isOpen={cartDrawerOpen} onClose={() => setCartDrawerOpen(false)} />
    </div>
  );
}
