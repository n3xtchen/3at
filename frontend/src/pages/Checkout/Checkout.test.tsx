import { ReactNode, useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import Checkout from './Checkout';
import { cartContext, type CartItem } from '../../contexts/CartContext';
import type { ServiceType, StoreInfoDto } from '../../types/api';
import type { FulfillmentMode } from '../../utils/menuRules';

vi.mock('@vis.gl/react-google-maps', () => ({
  APIProvider: ({ children }: { children: ReactNode }) => <>{children}</>,
  useMapsLibrary: () => null,
}));

const SAMPLE_CART: CartItem[] = [
  {
    id: 1,
    product_id: 10,
    variant_id: 1001,
    item_code: 'C5',
    name: "General Tso's Chicken",
    title: "General Tso's Chicken",
    variant_name: 'Qt',
    img_path: '/img.png',
    options_hash: 'h1',
    selected_modifiers: [],
    special_instructions: '',
    base_price_cents: 1600,
    modifiers_price_cents: 0,
    unit_price_cents: 1600,
    num: 1,
    subtotal_cents: 1600,
    is_orderable: true,
  },
];

function renderCheckout({
  initialServiceType = 'pickup',
  items = SAMPLE_CART,
  cashOrderSpy = vi.fn().mockResolvedValue({ status: 201 }),
  storeInfo = null,
}: {
  initialServiceType?: ServiceType;
  items?: CartItem[];
  cashOrderSpy?: ReturnType<typeof vi.fn>;
  storeInfo?: StoreInfoDto | null;
} = {}) {
  function Harness() {
    const [serviceType, setServiceType] = useState<ServiceType>(initialServiceType);
    const [fulfillmentMode, setFulfillmentMode] = useState<FulfillmentMode>('asap');
    const [scheduledAt, setScheduledAt] = useState<string>('');
    const [tipCents, setTipCents] = useState<number>(0);

    return (
      <MemoryRouter>
        <cartContext.Provider
          value={{
            cartItems: items,
            cashOrder: cashOrderSpy,
            getLoggedUserCart: vi.fn().mockResolvedValue(null),
            ensureSession: vi.fn().mockResolvedValue({ id: 1, username: 'guest', email: '', is_guest: true }),
            serviceType,
            setServiceType,
            fulfillmentMode,
            setFulfillmentMode,
            scheduledAt,
            setScheduledAt,
            tipCents,
            setTipCents,
            storeInfo,
            quote: null,
          }}
        >
          <Checkout />
        </cartContext.Provider>
      </MemoryRouter>
    );
  }

  return render(<Harness />);
}

describe('Checkout', () => {
  it('hides street address for Pickup and submits real Customer Name + US 10-digit phone', async () => {
    const cashOrderSpy = vi.fn().mockResolvedValue({ status: 201 });
    renderCheckout({ initialServiceType: 'pickup', cashOrderSpy });

    // Street address & City are hidden in Pickup mode
    expect(screen.queryByLabelText(/Address Details/i)).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/City/i)).not.toBeInTheDocument();

    fireEvent.change(screen.getByLabelText(/Customer Name/i), { target: { value: 'John Smith' } });
    fireEvent.change(screen.getByLabelText(/Mobile Phone/i), { target: { value: '(973) 555-0188' } });
    fireEvent.click(screen.getByRole('button', { name: /Pay at Pickup/i }));

    const submitBtn = screen.getByRole('button', { name: /Place Cash Order/i });
    await waitFor(() => expect(submitBtn).toBeEnabled());
    fireEvent.click(submitBtn);

    await waitFor(() => {
      expect(cashOrderSpy).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'John Smith',
          phone: '+19735550188',
        })
      );
    });
  });

  it('requires street address for Delivery, shows Delivery Fee, and uses NY slot dropdown for Schedule', async () => {
    renderCheckout({ initialServiceType: 'delivery' });

    expect(screen.getByLabelText(/Address Details/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/City/i)).toBeInTheDocument();
    expect(screen.getByText('Delivery Fee')).toBeInTheDocument();
    expect(screen.getByText('$3.00')).toBeInTheDocument();

    // Switch to Schedule -> renders <select> instead of raw datetime-local
    fireEvent.click(screen.getByRole('button', { name: 'Schedule' }));
    const slotSelect = screen.getByLabelText(/Scheduled Delivery Time/i);
    expect(slotSelect.tagName).toBe('SELECT');
  });

  it('formats Sales Tax label dynamically from storeInfo.tax_rate without NJ hardcoding', () => {
    renderCheckout({
      storeInfo: {
        name: 'Test Store',
        address: '100 Main St',
        phone: '2015550100',
        timezone: 'America/New_York',
        is_open: true,
        server_time: '2026-04-15T16:00:00Z',
        hours: [],
        lunch_window: {
          days: [],
          start: '',
          end: '',
          timezone: 'America/New_York',
          is_active_now: false,
          label: '',
        },
        pickup_prep_minutes: { min: 15, max: 20 },
        delivery_eta_minutes: { min: 40, max: 55 },
        delivery_fee_cents: 300,
        min_delivery_subtotal_cents: 1500,
        tax_rate: 0,
      },
    });

    expect(screen.getByText('Sales Tax (0%)')).toBeInTheDocument();
    expect(screen.queryByText(/NJ Sales Tax/i)).not.toBeInTheDocument();
  });
});
