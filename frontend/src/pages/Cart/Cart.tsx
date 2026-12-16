import { useContext, useEffect, useLayoutEffect, useState } from 'react';
import { Link } from 'react-router-dom';

import CartItemView from './CartItemView';
import { CartItem, cartContext } from '../../contexts/CartContext';
import { CART_COPY } from '../../copy/cart';
import { formatCents } from '../../utils/currency';

export default function Cart({ changeHref }: { changeHref: (value: string) => void }) {
  const [totalCartCents, setTotalCartCents] = useState(0);
  const { cartItems, numOfCartItems } = useContext(cartContext);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    if (Array.isArray(cartItems)) {
      setTotalCartCents(
        cartItems
          .map((item: CartItem) => item.unit_price_cents * item.num)
          .reduce((sum: number, current: number) => sum + current, 0)
      );
    }
    changeHref(window.location.hash);
  }, [cartItems, changeHref]);

  if (!cartItems) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-[var(--brand-primary)]">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  if (numOfCartItems === 0) {
    return (
      <div className="mx-auto my-12 max-w-md rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] p-10 text-center shadow-xs">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-[var(--bg-canvas)] text-[var(--text-muted)]">
          <i className={`${CART_COPY.iconClass} text-2xl`} />
        </div>
        <h2 className="text-xl font-bold text-[var(--text-primary)]">{CART_COPY.emptyTitle}</h2>
        <p className="mt-1 text-sm text-[var(--text-muted)]">{CART_COPY.emptyHint}</p>
        <Link
          to="/"
          className="mt-6 inline-block rounded-xl bg-[var(--brand-primary)] px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-[var(--brand-hover)]"
        >
          Browse Menu
        </Link>
      </div>
    );
  }

  return (
    <section>
      <div className="mb-6 flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="text-2xl font-bold tracking-tight text-[var(--text-primary)]">
          {CART_COPY.title}
        </h2>
        <span className="text-sm font-medium text-[var(--text-muted)]">
          {numOfCartItems} {numOfCartItems === 1 ? 'item' : 'items'}
        </span>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] px-5 py-2 shadow-xs lg:col-span-8">
          {cartItems.map((product: CartItem) => (
            <CartItemView key={product.id} {...product} />
          ))}
        </div>

        <aside className="lg:col-span-4">
          <div className="sticky top-24 rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] p-6 shadow-xs">
            <h3 className="text-lg font-bold text-[var(--text-primary)]">
              {CART_COPY.orderSummary}
            </h3>
            <div className="mt-4 space-y-2.5 text-sm">
              <div className="flex justify-between text-[var(--text-secondary)]">
                <span>Subtotal</span>
                <span>{formatCents(totalCartCents)}</span>
              </div>
              <div className="flex justify-between border-t border-[var(--border-divider)] pt-3 text-base font-bold text-[var(--text-primary)]">
                <span>Estimated Subtotal</span>
                <span className="text-[var(--brand-primary)]">{formatCents(totalCartCents)}</span>
              </div>
            </div>

            <div className="mt-6 space-y-2.5">
              <Link
                to="/checkout"
                className="flex w-full items-center justify-center gap-2 rounded-xl bg-[var(--brand-primary)] px-4 py-3 text-sm font-semibold text-white shadow-xs transition hover:bg-[var(--brand-hover)]"
              >
                <span>{CART_COPY.checkout}</span>
                <i className="fa-solid fa-arrow-right text-xs" />
              </Link>

              <div className="grid grid-cols-2 gap-2 pt-1">
                <Link
                  to="/onlinepay"
                  className="flex items-center justify-center gap-1.5 rounded-xl border border-[var(--border-warm)] bg-[var(--bg-canvas)] px-3 py-2 text-xs font-semibold text-[var(--text-secondary)] transition hover:border-[var(--brand-primary)] hover:text-[var(--brand-primary)]"
                >
                  <i className="fa-brands fa-cc-visa" />
                  <span>Online Pay</span>
                </Link>
                <Link
                  to="/cashorder"
                  className="flex items-center justify-center gap-1.5 rounded-xl border border-[var(--border-warm)] bg-[var(--bg-canvas)] px-3 py-2 text-xs font-semibold text-[var(--text-secondary)] transition hover:border-[var(--brand-primary)] hover:text-[var(--brand-primary)]"
                >
                  <i className="fa-solid fa-money-bill" />
                  <span>Cash order</span>
                </Link>
              </div>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
