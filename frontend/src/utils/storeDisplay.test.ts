import { describe, expect, it } from 'vitest';
import { getStoreCityState, getStoreInitials, getTimezoneShortLabel } from './storeDisplay';

describe('storeDisplay', () => {
  it('derives initials from short_name or up to 3 words of store name', () => {
    expect(getStoreInitials(null)).toBe('');
    expect(getStoreInitials({ name: 'Golden Lotus Kitchen Restaurant' })).toBe('GLK');
    expect(getStoreInitials({ name: 'Golden Lotus Kitchen', short_name: 'LK' })).toBe('LK');
    expect(getStoreInitials({ name: 'Bistro' })).toBe('B');
  });

  it('extracts City, ST from US street addresses without hardcoded fallback', () => {
    expect(getStoreCityState('456 Broad St, Boston, MA 02110')).toBe('Boston, MA');
    expect(getStoreCityState('789 Oak Ave, Jersey City, NJ')).toBe('Jersey City, NJ');
    expect(getStoreCityState('Boston, MA 02110')).toBe('Boston, MA');
    expect(getStoreCityState('')).toBe('');
    expect(getStoreCityState('Invalid single line address')).toBe('');
  });

  it('formats IANA timezone short labels dynamically', () => {
    const winterDate = new Date('2026-01-15T17:00:00Z');
    const summerDate = new Date('2026-07-15T17:00:00Z');
    expect(getTimezoneShortLabel('America/New_York', winterDate)).toBe('EST');
    expect(getTimezoneShortLabel('America/New_York', summerDate)).toBe('EDT');
    expect(getTimezoneShortLabel('America/Los_Angeles', winterDate)).toBe('PST');
    expect(getTimezoneShortLabel('Invalid/Zone', winterDate)).toBe('');
    expect(getTimezoneShortLabel('')).toBe('');
  });
});
