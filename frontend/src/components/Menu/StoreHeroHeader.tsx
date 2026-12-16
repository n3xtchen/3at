import type { ServiceType, StoreInfoDto } from '../../types/api';
import type { FulfillmentMode } from '../../utils/menuRules';
import { formatCents } from '../../utils/currency';
import { formatScheduledSlotShort, type ScheduleSlotOption } from '../../utils/schedule';
import { getTimezoneShortLabel } from '../../utils/storeDisplay';

interface StoreHeroHeaderProps {
  serviceType: ServiceType;
  fulfillmentMode: FulfillmentMode;
  scheduledAt: string;
  scheduleSlots: ScheduleSlotOption[];
  storeInfo?: StoreInfoDto | null;
  now?: Date;
  onChangeServiceType: (serviceType: ServiceType) => void;
  onChangeFulfillment: (mode: FulfillmentMode) => void;
  onChangeScheduledAt: (iso: string) => void;
}

const HERO_BANNER_SVG =
  'data:image/svg+xml;charset=UTF-8,' +
  encodeURIComponent(`
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 320">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#2D0F07"/>
      <stop offset="55%" stop-color="#7C2D12"/>
      <stop offset="100%" stop-color="#B45309"/>
    </linearGradient>
  </defs>
  <rect width="900" height="320" fill="url(#bg)"/>
  <circle cx="690" cy="175" r="145" fill="#1C1917" stroke="#F59E0B" stroke-width="5" opacity="0.92"/>
  <circle cx="690" cy="175" r="126" fill="#7C2D12"/>
  <g fill="#EA580C">
    <ellipse cx="645" cy="145" rx="36" ry="23" transform="rotate(-16 645 145)"/>
    <ellipse cx="715" cy="135" rx="34" ry="22" transform="rotate(14 715 135)"/>
    <ellipse cx="740" cy="190" rx="37" ry="24" transform="rotate(-8 740 190)"/>
    <ellipse cx="670" cy="212" rx="35" ry="23" transform="rotate(18 670 212)"/>
  </g>
  <g fill="#16A34A">
    <circle cx="595" cy="170" r="18"/>
    <circle cx="775" cy="155" r="16"/>
    <circle cx="730" cy="238" r="16"/>
  </g>
  <g fill="#FEF3C7">
    <circle cx="648" cy="142" r="2.4"/>
    <circle cx="718" cy="133" r="2.4"/>
    <circle cx="738" cy="188" r="2.4"/>
  </g>
</svg>
`.trim());

