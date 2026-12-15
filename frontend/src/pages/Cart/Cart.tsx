import { useContext, useEffect, useLayoutEffect, useState } from 'react';
import { Link } from 'react-router-dom';

import CartItemView from './CartItemView';
import { CartItem, cartContext } from '../../contexts/CartContext';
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
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  if (numOfCartItems === 0) {
    return (
      <div className="mx-auto my-12 max-w-md rounded-2xl border border-slate-200 bg-white p-10 text-center shadow-xs">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-slate-100 text-slate-400">
          <i className="fa-solid fa-cart-shopping text-2xl" />
        </div>
        <h2 className="text-xl font-bold text-slate-900">Cart is empty</h2>
        <p className="mt-1 text-sm text-slate-500">Looks like you haven&apos;t added anything yet.</p>
        <Link
          to="/products"
          className="mt-6 inline-block rounded-xl bg-emerald-600 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-emerald-700"
        >
          Start Shopping
        </Link>
      </div>
    );
  }

  return (
    <section>
      <div className="mb-6 flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="text-2xl font-bold tracking-tight text-slate-900">Shop Cart</h2>
        <span className="text-sm font-medium text-slate-500">
          {numOfCartItems} {numOfCartItems === 1 ? 'item' : 'items'}
        </span>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="rounded-2xl border border-slate-200 bg-white px-5 py-2 shadow-xs lg:col-span-8">
          {cartItems.map((product: CartItem) => (
            <CartItemView key={product.id} {...product} />
          ))}
        </div>

        <aside className="lg:col-span-4">
          <div className="sticky top-24 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
            <h3 className="text-lg font-bold text-slate-900">Order Summary</h3>
            <div className="mt-4 space-y-2.5 text-sm">
              <div className="flex justify-between text-slate-600">
                <span>Subtotal</span>
                <span>{formatCents(totalCartCents)}</span>
              </div>
              <div className="flex justify-between text-slate-600">
                <span>Shipping</span>
                <span className="font-semibold text-emerald-600">Free</span>
              </div>
              <div className="flex justify-between border-t border-slate-100 pt-3 text-base font-bold text-slate-900">
                <span>Total Cart Price</span>
                <span className="text-emerald-700">{formatCents(totalCartCents)}</span>
              </div>
            </div>

            <div className="mt-6 space-y-2.5">
              <Link
                to="/checkout"
                className="flex w-full items-center justify-center gap-2 rounded-xl bg-emerald-600 px-4 py-3 text-sm font-semibold text-white shadow-xs transition hover:bg-emerald-700"
              >
                <span>Proceed to Checkout</span>
                <i className="fa-solid fa-arrow-right text-xs" />
              </Link>

              <div className="grid grid-cols-2 gap-2 pt-1">
                <Link
                  to="/onlinepay"
                  className="flex items-center justify-center gap-1.5 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs font-semibold text-slate-700 transition hover:border-emerald-300 hover:bg-emerald-50 hover:text-emerald-700"
                >
                  <i className="fa-brands fa-cc-visa" />
                  <span>Online Pay</span>
                </Link>
                <Link
                  to="/cashorder"
                  className="flex items-center justify-center gap-1.5 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs font-semibold text-slate-700 transition hover:border-emerald-300 hover:bg-emerald-50 hover:text-emerald-700"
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
