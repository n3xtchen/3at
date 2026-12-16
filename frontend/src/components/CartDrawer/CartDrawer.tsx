import { useContext } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { CartItem, cartContext } from '../../contexts/CartContext';
import { CART_COPY } from '../../copy/cart';
import SmartImage from '../SmartImage/SmartImage';
import { formatCents } from '../../utils/currency';

interface CartDrawerProps {
  isOpen: boolean;
  onClose: () => void;
}

export default function CartDrawer({ isOpen, onClose }: CartDrawerProps) {
  const { cartItems, numOfCartItems, updateItem, deleteItem } = useContext(cartContext);
  const navigate = useNavigate();

  if (!isOpen) {
    return null;
  }

  const items: CartItem[] = Array.isArray(cartItems) ? cartItems : [];
  const subtotalCents = items.reduce((sum, item) => sum + item.unit_price_cents * item.num, 0);

  const handleNavigate = (to: string) => {
    onClose();
    navigate(to);
  };

  return (
    <div
      className="fixed inset-0 z-50 flex justify-end"
      role="dialog"
      aria-modal="true"
      aria-label={CART_COPY.title}
    >
      <div
        className="fixed inset-0 bg-slate-900/40 backdrop-blur-xs transition-opacity"
        onClick={onClose}
      />

      <aside className="relative z-10 flex h-full w-full max-w-md flex-col bg-[var(--bg-surface)] shadow-2xl">
        <div className="flex items-center justify-between border-b border-[var(--border-warm)] px-5 py-4">
          <div className="flex items-center gap-2">
            <i className={`${CART_COPY.iconClass} text-[var(--brand-primary)]`} />
            <h2 className="text-lg font-bold text-[var(--text-primary)]">{CART_COPY.title}</h2>
            <span className="rounded-full bg-[var(--brand-soft)] px-2.5 py-0.5 text-xs font-semibold text-[var(--brand-primary)]">
              {numOfCartItems} {numOfCartItems === 1 ? 'item' : 'items'}
            </span>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close cart drawer"
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-[var(--border-warm)] text-[var(--text-secondary)] transition hover:bg-[var(--bg-canvas)] hover:text-[var(--text-primary)]"
          >
            <i className="fa-solid fa-xmark" />
          </button>
        </div>

        <div className="flex-1 overflow-y-auto px-5 py-4">
          {items.length === 0 ? (
            <div className="flex h-full flex-col items-center justify-center py-12 text-center">
              <div className="mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-[var(--bg-canvas)] text-[var(--text-muted)]">
                <i className={`${CART_COPY.iconClass} text-2xl`} />
              </div>
              <p className="text-base font-semibold text-[var(--text-primary)]">
                {CART_COPY.emptyTitle}
              </p>
              <p className="mt-1 text-sm text-[var(--text-muted)]">{CART_COPY.emptyHint}</p>
              <button
                type="button"
                onClick={() => handleNavigate('/')}
                className="mt-5 rounded-xl bg-[var(--brand-primary)] px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-[var(--brand-hover)]"
              >
                Browse Menu
              </button>
            </div>
          ) : (
            <ul className="divide-y divide-[var(--border-divider)]">
              {items.map((item) => (
                <li key={item.id} className="flex items-start gap-3 py-4">
                  <Link
                    to={`/productDetails/${item.product_id || item.id}`}
                    onClick={onClose}
                    className="h-16 w-16 shrink-0 overflow-hidden rounded-xl border border-[var(--border-warm)] bg-[var(--bg-canvas)] p-1.5"
                  >
                    <SmartImage
                      src={item.img_path}
                      alt={item.title || item.name}
                      className="h-full w-full object-contain"
                    />
                  </Link>
                  <div className="min-w-0 flex-1">
                    <Link
                      to={`/productDetails/${item.product_id || item.id}`}
                      onClick={onClose}
                      className="block truncate text-sm font-semibold text-[var(--text-primary)] hover:text-[var(--brand-primary)]"
                    >
                      {item.title || item.name}
                    </Link>
                    {item.variant_name && (
                      <p className="text-[11px] font-medium text-[var(--text-secondary)]">
                        {item.variant_name}
                      </p>
                    )}
                    {item.selected_modifiers && item.selected_modifiers.length > 0 && (
                      <p className="truncate text-[11px] text-[var(--text-secondary)]">
                        {item.selected_modifiers.map((m) => m.option_name).join(', ')}
                      </p>
                    )}
                    <p className="mt-0.5 text-xs text-[var(--text-muted)]">
                      {formatCents(item.unit_price_cents)} each
                    </p>
                    <div className="mt-2 flex items-center gap-2">
                      <div className="inline-flex items-center rounded-lg border border-[var(--border-warm)] bg-[var(--bg-canvas)]">
                        <button
                          type="button"
                          onClick={() => updateItem(item.id, item.num - 1)}
                          className="px-2.5 py-1 text-xs font-bold text-[var(--text-primary)] hover:bg-white"
                          aria-label={`Decrease quantity of ${item.title || item.name}`}
                        >
                          -
                        </button>
                        <span className="px-2.5 text-xs font-semibold text-[var(--text-primary)]">
                          {item.num}
                        </span>
                        <button
                          type="button"
                          onClick={() => updateItem(item.id, item.num + 1)}
                          className="px-2.5 py-1 text-xs font-bold text-[var(--text-primary)] hover:bg-white"
                          aria-label={`Increase quantity of ${item.title || item.name}`}
                        >
                          +
                        </button>
                      </div>
                      <button
                        type="button"
                        onClick={() => deleteItem(item.id)}
                        className="text-xs font-medium text-rose-600 hover:text-rose-700"
                      >
                        Remove
                      </button>
                    </div>
                  </div>
                  <div className="text-right text-sm font-bold tabular-nums text-[var(--text-primary)]">
                    {formatCents(item.unit_price_cents * item.num)}
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>

        {items.length > 0 && (
          <div className="border-t border-[var(--border-warm)] bg-[var(--bg-canvas)] px-5 py-4">
            <div className="mb-3 flex items-center justify-between text-sm">
              <span className="text-[var(--text-secondary)]">Subtotal</span>
              <span className="text-lg font-bold tabular-nums text-[var(--text-primary)]">
                {formatCents(subtotalCents)}
              </span>
            </div>
            <button
              type="button"
              onClick={() => handleNavigate('/checkout')}
              className="w-full rounded-xl bg-[var(--brand-primary)] px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition hover:bg-[var(--brand-hover)]"
            >
              {CART_COPY.checkout} · {formatCents(subtotalCents)}
            </button>
          </div>
        )}
      </aside>
    </div>
  );
}
