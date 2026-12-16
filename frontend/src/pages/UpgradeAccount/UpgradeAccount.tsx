import { useEffect, useLayoutEffect, useState } from 'react';
import { useFormik } from 'formik';
import * as Yup from 'yup';
import { Link, useNavigate } from 'react-router-dom';
import toast from 'react-hot-toast';
import { authApi } from '../../api/auth';
import type { SessionUser } from '../../types/api';

interface UpgradeAccountProps {
  userData: SessionUser | null;
  saveUserData: (user: SessionUser) => void;
  changeHref: (value: string) => void;
}

export default function UpgradeAccount({ userData, saveUserData, changeHref }: UpgradeAccountProps) {
  const navigate = useNavigate();
  const [mode, setMode] = useState<'upgrade' | 'bind'>('upgrade');
  const [isLoading, setIsLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    changeHref(window.location.hash);
  }, [changeHref]);

  const upgradeFormik = useFormik({
    initialValues: {
      username: '',
      email: '',
      password: '',
    },
    validationSchema: Yup.object({
      username: Yup.string().required('Username is required').min(3).max(20),
      email: Yup.string().required('Email is required').email('Invalid email'),
      password: Yup.string().required('Password is required').min(6).max(20),
    }),
    onSubmit: async (values) => {
      setIsLoading(true);
      setErrorMsg('');
      try {
        const { data } = await authApi.upgradeGuest(values);
        saveUserData(data.user);
        toast.success('Account upgraded successfully');
        navigate('/allorders');
      } catch (error: any) {
        setErrorMsg(error.response?.data?.error || 'Failed to upgrade account');
      } finally {
        setIsLoading(false);
      }
    },
  });

  const bindFormik = useFormik({
    initialValues: {
      username: '',
      password: '',
    },
    validationSchema: Yup.object({
      username: Yup.string().required('Username is required').min(3).max(20),
      password: Yup.string().required('Password is required').min(6).max(20),
    }),
    onSubmit: async (values) => {
      setIsLoading(true);
      setErrorMsg('');
      try {
        const { data } = await authApi.login(values);
        saveUserData(data.user);
        toast.success('Signed in and linked guest cart & orders');
        navigate('/allorders');
      } catch (error: any) {
        setErrorMsg(error.response?.data?.error || 'Failed to link account');
      } finally {
        setIsLoading(false);
      }
    },
  });

  if (userData && !userData.is_guest) {
    return (
      <div className="mx-auto my-12 max-w-md rounded-2xl border border-emerald-200 bg-emerald-50 p-6 text-center text-emerald-950">
        <p className="mb-4 text-sm">
          Your account <strong>{userData.username}</strong> is already a registered account.
        </p>
        <Link
          to="/allorders"
          className="inline-block rounded-xl bg-emerald-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-700"
        >
          View My Orders
        </Link>
      </div>
    );
  }

  const inputClass =
    'mt-1.5 w-full rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-emerald-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/20';

  return (
    <div className="mx-auto my-8 max-w-lg rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:p-8">
      <h2 className="text-2xl font-bold text-slate-900">Save or Link Guest Account</h2>
      <p className="mt-2 text-sm text-slate-500">
        Create a new account or sign in to an existing account to keep your current cart items and guest order history.
      </p>

      <div className="my-5 grid grid-cols-2 gap-2 rounded-xl bg-slate-100 p-1" role="group" aria-label="Account binding mode">
        <button
          type="button"
          className={`rounded-lg py-2 text-sm font-semibold transition ${
            mode === 'upgrade' ? 'bg-white text-emerald-700 shadow-2xs' : 'text-slate-600 hover:text-slate-900'
          }`}
          onClick={() => {
            setMode('upgrade');
            setErrorMsg('');
          }}
        >
          Create New Account
        </button>
        <button
          type="button"
          className={`rounded-lg py-2 text-sm font-semibold transition ${
            mode === 'bind' ? 'bg-white text-emerald-700 shadow-2xs' : 'text-slate-600 hover:text-slate-900'
          }`}
          onClick={() => {
            setMode('bind');
            setErrorMsg('');
          }}
        >
          Link Existing Account
        </button>
      </div>

      {errorMsg && (
        <div className="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">
          {errorMsg}
        </div>
      )}

      {mode === 'upgrade' ? (
        <form onSubmit={upgradeFormik.handleSubmit} onBlur={upgradeFormik.handleBlur} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-700" htmlFor="upgrade_username">
              Username
            </label>
            <input
              type="text"
              className={inputClass}
              id="upgrade_username"
              name="username"
              value={upgradeFormik.values.username}
              onChange={upgradeFormik.handleChange}
            />
            {upgradeFormik.errors.username && upgradeFormik.touched.username && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
                {upgradeFormik.errors.username}
              </div>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700" htmlFor="upgrade_email">
              Email
            </label>
            <input
              type="email"
              className={inputClass}
              id="upgrade_email"
              name="email"
              value={upgradeFormik.values.email}
              onChange={upgradeFormik.handleChange}
            />
            {upgradeFormik.errors.email && upgradeFormik.touched.email && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
                {upgradeFormik.errors.email}
              </div>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700" htmlFor="upgrade_password">
              Password
            </label>
            <input
              type="password"
              className={inputClass}
              id="upgrade_password"
              name="password"
              value={upgradeFormik.values.password}
              onChange={upgradeFormik.handleChange}
            />
            {upgradeFormik.errors.password && upgradeFormik.touched.password && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
                {upgradeFormik.errors.password}
              </div>
            )}
          </div>

          <button
            type="submit"
            disabled={isLoading || !(upgradeFormik.isValid && upgradeFormik.dirty)}
            className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {isLoading ? <i className="fas fa-spinner fa-spin" /> : 'Confirm Account Upgrade'}
          </button>
        </form>
      ) : (
        <form onSubmit={bindFormik.handleSubmit} onBlur={bindFormik.handleBlur} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-700" htmlFor="bind_username">
              Existing Username
            </label>
            <input
              type="text"
              className={inputClass}
              id="bind_username"
              name="username"
              value={bindFormik.values.username}
              onChange={bindFormik.handleChange}
            />
            {bindFormik.errors.username && bindFormik.touched.username && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
                {bindFormik.errors.username}
              </div>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700" htmlFor="bind_password">
              Password
            </label>
            <input
              type="password"
              className={inputClass}
              id="bind_password"
              name="password"
              value={bindFormik.values.password}
              onChange={bindFormik.handleChange}
            />
            {bindFormik.errors.password && bindFormik.touched.password && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs text-rose-600">
                {bindFormik.errors.password}
              </div>
            )}
          </div>

          <button
            type="submit"
            disabled={isLoading || !(bindFormik.isValid && bindFormik.dirty)}
            className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {isLoading ? <i className="fas fa-spinner fa-spin" /> : 'Sign In & Link Guest Data'}
          </button>
        </form>
      )}
    </div>
  );
}
