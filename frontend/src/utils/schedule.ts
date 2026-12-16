import type { StoreInfoDto } from '../types/api';

export const STORE_TIMEZONE = 'America/New_York';
export const LUNCH_START_MIN = 11 * 60;
export const LUNCH_END_MIN = 15 * 60;

function formatHHMMTo12h(hhmm: string): string {
  const [hRaw, mRaw] = hhmm.split(':').map(Number);
  if (Number.isNaN(hRaw) || Number.isNaN(mRaw)) {
    return hhmm;
  }
  const h24 = ((hRaw % 24) + 24) % 24;
  const suffix = h24 >= 12 ? 'PM' : 'AM';
  const h12 = h24 % 12 === 0 ? 12 : h24 % 12;
  return `${h12}:${String(mRaw).padStart(2, '0')} ${suffix}`;
}

function formatHHMMToCompact(hhmm: string): string {
  const [hRaw, mRaw] = hhmm.split(':').map(Number);
  if (Number.isNaN(hRaw)) return hhmm;
  const h12 = ((hRaw % 12) + 12) % 12 || 12;
  return mRaw ? `${h12}:${String(mRaw).padStart(2, '0')}` : `${h12}`;
}

export function formatLunchWindowLabel(storeInfo?: StoreInfoDto | null): string {
  if (storeInfo?.lunch_window?.label) {
    return storeInfo.lunch_window.label;
  }
  const start = storeInfo?.lunch_window?.start || '11:00';
  const end = storeInfo?.lunch_window?.end || '15:00';
  return `Mon–Fri ${formatHHMMTo12h(start)} – ${formatHHMMTo12h(end)}`;
}

export function formatLunchWindowHours(storeInfo?: StoreInfoDto | null): string {
  const start = storeInfo?.lunch_window?.start || '11:00';
  const end = storeInfo?.lunch_window?.end || '15:00';
  return `${formatHHMMTo12h(start)} – ${formatHHMMTo12h(end)}`;
}

export function formatLunchStartTime(storeInfo?: StoreInfoDto | null): string {
  const start = storeInfo?.lunch_window?.start || '11:00';
  return formatHHMMTo12h(start);
}

export function formatLunchWindowShort(storeInfo?: StoreInfoDto | null): string {
  const start = storeInfo?.lunch_window?.start || '11:00';
  const end = storeInfo?.lunch_window?.end || '15:00';
  return `${formatHHMMToCompact(start)}–${formatHHMMToCompact(end)}`;
}

export interface ScheduleSlotOption {
  value: string; // RFC3339 ISO string
  label: string;
  dayGroup: string;
  isLunchSlot: boolean;
}

export type LunchBannerMode = 'pre_lunch' | 'active' | 'ending_soon' | 'inactive';

export interface LunchBannerState {
  mode: LunchBannerMode;
  minutesRemaining?: number;
}

interface NYParts {
  year: number;
  month: number;
  day: number;
  isoWeekday: number; // 1=Mon .. 7=Sun
  hour: number;
  minute: number;
  totalMinutes: number;
}

const WEEKDAY_MAP: Record<string, number> = {
  Mon: 1,
  Tue: 2,
  Wed: 3,
  Thu: 4,
  Fri: 5,
  Sat: 6,
  Sun: 7,
};

export function getNewYorkParts(date: Date, timeZone = STORE_TIMEZONE): NYParts {
  const formatter = new Intl.DateTimeFormat('en-US', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    weekday: 'short',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  });
  const parts = formatter.formatToParts(date);
  const year = Number(parts.find((p) => p.type === 'year')?.value ?? 2026);
  const month = Number(parts.find((p) => p.type === 'month')?.value ?? 1);
  const day = Number(parts.find((p) => p.type === 'day')?.value ?? 1);
  const weekdayStr = parts.find((p) => p.type === 'weekday')?.value ?? 'Mon';
  const hourRaw = Number(parts.find((p) => p.type === 'hour')?.value ?? 0);
  const minute = Number(parts.find((p) => p.type === 'minute')?.value ?? 0);
  const hour = hourRaw === 24 ? 0 : hourRaw;

  return {
    year,
    month,
    day,
    isoWeekday: WEEKDAY_MAP[weekdayStr] ?? 1,
    hour,
    minute,
    totalMinutes: hour * 60 + minute,
  };
}

function getStoreHoursMinutesForDay(
  isoWeekday: number,
  storeInfo?: StoreInfoDto | null
): [number, number] | null {
  if (storeInfo?.hours && storeInfo.hours.length > 0) {
    for (const rule of storeInfo.hours) {
      if (rule.days.includes(isoWeekday)) {
        const [sh, sm] = rule.start.split(':').map(Number);
        const [eh, em] = rule.end.split(':').map(Number);
        if (!Number.isNaN(sh) && !Number.isNaN(eh)) {
          return [sh * 60 + (sm || 0), eh * 60 + (em || 0)];
        }
      }
    }
    // storeInfo.hours is configured and this weekday is absent -> store is closed (e.g. Tuesday)
    return null;
  }
  if (isoWeekday === 2) return null;
  if (isoWeekday === 7) return [12 * 60, 22 * 60];
  return [11 * 60, 22 * 60];
}

export function isDateWithinLunchWindow(
  date: Date,
  storeInfo?: StoreInfoDto | null
): boolean {
  const tz = storeInfo?.timezone || STORE_TIMEZONE;
  const parts = getNewYorkParts(date, tz);
  const days = storeInfo?.lunch_window?.days || [1, 2, 3, 4, 5];
  if (!days.includes(parts.isoWeekday)) {
    return false;
  }
  const [sh, sm] = (storeInfo?.lunch_window?.start || '11:00').split(':').map(Number);
  const [eh, em] = (storeInfo?.lunch_window?.end || '15:00').split(':').map(Number);
  const startMin = sh * 60 + (sm || 0);
  const endMin = eh * 60 + (em || 0);
  return parts.totalMinutes >= startMin && parts.totalMinutes < endMin;
}

