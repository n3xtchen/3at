import { useContext, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import logo from '../../assets/img/freshcart-logo.svg';
import { cartContext } from '../../contexts/CartContext';
import { wishlistContext } from '../../contexts/WishListContext';
import type { SessionUser } from '../../types/api';

interface NavbarProps {
  userData: SessionUser | null;
  deleteUserData: (callBackend?: boolean) => void | Promise<void>;
  hash: string | null;
  onOpenCart: () => void;
}

export default function Navbar({ userData, deleteUserData, hash, onOpenCart }: NavbarProps) {
  const { numOfCartItems } = useContext(cartContext);
  const { numOfWishListItems } = useContext(wishlistContext);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const navigate = useNavigate();

  const isActive = (target: string) => {
    if (target === '#/') {
      return !hash || hash === '#/' || hash === '';
    }
    return hash === target;
  };

  const navLinkClass = (target: string) =>
    `rounded-lg px-3 py-1.5 text-sm font-medium transition ${
      isActive(target)
        ? 'bg-emerald-50 text-emerald-700 font-semibold'
        : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
    }`;

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setMobileOpen(false);
    navigate('/products');
  };

  return (
    <header className="sticky top-0 z-40 border-b border-slate-200/80 bg-white/90 backdrop-blur-md">
      <div className="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-3 sm:px-6 lg:px-8">
        {/* Brand & Desktop Links */}
        <div className="flex items-center gap-6">
          <Link to="/" className="flex shrink-0 items-center" onClick={() => setMobileOpen(false)}>
            <img src={logo} alt="FreshCart" className="h-7 w-auto" />
          </Link>

          <nav className="hidden items-center gap-1 lg:flex" aria-label="Main navigation">
            <Link className={navLinkClass('#/')} to="/">
              Home
            </Link>
            <Link className={navLinkClass('#/products')} to="/products">
              Products
            </Link>
            <Link className={navLinkClass('#/categories')} to="/categories">
              Categories
            </Link>
            {userData && (
              <Link className={navLinkClass('#/allorders')} to="/allorders">
                Orders
              </Link>
            )}
          </nav>
        </div>

        {/* Search Bar (Desktop) */}
        <form onSubmit={handleSearchSubmit} className="hidden max-w-xs flex-1 md:flex">
          <div className="relative w-full">
            <i className="fa-solid fa-magnifying-glass pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-xs text-slate-400" />
            <input
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search fresh groceries..."
              aria-label="Search products"
              className="w-full rounded-full border border-slate-200 bg-slate-50 py-1.5 pr-4 pl-8 text-sm text-slate-800 placeholder:text-slate-400 focus:border-emerald-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-emerald-500/20"
            />
          </div>
        </form>

        {/* Right Actions */}
        <div className="flex items-center gap-2">
          {userData && !userData.is_guest && (
            <Link
              to="/wishlist"
              aria-label="Wishlist"
              className="relative inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-600"
            >
              <i className="fa-solid fa-heart text-rose-500" />
              {numOfWishListItems > 0 && (
                <span className="rounded-full bg-rose-500 px-1.5 py-0.5 text-[11px] font-bold leading-none text-white">
                  {numOfWishListItems}
                </span>
              )}
            </Link>
          )}

          <button
            type="button"
            onClick={onOpenCart}
            aria-label="Open Cart"
            className="relative inline-flex items-center gap-2 rounded-full border border-slate-200 bg-white px-3.5 py-1.5 text-sm font-semibold text-slate-800 transition hover:border-emerald-500 hover:bg-emerald-50 hover:text-emerald-700"
          >
            <i className="fa-solid fa-cart-shopping text-emerald-600" />
            <span className="hidden sm:inline">Cart</span>
            <span className="rounded-full bg-emerald-600 px-2 py-0.5 text-[11px] font-bold leading-none text-white">
              {numOfCartItems || 0}
            </span>
          </button>

          <div className="hidden items-center gap-2 lg:flex">
            {userData ? (
              <>
                {userData.is_guest && (
                  <div className="flex items-center gap-2">
                    <span className="rounded-full bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-600">
                      Guest
                    </span>
                    <Link
                      to="/upgrade"
                      className="rounded-lg bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-700 transition hover:bg-emerald-100"
                    >
                      Upgrade / Bind
                    </Link>
                  </div>
                )}
                <button
                  type="button"
                  onClick={() => deleteUserData()}
                  className="rounded-lg px-3 py-1.5 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900"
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
                  className="rounded-lg bg-emerald-600 px-3.5 py-1.5 text-sm font-semibold text-white transition hover:bg-emerald-700"
                >
                  Register
                </Link>
              </>
            )}
          </div>

          {/* Mobile Hamburger */}
          <button
            type="button"
            onClick={() => setMobileOpen((prev) => !prev)}
            aria-label="Toggle navigation"
            aria-expanded={mobileOpen}
            className="inline-flex h-9 w-9 items-center justify-center rounded-lg border border-slate-200 text-slate-700 hover:bg-slate-100 lg:hidden"
          >
            <i className={`fa-solid ${mobileOpen ? 'fa-xmark' : 'fa-bars'}`} />
          </button>
        </div>
      </div>

      {/* Mobile Menu */}
      {mobileOpen && (
        <div className="border-t border-slate-200 bg-white px-4 py-4 lg:hidden">
          <form onSubmit={handleSearchSubmit} className="mb-3 md:hidden">
            <input
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search fresh groceries..."
              className="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none"
            />
          </form>
          <div className="flex flex-col gap-1">
            <Link className={navLinkClass('#/')} to="/" onClick={() => setMobileOpen(false)}>
              Home
            </Link>
            <Link className={navLinkClass('#/products')} to="/products" onClick={() => setMobileOpen(false)}>
              Products
            </Link>
            <Link className={navLinkClass('#/categories')} to="/categories" onClick={() => setMobileOpen(false)}>
              Categories
            </Link>
            {userData && (
              <Link className={navLinkClass('#/allorders')} to="/allorders" onClick={() => setMobileOpen(false)}>
                Orders
              </Link>
            )}
            <Link className={navLinkClass('#/cart')} to="/cart" onClick={() => setMobileOpen(false)}>
              Shop Cart ({numOfCartItems || 0})
            </Link>
          </div>

          <div className="mt-3 border-t border-slate-100 pt-3">
            {userData ? (
              <div className="flex flex-wrap items-center gap-2">
                {userData.is_guest && (
                  <>
                    <span className="rounded-full bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-600">
                      Guest
                    </span>
                    <Link
                      to="/upgrade"
                      onClick={() => setMobileOpen(false)}
                      className="rounded-lg bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-700"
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
                  className="rounded-lg bg-slate-100 px-3 py-1.5 text-sm font-medium text-slate-700"
                >
                  Logout
                </button>
              </div>
            ) : (
              <div className="flex items-center gap-2">
                <Link
                  to="/login"
                  onClick={() => setMobileOpen(false)}
                  className="flex-1 rounded-lg border border-slate-200 py-2 text-center text-sm font-semibold text-slate-700"
                >
                  Login
                </Link>
                <Link
                  to="/register"
                  onClick={() => setMobileOpen(false)}
                  className="flex-1 rounded-lg bg-emerald-600 py-2 text-center text-sm font-semibold text-white"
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
