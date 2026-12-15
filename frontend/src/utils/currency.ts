export function formatCents(cents: number | null | undefined): string {
  const safe = Number.isFinite(cents) ? Number(cents) : 0;
  return `$${(safe / 100).toFixed(2)}`;
}
