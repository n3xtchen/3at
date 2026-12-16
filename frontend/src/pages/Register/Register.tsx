import { useContext, useEffect, useLayoutEffect } from 'react';
import { useFormik } from 'formik';
import { Link, useNavigate } from 'react-router-dom';
import * as Yup from 'yup';
import { userContext } from '../../contexts/UserContext';
import { useStoreInfo } from '../../contexts/StoreContext';

export default function Register({ changeHref }: { changeHref: (value: string) => void }) {
  const { isLoading, errorMsg, handleRegister } = useContext(userContext);
  const { storeInfo } = useStoreInfo();
  const storeName = storeInfo?.name?.trim();
  const navigate = useNavigate();

  const validationSchema = Yup.object({
    user_name: Yup.string().required().min(3).max(10),
    nick_name: Yup.string().required().min(3).max(10),
    password: Yup.string().required().min(6).max(40),
    rePassword: Yup.string().required().oneOf([Yup.ref('password')], "rePassword dosn,t match password"),
    key: Yup.string().required().min(6).max(40),
  });

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    changeHref(window.location.hash);
  }, []);

  const formik = useFormik({
    initialValues: {
      password: '',
      rePassword: '',
      nick_name: '',
      user_name: '',
      key: '',
    },
    validationSchema,
    onSubmit: (values) => handleRegister({ values, navigate }),
  });

  const inputClass =
    'mt-1.5 w-full rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-emerald-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/20';

  return (
    <div className="mx-auto my-8 max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:p-8">
      <div className="mb-6 text-center">
        <h2 className="text-2xl font-bold text-slate-900">Register Now :</h2>
        <p className="mt-1 text-sm text-slate-500">
          {storeName ? `Create your ${storeName} account` : 'Create your account'}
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
          <label className="block text-sm font-medium text-slate-700" htmlFor="nick_name">
            nick_name :
          </label>
          <input
            type="text"
            className={inputClass}
            onChange={formik.handleChange}
            value={formik.values.nick_name}
            name="nick_name"
            id="nick_name"
          />
          {formik.errors.nick_name && formik.touched.nick_name && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
              {formik.errors.nick_name}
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

        <div>
          <label className="block text-sm font-medium text-slate-700" htmlFor="rePassword">
            rePassword :
          </label>
          <input
            type="password"
            className={inputClass}
            onChange={formik.handleChange}
            value={formik.values.rePassword}
            name="rePassword"
            id="rePassword"
          />
          {formik.errors.rePassword && formik.touched.rePassword && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
              {formik.errors.rePassword}
            </div>
          )}
        </div>

        <div>
          <label className="block text-sm font-medium text-slate-700" htmlFor="key">
            key :
          </label>
          <input
            type="password"
            className={inputClass}
            onChange={formik.handleChange}
            value={formik.values.key}
            name="key"
            id="key"
          />
          {formik.errors.key && formik.touched.key && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
              {formik.errors.key}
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
            Register
          </button>
        )}
      </form>

      <p className="mt-5 text-center text-xs text-slate-500">
        Already have an account?{' '}
        <Link to="/login" className="font-semibold text-emerald-600 hover:text-emerald-700">
          Login
        </Link>
      </p>
    </div>
  );
}
