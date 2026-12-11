import { useContext, useEffect, useLayoutEffect } from 'react';
import { Link } from 'react-router-dom';
import { productContext } from '../../contexts/ProductContext';
import SmartImage from '../../components/SmartImage/SmartImage';

export default function Categories({ changeHref }: { changeHref: (value: string) => void }) {
  const { categories, getCategories } = useContext(productContext);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    changeHref(window.location.hash);
    getCategories();
  }, []);

  if (!categories) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  return (
    <section>
      <div className="mb-6">
        <h2 className="text-2xl font-bold tracking-tight text-slate-900">Categories</h2>
        <p className="mt-1 text-sm text-slate-500">Browse groceries by category.</p>
      </div>
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
        {categories.map((category: any, i: number) => (
          <Link
            key={category.id ?? i}
            to={`/categoryproducts/${category.id}`}
            className="group overflow-hidden rounded-2xl border border-slate-200 bg-white p-3 shadow-2xs transition hover:-translate-y-0.5 hover:border-emerald-300 hover:shadow-md"
          >
            <div className="aspect-4/3 overflow-hidden rounded-xl bg-slate-100">
              <SmartImage
                src={category.img_path}
                className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
                alt={category.name || ''}
              />
            </div>
            <h3 className="mt-3 text-center text-sm font-semibold text-emerald-700">
              {category.name}
            </h3>
          </Link>
        ))}
      </div>
    </section>
  );
}
