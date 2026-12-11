import { Link } from 'react-router-dom';
import type { SessionUser } from '../../types/api';

export default function GuestBanner({ userData }: { userData: SessionUser | null }) {
  if (!userData?.is_guest) {
    return null;
  }

  return (
    <div
      className="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-emerald-200 bg-emerald-50/80 px-4 py-3 text-sm text-emerald-950"
      role="alert"
    >
      <div className="flex items-center gap-2.5">
        <span className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-emerald-100 text-emerald-700">
          <i className="fa-solid fa-user-clock text-xs" />
        </span>
        <span>
          您当前正以<strong>访客身份</strong>购物，绑定或升级为正式账号后可永久保留当前购物车与订单记录。
        </span>
      </div>
      <Link
        to="/upgrade"
        className="rounded-xl bg-emerald-600 px-3.5 py-1.5 text-xs font-semibold text-white transition hover:bg-emerald-700"
      >
        升级 / 绑定账号
      </Link>
    </div>
  );
}
