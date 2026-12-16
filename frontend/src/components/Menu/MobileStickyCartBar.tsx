import { CART_COPY } from '../../copy/cart';
import { formatCents } from '../../utils/currency';

interface MobileStickyCartBarProps {
  totalCount: number;
  subtotalCents: number;
  onOpenCart: () => void;
}

export default function MobileStickyCartBar({
  totalCount,
  subtotalCents,
  onOpenCart,
}: MobileStickyCartBarProps) {
  if (totalCount <= 0) {
    return null;
  }

  return (
    <div className="fixed inset-x-3.5 bottom-3.5 z-30 lg:hidden">
      <button
        type="button"
        onClick={onOpenCart}
        aria-label={`${CART_COPY.viewCart} (${totalCount})`}
        className="flex w-full items-center justify-between rounded-[14px] bg-[var(--brand-primary)] px-4 py-3.5 text-sm font-bold text-white shadow-lg transition active:scale-[0.99]"
        style={{ boxShadow: '0 10px 24px rgba(200, 62, 43, 0.36)' }}
      >
        <span className="inline-flex items-center gap-2">
          <i className={CART_COPY.iconClass} />
          <span>
            {CART_COPY.viewCart} · {totalCount} {totalCount === 1 ? 'item' : 'items'}
          </span>
        </span>
        <span className="tabular-nums">{formatCents(subtotalCents)}</span>
      </button>
    </div>
  );
}
