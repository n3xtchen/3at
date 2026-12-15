import { useContext, useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import toast from 'react-hot-toast';

import { cartContext } from '../../contexts/CartContext';
import { wishlistContext } from '../../contexts/WishListContext';
import { Product } from '../../contexts/ProductContext';
import type { CartModifierSelection, ModifierGroupDto, ProductVariantDto } from '../../types/api';
import SmartImage from '../../components/SmartImage/SmartImage';
import { formatCents } from '../../utils/currency';

function isReadOnlyFixedGroup(group: ModifierGroupDto): boolean {
  const availableOptions = (group.options || []).filter((o) => o.is_available);
  return group.min_select === 1 && group.max_select === 1 && availableOptions.length === 1;
}

function getDefaultVariant(product: Product): ProductVariantDto | null {
  const variants = product.variants || [];
  if (!variants.length) return null;
  return variants.find((v) => v.is_default) || variants[0];
}

function needsManualCustomization(product: Product): boolean {
  const variants = product.variants || [];
  if (variants.length !== 1) return true;
  const groups = variants[0].modifier_groups || [];
  return groups.some((g) => !isReadOnlyFixedGroup(g));
}

export default function ProductView(prod: Product) {
  const [product, setProduct] = useState<Product>(prod);
  const [addedProduct, setAddedProduct] = useState<number | null>(null);
  const [likedItem, setLikedItem] = useState<number>(0);

  const navigate = useNavigate();
  const { addToCart } = useContext(cartContext);
  const { likedProducts, addToWishList, deleteFromWishList } = useContext(wishlistContext);

  useEffect(() => {
    setProduct(prod);
  }, [prod]);

  const defaultVariant = getDefaultVariant(product);
  const requiresOptions = needsManualCustomization(product);

  async function handleQuickAdd() {
    if (requiresOptions || !defaultVariant || !defaultVariant.is_orderable) {
      navigate(`/productDetails/${product.id}`);
      return;
    }

    const fixedSelections: CartModifierSelection[] = [];
    for (const g of defaultVariant.modifier_groups || []) {
      const opt = (g.options || []).find((o) => o.is_available);
      if (opt) {
        fixedSelections.push({ group_id: g.id, option_id: opt.id });
      }
    }

    setAddedProduct(product.id);
    try {
      const response = await addToCart({
        variant_id: defaultVariant.id,
        quantity: 1,
        selected_modifiers: fixedSelections,
      });
      if (response?.status >= 200 && response.status < 300) {
        toast.success('Added to cart');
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
      if (response?.status >= 200 && response.status < 300) {
        toast.success('Added to wishlist');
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
  const priceCents = product.default_price_cents ?? defaultVariant?.price_cents ?? 0;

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
        <div className="flex items-center gap-1.5">
          {product.item_code && (
            <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-bold text-slate-600">
              {product.item_code}
            </span>
          )}
          <span className="truncate text-[11px] font-semibold uppercase tracking-wide text-emerald-600">
            {product.category?.category_name}
          </span>
        </div>
        <h3 className="mt-1 line-clamp-2 text-sm font-semibold text-slate-900 group-hover:text-emerald-700">
          {product.title || product.name}
        </h3>
        <div className="mt-auto flex items-center justify-between pt-3 text-sm">
          <span className="font-bold text-slate-900">{formatCents(priceCents)}</span>
          {product.is_spicy ? (
            <span className="inline-flex items-center gap-1 text-xs font-medium text-rose-600">
              <i className="fa-solid fa-pepper-hot" />
              Spicy
            </span>
          ) : (
            <span className="text-[11px] font-medium text-slate-500">
              {product.variants?.length > 1 ? `${product.variants.length} sizes` : ''}
            </span>
          )}
        </div>
      </Link>

      <button
        type="button"
        disabled={addedProduct === product.id}
        onClick={handleQuickAdd}
        className="mt-3 flex w-full items-center justify-center gap-1.5 rounded-xl bg-emerald-600 px-3 py-2 text-xs font-semibold text-white transition hover:bg-emerald-700 disabled:opacity-60"
      >
        {addedProduct === product.id ? (
          <i className="fas fa-spinner fa-spin" />
        ) : (
          <span>{requiresOptions ? 'Select Options' : '+ Add'}</span>
        )}
      </button>
    </div>
  );
}
