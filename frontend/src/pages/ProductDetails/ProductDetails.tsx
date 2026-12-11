import { useContext, useEffect, useLayoutEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import Slider from 'react-slick';
import toast from 'react-hot-toast';
import { cartContext } from '../../contexts/CartContext';
import { productContext } from '../../contexts/ProductContext';
import SmartImage from '../../components/SmartImage/SmartImage';

export default function ProductDetails() {
  const { addToCart } = useContext(cartContext);
  const { productInfo, getProductDetails } = useContext(productContext);
  const [isLoading, setIsLoading] = useState(false);
  const { id } = useParams();

  const settings = {
    dots: true,
    infinite: true,
    speed: 500,
    slidesToShow: 1,
    slidesToScroll: 1,
  };

  async function addProduct(productId: number) {
    setIsLoading(true);
    try {
      const response = await addToCart(productId, 1);
      if (response?.status >= 200 && response.status < 300) {
        toast.success('Added to cart');
      } else {
        toast.error('加入购物车失败');
      }
    } finally {
      setIsLoading(false);
    }
  }

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    getProductDetails(id);
  }, [id]);

  if (!productInfo) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center text-3xl text-emerald-600">
        <i className="fas fa-spinner fa-spin" />
      </div>
    );
  }

  return (
    <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:p-8">
      <div className="grid grid-cols-1 gap-8 md:grid-cols-12">
        <div className="md:col-span-5">
          {productInfo?.images ? (
            <Slider {...settings}>
              {productInfo.images.map((image: string, i: number) => (
                <div className="aspect-square overflow-hidden rounded-2xl bg-slate-50 p-4" key={i}>
                  <SmartImage
                    src={image}
                    alt={productInfo.title || ''}
                    className="h-full w-full object-contain"
                  />
                </div>
              ))}
            </Slider>
          ) : (
            <div className="flex aspect-square items-center justify-center rounded-2xl bg-slate-50 p-4">
              <SmartImage
                src={productInfo.img_path}
                alt={productInfo.title || ''}
                className="h-full w-full object-contain"
              />
            </div>
          )}
        </div>

        <div className="flex flex-col justify-center md:col-span-7">
          {productInfo.category?.category_name && (
            <span className="mb-2 inline-block w-fit rounded-full bg-emerald-50 px-3 py-1 text-xs font-semibold text-emerald-700">
              {productInfo.category.category_name}
            </span>
          )}
          <h1 className="text-2xl font-bold tracking-tight text-slate-900 sm:text-3xl">
            {productInfo.title}
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-600">
            {productInfo.description}
          </p>

          <div className="mt-6 flex items-center justify-between border-y border-slate-100 py-4">
            <span className="text-2xl font-bold text-slate-900">${productInfo.price}</span>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-amber-50 px-3 py-1 text-sm font-semibold text-amber-700">
              <i className="fas fa-star text-amber-400" />
              {productInfo.ratingsAverage}
            </span>
          </div>

          <button
            type="button"
            disabled={isLoading}
            onClick={() => addProduct(productInfo.id)}
            className="mt-6 flex w-full items-center justify-center gap-2 rounded-xl bg-emerald-600 px-6 py-3 text-sm font-semibold text-white shadow-xs transition hover:bg-emerald-700 disabled:opacity-60"
          >
            {isLoading ? (
              <i className="fas fa-spinner fa-spin" />
            ) : (
              <>
                <i className="fa-solid fa-cart-plus" />
                <span>Add to Cart +</span>
              </>
            )}
          </button>
        </div>
      </div>
    </div>
  );
}
