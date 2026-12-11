import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import OrderDetails from './OrderDetails';
import { ordersApi } from '../../api/orders';
import { paymentsApi } from '../../api/payments';

vi.mock('../../api/orders', () => ({
  ordersApi: {
    detail: vi.fn(),
  },
}));

vi.mock('../../api/payments', () => ({
  paymentsApi: {
    sync: vi.fn(),
  },
}));

describe('OrderDetails', () => {
  it('fetches and displays order details by order id and supports manual refresh', async () => {
    vi.mocked(paymentsApi.sync)
      .mockRejectedValueOnce(new Error('temporary network error'))
      .mockResolvedValueOnce({ data: { message: 'Order payment synced' } } as never);

    vi.mocked(ordersApi.detail)
      .mockResolvedValueOnce({
        data: {
          id: 42,
          order_number: '202607190042',
          amount: 299.5,
          status: 1,
          items: [
            {
              id: 7,
              product_id: 1,
              product_name: 'Wireless Mouse',
              quantity: 2,
              price: 149.75,
              total: 299.5,
            },
          ],
        },
      } as never)
      .mockResolvedValueOnce({
        data: {
          id: 42,
          order_number: '202607190042',
          amount: 299.5,
          status: 1,
          items: [
            {
              id: 7,
              product_id: 1,
              product_name: 'Wireless Mouse',
              quantity: 2,
              price: 149.75,
              total: 299.5,
            },
          ],
        },
      } as never)
      .mockResolvedValueOnce({
        data: {
          id: 42,
          order_number: '202607190042',
          amount: 299.5,
          status: 2,
          items: [
            {
              id: 7,
              product_id: 1,
              product_name: 'Wireless Mouse',
              quantity: 2,
              price: 149.75,
              total: 299.5,
            },
          ],
        },
      } as never);

    render(
      <MemoryRouter initialEntries={['/orderdetails/42']}>
        <Routes>
          <Route path='/orderdetails/:id' element={<OrderDetails />} />
        </Routes>
      </MemoryRouter>
    );

    await waitFor(() => {
      expect(paymentsApi.sync).toHaveBeenCalledWith(42);
      expect(ordersApi.detail).toHaveBeenCalledWith(42);
      expect(screen.getByText('Wireless Mouse')).toBeInTheDocument();
      expect(screen.getByText('Total Order Price : 299.5')).toBeInTheDocument();
      expect(screen.getByRole('button', { name: '刷新订单状态' })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: '刷新订单状态' }));

    await waitFor(() => {
      expect(paymentsApi.sync).toHaveBeenCalledTimes(2);
      expect(ordersApi.detail).toHaveBeenCalledTimes(3);
      expect(screen.getByText('Paid')).toBeInTheDocument();
    });
  });
});
