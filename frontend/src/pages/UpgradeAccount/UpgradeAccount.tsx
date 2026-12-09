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
        toast.success('已成功升级为正式账号');
        navigate('/allorders');
      } catch (error: any) {
        setErrorMsg(error.response?.data?.error || '升级账号失败');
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
        toast.success('已登录并合并访客订单与购物车');
        navigate('/allorders');
      } catch (error: any) {
        setErrorMsg(error.response?.data?.error || '绑定账号失败');
      } finally {
        setIsLoading(false);
      }
    },
  });

  if (userData && !userData.is_guest) {
    return (
      <div className="w-75 mx-auto mt-5 py-5 text-center">
        <div className="alert alert-success">
          <p className="mb-2">当前账号 <strong>{userData.username}</strong> 已是正式账号。</p>
          <Link to="/allorders" className="btn bg-main text-white">查看我的订单</Link>
        </div>
      </div>
    );
  }

  return (
    <div className="w-75 mx-auto form mt-5 py-5">
      <h2 className="mb-3">访客账号升级 / 绑定</h2>
      <p className="text-muted">
        升级为新账号或登录已有账号后，您当前的购物车商品和历史访客订单将自动保留并归属到该正式账号下。
      </p>

      <div className="btn-group mb-4" role="group" aria-label="Account binding mode">
        <button
          type="button"
          className={`btn ${mode === 'upgrade' ? 'bg-main text-white' : 'btn-outline-secondary'}`}
          onClick={() => {
            setMode('upgrade');
            setErrorMsg('');
          }}
        >
          升级为新账号
        </button>
        <button
          type="button"
          className={`btn ${mode === 'bind' ? 'bg-main text-white' : 'btn-outline-secondary'}`}
          onClick={() => {
            setMode('bind');
            setErrorMsg('');
          }}
        >
          绑定已有账号
        </button>
      </div>

      {errorMsg && <div className="alert alert-danger">{errorMsg}</div>}

      {mode === 'upgrade' ? (
        <form onSubmit={upgradeFormik.handleSubmit} onBlur={upgradeFormik.handleBlur}>
          <label className="mt-1" htmlFor="upgrade_username">用户名 :</label>
          <input
            type="text"
            className="form-control"
            id="upgrade_username"
            name="username"
            value={upgradeFormik.values.username}
            onChange={upgradeFormik.handleChange}
          />
          {upgradeFormik.errors.username && upgradeFormik.touched.username && (
            <div className="alert alert-danger mt-1">{upgradeFormik.errors.username}</div>
          )}

          <label className="mt-2" htmlFor="upgrade_email">邮箱 :</label>
          <input
            type="email"
            className="form-control"
            id="upgrade_email"
            name="email"
            value={upgradeFormik.values.email}
            onChange={upgradeFormik.handleChange}
          />
          {upgradeFormik.errors.email && upgradeFormik.touched.email && (
            <div className="alert alert-danger mt-1">{upgradeFormik.errors.email}</div>
          )}

          <label className="mt-2" htmlFor="upgrade_password">密码 :</label>
          <input
            type="password"
            className="form-control"
            id="upgrade_password"
            name="password"
            value={upgradeFormik.values.password}
            onChange={upgradeFormik.handleChange}
          />
          {upgradeFormik.errors.password && upgradeFormik.touched.password && (
            <div className="alert alert-danger mt-1">{upgradeFormik.errors.password}</div>
          )}

          <button
            type="submit"
            disabled={isLoading || !(upgradeFormik.isValid && upgradeFormik.dirty)}
            className="bg-main btn text-white mt-3"
          >
            {isLoading ? <i className="fas fa-spinner fa-spin" /> : '确认升级账号'}
          </button>
        </form>
      ) : (
        <form onSubmit={bindFormik.handleSubmit} onBlur={bindFormik.handleBlur}>
          <label className="mt-1" htmlFor="bind_username">已有用户名 :</label>
          <input
            type="text"
            className="form-control"
            id="bind_username"
            name="username"
            value={bindFormik.values.username}
            onChange={bindFormik.handleChange}
          />
          {bindFormik.errors.username && bindFormik.touched.username && (
            <div className="alert alert-danger mt-1">{bindFormik.errors.username}</div>
          )}

          <label className="mt-2" htmlFor="bind_password">密码 :</label>
          <input
            type="password"
            className="form-control"
            id="bind_password"
            name="password"
            value={bindFormik.values.password}
            onChange={bindFormik.handleChange}
          />
          {bindFormik.errors.password && bindFormik.touched.password && (
            <div className="alert alert-danger mt-1">{bindFormik.errors.password}</div>
          )}

          <button
            type="submit"
            disabled={isLoading || !(bindFormik.isValid && bindFormik.dirty)}
            className="bg-main btn text-white mt-3"
          >
            {isLoading ? <i className="fas fa-spinner fa-spin" /> : '登录并绑定访客数据'}
          </button>
        </form>
      )}
    </div>
  );
}
