import { describe, expect, it } from 'vitest';
import type { StoreInfoDto } from '../types/api';
import {
  generateScheduleSlots,
  getNewYorkParts,
  isDateWithinLunchWindow,
} from './schedule';

const STORE_INFO_TUE_CLOSED: StoreInfoDto = {
  name: '3AT Kitchen',
  address: '123 Main St, New York, NY 10001',
  phone: '(212) 555-0199',
  timezone: 'America/New_York',
  is_open: false,
  server_time: '2026-12-15T15:00:00Z',
  hours: [
    { days: [1, 3, 4, 5, 6], start: '11:00', end: '22:00', label: 'Mon, Wed, Thu, Fri, Sat: 11:00 AM – 10:00 PM' },
    { days: [7], start: '12:00', end: '22:00', label: 'Sun: 12:00 PM – 10:00 PM' },
  ],
  lunch_window: {
    days: [1, 3, 4, 5],
    start: '11:00',
    end: '15:00',
    timezone: 'America/New_York',
    is_active_now: false,
    label: 'Mon, Wed, Thu, Fri 11:00 AM – 3:00 PM',
  },
  pickup_prep_minutes: { min: 15, max: 20 },
  delivery_eta_minutes: { min: 40, max: 55 },
  delivery_fee_cents: 300,
  min_delivery_subtotal_cents: 1500,
  tax_rate: 0.06625,
};

describe('schedule utilities (Tuesday closed day handling)', () => {
  it('generates zero slots on Tuesday when store_hours omits Tuesday', () => {
    // Mon 2026-12-14 6:00 PM EST (23:00 UTC)
    const mondayEvening = new Date('2026-12-14T23:00:00Z');
    const slots = generateScheduleSlots(mondayEvening, STORE_INFO_TUE_CLOSED, 7);

    expect(slots.length).toBeGreaterThan(0);

    const tuesdaySlots = slots.filter(
      (s) => getNewYorkParts(new Date(s.value)).isoWeekday === 2
    );
    expect(tuesdaySlots).toHaveLength(0);

    // Sunday slots exist and start no earlier than 12:00 PM ET
    const sundaySlots = slots.filter(
      (s) => getNewYorkParts(new Date(s.value)).isoWeekday === 7
    );
    expect(sundaySlots.length).toBeGreaterThan(0);
    for (const s of sundaySlots) {
      const parts = getNewYorkParts(new Date(s.value));
      expect(parts.totalMinutes).toBeGreaterThanOrEqual(12 * 60);
      expect(parts.totalMinutes).toBeLessThan(22 * 60);
    }
  });

  it('starts from Wednesday 11:00 AM ET when queried on Tuesday (closed day)', () => {
    // Tue 2026-12-15 10:00 AM EST (15:00 UTC)
    const tuesdayMorning = new Date('2026-12-15T15:00:00Z');
    const slots = generateScheduleSlots(tuesdayMorning, STORE_INFO_TUE_CLOSED, 3);

    expect(slots.length).toBeGreaterThan(0);
    const firstParts = getNewYorkParts(new Date(slots[0].value));
    expect(firstParts.isoWeekday).toBe(3); // Wednesday
    expect(firstParts.hour).toBe(11);
    expect(firstParts.minute).toBe(0);
    expect(slots[0].isLunchSlot).toBe(true);
  });

  it('treats Tuesday noon as outside lunch window when lunch_window excludes Tuesday', () => {
    const tuesdayNoon = new Date('2026-12-15T17:00:00Z'); // Tue 12:00 PM EST
    const wednesdayNoon = new Date('2026-12-16T17:00:00Z'); // Wed 12:00 PM EST
    expect(isDateWithinLunchWindow(tuesdayNoon, STORE_INFO_TUE_CLOSED)).toBe(false);
    expect(isDateWithinLunchWindow(wednesdayNoon, STORE_INFO_TUE_CLOSED)).toBe(true);
  });
});
