import { Link } from 'react-router-dom';
import { CART_COPY } from '../../copy/cart';

export default function Footer() {
  return (
    <footer className="mt-16 border-t border-[var(--border-warm)] bg-[var(--bg-surface)]">
      <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-4 px-4 py-8 text-sm text-[var(--text-muted)] sm:flex-row sm:px-6 lg:px-8">
        <div className="flex items-center gap-3">
          <span className="grid h-7 w-7 place-items-center rounded-lg bg-[var(--brand-primary)] text-[11px] font-extrabold text-white">
            3AT
          </span>
          <span className="font-semibold text-[var(--text-primary)]">3AT Kitchen</span>
          <span>· New York, NY</span>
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