export default function StoreHeroHeader({
  serviceType,
  fulfillmentMode,
  scheduledAt,
  scheduleSlots,
  storeInfo,
  now,
  onChangeServiceType,
  onChangeFulfillment,
  onChangeScheduledAt,
}: StoreHeroHeaderProps) {
  const storeName = storeInfo?.name?.trim() || 'Online Ordering';
  const storeAddress = storeInfo?.address?.trim() || '';
  const storePhone = storeInfo?.phone?.trim() || '';
  const telHref = storePhone ? `tel:${storePhone.replace(/\D/g, '')}` : '';
  const tzShort = getTimezoneShortLabel(storeInfo?.timezone, now);
  const isOpen = storeInfo ? storeInfo.is_open : true;

  const pickupRange = storeInfo?.pickup_prep_minutes || { min: 15, max: 20 };
  const deliveryRange = storeInfo?.delivery_eta_minutes || { min: 40, max: 55 };
  const etaLabel =
    serviceType === 'delivery'
      ? `${deliveryRange.min}–${deliveryRange.max} min`
      : `${pickupRange.min}–${pickupRange.max} min`;

  const deliveryFeeCents = storeInfo?.delivery_fee_cents ?? 300;
  const minDeliveryCents = storeInfo?.min_delivery_subtotal_cents ?? 1500;

  return (
    <div className="overflow-hidden border-b border-[var(--border-warm)] bg-[var(--bg-surface)]">
      {/* Hero Banner */}
      <div className="relative h-36 bg-[#3B130A] lg:h-44">
        <img
          src={HERO_BANNER_SVG}
          alt={`${storeName} Kitchen Banner`}
          className="h-full w-full object-cover"
        />
        <div
          className="absolute inset-0"
          style={{
            background:
              'linear-gradient(180deg, rgba(28,25,23,0.25) 0%, rgba(28,25,23,0.12) 45%, rgba(28,25,23,0.72) 100%)',
          }}
        />
        <div className="absolute inset-x-3.5 bottom-3 z-10 flex flex-wrap items-center justify-between gap-2 lg:inset-x-6">
          <span
            className={`inline-flex items-center gap-1.5 rounded-full bg-white/95 px-2.5 py-1 text-[11px] font-bold shadow-xs ${
              isOpen ? 'text-[#15803D]' : 'text-[#B45309]'
            }`}
          >
            <span
              className={`h-2 w-2 rounded-full ${isOpen ? 'bg-[#16A34A]' : 'bg-[#F59E0B]'}`}
            />
            {isOpen ? `Open Now · ${etaLabel}` : 'Closed Now · Schedule Ahead'}
          </span>
          <span className="rounded-full bg-[#1C1917]/75 px-2.5 py-1 text-[11px] font-bold text-[#FEF3C7] backdrop-blur-xs">
            Direct Order · 0% Markup
          </span>
        </div>
      </div>

      {/* Store Info & Orthogonal Controls: [Pickup | Delivery] × [ASAP | Schedule] */}
      <div className="px-4 py-3.5 lg:px-6 lg:py-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h1 className="text-xl font-extrabold tracking-tight text-[var(--text-primary)]">
              {storeName}
            </h1>
            {(storeAddress || storePhone) && (
              <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-[var(--text-secondary)]">
                {storeAddress && <span>{storeAddress}</span>}
                {storeAddress && storePhone && <span aria-hidden="true">·</span>}
                {storePhone && (
                  <a
                    href={telHref}
                    className="inline-flex items-center gap-1 font-semibold text-[var(--brand-primary)] hover:underline"
                  >
                    <i className="fa-solid fa-phone text-[10px]" />
                    {storePhone}
                  </a>
                )}
              </div>
            )}
            {serviceType === 'delivery' && (
              <div className="mt-1 text-[11.5px] font-semibold text-[var(--text-muted)]">
                Delivery fee {formatCents(deliveryFeeCents)} · {formatCents(minDeliveryCents)} minimum · Est. {etaLabel}
              </div>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {/* Dimension 1: Service Type [Pickup | Delivery] */}
            <div
              role="group"
              aria-label="Service type"
              className="inline-flex rounded-full border border-[var(--border-warm)] bg-[var(--bg-canvas)] p-0.5"
            >
              <button
                type="button"
                onClick={() => onChangeServiceType('pickup')}
                aria-pressed={serviceType === 'pickup'}
                className={`rounded-full px-3 py-1.5 text-xs font-bold transition ${
                  serviceType === 'pickup'
                    ? 'bg-[var(--brand-primary)] text-white shadow-xs'
                    : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
                }`}
              >
                Pickup
              </button>
              <button
                type="button"
                onClick={() => onChangeServiceType('delivery')}
                aria-pressed={serviceType === 'delivery'}
                className={`rounded-full px-3 py-1.5 text-xs font-bold transition ${
                  serviceType === 'delivery'
                    ? 'bg-[var(--brand-primary)] text-white shadow-xs'
                    : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
                }`}
              >
                Delivery
              </button>
            </div>

            {/* Dimension 2: Time Pill [ASAP | Schedule] */}
            <div
              role="group"
              aria-label="Order timing"
              className="inline-flex rounded-full border border-[var(--border-warm)] bg-[var(--bg-canvas)] p-0.5"
            >
              <button
                type="button"
                disabled={!isOpen}
                title={!isOpen ? 'Store is currently closed; please schedule your order' : undefined}
                onClick={() => {
                  if (isOpen) {
                    onChangeFulfillment('asap');
                  }
                }}
                aria-pressed={fulfillmentMode === 'asap'}
                className={`rounded-full px-3 py-1.5 text-xs font-bold transition disabled:cursor-not-allowed disabled:opacity-45 ${
                  fulfillmentMode === 'asap'
                    ? 'bg-[var(--text-primary)] text-white shadow-xs'
                    : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
                }`}
              >
                ASAP · {etaLabel}
              </button>
              <button
                type="button"
                onClick={() => onChangeFulfillment('schedule')}
                aria-pressed={fulfillmentMode === 'schedule'}
                className={`rounded-full px-3 py-1.5 text-xs font-bold transition ${
                  fulfillmentMode === 'schedule'
                    ? 'bg-[var(--text-primary)] text-white shadow-xs'
                    : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
                }`}
              >
                {fulfillmentMode === 'schedule' && scheduledAt
                  ? `Schedule · ${formatScheduledSlotShort(scheduledAt, now, storeInfo)}`
                  : 'Schedule'}
              </button>
            </div>
          </div>
        </div>

        {/* Store-Timezone Schedule Slot Selector (America/New_York) */}
        {fulfillmentMode === 'schedule' && (
          <div className="mt-3 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[var(--border-warm)] bg-[var(--bg-canvas)] px-3.5 py-2.5">
            <label
              htmlFor="hero-schedule-slot"
              className="text-xs font-semibold text-[var(--text-secondary)]"
            >
              Scheduled {serviceType === 'delivery' ? 'Delivery' : 'Pickup'} Time{tzShort ? ` (${tzShort})` : ''}
            </label>
            <select
              id="hero-schedule-slot"
              aria-label="Scheduled time slot"
              value={scheduledAt}
              onChange={(e) => onChangeScheduledAt(e.target.value)}
              className="min-w-[230px] rounded-lg border border-[var(--border-warm)] bg-white px-3 py-1.5 text-xs font-semibold text-[var(--text-primary)] outline-none focus:border-[var(--brand-primary)]"
            >
              {scheduleSlots.length === 0 ? (
                <option value="">No available slots</option>
              ) : (
                scheduleSlots.map((slot) => (
                  <option key={slot.value} value={slot.value}>
                    {slot.label}
                  </option>
                ))
              )}
            </select>
          </div>
        )}
      </div>
    </div>
  );
}