export function isScheduledIsoInLunchWindow(
  scheduledAtIso?: string | null,
  storeInfo?: StoreInfoDto | null
): boolean {
  if (!scheduledAtIso) {
    return false;
  }
  const parsed = new Date(scheduledAtIso);
  if (Number.isNaN(parsed.getTime())) {
    return false;
  }
  return isDateWithinLunchWindow(parsed, storeInfo);
}

/**
 * 计算工作日三态午市入口状态：
 * - pre_lunch: 工作日 11:00 前 -> 引导预约午市
 * - active: 工作日 11:00–14:45 -> 午市强曝光
 * - ending_soon: 工作日 14:45–15:00 -> 午市倒计时
 * - inactive: 15:00 后及周末 -> 弱提示
 */
export function getLunchBannerState(
  now: Date = new Date(),
  storeInfo?: StoreInfoDto | null
): LunchBannerState {
  const tz = storeInfo?.timezone || STORE_TIMEZONE;
  const parts = getNewYorkParts(now, tz);
  const days = storeInfo?.lunch_window?.days || [1, 2, 3, 4, 5];
  if (!days.includes(parts.isoWeekday)) {
    return { mode: 'inactive' };
  }
  const [sh, sm] = (storeInfo?.lunch_window?.start || '11:00').split(':').map(Number);
  const [eh, em] = (storeInfo?.lunch_window?.end || '15:00').split(':').map(Number);
  const startMin = sh * 60 + (sm || 0);
  const endMin = eh * 60 + (em || 0);

  if (parts.totalMinutes < startMin) {
    return { mode: 'pre_lunch' };
  }
  if (parts.totalMinutes >= startMin && parts.totalMinutes < endMin) {
    const remaining = endMin - parts.totalMinutes;
    if (remaining <= 15) {
      return { mode: 'ending_soon', minutesRemaining: remaining };
    }
    return { mode: 'active', minutesRemaining: remaining };
  }
  return { mode: 'inactive' };
}

function formatSlotTimeNY(date: Date, timeZone = STORE_TIMEZONE): string {
  return new Intl.DateTimeFormat('en-US', {
    timeZone,
    hour: 'numeric',
    minute: '2-digit',
    hour12: true,
  }).format(date);
}

function formatSlotDayNY(date: Date, todayParts: NYParts, timeZone = STORE_TIMEZONE): string {
  const parts = getNewYorkParts(date, timeZone);
  if (parts.year === todayParts.year && parts.month === todayParts.month && parts.day === todayParts.day) {
    return 'Today';
  }
  const tomorrowDate = new Date(date.getTime() - 24 * 60 * 60 * 1000);
  const tParts = getNewYorkParts(tomorrowDate, timeZone);
  if (tParts.year === todayParts.year && tParts.month === todayParts.month && tParts.day === todayParts.day) {
    return 'Tomorrow';
  }
  return new Intl.DateTimeFormat('en-US', {
    timeZone,
    weekday: 'short',
    month: 'short',
    day: 'numeric',
  }).format(date);
}

/**
 * 按 America/New_York 时区生成未来 7 天内的合法营业时段下拉选项（步长 15 分钟，最早为 now + 20 分钟以留出提交缓冲）。
 */
export function generateScheduleSlots(
  now: Date = new Date(),
  storeInfo?: StoreInfoDto | null,
  maxDays = 7
): ScheduleSlotOption[] {
  const tz = storeInfo?.timezone || STORE_TIMEZONE;
  const todayParts = getNewYorkParts(now, tz);
  const minMs = now.getTime() + 20 * 60 * 1000; // 20 min buffer > 15 min backend minimum
  const maxMs = now.getTime() + maxDays * 24 * 60 * 60 * 1000 - 5 * 60 * 1000;

  // Align start cursor to next 15-minute boundary
  const stepMs = 15 * 60 * 1000;
  let cursorMs = Math.ceil(minMs / stepMs) * stepMs;

  const slots: ScheduleSlotOption[] = [];
  while (cursorMs <= maxMs) {
    const slotDate = new Date(cursorMs);
    const parts = getNewYorkParts(slotDate, tz);
    const dayHours = getStoreHoursMinutesForDay(parts.isoWeekday, storeInfo);
    if (dayHours) {
      const [openMin, closeMin] = dayHours;
      if (parts.totalMinutes >= openMin && parts.totalMinutes < closeMin) {
        const isLunch = isDateWithinLunchWindow(slotDate, storeInfo);
        const dayLabel = formatSlotDayNY(slotDate, todayParts, tz);
        const timeLabel = formatSlotTimeNY(slotDate, tz);
        slots.push({
          value: slotDate.toISOString(),
          label: `${dayLabel} · ${timeLabel}${isLunch ? ' (Lunch)' : ''}`,
          dayGroup: dayLabel,
          isLunchSlot: isLunch,
        });
      }
    }
    cursorMs += stepMs;
  }
  return slots;
}

export function formatScheduledSlotShort(
  scheduledAtIso?: string | null,
  now: Date = new Date(),
  storeInfo?: StoreInfoDto | null
): string {
  if (!scheduledAtIso) return 'Choose time';
  const parsed = new Date(scheduledAtIso);
  if (Number.isNaN(parsed.getTime())) return 'Choose time';
  const tz = storeInfo?.timezone || STORE_TIMEZONE;
  const todayParts = getNewYorkParts(now, tz);
  return `${formatSlotDayNY(parsed, todayParts, tz)} · ${formatSlotTimeNY(parsed, tz)}`;
}
