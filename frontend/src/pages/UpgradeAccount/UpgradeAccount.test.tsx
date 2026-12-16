import { describe, expect, it, vi, beforeEach } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import UpgradeAccount from './UpgradeAccount';
import { authApi } from '../../api/auth';

vi.mock('../../api/auth', () => ({
  authApi: {
    upgradeGuest: vi.fn(),
    login: vi.fn(),
  },
}));

describe('UpgradeAccount', () => {
  const guestUser = {
    id: 99,
    username: 'g_abc123def456',
    email: 'g_abc123def456@guest.local',
    is_guest: true,
  };

  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('upgrades a guest account to a registered account', async () => {
    const saveUserData = vi.fn();
    const changeHref = vi.fn();
    vi.mocked(authApi.upgradeGuest).mockResolvedValueOnce({
      data: {
        message: 'Account upgraded successfully',
        user: { id: 99, username: 'alice', email: 'alice@example.com' },
      },
    } as any);

    render(
      <MemoryRouter>
        <UpgradeAccount userData={guestUser} saveUserData={saveUserData} changeHref={changeHref} />
      </MemoryRouter>
    );

    fireEvent.change(screen.getByLabelText(/^Username$/i), { target: { value: 'alice' } });
    fireEvent.change(screen.getByLabelText(/^Email$/i), { target: { value: 'alice@example.com' } });
    fireEvent.change(screen.getByLabelText(/^Password$/i), { target: { value: 'password123' } });

    const submitBtn = screen.getByRole('button', { name: 'Confirm Account Upgrade' });
    await waitFor(() => expect(submitBtn).not.toBeDisabled());
    fireEvent.click(submitBtn);

    await waitFor(() => {
      expect(authApi.upgradeGuest).toHaveBeenCalledWith({
        username: 'alice',
        email: 'alice@example.com',
        password: 'password123',
      });
      expect(saveUserData).toHaveBeenCalledWith({
        id: 99,
        username: 'alice',
        email: 'alice@example.com',
      });
    });
  });

  it('binds guest data to an existing account on login', async () => {
    const saveUserData = vi.fn();
    const changeHref = vi.fn();
    vi.mocked(authApi.login).mockResolvedValueOnce({
      data: {
        message: 'User logged in successfully',
        user: { id: 1, username: 'bob', email: 'bob@example.com' },
      },
    } as any);

    render(
      <MemoryRouter>
        <UpgradeAccount userData={guestUser} saveUserData={saveUserData} changeHref={changeHref} />
      </MemoryRouter>
    );

    fireEvent.click(screen.getByRole('button', { name: 'Link Existing Account' }));
    fireEvent.change(screen.getByLabelText(/Existing Username/i), { target: { value: 'bob' } });
    fireEvent.change(screen.getByLabelText(/^Password$/i), { target: { value: 'password123' } });

    const submitBtn = screen.getByRole('button', { name: 'Sign In & Link Guest Data' });
    await waitFor(() => expect(submitBtn).not.toBeDisabled());
    fireEvent.click(submitBtn);

    await waitFor(() => {
      expect(authApi.login).toHaveBeenCalledWith({
        username: 'bob',
        password: 'password123',
      });
      expect(saveUserData).toHaveBeenCalledWith({
        id: 1,
        username: 'bob',
        email: 'bob@example.com',
      });
    });
  });
});
