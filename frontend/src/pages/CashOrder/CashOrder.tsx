import { useContext, useLayoutEffect, useState } from 'react';
import { useFormik } from 'formik';
import * as Yup from 'yup';
import { Link, useNavigate } from 'react-router-dom';
import { APIProvider } from '@vis.gl/react-google-maps';
import toast from 'react-hot-toast';

import { cartContext } from '../../contexts/CartContext';
import AddressForm from '../../components/Address/AddressForm';

export default function CashOrder() {
  const GOOGLE_MAPS_API_KEY = import.meta.env.VITE_GOOGLE_MAPS_API_KEY || '';
  const navigate = useNavigate();
  const { cashOrder, getLoggedUserCart } = useContext(cartContext);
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

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  return (
    <APIProvider apiKey={GOOGLE_MAPS_API_KEY}>
      <div className="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:p-8">
        <div className="mb-6 text-center">
          <h2 className="text-2xl font-bold text-slate-900">
            Checkout <span className="text-emerald-600">Info</span>
          </h2>
          <p className="mt-1.5 text-sm text-slate-500">
            Please write your <span className="font-semibold text-emerald-600">address, phone and city</span> to receive your order.
          </p>
        </div>

        <form onSubmit={formik.handleSubmit} onBlur={formik.handleBlur} className="space-y-5">
          <AddressForm formik={formik} />

          {isLoading ? (
            <button
              type="button"
              disabled
              className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white opacity-70"
            >
              <i className="fas fa-spinner fa-spin" />
            </button>
          ) : (
            <button
              disabled={!(formik.isValid && formik.dirty)}
              type="submit"
              className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
            >
              Place order
            </button>
          )}
        </form>

        <div className="mt-4 text-center">
          <Link to="/checkout" className="text-xs font-semibold text-emerald-600 hover:text-emerald-700">
            ← Switch to unified checkout
          </Link>
        </div>
      </div>
    </APIProvider>
  );
}
