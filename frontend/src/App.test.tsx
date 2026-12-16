import { describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import App from './App';

vi.mock('axios', () => {
  const client = {
    get: vi.fn((url: string) => {
      if (url === '/users/me') {
        return Promise.reject({ response: { status: 401 } });
      }
      if (url === '/store/info') {
        return Promise.resolve({
          data: {
            name: 'Golden Lotus Kitchen',
            address: '88 Oak Ave, Jersey City, NJ 07302',
            phone: '(201) 555-0142',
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
            tax_rate: 0.06625,
          },
        });
      }
      return Promise.resolve({ data: [] });
    }),
    post: vi.fn().mockResolvedValue({ data: [] }),
    interceptors: {
      response: { use: vi.fn() },
    },
  };
  return {
    default: {
      create: vi.fn(() => client),
    },
  };
});

describe('App', () => {
  it('renders dynamic store brand from /store/info, Menu, Login, and Register links', async () => {
    render(<App />);

    await waitFor(() => {
      expect(screen.getAllByText('Golden Lotus Kitchen').length).toBeGreaterThan(0);
      expect(screen.getAllByText('GLK').length).toBeGreaterThan(0);
      expect(document.title).toBe('Golden Lotus Kitchen — Direct Online Ordering');
      expect(screen.queryByText('3AT Bistro')).not.toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Menu' })).toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Login' })).toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Register' })).toBeInTheDocument();
    });
  });
});
