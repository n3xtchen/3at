import { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import OnlinePay from './OnlinePay';
import Cart from '../Cart/Cart';
import { cartContext } from '../../contexts/CartContext';
import { paymentsApi } from '../../api/payments';

vi.mock('../../api/payments', () => ({
  paymentsApi: {
    createIntent: vi.fn(),
    cancel: vi.fn(),
  },
}));

vi.mock('@vis.gl/react-google-maps', () => ({
  APIProvider: ({ children }: { children: ReactNode }) => <>{children}</>,
  useMapsLibrary: () => null,
}));

vi.mock('@stripe/react-stripe-js', () => ({
  Elements: ({ children }: { children: ReactNode }) => <div data-testid='stripe-elements'>{children}</div>,
  PaymentElement: () => <div data-testid='payment-element'>Mock PaymentElement</div>,
  useStripe: () => ({
    confirmPayment: vi.fn().mockResolvedValue({}),
  }),
  useElements: () => ({}),
}));

describe('OnlinePay two-step flow and Cart entry', () => {
  it('shows friendly notice when VITE_STRIPE_PUB_KEY is missing', () => {
    render(
      <MemoryRouter>
        <cartContext.Provider value={{ cartItems: [], getLoggedUserCart: vi.fn() }}>
          <OnlinePay stripeClientPromise={null} />
        </cartContext.Provider>
      </MemoryRouter>
    );

    expect(screen.getByText(/在线支付尚未配置/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: '使用货到付款' })).toHaveAttribute('href', '/cashorder');
  });

  it('creates PaymentIntent from address form and mounts PaymentElement in step 2', async () => {
    vi.mocked(paymentsApi.createIntent).mockResolvedValueOnce({
      data: {
        order_id: 77,
        order_number: 'ORD-77',
        total_cents: 1850,
        client_secret: 'pi_77_secret_abc',
      },
    } as never);

    const getLoggedUserCart = vi.fn().mockResolvedValue(null);
    const fakeStripePromise = Promise.resolve({} as never);

    render(
      <MemoryRouter>
        <cartContext.Provider
          value={{
            cartItems: [
              {
                id: 1,
                product_id: 5,
                variant_id: 7,
                item_code: 'A1',
                name: 'Fried Shrimp & Crab Stick',
                title: 'Fried Shrimp & Crab Stick',
                variant_name: 'Combo',
                img_path: '/img.png',
                options_hash: 'abc',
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
                special_instructions: 'extra crispy',
                base_price_cents: 850,
                modifiers_price_cents: 75,
                unit_price_cents: 925,
                num: 2,
                subtotal_cents: 1850,
              },
            ],
            getLoggedUserCart,
          }}
        >
          <OnlinePay stripeClientPromise={fakeStripePromise} />
        </cartContext.Provider>
      </MemoryRouter>
    );

    fireEvent.change(screen.getByLabelText(/Address Details/i), {
      target: { value: '123 Main St' },
    });
    fireEvent.change(screen.getByLabelText(/Phone/i), {
      target: { value: '13800138000' },
    });
    fireEvent.change(screen.getByLabelText(/City/i), {
      target: { value: 'New York' },
    });

    const submitButton = screen.getByRole('button', { name: '提交地址并继续支付' });
    await waitFor(() => expect(submitButton).toBeEnabled());
    fireEvent.click(submitButton);

    await waitFor(() => {
      expect(paymentsApi.createIntent).toHaveBeenCalledWith({
        address: {
          name: 'Customer',
          phone: '13800138000',
          address: '123 Main St, New York',
        },
        order_items: [
          {
            variant_id: 7,
            quantity: 2,
            selected_modifiers: [{ group_id: 5, option_id: 10 }],
            special_instructions: 'extra crispy',
          },
        ],
      });
      expect(screen.getByTestId('stripe-elements')).toBeInTheDocument();
      expect(screen.getByTestId('payment-element')).toBeInTheDocument();
      expect(screen.getByText(/待支付订单号: #77/)).toBeInTheDocument();
      expect(screen.getByText(/应付金额: \$18\.50/)).toBeInTheDocument();
      expect(screen.getByRole('button', { name: 'Pay Now' })).toBeInTheDocument();
    });
  });

  it('enables Online Pay link in Cart', () => {
    render(
      <MemoryRouter>
        <cartContext.Provider
          value={{
            cartItems: [
              {
                id: 1,
                product_id: 1,
                variant_id: 1,
                item_code: '1',
                name: 'Roast Pork Egg Roll',
                title: 'Roast Pork Egg Roll',
                variant_name: 'Regular',
                img_path: '/img.png',
                options_hash: 'h1',
                selected_modifiers: [],
                special_instructions: '',
                base_price_cents: 195,
                modifiers_price_cents: 0,
                unit_price_cents: 195,
                num: 1,
                subtotal_cents: 195,
              },
            ],
            numOfCartItems: 1,
          }}
        >
          <Cart changeHref={() => {}} />
        </cartContext.Provider>
      </MemoryRouter>
    );

    expect(screen.getByRole('link', { name: /Online Pay/i })).toHaveAttribute('href', '/onlinepay');
    expect(screen.getByRole('link', { name: /Cash order/i })).toHaveAttribute('href', '/cashorder');
  });
});
