import { Link } from 'react-router-dom';
import logo from '../../assets/img/freshcart-logo.svg';

export default function Footer() {
  return (
    <footer className="mt-16 border-t border-slate-200 bg-white">
      <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-4 px-4 py-8 text-sm text-slate-500 sm:flex-row sm:px-6 lg:px-8">
        <div className="flex items-center gap-3">
          <img src={logo} alt="FreshCart" className="h-6 w-auto" />
          <span>Fresh groceries delivered daily.</span>
        </div>
        <div className="flex items-center gap-5 font-medium text-slate-600">
          <Link to="/" className="hover:text-emerald-600">FreshCart Home</Link>
          <Link to="/products" className="hover:text-emerald-600">Shop All</Link>
          <Link to="/categories" className="hover:text-emerald-600">Browse Categories</Link>
          <Link to="/cart" className="hover:text-emerald-600">Shopping Cart</Link>
        </div>
      </div>
    </footer>
  );
}
