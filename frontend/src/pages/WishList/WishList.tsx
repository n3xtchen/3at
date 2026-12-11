import { useContext, useEffect, useLayoutEffect } from 'react';
import { Link } from 'react-router-dom';
import { wishlistContext } from '../../contexts/WishListContext';
import { Product } from '../../contexts/ProductContext';
import ProductView from '../Products/ProductView';

export default function WishList({ changeHref }: { changeHref: (value: string) => void }) {
  const { wishItems } = useContext(wishlistContext);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    changeHref(window.location.hash);
  }, []);

  if (!wishItems) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  if (wishItems.length === 0) {
    return (
      <div className="mx-auto my-12 max-w-md rounded-2xl border border-slate-200 bg-white p-10 text-center shadow-xs">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-rose-50 text-rose-500">
          <i className="fa-regular fa-heart text-2xl" />
        </div>
        <h2 className="text-xl font-bold text-slate-900">
          WishList is <span className="text-emerald-600">empty</span>
        </h2>
        <p className="mt-1 text-sm text-slate-500">Save your favorite products to find them easily later.</p>
        <Link
          to="/products"
          className="mt-6 inline-block rounded-xl bg-emerald-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-700"
        >
          Browse Products
        </Link>
      </div>
    );
  }

  return (
    <section>
      <div className="mb-6">
        <h2 className="text-2xl font-bold tracking-tight text-slate-900">
          Get Your <span className="text-emerald-600">WishList</span>
        </h2>
        <p className="mt-1 text-sm text-slate-500">Your saved items ready to add to cart.</p>
      </div>
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
        {wishItems.map((product: Product, i: number) => (
          <ProductView key={product.id ?? i} {...product} />
        ))}
      </div>
    </section>
  );
}
