/**
 * 美国 10 位电话号码校验与格式化（兼容 +1 / 1 前缀与 (973) 555-0188 / 973-555-0188）。
 */
export function normalizeUSPhone(raw: string): string | null {
  const trimmed = (raw || '').trim();
  if (!trimmed) {
    return null;
  }
  if (!/^[+\d\s().-]+$/.test(trimmed)) {
    return null;
  }
  const digits = trimmed.replace(/\D/g, '');
  const tenDigits = digits.length === 11 && digits.startsWith('1') ? digits.slice(1) : digits;
  if (tenDigits.length !== 10) {
    return null;
  }
  // US NANP area code & exchange cannot start with 0 or 1
  if (tenDigits[0] < '2' || tenDigits[3] < '2') {
    return null;
  }
  return `+1${tenDigits}`;
}

export function isValidUSPhone(raw: string): boolean {
  return normalizeUSPhone(raw) !== null;
}

export function formatUSPhoneDisplay(raw: string): string {
  const normalized = normalizeUSPhone(raw);
  if (!normalized) {
    return raw;
  }
  const d = normalized.slice(2);
  return `(${d.slice(0, 3)}) ${d.slice(3, 6)}-${d.slice(6)}`;
}
