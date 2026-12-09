import { Link } from 'react-router-dom';
import type { SessionUser } from '../../types/api';

export default function GuestBanner({ userData }: { userData: SessionUser | null }) {
  if (!userData?.is_guest) {
    return null;
  }

  return (
    <div className="alert alert-info d-flex flex-wrap justify-content-between align-items-center gap-2 my-3" role="alert">
      <span>
        您当前正以<strong>访客身份</strong>购物，绑定或升级为正式账号后可永久保留当前购物车与订单记录。
      </span>
      <Link to="/upgrade" className="btn btn-sm bg-main text-white">
        升级 / 绑定账号
      </Link>
    </div>
  );
}
