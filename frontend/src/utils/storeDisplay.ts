import type { StoreInfoDto } from '../types/api';

/**
 * Derive a short monogram (up to 3 characters) from storeInfo.short_name or storeInfo.name.
 * Returns an empty string when storeInfo is not yet loaded.
 */
export function getStoreInitials(storeInfo?: Pick<StoreInfoDto, 'name' | 'short_name'> | null): string {
  const shortName = storeInfo?.short_name?.trim();
  if (shortName) {
    return shortName;
  }

  const name = storeInfo?.name?.trim();
  if (!name) {
    return '';
  }

  const words = name.split(/\s+/).filter(Boolean);
  const letters: string[] = [];
  for (const word of words) {
    const match = word.match(/[A-Za-z0-9]/);
    if (match) {
      letters.push(match[0].toUpperCase());
    }
    if (letters.length >= 3) {
      break;
    }
  }
  return letters.join('');
}

/**
 * Extract "City, ST" from a US street address string (e.g. "123 Main St, Newark, NJ 07102" -> "Newark, NJ").
 * Returns an empty string if the address cannot be parsed.
 */
export function getStoreCityState(address?: string | null): string {
  const raw = address?.trim();
  if (!raw) {
    return '';
  }

  const parts = raw
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean);
  if (parts.length < 2) {
    return '';
  }

  const city = parts[parts.length - 2];
  const stateZip = parts[parts.length - 1];
  const stateMatch = stateZip.match(/^([A-Za-z]{2})(?:\s+\d{5}(?:-\d{4})?)?$/);
  if (!city || !stateMatch) {
    return '';
  }

  return `${city}, ${stateMatch[1].toUpperCase()}`;
}

/**
 * Format an IANA timezone (e.g. "America/New_York") into its current short label (e.g. "EST" / "EDT").
 * Returns an empty string when timezone is missing or invalid.
 */
export function getTimezoneShortLabel(timezone?: string | null, date: Date = new Date()): string {
  const tz = timezone?.trim();
  if (!tz) {
    return '';
  }

  try {
    const parts = new Intl.DateTimeFormat('en-US', {
      timeZone: tz,
      timeZoneName: 'short',
    }).formatToParts(date);
    const tzPart = parts.find((p) => p.type === 'timeZoneName');
    return tzPart?.value || '';
  } catch {
    return '';
  }
}
