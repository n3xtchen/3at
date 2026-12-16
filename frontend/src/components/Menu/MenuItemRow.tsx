import type { Product } from '../../contexts/ProductContext';
import type { CartItem } from '../../contexts/CartContext';
import type { StoreInfoDto } from '../../types/api';
import {
  getDisplayPriceLabel,
  getOrderableVariants,
  isDirectAddProduct,
  type FulfillmentMode,
  type VariantDisplayScope,
} from '../../utils/menuRules';

interface MenuItemRowProps {
  product: Product;
  fulfillmentMode: FulfillmentMode;
  scheduledAt?: string | null;
  storeInfo?: StoreInfoDto | null;
  variantScope?: VariantDisplayScope;
  categoryDisabled: boolean;
  totalCartQty: number;
  directCartItem?: CartItem;
  busy?: boolean;
  onOpenDetail: (product: Product) => void;
  onQuickAdd: (product: Product) => void;
  onStepDirect: (cartItem: CartItem, delta: number) => void;
}

export default function MenuItemRow({
  product,
  fulfillmentMode,
  scheduledAt,
  storeInfo,
  variantScope = 'default',
  categoryDisabled,
  totalCartQty,
  directCartItem,
  busy = false,
  onOpenDetail,
  onQuickAdd,
  onStepDirect,
}: MenuItemRowProps) {
  const orderableVariants = getOrderableVariants(product, fulfillmentMode, scheduledAt, storeInfo);
  const soldOut = !product.is_available || (!categoryDisabled && orderableVariants.length === 0);
  const unavailable = soldOut || categoryDisabled;
  const direct = isDirectAddProduct(product, fulfillmentMode, scheduledAt, variantScope, storeInfo);
  const priceLabel = getDisplayPriceLabel(product, fulfillmentMode, scheduledAt, variantScope, storeInfo);

  return (
    <div
      role="button"
      tabIndex={unavailable ? -1 : 0}
      aria-disabled={unavailable}
      onClick={() => {
        if (!unavailable) {
          onOpenDetail(product);
        }
      }}
      onKeyDown={(e) => {
        if (!unavailable && (e.key === 'Enter' || e.key === ' ')) {
          e.preventDefault();
          onOpenDetail(product);
        }
      }}
      className={`flex items-center justify-between gap-3 border-b border-[var(--border-divider)] py-2.5 transition last:border-b-0 lg:last:border-b ${
        unavailable
          ? 'cursor-not-allowed opacity-55'
          : 'cursor-pointer hover:bg-[#FCFBFA]'
      }`}
    >
      {/* Left: Pure Typography Info */}
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-1.5">
          {product.item_code && (
            <span className="rounded bg-[var(--code-bg)] px-1.5 py-0.5 text-[10.5px] font-bold tabular-nums text-[var(--code-text)]">
              {product.item_code}
            </span>
          )}
          <span className="text-sm font-bold leading-snug text-[var(--text-primary)]">
            {product.name}
          </span>
          {product.is_spicy && (
            <span className="text-xs" aria-label="Spicy" title="Spicy">
              🌶
            </span>
          )}
          {soldOut ? (
            <span className="rounded bg-[#E7E5E4] px-1.5 py-0.5 text-[10px] font-bold text-[#57534E]">
              Sold Out
            </span>
          ) : product.badge ? (
            <span className="rounded bg-[var(--brand-soft)] px-1.5 py-0.5 text-[10px] font-bold text-[var(--brand-primary)]">
              {product.badge}
            </span>
          ) : null}
        </div>

        {product.description && (
          <p className="mt-0.5 line-clamp-2 text-xs leading-relaxed text-[var(--text-secondary)]">
            {product.description}
          </p>
        )}

        <div className="mt-1 text-[13px] font-bold tabular-nums text-[var(--text-primary)]">
          {priceLabel}
        </div>
      </div>

      {/* Right: Unified 34x34 Action Zone */}
      <div
        className="flex shrink-0 items-center"
        onClick={(e) => e.stopPropagation()}
      >
        {unavailable ? (
          <button
            type="button"
            disabled
            aria-label={`${product.name} unavailable`}
            className="grid h-[34px] w-[34px] cursor-not-allowed place-items-center rounded-full border border-[#D6D3D1] bg-white text-lg font-semibold text-[var(--text-primary)] opacity-40"
          >
            +
          </button>
        ) : direct && directCartItem && directCartItem.num > 0 ? (
          <div
            className="inline-flex h-[34px] items-center gap-0.5 rounded-full bg-[var(--text-primary)] p-0.5 text-white"
            aria-label={`Quantity controls for ${product.name}`}
          >
            <button
              type="button"
              disabled={busy}
              aria-label={`Decrease ${product.name}`}
              onClick={() => onStepDirect(directCartItem, -1)}
              className="grid h-7 w-7 place-items-center rounded-full text-base font-bold transition hover:bg-white/15 disabled:opacity-50"
            >
              −
            </button>
            <span className="min-w-[18px] text-center text-xs font-bold tabular-nums">
              {directCartItem.num}
            </span>
            <button
              type="button"
              disabled={busy}
              aria-label={`Increase ${product.name}`}
              onClick={() => onStepDirect(directCartItem, 1)}
              className="grid h-7 w-7 place-items-center rounded-full text-base font-bold transition hover:bg-white/15 disabled:opacity-50"
            >
              +
            </button>
          </div>
        ) : !direct && totalCartQty > 0 ? (
          <button
            type="button"
            disabled={busy}
            aria-label={`Customize ${product.name}, ${totalCartQty} in cart`}
            title="Add or customize"
            onClick={() => onQuickAdd(product)}
            className="inline-flex h-[34px] min-w-[34px] items-center justify-center rounded-full bg-[var(--brand-primary)] px-2.5 text-[13px] font-extrabold tabular-nums text-white transition hover:bg-[var(--brand-hover)]"
          >
            {totalCartQty}
          </button>
        ) : (
          <button
            type="button"
            disabled={busy}
            aria-label={`Add ${product.name}`}
            title="Add"
            onClick={() => onQuickAdd(product)}
            className="grid h-[34px] w-[34px] place-items-center rounded-full border border-[#D6D3D1] bg-white text-[19px] font-semibold leading-none text-[var(--text-primary)] transition hover:border-[var(--brand-primary)] hover:bg-[var(--brand-soft)] hover:text-[var(--brand-primary)] disabled:opacity-50"
          >
            +
          </button>
        )}
      </div>
    </div>
  );
}
