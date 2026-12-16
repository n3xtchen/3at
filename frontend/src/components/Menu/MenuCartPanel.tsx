import { useNavigate } from 'react-router-dom';
import type { CartItem } from '../../contexts/CartContext';
import type { OrderQuoteResponse, ServiceType, StoreInfoDto } from '../../types/api';
import { CART_COPY } from '../../copy/cart';
import { formatCents } from '../../utils/currency';
import {
  calculateEstimatedTaxCents,
  DEFAULT_DELIVERY_FEE_CENTS,
  DEFAULT_MIN_DELIVERY_SUBTOTAL_CENTS,
  NJ_SALES_TAX_RATE,
  type FulfillmentMode,
} from '../../utils/menuRules';
import { formatLunchWindowLabel } from '../../utils/schedule';

interface MenuCartPanelProps {
  items: CartItem[];
  subtotalCents: number;
  serviceType: ServiceType;
  fulfillmentMode: FulfillmentMode;
  storeInfo?: StoreInfoDto | null;
  tipCents?: number;
  onChangeTipCents?: (cents: number) => void;
  quote?: OrderQuoteResponse | null;
  onUpdateItem: (itemId: number, quantity: number) => void | Promise<any>;
  onClearCart: () => void | Promise<any>;
  onAfterCheckoutClick?: () => void;
  variant?: 'sidebar' | 'sheet';
  onCloseSheet?: () => void;
}

const TIP_PRESETS = [
  { label: 'No Tip', pct: 0 },
  { label: '10%', pct: 0.1 },
  { label: '15%', pct: 0.15 },
  { label: '20%', pct: 0.2 },
];

function getCartUnavailableLabel(reason?: string, storeInfo?: StoreInfoDto | null): string {
  switch (reason) {
    case 'LUNCH_ONLY':
      return `Lunch only (${formatLunchWindowLabel(storeInfo)}) · Switch to a lunch schedule slot or remove`;
    case 'SCHEDULE_TIME_REQUIRED':
      return 'Please select a valid scheduled time slot';
    case 'OUT_OF_STOCK':
      return 'Out of stock';
    case 'SOLD_OUT':
      return 'Sold out';
    default:
      return 'Unavailable for selected time';
  }
}

