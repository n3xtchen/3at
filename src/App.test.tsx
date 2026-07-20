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
  it('renders public navigation after the session check', async () => {
    render(<App />);

    await waitFor(() => {
      expect(screen.getByRole('link', { name: 'Login' })).toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Register' })).toBeInTheDocument();
    });
  });
});
