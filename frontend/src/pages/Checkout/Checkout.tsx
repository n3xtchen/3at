import { useContext, useLayoutEffect, useState } from 'react';
import { useFormik } from 'formik';
import * as Yup from 'yup';
import { Link, useNavigate } from 'react-router-dom';
import { APIProvider } from '@vis.gl/react-google-maps';
import { Elements } from '@stripe/react-stripe-js';
import { loadStripe, Stripe } from '@stripe/stripe-js';
import toast from 'react-hot-toast';

import { CartItem, cartContext } from '../../contexts/CartContext';
import { paymentsApi } from '../../api/payments';
import AddressForm from '../../components/Address/AddressForm';
import { OnlinePayForm } from '../OnlinePay/OnlinePay';
import { formatCents } from '../../utils/currency';

const STRIPE_API_KEY = import.meta.env.VITE_STRIPE_PUB_KEY as string | undefined;
const stripePromise: Promise<Stripe | null> | null = STRIPE_API_KEY
  ? loadStripe(STRIPE_API_KEY)
  : null;

type PaymentMethod = 'online' | 'cash';

export default function Checkout() {
  const GOOGLE_MAPS_API_KEY = (import.meta.env.VITE_GOOGLE_MAPS_API_KEY as string | undefined) || '';
  const navigate = useNavigate();
  const { cartItems, cashOrder, getLoggedUserCart, ensureSession } = useContext(cartContext);

  const [paymentMethod, setPaymentMethod] = useState<PaymentMethod>(stripePromise ? 'online' : 'cash');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [clientSecret, setClientSecret] = useState('');
  const [orderId, setOrderId] = useState<number | null>(null);
  const [orderTotalCents, setOrderTotalCents] = useState<number | null>(null);
  const [isCanceling, setIsCanceling] = useState(false);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  const items: CartItem[] = Array.isArray(cartItems) ? cartItems : [];
  const totalCents = items.reduce((sum, item) => sum + item.unit_price_cents * item.num, 0);

  const formik = useFormik({
    initialValues: { details: '', phone: '', city: '' },
    validationSchema: Yup.object({
      details: Yup.string().required('Address details are required'),
      phone: Yup.string().required('Phone is required').length(11, 'Phone must be 11 digits'),
      city: Yup.string().required('City is required'),
    }),
    onSubmit: async (values) => {
      if (items.length === 0) {
        toast.error('Cart is empty');
        return;
      }

      setIsSubmitting(true);
      try {
        if (paymentMethod === 'cash') {
          const response = await cashOrder(values);
          if (response.status === 201 || response.data?.code === 0) {
            await getLoggedUserCart();
            toast.success('Order placed successfully');
            navigate('/allorders');
          } else {
            toast.error(response.data?.message || '下单失败');
          }
        } else {
          if (!stripePromise) {
            toast.error('Online payment is not configured');
            return;
          }
          await ensureSession?.();
          const response = await paymentsApi.createIntent({
            address: {
              name: 'Customer',
              phone: values.phone,
              address: `${values.details}, ${values.city}`,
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

  async function handleCancelPayment() {
    if (!orderId) return;
    setIsCanceling(true);
    try {
      await paymentsApi.cancel(orderId);
      toast.success('已取消订单支付');
      navigate('/allorders');
    } catch (error: any) {
      toast.error(error.response?.data?.error || '取消支付失败');
    } finally {
      setIsCanceling(false);
    }
  }

  return (
    <APIProvider apiKey={GOOGLE_MAPS_API_KEY}>
      <section>
        <div className="mb-6 flex items-center justify-between">
          <div>
            <h2 className="text-2xl font-bold tracking-tight text-slate-900">Checkout</h2>
            <p className="mt-1 text-sm text-slate-500">Complete your shipping address and payment method.</p>
          </div>
          <Link to="/cart" className="text-sm font-semibold text-emerald-600 hover:text-emerald-700">
            ← Back to Cart
          </Link>
        </div>

        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <div className="space-y-6 lg:col-span-8">
            {!clientSecret || !orderId ? (
              <form onSubmit={formik.handleSubmit} onBlur={formik.handleBlur} className="space-y-6">
                <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                  <h3 className="mb-4 text-base font-bold text-slate-900">1. Shipping Address</h3>
                  <AddressForm formik={formik} />
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                  <h3 className="mb-4 text-base font-bold text-slate-900">2. Payment Method</h3>
                  <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    <button
                      type="button"
                      onClick={() => setPaymentMethod('online')}
                      disabled={!stripePromise}
                      className={`flex items-center justify-between rounded-xl border-2 p-4 text-left transition ${
                        paymentMethod === 'online'
                          ? 'border-emerald-600 bg-emerald-50/70'
                          : 'border-slate-200 bg-white hover:border-slate-300'
                      } ${!stripePromise ? 'cursor-not-allowed opacity-50' : ''}`}
                    >
                      <div>
                        <div className="text-sm font-bold text-slate-900">Online Pay</div>
                        <div className="text-xs text-slate-500">
                          {stripePromise ? 'Card / Stripe Checkout' : 'Stripe not configured'}
                        </div>
                      </div>
                      <i className="fa-brands fa-cc-visa text-xl text-emerald-600" />
                    </button>

                    <button
                      type="button"
                      onClick={() => setPaymentMethod('cash')}
                      className={`flex items-center justify-between rounded-xl border-2 p-4 text-left transition ${
                        paymentMethod === 'cash'
                          ? 'border-emerald-600 bg-emerald-50/70'
                          : 'border-slate-200 bg-white hover:border-slate-300'
                      }`}
                    >
                      <div>
                        <div className="text-sm font-bold text-slate-900">Cash on Delivery</div>
                        <div className="text-xs text-slate-500">Pay when your order arrives</div>
                      </div>
                      <i className="fa-solid fa-money-bill text-xl text-emerald-600" />
                    </button>
                  </div>
                </div>

                <button
                  type="submit"
                  disabled={!(formik.isValid && formik.dirty) || isSubmitting || items.length === 0}
                  className="w-full rounded-xl bg-emerald-600 py-3.5 text-sm font-semibold text-white shadow-xs transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {isSubmitting ? (
                    <i className="fas fa-spinner fa-spin" />
                  ) : paymentMethod === 'online' ? (
                    'Continue to Stripe Pay'
                  ) : (
                    'Place Cash Order'
                  )}
                </button>
              </form>
            ) : (
              <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
                <div className="mb-5 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                  <span>待支付订单号: #{orderId}</span>
                  {orderTotalCents !== null && <strong>应付金额: {formatCents(orderTotalCents)}</strong>}
                </div>
                {stripePromise && (
                  <Elements options={{ clientSecret, appearance: { theme: 'stripe' } }} stripe={stripePromise}>
                    <OnlinePayForm orderId={orderId} onCancel={handleCancelPayment} isCanceling={isCanceling} />
                  </Elements>
                )}
              </div>
            )}
          </div>

          <aside className="lg:col-span-4">
            <div className="sticky top-24 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs">
              <h3 className="text-base font-bold text-slate-900">Order Summary</h3>
              {items.length === 0 && !orderId ? (
                <p className="mt-3 text-sm text-slate-500">Your cart is empty.</p>
              ) : (
                <>
                  <ul className="mt-4 divide-y divide-slate-100 text-sm">
                    {items.map((item) => (
                      <li key={item.id} className="flex justify-between gap-2 py-2.5">
                        <div className="min-w-0">
                          <div className="truncate font-medium text-slate-800">
                            {item.title || item.name} ×{item.num}
                          </div>
                          {item.variant_name && (
                            <div className="text-xs text-slate-500">{item.variant_name}</div>
                          )}
                          {item.selected_modifiers && item.selected_modifiers.length > 0 && (
                            <div className="truncate text-xs text-slate-500">
                              {item.selected_modifiers.map((m) => m.option_name).join(', ')}
                            </div>
                          )}
                        </div>
                        <span className="shrink-0 font-semibold text-slate-900">
                          {formatCents(item.unit_price_cents * item.num)}
                        </span>
                      </li>
                    ))}
                  </ul>
                  <div className="mt-4 flex justify-between border-t border-slate-100 pt-3 text-base font-bold text-slate-900">
                    <span>Total</span>
                    <span className="text-emerald-700">
                      {formatCents(orderTotalCents !== null ? orderTotalCents : totalCents)}
                    </span>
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
