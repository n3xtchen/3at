import { useContext, useEffect, useLayoutEffect } from 'react';
import { useFormik } from 'formik';
import { Link, useNavigate } from 'react-router-dom';
import * as Yup from 'yup';
import { userContext } from '../../contexts/UserContext';
import { useStoreInfo } from '../../contexts/StoreContext';
import type { SessionUser } from '../../types/api';

export default function Login({
  saveUserData,
  changeHref,
}: {
  saveUserData: (user: SessionUser) => void;
  changeHref: (value: string) => void;
}) {
  const { isLoading, errorMsg, handleLogin } = useContext(userContext);
  const { storeInfo } = useStoreInfo();
  const storeName = storeInfo?.name?.trim();
  const navigate = useNavigate();

  const validationSchema = Yup.object({
    user_name: Yup.string().required(),
    password: Yup.string().required().min(6).max(40),
  });

  useEffect(() => {
    changeHref(window.location.hash);
  }, []);

  const formik = useFormik({
    initialValues: {
      user_name: '',
      password: '',
    },
    validationSchema,
    onSubmit: (values) => handleLogin({ values, saveUserData, navigate }),
  });

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  const inputClass =
    'mt-1.5 w-full rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-emerald-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/20';

  return (
    <div className="mx-auto my-8 max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:p-8">
      <div className="mb-6 text-center">
        <h2 className="text-2xl font-bold text-slate-900">Login Now :</h2>
        <p className="mt-1 text-sm text-slate-500">
          {storeName ? `Welcome back to ${storeName}` : 'Welcome back'}
        </p>
      </div>

      {errorMsg && (
        <div className="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">
          {errorMsg}
        </div>
      )}

      <form onSubmit={formik.handleSubmit} onBlur={formik.handleBlur} className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-slate-700" htmlFor="user_name">
            user_name :
          </label>
          <input
            type="text"
            className={inputClass}
            onChange={formik.handleChange}
            value={formik.values.user_name}
            name="user_name"
            id="user_name"
          />
          {formik.errors.user_name && formik.touched.user_name && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
              {formik.errors.user_name}
            </div>
          )}
        </div>

        <div>
          <label className="block text-sm font-medium text-slate-700" htmlFor="password">
            password :
          </label>
          <input
            type="password"
            className={inputClass}
            onChange={formik.handleChange}
            value={formik.values.password}
            name="password"
            id="password"
          />
          {formik.errors.password && formik.touched.password && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
              {formik.errors.password}
            </div>
          )}
        </div>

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
            Login
          </button>
        )}
      </form>

      <p className="mt-5 text-center text-xs text-slate-500">
        Don&apos;t have an account?{' '}
        <Link to="/register" className="font-semibold text-emerald-600 hover:text-emerald-700">
          Register
        </Link>
      </p>
    </div>
  );
}
