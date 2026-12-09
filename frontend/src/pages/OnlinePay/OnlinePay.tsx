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
    <form onSubmit={handleSubmit}>
      <label className='mt-2' htmlFor='payment'>
        Payment:
      </label>
      <PaymentElement id='payment' options={paymentElementOptions} />
      {isLoading ? (
        <button
          type='button'
          disabled
          className='bg-main btn text-white mt-3 w-100'
          id='payment-submit'
        >
          <i className='fas fa-spinner fa-spin'></i>
        </button>
      ) : (
        <>
          <button
            disabled={!stripe || !elements || isCanceling}
            type='submit'
            className='bg-main btn text-white mt-3 w-100'
          >
            Pay Now
          </button>
          {(!stripe || !elements) && (
            <p className='text-muted small mt-2 mb-0 text-center'>
              正在加载 Stripe 支付组件，请确保浏览器可访问 js.stripe.com…
            </p>
          )}
        </>
      )}
      {onCancel && (
        <button
          type='button'
          disabled={isLoading || isCanceling}
          onClick={onCancel}
          className='btn btn-outline-secondary mt-2 w-100'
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
  const [orderAmount, setOrderAmount] = useState<number | null>(null);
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
            product_id: item.product_id,
            quantity: item.num,
          })),
        });
        setClientSecret(response.data.client_secret);
        setOrderId(response.data.order_id);
        setOrderAmount(response.data.amount);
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
      <div className='w-75 py-5 mx-auto cash m mt-5 text-center'>
        <h2 className='text-center'>
          Online <span className='text-main'>Payment</span>
        </h2>
        <div className='alert alert-warning mt-4' role='alert'>
          <p className='mb-2 fw-semibold'>在线支付尚未配置（缺少 VITE_STRIPE_PUB_KEY）</p>
          <p className='mb-0 text-muted small'>
            请联系管理员配置 Stripe 公钥，或选择货到付款完成下单。
          </p>
        </div>
        <div className='d-flex justify-content-center gap-3 mt-3'>
          <Link to='/cashorder' className='btn bg-main text-white'>
            使用货到付款
          </Link>
          <Link to='/cart' className='btn btn-outline-secondary'>
            返回购物车
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className='w-75 py-5 mx-auto cash m mt-5'>
      <h2 className='text-center'>
        Online <span className='text-main'>Checkout</span>
      </h2>
      {!clientSecret || !orderId ? (
        <>
          <p className='text-center'>
            请填写 <span className='text-main'>收货地址、手机号和城市</span> 以创建待支付订单
          </p>
          {!cartItems || cartItems.length === 0 ? (
            <div className='alert alert-info text-center mt-4'>
              <p className='mb-2'>购物车为空，请先添加商品</p>
              <Link to='/cart' className='btn bg-main text-white'>
                返回购物车
              </Link>
            </div>
          ) : (
            <APIProvider apiKey={GOOGLE_MAPS_API_KEY}>
              <form onSubmit={formik.handleSubmit} onBlur={formik.handleBlur}>
                <AddressForm formik={formik} />
                {isCreatingIntent ? (
                  <button
                    type='button'
                    disabled
                    className='bg-main btn text-white mt-3 w-100'
                  >
                    <i className='fas fa-spinner fa-spin'></i>
                  </button>
                ) : (
                  <button
                    type='submit'
                    className='bg-main btn text-white mt-3 w-100'
                  >
                    提交地址并继续支付
                  </button>
                )}
              </form>
            </APIProvider>
          )}
        </>
      ) : (
        <div className='mt-4'>
          <div className='alert alert-light border mb-3'>
            <div className='d-flex justify-content-between'>
              <span>待支付订单号: #{orderId}</span>
              {orderAmount !== null && (
                <strong className='text-main'>应付金额: ${orderAmount}</strong>
              )}
            </div>
          </div>
          <Elements stripe={stripeClientPromise} options={{ clientSecret }}>
            <OnlinePayForm
              orderId={orderId}
              onCancel={handleCancelPayment}
              isCanceling={isCanceling}
            />
          </Elements>
        </div>
      )}
    </div>
  );
}
