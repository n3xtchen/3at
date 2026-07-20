import { useLayoutEffect, useState, useContext, useEffect } from 'react'
import { useFormik } from 'formik'
import * as Yup from "yup" ;
import { APIProvider } from '@vis.gl/react-google-maps';
import { PaymentElement, useStripe, useElements, Elements } from '@stripe/react-stripe-js';
import type { StripePaymentElementOptions } from '@stripe/stripe-js';
import {loadStripe} from '@stripe/stripe-js';
import toast from 'react-hot-toast'

import { cartContext } from '../../Context/CartContext/CartContext';
import AddressForm from '../Address/AddressForm';

export function OnlinePayForm({ orderId }: { orderId: string | number }) {

  const [isLoading, setIsLoading] = useState(false);
  let {setNumOfCartItems} =  useContext(cartContext);

  const stripe = useStripe()
  const elements = useElements();

  const paymentElementOptions: StripePaymentElementOptions = {
    layout: "accordion"
  }

  let validationSchema = Yup.object({
    details: Yup.string().required(),
    // todo: 手机号验证，如 .matches(/^01[0125][0-9]{8}$/ , "enter valid Phone Number")
    phone: Yup.string().required(),
    city: Yup.string().required(),
  })

  let formik = useFormik({
    initialValues:{
      // todo: 获取当前的地址
      details:"",
      phone:"",
      city:"",
      payment: ""
    }, validationSchema, onSubmit:handleSubmit
  })

  async function handleSubmit() {
    if (!stripe || !elements) {
      return;
    }

    setIsLoading(true);

    const { error } = await stripe.confirmPayment({
       elements,
       confirmParams: {
         return_url: `${window.location.protocol}//${window.location.host}/#/orderdetails/${orderId}`
       }
    })

    if (error) {
      if (error.type === "card_error" || error.type === "validation_error") {
        toast.error(error.message || '支付信息无效');
      } else {
        toast.error("支付过程中出现错误");
      }
      setIsLoading(false);
    } else {
      // 支付成功，清空购物车数量
      setNumOfCartItems(0);
    }
  }

  return <form onSubmit={formik.handleSubmit} onBlur={formik.handleBlur}>
    <AddressForm formik={formik} />
    <label className='mt-2' htmlFor="pyment">Payment: </label>
    <PaymentElement options={paymentElementOptions} />
    {isLoading ? <button  className='bg-main btn text-white mt-2 w-100' id="address-submit"><i className='fas fa-spinner fa-spin'></i></button> : 
      <button disabled = {!(formik.isValid && formik.dirty)} type='submit' className='bg-main btn text-white mt-2 w-100'>Pay</button>}
  </form>
}

export default function OnlinePay() {

	const GOOGLE_MAPS_API_KEY = import.meta.env.VITE_GOOGLE_MAPS_API_KEY
  const STRIPE_API_KEY = import.meta.env.VITE_STRIPE_PUB_KEY
  const {payOnline, cartId} = useContext(cartContext);

  const stripePromise = loadStripe(STRIPE_API_KEY);
  const [clientSecret, setClientSecret] = useState("");
  const [orderId, setOrderId] = useState<string | number | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useLayoutEffect(()=>{
    document.documentElement.scrollTop = 0;
  },[])

  useEffect(() => {
    // 创建支付会话
    async function createCheckoutSession() {
      try {
        setIsLoading(true);
        const response = await payOnline({}, cartId);

        if (response?.data?.status === 200) {
          setClientSecret(response.data.data.clientSecret);
          setOrderId(response.data.data.orderId);
        } else {
          setError('创建支付会话失败');
          toast.error('创建支付会话失败');
        }
      } catch (err) {
        setError('创建支付会话时出错');
        toast.error('创建支付会话时出错');
      } finally {
        setIsLoading(false);
      }
    }

    if (cartId) {
      createCheckoutSession();
    } else {
      setError('购物车信息无效，无法创建支付订单');
      setIsLoading(false);
    }
  }, [cartId])

  return <div className="w-75 py-5 mx-auto cash m mt-5">
      <h2 className='text-center'>Checkout <span className='text-main'>Info</span></h2>
      <p className=' text-center'>please write your <span className='text-main'>adderess , phone and city</span>  <br/> to contact with you to recieve your order</p>
      <APIProvider apiKey={GOOGLE_MAPS_API_KEY} >
        {isLoading ? (
          <div className="text-center py-5">
            <i className='fas fa-spinner fa-spin fa-3x text-main'></i>
            <p className="mt-3">正在加载支付信息...</p>
          </div>
        ) : error ? (
          <div className="alert alert-danger">
            <p>{error}</p>
          </div>
        ) : clientSecret && orderId ? (
          <Elements stripe={stripePromise} options={{clientSecret}}>
            <OnlinePayForm orderId={orderId} />
          </Elements>
        ) : null}
      </APIProvider>
    </div>
}
