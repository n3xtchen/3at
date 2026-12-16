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

    const makeOrder = (status: number) => ({
      data: {
        id: 42,
        order_number: '202607190042',
        subtotal_cents: 1850,
        tax_cents: 0,
        delivery_fee_cents: 0,
        tip_cents: 0,
        total_cents: 1850,
        status,
        items: [
          {
            id: 7,
            product_id: 5,
            variant_id: 7,
            item_code: 'A1',
            product_name: 'Fried Shrimp & Crab Stick',
            variant_name: 'Combo',
            selected_modifiers: [
              {
                group_id: 5,
                group_code: 'happy_meal_side',
                group_title: 'Side Choice',
                option_id: 10,
                option_name: 'w. Fried Rice',
                extra_price_cents: 75,
              },
            ],
            special_instructions: '',
            stock_deducted_qty: 2,
            base_price_cents: 850,
            modifiers_price_cents: 75,
            unit_price_cents: 925,
            quantity: 2,
            subtotal_cents: 1850,
          },
        ],
      },
    });

    vi.mocked(ordersApi.detail)
      .mockResolvedValueOnce(makeOrder(1) as never)
      .mockResolvedValueOnce(makeOrder(1) as never)
      .mockResolvedValueOnce(makeOrder(2) as never);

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
      expect(screen.getByText(/Fried Shrimp & Crab Stick/)).toBeInTheDocument();
      expect(screen.getByText('Total Order Price : $18.50')).toBeInTheDocument();
      expect(screen.getByRole('button', { name: 'Refresh Order Status' })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: 'Refresh Order Status' }));

    await waitFor(() => {
      expect(paymentsApi.sync).toHaveBeenCalledTimes(2);
      expect(ordersApi.detail).toHaveBeenCalledTimes(3);
      expect(screen.getByText('Paid')).toBeInTheDocument();
    });
  });
});
