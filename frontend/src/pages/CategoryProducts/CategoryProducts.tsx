import { useContext, useEffect, useLayoutEffect } from 'react';
import { Link, useParams } from 'react-router-dom';
import { Product, productContext } from '../../contexts/ProductContext';
import ProductView from '../Products/ProductView';

export default function CategoryProducts() {
  const { categoryProducts, getCategoryProducts } = useContext(productContext);
  const { id } = useParams();

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    getCategoryProducts(id);
  }, [id]);

  if (!categoryProducts) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  if (categoryProducts.length === 0) {
    return (
      <div className="mx-auto my-12 max-w-md rounded-2xl border border-slate-200 bg-white p-8 text-center shadow-xs">
        <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-slate-100 text-slate-400">
          <i className="fa-solid fa-ban text-2xl" />
        </div>
        <h2 className="text-lg font-bold text-slate-900">No Products Available Now</h2>
        <p className="mt-1 text-sm text-slate-500">Try browsing another category or view all products.</p>
        <Link
          to="/categories"
          className="mt-5 inline-block rounded-xl bg-emerald-600 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-700"
        >
          Back to Categories
        </Link>
      </div>
    );
  }

  return (
    <section>
      <div className="mb-6 flex items-center justify-between">
        <h2 className="text-2xl font-bold tracking-tight text-slate-900">Category Products</h2>
        <Link to="/categories" className="text-sm font-semibold text-emerald-600 hover:text-emerald-700">
          ← All Categories
        </Link>
      </div>
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
        {categoryProducts.map((product: Product, i: number) => (
          <ProductView key={product.id ?? i} {...product} />
        ))}
      </div>
    </section>
  );
}
