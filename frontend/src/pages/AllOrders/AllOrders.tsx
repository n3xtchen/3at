import { useContext, useEffect, useLayoutEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { cartContext } from '../../contexts/CartContext';
import type { OrderDto } from '../../types/api';
import { formatCents } from '../../utils/currency';

function getOrderStatusBadge(status: number) {
  switch (status) {
    case 2:
      return (
        <span className="rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700">
          Paid
        </span>
      );
    case 3:
      return (
        <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-semibold text-slate-600">
          Cancelled
        </span>
      );
    case 4:
      return (
        <span className="rounded-full bg-sky-50 px-2.5 py-0.5 text-xs font-semibold text-sky-700">
          Refunded
        </span>
      );
    case 5:
      return (
        <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-semibold text-emerald-800">
          Completed
        </span>
      );
    default:
      return (
        <span className="rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-semibold text-amber-700">
          Unpaid
        </span>
      );
  }
}

export default function AllOrders({ changeHref }: { changeHref: (value: string) => void }) {
  const [orders, setOrders] = useState<OrderDto[] | null>(null);
  const { getUserOrders } = useContext(cartContext);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  async function getOrders() {
    const { data } = await getUserOrders();
    setOrders(data);
  }

  useEffect(() => {
    changeHref(window.location.hash);
    getOrders();
  }, []);

  if (!orders) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  if (orders.length === 0) {
    return (
      <div className="mx-auto my-12 max-w-md rounded-2xl border border-slate-200 bg-white p-10 text-center shadow-xs">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-slate-100 text-slate-400">
          <i className="fa-solid fa-box-open text-2xl" />
        </div>
        <h2 className="text-xl font-bold text-slate-900">No Orders Yet</h2>
        <p className="mt-1 text-sm text-slate-500">Your placed orders will appear here.</p>
        <Link
          to="/products"
          className="mt-6 inline-block rounded-xl bg-emerald-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-700"
        >
          Start Shopping
        </Link>
      </div>
    );
  }

  return (
    <section>
      <div className="mb-6">
        <h2 className="text-2xl font-bold tracking-tight text-slate-900">
          Get Your <span className="text-emerald-600">Orders</span>
        </h2>
        <p className="mt-1 text-sm text-slate-500">Track your recent orders and payment status.</p>
      </div>

      <div className="space-y-3">
        {orders.map((order) => {
          const itemCount = order.items?.reduce((sum, item) => sum + (item.quantity || 0), 0) ?? 0;
          const formattedDate = order.created_at
            ? new Date(order.created_at).toLocaleDateString()
            : null;

          return (
            <Link
              key={order.id}
              to={`/orderdetails/${order.id}`}
              className="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs transition hover:border-emerald-300 hover:shadow-md sm:flex-row sm:items-center"
            >
              <div className="flex items-start gap-4">
                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600">
                  <i className="fa-solid fa-box text-lg" />
                </div>
                <div>
                  <div className="flex flex-wrap items-center gap-2.5">
                    <span className="text-base font-bold text-slate-900">
                      Order #{order.order_number || order.id}
                    </span>
                    {getOrderStatusBadge(order.status)}
                  </div>
                  <div className="mt-1 flex flex-wrap items-center gap-3 text-xs text-slate-500">
                    {formattedDate && <span>{formattedDate}</span>}
                    {itemCount > 0 && <span>{itemCount} {itemCount === 1 ? 'item' : 'items'}</span>}
                    {order.address?.address && (
                      <span className="truncate max-w-xs">{order.address.address}</span>
                    )}
                  </div>
                </div>
              </div>

              <div className="flex items-center justify-between gap-4 sm:justify-end">
                <div className="text-left sm:text-right">
                  <div className="text-base font-bold text-slate-900">{formatCents(order.total_cents)}</div>
                  <span className="text-xs font-semibold text-emerald-600">View Details →</span>
                </div>
              </div>
            </Link>
          );
        })}
      </div>
    </section>
  );
}
