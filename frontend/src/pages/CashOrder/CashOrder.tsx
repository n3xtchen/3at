import { useContext, useLayoutEffect, useState } from 'react'
import { useFormik } from 'formik';
import * as Yup from 'yup';
import { useNavigate } from 'react-router-dom';
import { APIProvider } from '@vis.gl/react-google-maps';
import toast from 'react-hot-toast';

import { cartContext } from '../../contexts/CartContext';
import AddressForm from '../../components/Address/AddressForm';

export default function CashOrder() {

  // todo: 管理环境变量
	const GOOGLE_MAPS_API_KEY = import.meta.env.VITE_GOOGLE_MAPS_API_KEY

  let navigate = useNavigate();
  let { cashOrder, getLoggedUserCart } = useContext(cartContext);
  const [isLoading, setIsLoading] = useState(false);

  const formik = useFormik({
    initialValues: { details: '', phone: '', city: '' },
    validationSchema: Yup.object({
      details: Yup.string().required(),
      phone: Yup.string().required().length(11),
      city: Yup.string().required(),
    }),
    onSubmit: async (values) => {
      setIsLoading(true);
      try {
        const response = await cashOrder(values);
        if (response.status === 201 || response.data?.code === 0) {
          await getLoggedUserCart();
          navigate('/allorders');
        } else {
          toast.error(response.data?.message || '下单失败');
        }
      } catch (error: any) {
        toast.error(error.response?.data?.error || '下单失败');
      } finally {
        setIsLoading(false);
      }
    },
  });

  useLayoutEffect(()=>{
    document.documentElement.scrollTop = 0;
  },[])

  return <APIProvider apiKey={GOOGLE_MAPS_API_KEY} >
  <div className=" w-75 cash py-5 mx-auto m mt-5">
    <h2 className='text-center'>Checkout <span className='text-main'>Info</span></h2>
    <p className=' text-center'> please write your <span className='text-main'>adderess , phone and city</span>  <br/> to contact with you to recieve your order</p>
    <form onSubmit={formik.handleSubmit} onBlur={formik.handleBlur}>
      <AddressForm formik={formik} />
      {isLoading ? (
        <button className='bg-main btn text-white mt-2 w-100' disabled>
          <i className='fas fa-spinner fa-spin'></i>
        </button>
      ) : (
        <button disabled={!(formik.isValid && formik.dirty)} type='submit' className='bg-main btn text-white mt-2 w-100'>
          Place order
        </button>
      )}
    </form>
  </div>
  </APIProvider>
}
