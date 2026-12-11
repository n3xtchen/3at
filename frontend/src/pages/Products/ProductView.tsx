import { useContext, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import toast from 'react-hot-toast';

import { cartContext } from '../../contexts/CartContext';
import { wishlistContext } from '../../contexts/WishListContext';
import { Product } from '../../contexts/ProductContext';
import SmartImage from '../../components/SmartImage/SmartImage';

export default function ProductView(prod: Product) {
  const [product, setProduct] = useState<Product>(prod);
  const [addedProduct, setAddedProduct] = useState<number | null>(null);
  const [likedItem, setLikedItem] = useState<number>(0);

  const { addToCart } = useContext(cartContext);
  const { likedProducts, addToWishList, deleteFromWishList } = useContext(wishlistContext);

  useEffect(() => {
    setProduct(prod);
  }, [prod]);

  async function addProductToCart(productId: number, num: number) {
    setAddedProduct(productId);
    try {
      const response = await addToCart(productId, num);
      if (response?.status >= 200 && response.status < 300) {
        toast.success(response.statusText || 'Added to cart');
      } else {
        toast.error('购物车接口暂不可用');
      }
    } catch (error: any) {
      toast.error(error.response?.data?.error || error.message || '加入购物车失败');
    } finally {
      setAddedProduct(null);
    }
  }

  async function addProductToWishList(productId: number) {
    setLikedItem(productId);
    try {
      const response = await addToWishList(productId);
      const data = response?.data;
      if (data?.status === 200 || (response?.status >= 200 && response.status < 300)) {
        toast.success(data?.msg || 'Added to wishlist');
      } else {
        toast.error('收藏接口暂不可用');
      }
    } catch (error: any) {
      toast.error(error.response?.data?.error || error.message || '收藏失败');
    } finally {
      setLikedItem(0);
    }
  }

  async function removeProductFromWishList(productId: number) {
    setLikedItem(productId);
    try {
      const response = await deleteFromWishList(productId);
      if (response?.status >= 200 && response.status < 300) {
        toast.success('Removed from wishlist');
      } else {
        toast.error('收藏接口暂不可用');
      }
    } catch (error: any) {
      toast.error(error.response?.data?.error || error.message || '取消收藏失败');
    } finally {
      setLikedItem(0);
    }
  }

  const isLiked = likedProducts?.includes(product.id);
  const displayTitle = product.title ? product.title.split(' ').slice(0, 3).join(' ') : product.name;

  return (
    <div className="group relative flex flex-col rounded-2xl border border-slate-200/90 bg-white p-3.5 shadow-2xs transition duration-200 hover:-translate-y-0.5 hover:border-emerald-300 hover:shadow-md">
      <button
        type="button"
        aria-label={isLiked ? 'Remove from wishlist' : 'Add to wishlist'}
        onClick={() => (isLiked ? removeProductFromWishList(product.id) : addProductToWishList(product.id))}
        className={`absolute top-3 right-3 z-10 flex h-8 w-8 items-center justify-center rounded-full border transition ${
          isLiked
            ? 'border-rose-200 bg-rose-50 text-rose-500'
            : 'border-slate-200 bg-white/90 text-slate-400 hover:border-rose-200 hover:text-rose-500'
        }`}
      >
        {product.id === likedItem ? (
          <i className="fas fa-spin fa-spinner text-xs text-rose-500" />
        ) : (
          <i className={`${isLiked ? 'fa-solid' : 'fa-regular'} fa-heart text-xs`} />
        )}
      </button>

      <Link to={`/productDetails/${product.id}`} className="flex flex-1 flex-col">
        <div className="mb-3 aspect-square w-full overflow-hidden rounded-xl bg-slate-50 p-3">
          <SmartImage
            src={product.img_path}
            alt={product.title || product.name || ''}
            className="h-full w-full object-contain transition duration-300 group-hover:scale-105"
          />
        </div>
        <span className="text-[11px] font-semibold uppercase tracking-wide text-emerald-600">
          {product.category?.category_name}
        </span>
        <h3 className="mt-1 line-clamp-2 text-sm font-semibold text-slate-900 group-hover:text-emerald-700">
          {displayTitle}
        </h3>
        <div className="mt-auto flex items-center justify-between pt-3 text-sm">
          <span className="font-bold text-slate-900">${product.price}</span>
          <span className="inline-flex items-center gap-1 text-xs font-medium text-slate-600">
            <i className="fas fa-star text-amber-400" />
            {product.ratingsAverage}
          </span>
        </div>
      </Link>

      <button
        type="button"
        disabled={addedProduct === product.id}
        onClick={() => addProductToCart(product.id, 1)}
        className="mt-3 flex w-full items-center justify-center gap-1.5 rounded-xl bg-emerald-600 px-3 py-2 text-xs font-semibold text-white transition hover:bg-emerald-700 disabled:opacity-60"
      >
        {addedProduct === product.id ? (
          <i className="fas fa-spinner fa-spin" />
        ) : (
          <>
            <span>+ Add</span>
          </>
        )}
      </button>
    </div>
  );
}
