import { FormEvent, useContext, useLayoutEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useFormik } from 'formik';
import * as Yup from 'yup';
import { APIProvider } from '@vis.gl/react-google-maps';
import { PaymentElement, useStripe, useElements, Elements } from '@stripe/react-stripe-js';
import type { Stripe, StripePaymentElementOptions } from '@stripe/stripe-js';
import { loadStripe } from '@stripe/stripe-js';
import toast from 'react-hot-toast';

import { cartContext, CartItem } from '../../contexts/CartContext';
import { paymentsApi } from '../../api/payments';
import AddressForm from '../../components/Address/AddressForm';
import { formatCents } from '../../utils/currency';

const STRIPE_API_KEY = import.meta.env.VITE_STRIPE_PUB_KEY as string | undefined;
const stripePromise: Promise<Stripe | null> | null = STRIPE_API_KEY
  ? loadStripe(STRIPE_API_KEY)
  : null;

export function OnlinePayForm({
  orderId,
  onCancel,
  isCanceling,
}: {
  orderId: number;
  onCancel?: () => void;
  isCanceling?: boolean;
}) {
  const [isLoading, setIsLoading] = useState(false);

  const stripe = useStripe();
  const elements = useElements();

  const paymentElementOptions: StripePaymentElementOptions = {
    layout: 'accordion',
  };

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!stripe || !elements) {
      return;
    }

    setIsLoading(true);

    const { error } = await stripe.confirmPayment({
      elements,
      confirmParams: {
        return_url: `${window.location.protocol}//${window.location.host}/#/orderdetails/${orderId}`,
      },
    });

    if (error) {
      if (error.type === 'card_error' || error.type === 'validation_error') {
        toast.error(error.message || '支付信息无效');
      } else {
        toast.error('支付过程中出现错误');
      }
      setIsLoading(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div>
        <label className="mb-2 block text-sm font-medium text-slate-700" htmlFor="payment">
          Payment:
        </label>
        <div className="rounded-xl border border-slate-200 bg-slate-50 p-3">
          <PaymentElement id="payment" options={paymentElementOptions} />
        </div>
      </div>

      {isLoading ? (
        <button
          type="button"
          disabled
          className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white opacity-70"
          id="payment-submit"
        >
          <i className="fas fa-spinner fa-spin" />
        </button>
      ) : (
        <>
          <button
            disabled={!stripe || !elements || isCanceling}
            type="submit"
            className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            Pay Now
          </button>
          {(!stripe || !elements) && (
            <p className="text-center text-xs text-slate-500">
              正在加载 Stripe 支付组件，请确保浏览器可访问 js.stripe.com…
            </p>
          )}
        </>
      )}

      {onCancel && (
        <button
          type="button"
          disabled={isLoading || isCanceling}
          onClick={onCancel}
          className="w-full rounded-xl border border-slate-200 bg-white py-2.5 text-sm font-semibold text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
        >
          {isCanceling ? '正在取消...' : '取消支付'}
        </button>
      )}
    </form>
  );
}

