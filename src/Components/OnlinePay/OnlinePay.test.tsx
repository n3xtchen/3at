import { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import OnlinePay from './OnlinePay';
import Cart from '../Cart/Cart';
import { cartContext } from '../../Context/CartContext/CartContext';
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
        amount: 200,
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
                product_id: 10,
                name: 'Keyboard',
                title: 'Keyboard',
                img_path: '/img.png',
                price: 100,
                num: 2,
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
      target: { value: 'Shanghai' },
    });

    const submitButton = screen.getByRole('button', { name: '提交地址并继续支付' });
    await waitFor(() => expect(submitButton).toBeEnabled());
    fireEvent.click(submitButton);

    await waitFor(() => {
      expect(paymentsApi.createIntent).toHaveBeenCalledWith({
        address: {
          name: 'Customer',
          phone: '13800138000',
          address: '123 Main St, Shanghai',
        },
        order_items: [{ product_id: 10, quantity: 2 }],
      });
      expect(screen.getByTestId('stripe-elements')).toBeInTheDocument();
      expect(screen.getByTestId('payment-element')).toBeInTheDocument();
      expect(screen.getByText(/待支付订单号: #77/)).toBeInTheDocument();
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
                product_id: 10,
                name: 'Keyboard',
                title: 'Keyboard',
                img_path: '/img.png',
                price: 100,
                num: 1,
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
