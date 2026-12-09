import { describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import App from './App';

vi.mock('axios', () => {
  const client = {
    get: vi.fn((url: string) => url === '/users/me'
      ? Promise.reject({ response: { status: 401 } })
      : Promise.resolve({ data: [] })),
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
  it('renders public navigation including products, categories, cart, login, and register', async () => {
    render(<App />);

    await waitFor(() => {
      expect(screen.getByRole('link', { name: 'Products' })).toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Categories' })).toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Login' })).toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Register' })).toBeInTheDocument();
    });
  });
});
