import { useCallback, useEffect, useLayoutEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { ordersApi } from '../../api/orders';
import { paymentsApi } from '../../api/payments';
import type { OrderDto } from '../../types/api';

function renderOrderStatus(status: number) {
  switch (status) {
    case 2:
      return (
        <span className="inline-flex items-center rounded-full bg-emerald-50 px-3 py-1 text-xs font-semibold text-emerald-700">
          Paid
        </span>
      );
    case 3:
      return (
        <span className="inline-flex items-center rounded-full bg-slate-100 px-3 py-1 text-xs font-semibold text-slate-600">
          Cancelled
        </span>
      );
    case 4:
      return (
        <span className="inline-flex items-center rounded-full bg-sky-50 px-3 py-1 text-xs font-semibold text-sky-700">
          Refunded
        </span>
      );
    case 5:
      return (
        <span className="inline-flex items-center rounded-full bg-emerald-100 px-3 py-1 text-xs font-semibold text-emerald-800">
          Completed
        </span>
      );
    default:
      return (
        <span className="inline-flex items-center rounded-full bg-amber-50 px-3 py-1 text-xs font-semibold text-amber-700">
          Unpaid
        </span>
      );
  }
}

export default function OrderDetails() {
  const [order, setOrder] = useState<OrderDto | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { id } = useParams<{ id: string }>();

  const loadOrder = useCallback(
    async (isManualRefresh = false) => {
      const orderId = Number(id);
      if (!id || !Number.isInteger(orderId) || orderId <= 0) {
        setError('Invalid order ID');
        setIsLoading(false);
        return;
      }

      if (isManualRefresh) {
        setIsRefreshing(true);
      } else {
        setIsLoading(true);
      }
      setError(null);

      try {
        const { data } = await ordersApi.detail(orderId);
        if (data.status === 1) {
          try {
            await paymentsApi.sync(orderId);
            const refreshed = await ordersApi.detail(orderId);
            setOrder(refreshed.data);
          } catch {
            setOrder(data);
          }
        } else {
          setOrder(data);
        }
      } catch {
        setError('Order not found');
        setOrder(null);
      } finally {
        setIsLoading(false);
        setIsRefreshing(false);
      }
    },
    [id]
  );

  useEffect(() => {
    loadOrder(false);
  }, [loadOrder]);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  if (isLoading) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  if (error || !order) {
    return (
      <div className="mx-auto my-12 max-w-md rounded-2xl border border-amber-200 bg-amber-50 p-6 text-center text-amber-900">
        <p className="mb-4 font-semibold">{error || 'Order not found'}</p>
        <Link
          to="/allorders"
          className="inline-block rounded-xl bg-emerald-600 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-700"
        >
          Back to Orders
        </Link>
      </div>
    );
  }

  return (
    <section className="mx-auto max-w-4xl">
      <div className="mb-4">
        <Link to="/allorders" className="text-sm font-semibold text-emerald-600 hover:text-emerald-700">
          ← Back to Orders
        </Link>
      </div>

      <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
        <div className="flex flex-wrap items-start justify-between gap-4 border-b border-slate-100 pb-5">
          <div>
            <h2 className="text-2xl font-bold text-slate-900">Order Details</h2>
            <p className="mt-1 text-sm font-semibold text-emerald-600">
              Total Order Price : {order.amount}
            </p>
          </div>
          <div className="flex items-center gap-3">
            {renderOrderStatus(order.status)}
            {order.status === 1 && (
              <button
                type="button"
                className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
                disabled={isRefreshing}
                onClick={() => loadOrder(true)}
              >
                {isRefreshing ? '刷新中...' : '刷新订单状态'}
              </button>
            )}
          </div>
        </div>

        {order.status === 1 && (
          <div className="mt-4 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-800">
            订单当前为未支付状态；如果您刚完成在线支付，请稍候点击“刷新订单状态”同步最新结果。
          </div>
        )}

        <div className="mt-6 divide-y divide-slate-100">
          {order.items.map((product) => (
            <div
              key={product.id ?? product.product_id}
              className="flex flex-col justify-between gap-4 py-4 sm:flex-row sm:items-center"
            >
              <div className="flex items-center gap-4">
                <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-emerald-600">
                  <i className="fa-solid fa-box text-lg" />
                </div>
                <div>
                  <h3 className="text-sm font-semibold text-slate-900">{product.product_name}</h3>
                  <p className="mt-0.5 text-xs font-medium text-emerald-600">
                    price : {product.price}
                  </p>
                </div>
              </div>
              <div className="text-sm font-semibold text-slate-700 sm:text-right">
                <span>Count : {product.quantity}</span>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
