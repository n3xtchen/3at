import { useContext, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { useFormik } from 'formik';
import * as Yup from 'yup';
import { Link, useNavigate } from 'react-router-dom';
import { APIProvider } from '@vis.gl/react-google-maps';
import { Elements } from '@stripe/react-stripe-js';
import { loadStripe, Stripe } from '@stripe/stripe-js';
import toast from 'react-hot-toast';

import { CartItem, cartContext } from '../../contexts/CartContext';
import { paymentsApi } from '../../api/payments';
import type { ServiceType } from '../../types/api';
import AddressForm from '../../components/Address/AddressForm';
import OnlinePayForm from '../../components/Payment/OnlinePayForm';
import { CART_COPY } from '../../copy/cart';
import { formatCents } from '../../utils/currency';
import {
  calculateEstimatedTaxCents,
  DEFAULT_DELIVERY_FEE_CENTS,
  DEFAULT_MIN_DELIVERY_SUBTOTAL_CENTS,
  NJ_SALES_TAX_RATE,
  type FulfillmentMode,
} from '../../utils/menuRules';
import { isValidUSPhone, normalizeUSPhone } from '../../utils/phone';
import { formatLunchWindowLabel, generateScheduleSlots } from '../../utils/schedule';
import { getTimezoneShortLabel } from '../../utils/storeDisplay';

const STRIPE_API_KEY = import.meta.env.VITE_STRIPE_PUB_KEY as string | undefined;
const stripePromise: Promise<Stripe | null> | null = STRIPE_API_KEY
  ? loadStripe(STRIPE_API_KEY)
  : null;

type PaymentMethod = 'online' | 'cash';

interface PendingOrderSummary {
  items: CartItem[];
  isDelivery: boolean;
  subtotalCents: number;
  deliveryFeeCents: number;
  taxCents: number;
  tipCents: number;
  totalCents: number;
}

const TIP_PRESETS = [
  { label: 'No Tip', pct: 0 },
  { label: '10%', pct: 0.1 },
  { label: '15%', pct: 0.15 },
  { label: '20%', pct: 0.2 },
];

export default function Checkout() {
  const GOOGLE_MAPS_API_KEY =
    (import.meta.env.VITE_GOOGLE_MAPS_API_KEY as string | undefined) || '';
  const navigate = useNavigate();
  const {
    cartItems,
    cashOrder,
    getLoggedUserCart,
    ensureSession,
    serviceType,
    setServiceType,
    fulfillmentMode,
    setFulfillmentMode,
    scheduledAt,
    setScheduledAt,
    tipCents,
    setTipCents,
    storeInfo,
    quote,
  } = useContext(cartContext);

  const [paymentMethod, setPaymentMethod] = useState<PaymentMethod>(
    stripePromise ? 'online' : 'cash'
  );
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [clientSecret, setClientSecret] = useState('');
  const [orderId, setOrderId] = useState<number | null>(null);
  const [orderTotalCents, setOrderTotalCents] = useState<number | null>(null);
  const [pendingSummary, setPendingSummary] = useState<PendingOrderSummary | null>(null);
  const [isCanceling, setIsCanceling] = useState(false);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  const activeServiceType: ServiceType = serviceType || 'pickup';
  const isDelivery = activeServiceType === 'delivery';
  const activeMode: FulfillmentMode = fulfillmentMode || 'asap';

  const scheduleSlots = useMemo(
    () => generateScheduleSlots(new Date(), storeInfo),
    [storeInfo]
  );

  const isStoreOpen = storeInfo ? storeInfo.is_open : true;

  useEffect(() => {
    if (storeInfo?.is_open === false && activeMode === 'asap') {
      setFulfillmentMode?.('schedule');
      if (!scheduledAt && scheduleSlots.length > 0) {
        setScheduledAt?.(scheduleSlots[0].value);
      }
      return;
    }
    if (activeMode === 'schedule' && !scheduledAt && scheduleSlots.length > 0) {
      setScheduledAt?.(scheduleSlots[0].value);
    }
  }, [storeInfo?.is_open, activeMode, scheduledAt, scheduleSlots, setFulfillmentMode, setScheduledAt]);

  const items: CartItem[] = Array.isArray(cartItems) ? cartItems : [];
  const subtotalCents =
    quote?.subtotal_cents ??
    items.reduce((sum, item) => sum + item.unit_price_cents * item.num, 0);
  const minDeliveryCents =
    quote?.min_delivery_subtotal_cents ??
    storeInfo?.min_delivery_subtotal_cents ??
    DEFAULT_MIN_DELIVERY_SUBTOTAL_CENTS;
  const deliveryFeeCents =
    quote?.delivery_fee_cents ??
    (isDelivery && subtotalCents > 0
      ? storeInfo?.delivery_fee_cents ?? DEFAULT_DELIVERY_FEE_CENTS
      : 0);
  const taxRate = storeInfo?.tax_rate ?? NJ_SALES_TAX_RATE;
  const taxRatePct = `${Number((taxRate * 100).toFixed(3))}%`;
  const taxCents =
    quote?.tax_cents ?? calculateEstimatedTaxCents(subtotalCents, taxRate);
  const effectiveTipCents = quote?.tip_cents ?? Number(tipCents ?? 0);
  const totalCents =
    quote?.total_cents ?? subtotalCents + taxCents + deliveryFeeCents + effectiveTipCents;
  const meetsDeliveryMinimum =
    quote?.meets_delivery_minimum ?? (!isDelivery || subtotalCents >= minDeliveryCents);
  const amountToDeliveryMin =
    quote?.amount_to_delivery_minimum_cents ??
    (isDelivery && subtotalCents < minDeliveryCents ? minDeliveryCents - subtotalCents : 0);

  const hasUnavailableItems = items.some((item) => item.is_orderable === false);
  const missingScheduleTime = activeMode === 'schedule' && !scheduledAt;

  const validationSchema = useMemo(
    () =>
      Yup.object({
        name: Yup.string().trim().required('Customer name is required').max(64, 'Name is too long'),
        phone: Yup.string()
          .required('US 10-digit phone number is required')
          .test('us-phone', 'Please enter a valid 10-digit US phone number', (val) =>
            isValidUSPhone(val || '')
          ),
        details: isDelivery
          ? Yup.string().trim().required('Delivery address is required')
          : Yup.string(),
        city: isDelivery
          ? Yup.string().trim().required('City is required')
          : Yup.string(),
      }),
    [isDelivery]
  );

  const formik = useFormik({
    initialValues: { name: '', details: '', phone: '', city: '' },
    validationSchema,
    enableReinitialize: false,
    onSubmit: async (values) => {
      if (items.length === 0) {
        toast.error(CART_COPY.emptyTitle);
        return;
      }
      if (hasUnavailableItems) {
        toast.error('Please remove unavailable items or select a valid lunch time slot.');
        return;
      }
      if (isDelivery && !meetsDeliveryMinimum) {
        toast.error(`Delivery requires a ${formatCents(minDeliveryCents)} subtotal minimum.`);
        return;
      }
      if (!isStoreOpen && activeMode === 'asap') {
        toast.error('Store is currently closed; please schedule your order.');
        return;
      }
      if (activeMode === 'schedule' && !scheduledAt) {
        toast.error('Please select a scheduled time slot.');
        return;
      }

      const normalizedPhone = normalizeUSPhone(values.phone) || values.phone.trim();
      const customerName = values.name.trim();
      const fullAddress = isDelivery
        ? [values.details.trim(), values.city.trim()].filter(Boolean).join(', ')
        : '';

      setIsSubmitting(true);
      try {
        if (paymentMethod === 'cash') {
          const response = await cashOrder({
            name: customerName,
            phone: normalizedPhone,
            details: values.details.trim(),
            city: values.city.trim(),
          });
          if (response.status === 201 || response.data?.code === 0) {
            await getLoggedUserCart();
            toast.success('Order placed successfully');
            navigate('/allorders');
          } else {
            toast.error(response.data?.message || 'Failed to place order');
          }
        } else {
          if (!stripePromise) {
            toast.error('Online payment is not configured');
            return;
          }
          const summarySnapshot: PendingOrderSummary = {
            items: items.map((item) => ({
              ...item,
              selected_modifiers: [...(item.selected_modifiers || [])],
            })),
            isDelivery,
            subtotalCents,
            deliveryFeeCents,
            taxCents,
            tipCents: effectiveTipCents,
            totalCents,
          };
          await ensureSession?.();
          const response = await paymentsApi.createIntent({
            address: {
              name: customerName,
              phone: normalizedPhone,
              address: fullAddress,
            },
            order_items: items.map((item) => ({
              variant_id: item.variant_id,
              quantity: item.num,
              selected_modifiers: (item.selected_modifiers || []).map((m) => ({
                group_id: m.group_id,
                option_id: m.option_id,
              })),
              special_instructions: item.special_instructions,
            })),
            service_type: activeServiceType,
            is_delivery: isDelivery,
            tip_cents: effectiveTipCents,
            fulfillment_mode: activeMode,
            scheduled_at:
              activeMode === 'schedule' && scheduledAt
                ? new Date(scheduledAt).toISOString()
                : undefined,
          });
          setPendingSummary({
            ...summarySnapshot,
            totalCents: response.data.total_cents ?? summarySnapshot.totalCents,
          });
          setClientSecret(response.data.client_secret);
          setOrderId(response.data.order_id);
          setOrderTotalCents(response.data.total_cents);
          await getLoggedUserCart?.();
        }
      } catch (error: any) {
        toast.error(error.response?.data?.error || 'Checkout failed');
      } finally {
        setIsSubmitting(false);
      }
    },
  });

  const prevIsDeliveryRef = useRef(isDelivery);
  // 当 pickup/delivery 切换时重新触发表单校验
  useEffect(() => {
    if (prevIsDeliveryRef.current === isDelivery) return;
    prevIsDeliveryRef.current = isDelivery;
    formik.validateForm();
  }, [isDelivery, formik.validateForm]);

  async function handleCancelPayment() {
    if (!orderId) return;
    setIsCanceling(true);
    try {
      await paymentsApi.cancel(orderId);
      toast.success('Order payment cancelled');
      navigate('/allorders');
    } catch (error: any) {
      toast.error(error.response?.data?.error || 'Failed to cancel payment');
    } finally {
      setIsCanceling(false);
    }
  }

  const storeAddress = storeInfo?.address?.trim() || '';
  const tzShort = getTimezoneShortLabel(storeInfo?.timezone) || storeInfo?.timezone || '';
  const activeSummary = orderId && pendingSummary ? pendingSummary : null;
  const summaryItems = activeSummary ? activeSummary.items : items;
  const summaryIsDelivery = activeSummary ? activeSummary.isDelivery : isDelivery;
  const summarySubtotalCents = activeSummary ? activeSummary.subtotalCents : subtotalCents;
  const summaryDeliveryFeeCents = activeSummary ? activeSummary.deliveryFeeCents : deliveryFeeCents;
  const summaryTaxCents = activeSummary ? activeSummary.taxCents : taxCents;
  const summaryTipCents = activeSummary ? activeSummary.tipCents : effectiveTipCents;
  const summaryTotalCents =
    orderTotalCents !== null
      ? orderTotalCents
      : activeSummary
      ? activeSummary.totalCents
      : totalCents;

  const submitDisabled =
    isSubmitting ||
    items.length === 0 ||
    hasUnavailableItems ||
    (isDelivery && !meetsDeliveryMinimum) ||
    missingScheduleTime ||
    !(formik.isValid && formik.dirty);

  return (
    <APIProvider apiKey={GOOGLE_MAPS_API_KEY}>
      <section>
        <div className="mb-6 flex items-center justify-between">
          <div>
            <h2 className="text-2xl font-bold tracking-tight text-[var(--text-primary)]">
              {CART_COPY.checkout}
            </h2>
            <p className="mt-1 text-sm text-[var(--text-secondary)]">
              {isDelivery
                ? 'Complete your delivery address, timing, and payment details.'
                : 'Complete your pickup contact, timing, and payment details.'}
            </p>
          </div>
          <Link
            to="/"
            className="text-sm font-semibold text-[var(--brand-primary)] hover:text-[var(--brand-hover)]"
          >
            {CART_COPY.backToMenu}
          </Link>
        </div>

        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <div className="space-y-6 lg:col-span-8">
            {!clientSecret || !orderId ? (
              <form
                onSubmit={formik.handleSubmit}
                onBlur={formik.handleBlur}
                className="space-y-6"
              >
                {/* 0. Fulfillment & Time */}
                <div className="rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] p-6 shadow-xs">
                  <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                    <h3 className="text-base font-bold text-[var(--text-primary)]">
                      1. Fulfillment &amp; Time
                    </h3>
                    <div className="flex flex-wrap items-center gap-2">
                      <div
                        role="group"
                        aria-label="Checkout service type"
                        className="inline-flex rounded-full border border-[var(--border-warm)] bg-[var(--bg-canvas)] p-0.5"
                      >
                        <button
                          type="button"
                          onClick={() => setServiceType?.('pickup')}
                          aria-pressed={!isDelivery}
                          className={`rounded-full px-3 py-1 text-xs font-bold transition ${
                            !isDelivery
                              ? 'bg-[var(--brand-primary)] text-white'
                              : 'text-[var(--text-secondary)]'
                          }`}
                        >
                          Pickup
                        </button>
                        <button
                          type="button"
                          onClick={() => setServiceType?.('delivery')}
                          aria-pressed={isDelivery}
                          className={`rounded-full px-3 py-1 text-xs font-bold transition ${
                            isDelivery
                              ? 'bg-[var(--brand-primary)] text-white'
                              : 'text-[var(--text-secondary)]'
                          }`}
                        >
                          Delivery
                        </button>
                      </div>

                      <div
                        role="group"
                        aria-label="Checkout timing mode"
                        className="inline-flex rounded-full border border-[var(--border-warm)] bg-[var(--bg-canvas)] p-0.5"
                      >
                        <button
                          type="button"
                          disabled={!isStoreOpen}
                          title={
                            !isStoreOpen
                              ? 'Store is currently closed; please schedule your order'
                              : undefined
                          }
                          onClick={() => {
                            if (isStoreOpen) {
                              setFulfillmentMode?.('asap');
                            }
                          }}
                          aria-pressed={activeMode === 'asap'}
                          className={`rounded-full px-3 py-1 text-xs font-bold transition disabled:cursor-not-allowed disabled:opacity-45 ${
                            activeMode === 'asap'
                              ? 'bg-[var(--text-primary)] text-white'
                              : 'text-[var(--text-secondary)]'
                          }`}
                        >
                          ASAP
                        </button>
                        <button
                          type="button"
                          onClick={() => setFulfillmentMode?.('schedule')}
                          aria-pressed={activeMode === 'schedule'}
                          className={`rounded-full px-3 py-1 text-xs font-bold transition ${
                            activeMode === 'schedule'
                              ? 'bg-[var(--text-primary)] text-white'
                              : 'text-[var(--text-secondary)]'
                          }`}
                        >
                          Schedule
                        </button>
                      </div>
                    </div>
                  </div>

                  {activeMode === 'schedule' ? (
                    <div className="space-y-1.5">
                      <label
                        htmlFor="scheduled-at"
                        className="block text-xs font-semibold text-[var(--text-secondary)]"
                      >
                        Scheduled {isDelivery ? 'Delivery' : 'Pickup'} Time ({tzShort ? `${tzShort} · ` : ''}{formatLunchWindowLabel(storeInfo)} for Lunch Specials)
                      </label>
                      <select
                        id="scheduled-at"
                        value={scheduledAt || ''}
                        onChange={(e) => setScheduledAt?.(e.target.value)}
                        className="w-full rounded-xl border border-[var(--border-warm)] bg-[var(--bg-canvas)] px-3.5 py-2.5 text-sm text-[var(--text-primary)] outline-none focus:border-[var(--brand-primary)] focus:bg-white"
                      >
                        {scheduleSlots.length === 0 ? (
                          <option value="">No available time slots</option>
                        ) : (
                          scheduleSlots.map((slot) => (
                            <option key={slot.value} value={slot.value}>
                              {slot.label}
                            </option>
                          ))
                        )}
                      </select>
                    </div>
                  ) : (
                    <p className="text-xs text-[var(--text-secondary)]">
                      {isDelivery
                        ? `Estimated delivery in ${storeInfo?.delivery_eta_minutes?.min ?? 40}–${storeInfo?.delivery_eta_minutes?.max ?? 55} minutes · Delivery fee ${formatCents(deliveryFeeCents)} · ${formatCents(minDeliveryCents)} subtotal minimum.`
                        : `Estimated pickup ready in ${storeInfo?.pickup_prep_minutes?.min ?? 15}–${storeInfo?.pickup_prep_minutes?.max ?? 20} minutes${storeAddress ? ` at ${storeAddress}` : ''}.`}
                    </p>
                  )}
                </div>

                {/* 2. Contact / Address */}
                <div className="rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] p-6 shadow-xs">
                  <h3 className="mb-4 text-base font-bold text-[var(--text-primary)]">
                    {isDelivery ? '2. Contact & Delivery Address' : '2. Pickup Contact'}
                  </h3>
                  <AddressForm
                    formik={formik}
                    serviceType={activeServiceType}
                    showCustomerName
                  />
                </div>

                {/* 3. Optional Tip */}
                <div className="rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] p-6 shadow-xs">
                  <div className="mb-3 flex items-center justify-between">
                    <h3 className="text-base font-bold text-[var(--text-primary)]">
                      3. Add a Tip (Optional)
                    </h3>
                    <span className="text-sm font-bold tabular-nums text-[var(--text-primary)]">
                      {formatCents(effectiveTipCents)}
                    </span>
                  </div>
                  <div className="grid grid-cols-4 gap-2">
                    {TIP_PRESETS.map((preset) => {
                      const presetCents = Math.round(subtotalCents * preset.pct);
                      const active = effectiveTipCents === presetCents;
                      return (
                        <button
                          key={preset.label}
                          type="button"
                          onClick={() => setTipCents?.(presetCents)}
                          className={`rounded-xl border-2 px-3 py-2 text-xs font-bold transition ${
                            active
                              ? 'border-[var(--brand-primary)] bg-[var(--brand-soft)] text-[var(--brand-primary)]'
                              : 'border-[var(--border-warm)] bg-white text-[var(--text-secondary)] hover:border-[#D6D3D1]'
                          }`}
                        >
                          {preset.label}
                        </button>
                      );
                    })}
                  </div>
                </div>

                {/* 4. Payment Method */}
                <div className="rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] p-6 shadow-xs">
                  <h3 className="mb-4 text-base font-bold text-[var(--text-primary)]">
                    4. Payment Method
                  </h3>
                  <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    <button
                      type="button"
                      onClick={() => setPaymentMethod('online')}
                      disabled={!stripePromise}
                      className={`flex items-center justify-between rounded-xl border-2 p-4 text-left transition ${
                        paymentMethod === 'online'
                          ? 'border-[var(--brand-primary)] bg-[var(--brand-soft)]'
                          : 'border-[var(--border-warm)] bg-white hover:border-[#D6D3D1]'
                      } ${!stripePromise ? 'cursor-not-allowed opacity-50' : ''}`}
                    >
                      <div>
                        <div className="text-sm font-bold text-[var(--text-primary)]">
                          Online Pay
                        </div>
                        <div className="text-xs text-[var(--text-secondary)]">
                          {stripePromise ? 'Card / Apple Pay (Stripe)' : 'Stripe not configured'}
                        </div>
                      </div>
                      <i className="fa-brands fa-cc-visa text-xl text-[var(--brand-primary)]" />
                    </button>

                    <button
                      type="button"
                      onClick={() => setPaymentMethod('cash')}
                      className={`flex items-center justify-between rounded-xl border-2 p-4 text-left transition ${
                        paymentMethod === 'cash'
                          ? 'border-[var(--brand-primary)] bg-[var(--brand-soft)]'
                          : 'border-[var(--border-warm)] bg-white hover:border-[#D6D3D1]'
                      }`}
                    >
                      <div>
                        <div className="text-sm font-bold text-[var(--text-primary)]">
                          {isDelivery ? 'Cash on Delivery' : 'Pay at Pickup'}
                        </div>
                        <div className="text-xs text-[var(--text-secondary)]">
                          {isDelivery
                            ? 'Pay cash when your order arrives'
                            : 'Pay cash when picking up'}
                        </div>
                      </div>
                      <i className="fa-solid fa-money-bill text-xl text-[var(--brand-primary)]" />
                    </button>
                  </div>
                </div>

                {/* Validation blockers */}
                {isDelivery && items.length > 0 && !meetsDeliveryMinimum && (
                  <div
                    role="alert"
                    className="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm font-semibold text-amber-900"
                  >
                    Add {formatCents(amountToDeliveryMin)} more to meet the{' '}
                    {formatCents(minDeliveryCents)} delivery minimum.
                  </div>
                )}

                {hasUnavailableItems && (
                  <div
                    role="alert"
                    className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm font-semibold text-rose-700"
                  >
                    Some items in your cart are unavailable for the selected time. Return to the menu to update your cart or choose a weekday lunch slot.
                  </div>
                )}

                <button
                  type="submit"
                  disabled={submitDisabled}
                  className="w-full rounded-xl bg-[var(--brand-primary)] py-3.5 text-sm font-semibold text-white shadow-xs transition hover:bg-[var(--brand-hover)] disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {isSubmitting ? (
                    <i className="fas fa-spinner fa-spin" />
                  ) : paymentMethod === 'online' ? (
                    `Continue to Stripe Pay · ${formatCents(totalCents)}`
                  ) : (
                    `Place Cash Order · ${formatCents(totalCents)}`
                  )}
                </button>
              </form>
            ) : (
              <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                <div className="mb-5 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                  <span>Pending Order: #{orderId}</span>
                  {orderTotalCents !== null && (
                    <strong>Amount Due: {formatCents(orderTotalCents)}</strong>
                  )}
                </div>
                {stripePromise && (
                  <Elements
                    options={{ clientSecret, appearance: { theme: 'stripe' } }}
                    stripe={stripePromise}
                  >
                    <OnlinePayForm
                      orderId={orderId}
                      onCancel={handleCancelPayment}
                      isCanceling={isCanceling}
                    />
                  </Elements>
                )}
              </div>
            )}
          </div>

          <aside className="lg:col-span-4">
            <div className="sticky top-24 rounded-2xl border border-[var(--border-warm)] bg-[var(--bg-surface)] p-6 shadow-xs">
              <div className="flex items-center justify-between">
                <h3 className="text-base font-bold text-[var(--text-primary)]">
                  {CART_COPY.orderSummary}
                </h3>
                <span className="rounded-full bg-[var(--brand-soft)] px-2.5 py-0.5 text-xs font-bold text-[var(--brand-primary)]">
                  {summaryIsDelivery ? 'Delivery' : 'Pickup'}
                </span>
              </div>

              {summaryItems.length === 0 && !orderId ? (
                <p className="mt-3 text-sm text-[var(--text-muted)]">{CART_COPY.emptyTitle}.</p>
              ) : (
                <>
                  <ul className="mt-4 divide-y divide-[var(--border-divider)] text-sm">
                    {summaryItems.map((item) => {
                      const isUnavailable = !activeSummary && item.is_orderable === false;
                      return (
                        <li
                          key={item.id}
                          className={`flex justify-between gap-2 py-2.5 ${
                            isUnavailable ? 'rounded-lg bg-rose-50 px-2 text-rose-800' : ''
                          }`}
                        >
                          <div className="min-w-0">
                            <div className="truncate font-medium text-[var(--text-primary)]">
                              {item.title || item.name} ×{item.num}
                            </div>
                            {item.variant_name && (
                              <div className="text-xs text-[var(--text-secondary)]">
                                {item.variant_name}
                              </div>
                            )}
                            {item.selected_modifiers && item.selected_modifiers.length > 0 && (
                              <div className="truncate text-xs text-[var(--text-secondary)]">
                                {item.selected_modifiers.map((m) => m.option_name).join(', ')}
                              </div>
                            )}
                            {isUnavailable && (
                              <div className="mt-0.5 text-[11px] font-semibold text-rose-700">
                                Unavailable for selected time
                              </div>
                            )}
                          </div>
                          <span className="shrink-0 font-semibold tabular-nums text-[var(--text-primary)]">
                            {formatCents(item.unit_price_cents * item.num)}
                          </span>
                        </li>
                      );
                    })}
                  </ul>
                  <div className="mt-4 space-y-1.5 border-t border-[var(--border-divider)] pt-3 text-sm tabular-nums">
                    <div className="flex justify-between text-[var(--text-secondary)]">
                      <span>Subtotal</span>
                      <span>{formatCents(summarySubtotalCents)}</span>
                    </div>
                    {summaryIsDelivery && (
                      <div className="flex justify-between text-[var(--text-secondary)]">
                        <span>Delivery Fee</span>
                        <span>{formatCents(summaryDeliveryFeeCents)}</span>
                      </div>
                    )}
                    <div className="flex justify-between text-[var(--text-secondary)]">
                      <span>Sales Tax ({taxRatePct})</span>
                      <span>{formatCents(summaryTaxCents)}</span>
                    </div>
                    {summaryTipCents > 0 && (
                      <div className="flex justify-between text-[var(--text-secondary)]">
                        <span>Tip</span>
                        <span>{formatCents(summaryTipCents)}</span>
                      </div>
                    )}
                    <div className="flex justify-between border-t border-[var(--border-divider)] pt-2 text-base font-bold text-[var(--text-primary)]">
                      <span>Total</span>
                      <span className="text-[var(--brand-primary)]">
                        {formatCents(summaryTotalCents)}
                      </span>
                    </div>
                  </div>
                </>
              )}
            </div>
          </aside>
        </div>
      </section>
    </APIProvider>
  );
}
