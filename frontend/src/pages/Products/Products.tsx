import { useEffect, useLayoutEffect } from 'react';
import FeaturedProducts from '../../components/FeaturedProducts/FeaturedProducts';

export default function Products({ changeHref }: { changeHref: (value: string) => void }) {
  useEffect(() => {
    changeHref(window.location.hash);
  });

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  return (
    <section>
      <div className="mb-6">
        <h2 className="text-2xl font-bold tracking-tight text-slate-900">All Products</h2>
        <p className="mt-1 text-sm text-slate-500">Fresh daily essentials curated for your home.</p>
      </div>
      <FeaturedProducts />
    </section>
  );
}