export default function MenuCartPanel({
  items,
  subtotalCents,
  serviceType,
  fulfillmentMode,
  storeInfo,
  tipCents = 0,
  onChangeTipCents,
  quote,
  onUpdateItem,
  onClearCart,
  onAfterCheckoutClick,
  variant = 'sidebar',
  onCloseSheet,
}: MenuCartPanelProps) {
  const navigate = useNavigate();
  const isDelivery = serviceType === 'delivery';
  const taxRate = storeInfo?.tax_rate ?? NJ_SALES_TAX_RATE;
  const taxRatePct = `${Number((taxRate * 100).toFixed(3))}%`;
  const pickupEta = storeInfo?.pickup_prep_minutes || { min: 15, max: 20 };
  const deliveryEta = storeInfo?.delivery_eta_minutes || { min: 40, max: 55 };
  const minDeliveryCents =
    quote?.min_delivery_subtotal_cents ??
    storeInfo?.min_delivery_subtotal_cents ??
    DEFAULT_MIN_DELIVERY_SUBTOTAL_CENTS;
  const deliveryFeeCents =
    quote?.delivery_fee_cents ??
    (isDelivery && subtotalCents > 0
      ? storeInfo?.delivery_fee_cents ?? DEFAULT_DELIVERY_FEE_CENTS
      : 0);
  const taxCents = quote?.tax_cents ?? calculateEstimatedTaxCents(subtotalCents, taxRate);
  const effectiveTipCents = quote?.tip_cents ?? tipCents;
  const totalCents =
    quote?.total_cents ?? subtotalCents + taxCents + deliveryFeeCents + effectiveTipCents;
  const meetsDeliveryMinimum =
    quote?.meets_delivery_minimum ?? (!isDelivery || subtotalCents >= minDeliveryCents);
  const amountToDeliveryMin =
    quote?.amount_to_delivery_minimum_cents ??
    (isDelivery && subtotalCents < minDeliveryCents ? minDeliveryCents - subtotalCents : 0);

  const totalCount = items.reduce((sum, item) => sum + item.num, 0);
  const hasUnavailableItems = items.some((item) => item.is_orderable === false);
  const canCheckout = totalCount > 0 && !hasUnavailableItems && (!isDelivery || meetsDeliveryMinimum);
  const deliveryProgressPct = isDelivery
    ? Math.min(100, Math.round((subtotalCents / Math.max(1, minDeliveryCents)) * 100))
    : 100;

  const handleCheckout = () => {
    if (!canCheckout) return;
    onAfterCheckoutClick?.();
    navigate('/checkout');
  };

  const content = (
    <>
      {/* Header */}
      <div className="flex items-center justify-between border-b border-[var(--border-warm)] px-4.5 py-4">
        <div>
          <h3 className="flex items-center gap-2 text-base font-extrabold text-[var(--text-primary)]">
            <i className={`${CART_COPY.iconClass} text-sm text-[var(--brand-primary)]`} />
            <span>{CART_COPY.title}</span>
            {totalCount > 0 && (
              <span className="rounded-full bg-[var(--brand-soft)] px-2 py-0.5 text-xs font-bold tabular-nums text-[var(--brand-primary)]">
                {totalCount}
              </span>
            )}
          </h3>
          <p className="mt-0.5 text-xs text-[var(--text-muted)]">
            {isDelivery ? 'Delivery' : 'Pickup'} ·{' '}
            {fulfillmentMode === 'asap'
              ? isDelivery
                ? `ASAP (${deliveryEta.min}–${deliveryEta.max} min)`
                : `ASAP (${pickupEta.min}–${pickupEta.max} min)`
              : 'Scheduled'}
          </p>
        </div>

        <div className="flex items-center gap-2">
          {items.length > 0 && (
            <button
              type="button"
              onClick={onClearCart}
              className="text-xs font-semibold text-[var(--text-muted)] transition hover:text-[var(--brand-primary)]"
            >
              {CART_COPY.clear}
            </button>
          )}
          {variant === 'sheet' && onCloseSheet && (
            <button
              type="button"
              onClick={onCloseSheet}
              aria-label="Close cart"
              className="grid h-8 w-8 place-items-center rounded-full bg-[#F5F5F4] text-sm font-bold text-[var(--text-primary)]"
            >
              ✕
            </button>
          )}
        </div>
      </div>

      {/* Delivery Minimum Progress Banner */}
      {isDelivery && items.length > 0 && !meetsDeliveryMinimum && (
        <div
          role="status"
          className="border-b border-amber-200 bg-amber-50 px-4.5 py-2.5 text-xs text-amber-900"
        >
          <div className="flex items-center justify-between font-bold">
            <span>Add {formatCents(amountToDeliveryMin)} more for delivery</span>
            <span className="tabular-nums">{formatCents(minDeliveryCents)} min</span>
          </div>
          <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-amber-200">
            <div
              className="h-full rounded-full bg-amber-600 transition-all"
              style={{ width: `${deliveryProgressPct}%` }}
            />
          </div>
        </div>
      )}

      {/* Unavailable Items Warning */}
      {hasUnavailableItems && (
        <div
          role="alert"
          className="border-b border-rose-200 bg-rose-50 px-4.5 py-2.5 text-xs font-semibold text-rose-700"
        >
          Some items in your cart are unavailable for the selected time. Remove them or choose a valid lunch time slot.
        </div>
      )}

      {/* Items List */}
      <div className="flex-1 overflow-y-auto px-4.5 py-3">
        {items.length === 0 ? (
          <div className="px-4 py-12 text-center text-[13px] text-[var(--text-muted)]">
            <div className="mb-2 text-lg text-[var(--text-muted)]">
              <i className={CART_COPY.iconClass} />
            </div>
            <div className="font-semibold text-[var(--text-primary)]">{CART_COPY.emptyTitle}</div>
            <div className="mt-1">{CART_COPY.emptyHint}</div>
          </div>
        ) : (
          <div className="divide-y divide-[var(--border-divider)]">
            {items.map((line) => {
              const metaParts = [
                line.variant_name,
                ...(line.selected_modifiers || []).map((m) => m.option_name),
              ].filter(Boolean);
              const isUnavailable = line.is_orderable === false;

              return (
                <div
                  key={line.id}
                  className={`py-2.5 first:pt-0 last:pb-0 ${
                    isUnavailable ? 'rounded-lg border border-rose-200 bg-rose-50/70 px-2.5 my-1.5' : ''
                  }`}
                >
                  <div className="flex items-start justify-between gap-2.5">
                    <div className="min-w-0">
                      <div
                        className={`text-[13.5px] font-bold ${
                          isUnavailable ? 'text-rose-800' : 'text-[var(--text-primary)]'
                        }`}
                      >
                        {line.item_code && (
                          <span className="mr-1.5 rounded bg-[var(--code-bg)] px-1.5 py-0.5 text-[10.5px] font-bold tabular-nums text-[var(--code-text)]">
                            {line.item_code}
                          </span>
                        )}
                        {line.title || line.name}
                      </div>
                      {metaParts.length > 0 && (
                        <div className="mt-0.5 text-[11.5px] text-[var(--text-secondary)]">
                          {metaParts.join(' · ')}
                        </div>
                      )}
                      {line.special_instructions && (
                        <div className="mt-1 inline-block rounded bg-[var(--code-bg)] px-1.5 py-0.5 text-[11px] font-medium text-[var(--code-text)]">
                          Note: {line.special_instructions}
                        </div>
                      )}
                      {isUnavailable && (
                        <div className="mt-1 text-[11px] font-semibold text-rose-700">
                          {getCartUnavailableLabel(line.unavailable_reason, storeInfo)}
                        </div>
                      )}
                    </div>
                    <strong className="shrink-0 text-[13px] font-bold tabular-nums text-[var(--text-primary)]">
                      {formatCents(line.subtotal_cents)}
                    </strong>
                  </div>

                  <div className="mt-2 flex items-center justify-between">
                    <div className="inline-flex items-center rounded-full border border-[var(--border-warm)] bg-[var(--bg-canvas)] p-0.5">
                      <button
                        type="button"
                        aria-label={`Decrease ${line.title || line.name}`}
                        onClick={() => onUpdateItem(line.id, line.num - 1)}
                        className="grid h-6 w-6 place-items-center rounded-full text-sm font-bold text-[var(--text-primary)] hover:bg-white"
                      >
                        −
                      </button>
                      <span className="min-w-[20px] text-center text-xs font-bold tabular-nums">
                        {line.num}
                      </span>
                      <button
                        type="button"
                        aria-label={`Increase ${line.title || line.name}`}
                        onClick={() => onUpdateItem(line.id, line.num + 1)}
                        className="grid h-6 w-6 place-items-center rounded-full text-sm font-bold text-[var(--text-primary)] hover:bg-white"
                      >
                        +
                      </button>
                    </div>
                    {isUnavailable && (
                      <button
                        type="button"
                        onClick={() => onUpdateItem(line.id, 0)}
                        className="text-xs font-bold text-rose-700 hover:underline"
                      >
                        Remove
                      </button>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Footer Totals, Optional Tip & Checkout */}
      <div className="border-t border-[var(--border-warm)] bg-[var(--bg-surface)] px-4.5 py-4">
        {items.length > 0 && onChangeTipCents && (
          <div className="mb-3">
            <div className="mb-1.5 flex items-center justify-between text-[11.5px] font-semibold text-[var(--text-secondary)]">
              <span>Optional Tip</span>
              <span className="tabular-nums">{formatCents(effectiveTipCents)}</span>
            </div>
            <div className="grid grid-cols-4 gap-1.5">
              {TIP_PRESETS.map((preset) => {
                const presetCents = Math.round(subtotalCents * preset.pct);
                const active = effectiveTipCents === presetCents;
                return (
                  <button
                    key={preset.label}
                    type="button"
                    onClick={() => onChangeTipCents(presetCents)}
                    className={`rounded-lg border px-1.5 py-1 text-[11px] font-bold transition ${
                      active
                        ? 'border-[var(--brand-primary)] bg-[var(--brand-soft)] text-[var(--brand-primary)]'
                        : 'border-[var(--border-warm)] bg-[var(--bg-canvas)] text-[var(--text-secondary)] hover:border-[#D6D3D1]'
                    }`}
                  >
                    {preset.label}
                  </button>
                );
              })}
            </div>
          </div>
        )}

        <div className="mb-1 flex justify-between text-[12.5px] tabular-nums text-[var(--text-secondary)]">
          <span>Subtotal</span>
          <span>{formatCents(subtotalCents)}</span>
        </div>
        {isDelivery && (
          <div className="mb-1 flex justify-between text-[12.5px] tabular-nums text-[var(--text-secondary)]">
            <span>Delivery Fee</span>
            <span>{formatCents(deliveryFeeCents)}</span>
          </div>
        )}
        <div className="mb-1 flex justify-between text-[12.5px] tabular-nums text-[var(--text-secondary)]">
          <span>NJ Sales Tax ({taxRatePct})</span>
          <span>{formatCents(taxCents)}</span>
        </div>
        {effectiveTipCents > 0 && (
          <div className="mb-1 flex justify-between text-[12.5px] tabular-nums text-[var(--text-secondary)]">
            <span>Tip</span>
            <span>{formatCents(effectiveTipCents)}</span>
          </div>
        )}
        <div className="mt-2 flex justify-between border-t border-[var(--border-divider)] pt-2 text-[15px] font-extrabold tabular-nums text-[var(--text-primary)]">
          <span>Total</span>
          <span>{formatCents(totalCents)}</span>
        </div>

        <button
          type="button"
          disabled={!canCheckout}
          onClick={handleCheckout}
          className="mt-3 w-full rounded-xl bg-[var(--brand-primary)] py-3 text-sm font-bold text-white transition hover:bg-[var(--brand-hover)] disabled:cursor-not-allowed disabled:opacity-45"
        >
          {totalCount > 0 ? `${CART_COPY.checkout} · ${formatCents(totalCents)}` : CART_COPY.checkout}
        </button>
      </div>
    </>
  );

  if (variant === 'sheet') {
    return (
      <div
        role="dialog"
        aria-modal="true"
        aria-label={CART_COPY.title}
        className="fixed inset-0 z-50 flex items-end bg-[#1C1917]/50 backdrop-blur-[1px] lg:hidden"
        onClick={(e) => {
          if (e.target === e.currentTarget) {
            onCloseSheet?.();
          }
        }}
      >
        <div className="flex max-h-[85vh] w-full flex-col overflow-hidden rounded-t-[22px] bg-[var(--bg-surface)] shadow-2xl">
          {content}
        </div>
      </div>
    );
  }

  return (
    <aside
      aria-label={CART_COPY.title}
      className="sticky top-[57px] hidden h-[calc(100vh-57px)] flex-col border-l border-[var(--border-warm)] bg-[var(--bg-surface)] lg:flex"
    >
      {content}
    </aside>
  );
}
