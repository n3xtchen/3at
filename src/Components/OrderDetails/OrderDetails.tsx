import { useCallback, useEffect, useLayoutEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { ordersApi } from '../../api/orders';
import type { OrderDto } from '../../types/api';

function renderOrderStatus(status: number) {
  switch (status) {
    case 2:
      return <span className='bg-main text-center text-white py-2 btn'>Paid</span>;
    case 3:
      return <span className='bg-secondary text-center text-white py-2 btn'>Cancelled</span>;
    case 4:
      return <span className='bg-info text-center text-white py-2 btn'>Refunded</span>;
    case 5:
      return <span className='bg-success text-center text-white py-2 btn'>Completed</span>;
    default:
      return <span className='bg-warning text-center text-dark py-2 btn'>Unpaid</span>;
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
        setOrder(data);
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
      <div className='w-100 vh-100 d-flex justify-content-center align-items-center text-main fa-3x'>
        <i className='fas fa-spinner fa-spin'></i>
      </div>
    );
  }

  if (error || !order) {
    return (
      <div className='mt-5 text-center'>
        <div className='alert alert-warning d-inline-block px-4 py-3'>
          <p className='mb-2'>{error || 'Order not found'}</p>
          <Link to='/allorders' className='btn bg-main text-white'>
            Back to Orders
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className='mt-5 order-details'>
      <h2>Order Details</h2>
      <h3 className='h6 text-main'>Total Order Price : {order.amount}</h3>
      <div className='d-flex align-items-center gap-3 my-2'>
        {renderOrderStatus(order.status)}
        {order.status === 1 && (
          <button
            type='button'
            className='btn btn-outline-secondary btn-sm'
            disabled={isRefreshing}
            onClick={() => loadOrder(true)}
          >
            {isRefreshing ? '刷新中...' : '刷新订单状态'}
          </button>
        )}
      </div>
      {order.status === 1 && (
        <p className='text-muted small mb-3'>
          订单当前为未支付状态；如果您刚完成在线支付，请稍候点击“刷新订单状态”同步最新结果。
        </p>
      )}

      {order.items.map((product) => (
        <div
          key={product.id ?? product.product_id}
          className='row justify-content-around my-2 px-0 py-4 cart-item align-items-center py-2 border-bottom'
        >
          <div className='col-lg-10 col-md-8 col-6 d-flex align-items-center'>
            <div className='cart-img mx-2 d-flex align-items-center justify-content-center bg-light'>
              <i className='fa-solid fa-box text-main'></i>
            </div>
            <div>
              <h6>{product.product_name}</h6>
              <h6 className='text-main'>price : {product.price}</h6>
            </div>
          </div>
          <div className='col-lg-2 col-md-4 col-6'>
            <h6 className='text-main h5'>count : {product.quantity}</h6>
          </div>
        </div>
      ))}
    </div>
  );
}
