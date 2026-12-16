import { useContext } from 'react';
import { Link } from 'react-router-dom';
import { cartContext } from '../../contexts/CartContext';
import { useStoreInfo } from '../../contexts/StoreContext';
import { CART_COPY } from '../../copy/cart';
import { getStoreCityState, getStoreInitials } from '../../utils/storeDisplay';

export default function Footer() {
  const { storeInfo: cartStoreInfo } = useContext(cartContext);
  const { storeInfo: ctxStoreInfo } = useStoreInfo();
  const storeInfo = ctxStoreInfo ?? cartStoreInfo;
  const storeName = storeInfo?.name?.trim() || 'Online Ordering';
  const storeInitials = getStoreInitials(storeInfo);
  const cityState = getStoreCityState(storeInfo?.address);

  return (
    <footer className="mt-16 border-t border-[var(--border-warm)] bg-[var(--bg-surface)]">
      <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-4 px-4 py-8 text-sm text-[var(--text-muted)] sm:flex-row sm:px-6 lg:px-8">
        <div className="flex items-center gap-3">
          <span className="grid h-7 w-7 place-items-center rounded-lg bg-[var(--brand-primary)] text-[11px] font-extrabold text-white">
            {storeInitials || <i className="fa-solid fa-utensils text-[11px]" aria-hidden="true" />}
          </span>
          <span className="font-semibold text-[var(--text-primary)]">{storeName}</span>
          {cityState && <span>· {cityState}</span>}
        </div>
        <div className="flex items-center gap-5 font-medium text-[var(--text-secondary)]">
          <Link to="/" className="hover:text-[var(--brand-primary)]">Menu</Link>
          <Link to="/allorders" className="hover:text-[var(--brand-primary)]">{CART_COPY.orders}</Link>
          <Link to="/checkout" className="hover:text-[var(--brand-primary)]">{CART_COPY.checkout}</Link>
        </div>
      </div>
    </footer>
  );
}
