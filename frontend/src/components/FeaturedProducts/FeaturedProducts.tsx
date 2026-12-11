import { useContext, useEffect, useLayoutEffect } from 'react';
import { Product, productContext } from '../../contexts/ProductContext';
import ProductView from '../../pages/Products/ProductView';

export default function FeaturedProducts() {
  const { products, getProducts } = useContext(productContext);

  useEffect(() => {
    getProducts();
  }, []);

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  if (!products) {
    return (
      <div className="flex min-h-[40vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  return (
    <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
      {products.map((product: Product, i: number) => (
        <ProductView key={product.id ?? i} {...product} />
      ))}
    </div>
  );
}
