import { useContext, useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { cartContext } from '../../contexts/CartContext';
import { useStoreInfo } from '../../contexts/StoreContext';
import { CART_COPY } from '../../copy/cart';
import type { SessionUser } from '../../types/api';
import { getStoreCityState, getStoreInitials } from '../../utils/storeDisplay';

interface NavbarProps {
  userData: SessionUser | null;
  deleteUserData: (callBackend?: boolean) => void | Promise<void>;
  hash: string | null;
  onOpenCart: () => void;
}

export default function Navbar({ userData, deleteUserData, hash, onOpenCart }: NavbarProps) {
  const { numOfCartItems, storeInfo: cartStoreInfo } = useContext(cartContext);
  const { storeInfo: ctxStoreInfo } = useStoreInfo();
  const storeInfo = ctxStoreInfo ?? cartStoreInfo;
  const storeName = storeInfo?.name?.trim() || '';
  const storeInitials = getStoreInitials(storeInfo);
  const cityState = getStoreCityState(storeInfo?.address);
  const [mobileOpen, setMobileOpen] = useState(false);
  const location = useLocation();
  const isMenuHome = location.pathname === '/' || location.pathname === '';

  const isActive = (target: string) => {
    if (target === '#/') {
      return isMenuHome || !hash || hash === '#/' || hash === '';
    }
    return hash === target || location.pathname === target.replace(/^#/, '');
  };

  const navLinkClass = (target: string) =>
    `rounded-lg px-3 py-1.5 text-sm font-semibold transition ${
      isActive(target)
        ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)]'
        : 'text-[var(--text-secondary)] hover:bg-[var(--bg-canvas)] hover:text-[var(--text-primary)]'
    }`;

  return (
    <header className="sticky top-0 z-40 border-b border-[var(--border-warm)] bg-[var(--bg-surface)]/95 backdrop-blur-md">
      <div className="mx-auto flex h-[57px] max-w-[1320px] items-center justify-between gap-4 px-4 sm:px-6">
        {/* Brand & Primary Links */}
        <div className="flex items-center gap-5">
          <Link
            to="/"
            className="flex shrink-0 items-center gap-2"
            onClick={() => setMobileOpen(false)}
          >
            <span className="grid h-8 w-8 place-items-center rounded-lg bg-[var(--brand-primary)] text-xs font-extrabold tracking-tight text-white">
              {storeInitials || <i className="fa-solid fa-utensils text-xs" aria-hidden="true" />}
            </span>
            <div className="leading-tight">
              <span className="block text-[15px] font-extrabold tracking-tight text-[var(--text-primary)]">
                {storeName || 'Online Ordering'}
              </span>
              <span className="hidden text-[11px] font-medium text-[var(--text-muted)] sm:block">
                {cityState ? `${cityState} · Pickup & Delivery` : 'Pickup & Delivery'}
              </span>
            </div>
          </Link>

          <nav className="hidden items-center gap-1 lg:flex" aria-label="Main navigation">
            <Link className={navLinkClass('#/')} to="/">
              Menu
            </Link>
            {userData && (
              <Link className={navLinkClass('#/allorders')} to="/allorders">
                {CART_COPY.orders}
              </Link>
            )}
          </nav>
        </div>

        {/* Right Actions */}
        <div className="flex items-center gap-2">
          {!isMenuHome && (
            <button
              type="button"
              onClick={onOpenCart}
              aria-label="Open Cart"
              className="relative inline-flex items-center gap-2 rounded-full border border-[var(--border-warm)] bg-[var(--bg-surface)] px-3.5 py-1.5 text-sm font-semibold text-[var(--text-primary)] transition hover:border-[var(--brand-primary)] hover:bg-[var(--brand-soft)] hover:text-[var(--brand-primary)]"
            >
              <i className={`${CART_COPY.iconClass} text-[var(--brand-primary)]`} />
              <span className="hidden sm:inline">{CART_COPY.navLabel}</span>
              <span className="rounded-full bg-[var(--brand-primary)] px-2 py-0.5 text-[11px] font-bold leading-none text-white tabular-nums">
                {numOfCartItems || 0}
              </span>
            </button>
          )}

          <div className="hidden items-center gap-2 lg:flex">
            {userData ? (
              <>
                {userData.is_guest && (
                  <div className="flex items-center gap-2">
                    <span className="rounded-full bg-[var(--bg-canvas)] px-2.5 py-1 text-xs font-semibold text-[var(--text-secondary)]">
                      Guest
                    </span>
                    <Link
                      to="/upgrade"
                      className="rounded-lg bg-[var(--brand-soft)] px-3 py-1.5 text-xs font-semibold text-[var(--brand-primary)] transition hover:opacity-90"
                    >
                      Upgrade / Bind
                    </Link>
                  </div>
                )}
                <button
                  type="button"
                  onClick={() => deleteUserData()}
                  className="rounded-lg px-3 py-1.5 text-sm font-medium text-[var(--text-secondary)] transition hover:bg-[var(--bg-canvas)] hover:text-[var(--text-primary)]"
                >
                  Logout
                </button>
              </>
            ) : (
              <>
                <Link className={navLinkClass('#/login')} to="/login">
                  Login
                </Link>
                <Link
                  to="/register"
                  className="rounded-lg bg-[var(--brand-primary)] px-3.5 py-1.5 text-sm font-semibold text-white transition hover:bg-[var(--brand-hover)]"
                >
                  Register
                </Link>
              </>
            )}
          </div>

          {/* Mobile Menu Toggle */}
          <button
            type="button"
            onClick={() => setMobileOpen((prev) => !prev)}
            aria-label="Toggle navigation"
            aria-expanded={mobileOpen}
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-[var(--border-warm)] text-[var(--text-primary)] hover:bg-[var(--bg-canvas)] lg:hidden"
          >
            <i className={`fa-solid ${mobileOpen ? 'fa-xmark' : 'fa-bars'}`} />
          </button>
        </div>
      </div>

      {/* Mobile Dropdown */}
      {mobileOpen && (
        <div className="border-t border-[var(--border-warm)] bg-[var(--bg-surface)] px-4 py-3.5 lg:hidden">
          <div className="flex flex-col gap-1">
            <Link className={navLinkClass('#/')} to="/" onClick={() => setMobileOpen(false)}>
              Menu
            </Link>
            {userData && (
              <Link
                className={navLinkClass('#/allorders')}
                to="/allorders"
                onClick={() => setMobileOpen(false)}
              >
                Orders
              </Link>
            )}
            <button
              type="button"
              className={`${navLinkClass('#/cart')} text-left`}
              onClick={() => {
                setMobileOpen(false);
                onOpenCart();
              }}
            >
              {CART_COPY.cartCount(numOfCartItems || 0)}
            </button>
          </div>

          <div className="mt-3 border-t border-[var(--border-divider)] pt-3">
            {userData ? (
              <div className="flex flex-wrap items-center gap-2">
                {userData.is_guest && (
                  <>
                    <span className="rounded-full bg-[var(--bg-canvas)] px-2.5 py-1 text-xs font-semibold text-[var(--text-secondary)]">
                      Guest
                    </span>
                    <Link
                      to="/upgrade"
                      onClick={() => setMobileOpen(false)}
                      className="rounded-lg bg-[var(--brand-soft)] px-3 py-1.5 text-xs font-semibold text-[var(--brand-primary)]"
                    >
                      Upgrade / Bind
                    </Link>
                  </>
                )}
                <button
                  type="button"
                  onClick={() => {
                    setMobileOpen(false);
                    deleteUserData();
                  }}
                  className="rounded-lg bg-[var(--bg-canvas)] px-3 py-1.5 text-sm font-medium text-[var(--text-primary)]"
                >
                  Logout
                </button>
              </div>
            ) : (
              <div className="flex items-center gap-2">
                <Link
                  to="/login"
                  onClick={() => setMobileOpen(false)}
                  className="flex-1 rounded-lg border border-[var(--border-warm)] py-2 text-center text-sm font-semibold text-[var(--text-primary)]"
                >
                  Login
                </Link>
                <Link
                  to="/register"
                  onClick={() => setMobileOpen(false)}
                  className="flex-1 rounded-lg bg-[var(--brand-primary)] py-2 text-center text-sm font-semibold text-white"
                >
                  Register
                </Link>
              </div>
            )}
          </div>
        </div>
      )}
    </header>
  );
}