export default function OnlinePay({
  stripeClientPromise = stripePromise,
}: {
  stripeClientPromise?: Promise<Stripe | null> | null;
}) {
  const GOOGLE_MAPS_API_KEY = (import.meta.env.VITE_GOOGLE_MAPS_API_KEY as string | undefined) || '';
  const navigate = useNavigate();
  const { cartItems, getLoggedUserCart, ensureSession } = useContext(cartContext);

  const [clientSecret, setClientSecret] = useState<string>('');
  const [orderId, setOrderId] = useState<number | null>(null);
  const [orderTotalCents, setOrderTotalCents] = useState<number | null>(null);
  const [isCreatingIntent, setIsCreatingIntent] = useState(false);
  const [isCanceling, setIsCanceling] = useState(false);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  const formik = useFormik({
    initialValues: {
      details: '',
      phone: '',
      city: '',
    },
    validationSchema: Yup.object({
      details: Yup.string().required('Address details are required'),
      phone: Yup.string().required('Phone is required').length(11, 'Phone must be 11 digits'),
      city: Yup.string().required('City is required'),
    }),
    onSubmit: async (values) => {
      if (!cartItems || cartItems.length === 0) {
        toast.error('购物车为空，无法创建订单');
        return;
      }

      setIsCreatingIntent(true);
      try {
        await ensureSession?.();
        const response = await paymentsApi.createIntent({
          address: {
            name: 'Customer',
            phone: values.phone,
            address: `${values.details}, ${values.city}`,
          },
          order_items: (cartItems as CartItem[]).map((item) => ({
            variant_id: item.variant_id,
            quantity: item.num,
            selected_modifiers: (item.selected_modifiers || []).map((m) => ({
              group_id: m.group_id,
              option_id: m.option_id,
            })),
            special_instructions: item.special_instructions || '',
          })),
        });
        setClientSecret(response.data.client_secret);
        setOrderId(response.data.order_id);
        setOrderTotalCents(response.data.total_cents);
        await getLoggedUserCart?.();
      } catch (err: unknown) {
        const message =
          (err as { response?: { data?: { error?: string } } })?.response?.data?.error ||
          '创建支付订单失败';
        toast.error(message);
      } finally {
        setIsCreatingIntent(false);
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
    } catch (err: unknown) {
      const message =
        (err as { response?: { data?: { error?: string } } })?.response?.data?.error ||
        '取消支付失败';
      toast.error(message);
    } finally {
      setIsCanceling(false);
    }
  }

  if (!stripeClientPromise) {
    return (
      <div className="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-8 text-center shadow-xs">
        <h2 className="text-2xl font-bold text-slate-900">
          Online <span className="text-emerald-600">Payment</span>
        </h2>
        <div className="mt-5 rounded-xl border border-amber-200 bg-amber-50 p-4 text-amber-900" role="alert">
          <p className="font-semibold">在线支付尚未配置（缺少 VITE_STRIPE_PUB_KEY）</p>
          <p className="mt-1 text-xs text-amber-700">
            请联系管理员配置 Stripe 公钥，或选择货到付款完成下单。
          </p>
        </div>
        <div className="mt-6 flex flex-wrap justify-center gap-3">
          <Link
            to="/cashorder"
            className="rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-emerald-700"
          >
            使用货到付款
          </Link>
          <Link
            to="/cart"
            className="rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-50"
          >
            返回购物车
          </Link>
        </div>
      </div>
    );
  }

  return (
    <APIProvider apiKey={GOOGLE_MAPS_API_KEY}>
      <div className="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:p-8">
        <div className="mb-6 text-center">
          <h2 className="text-2xl font-bold text-slate-900">
            Online <span className="text-emerald-600">Payment</span>
          </h2>
        </div>

        {!clientSecret || !orderId ? (
          <>
            <p className="mb-5 text-center text-sm text-slate-500">
              请填写收货地址信息，系统将为您锁定库存并生成支付订单
            </p>
            <form onSubmit={formik.handleSubmit} onBlur={formik.handleBlur} className="space-y-5">
              <AddressForm formik={formik} />
              <button
                type="submit"
                disabled={!(formik.isValid && formik.dirty) || isCreatingIntent}
                className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
              >
                {isCreatingIntent ? <i className="fas fa-spinner fa-spin" /> : '提交地址并继续支付'}
              </button>
            </form>
          </>
        ) : (
          <div>
            <div className="mb-5 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
              <span>待支付订单号: #{orderId}</span>
              {orderTotalCents !== null && <strong>应付金额: {formatCents(orderTotalCents)}</strong>}
            </div>
            <Elements options={{ clientSecret, appearance: { theme: 'stripe' } }} stripe={stripeClientPromise}>
              <OnlinePayForm orderId={orderId} onCancel={handleCancelPayment} isCanceling={isCanceling} />
            </Elements>
          </div>
        )}
      </div>
    </APIProvider>
  );
}
