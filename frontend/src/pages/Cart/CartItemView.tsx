import { useContext, useEffect, useState } from 'react';
import toast from 'react-hot-toast';
import { CartItem, cartContext } from '../../contexts/CartContext';
import SmartImage from '../../components/SmartImage/SmartImage';
import { formatCents } from '../../utils/currency';

export default function CartItemView(cartItem: CartItem) {
  const [product, setProduct] = useState<CartItem>(cartItem);
  const [isDeleting, setIsDeleting] = useState(false);
  const [isUpdated, setIsUpdated] = useState(true);

  const { deleteItem, updateItem } = useContext(cartContext);

  useEffect(() => {
    setProduct(cartItem);
  }, [cartItem]);

  async function updateProduct(num: number) {
    setIsUpdated(false);
    try {
      await updateItem(product.id, num);
      if (num > 0) {
        setProduct({ ...product, num });
      }
    } catch (error: any) {
      toast.error(error.response?.data?.error || error.message || '更新购物车失败');
    } finally {
      setIsUpdated(true);
    }
  }

  async function deleteProduct() {
    setIsDeleting(true);
    try {
      await deleteItem(product.id);
    } catch (error: any) {
      toast.error(error.response?.data?.error || error.message || '删除购物车失败');
    } finally {
      setIsDeleting(false);
    }
  }

  return (
    <div className="flex flex-col justify-between gap-4 border-b border-slate-100 py-4 last:border-b-0 sm:flex-row sm:items-center">
      <div className="flex items-start gap-4">
        <div className="h-20 w-20 shrink-0 overflow-hidden rounded-xl border border-slate-200 bg-slate-50 p-2">
          <SmartImage
            src={product.img_path}
            className="h-full w-full object-contain"
            alt={product.title || ''}
          />
        </div>
        <div>
          <h3 className="text-sm font-semibold text-slate-900 sm:text-base">
            {product.item_code ? `#${product.item_code} ` : ''}
            {product.title}
          </h3>
          {product.variant_name && (
            <p className="mt-0.5 text-xs font-medium text-slate-500">
              Option: {product.variant_name}
            </p>
          )}
          {product.selected_modifiers && product.selected_modifiers.length > 0 && (
            <div className="mt-1 flex flex-wrap gap-1">
              {product.selected_modifiers.map((mod) => (
                <span
                  key={`${mod.group_id}-${mod.option_id}`}
                  className="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-700"
                >
                  {mod.option_name}
                  {mod.extra_price_cents > 0 ? ` (+${formatCents(mod.extra_price_cents)})` : ''}
                </span>
              ))}
            </div>
          )}
          {product.special_instructions && (
            <p className="mt-1 text-xs italic text-slate-500">
              Note: {product.special_instructions}
            </p>
          )}
          <p className="mt-1 text-sm font-medium text-emerald-600">
            Unit: {formatCents(product.unit_price_cents)}
          </p>
          {isDeleting ? (
            <button
              type="button"
              disabled
              className="mt-2 inline-flex items-center gap-1.5 text-xs font-medium text-slate-400"
            >
              <i className="fas fa-spinner fa-spin" />
              <span>Removing...</span>
            </button>
          ) : (
            <button
              type="button"
              onClick={deleteProduct}
              className="mt-2 inline-flex items-center gap-1.5 text-xs font-medium text-rose-600 transition hover:text-rose-700"
            >
              <i className="fa-regular fa-trash-can" />
              <span>Remove</span>
            </button>
          )}
        </div>
      </div>

      <div className="flex items-center justify-between gap-4 sm:justify-end">
        <div className="inline-flex items-center rounded-xl border border-slate-200 bg-slate-50 p-0.5">
          {isUpdated ? (
            <button
              type="button"
              onClick={() => updateProduct(product.num - 1)}
              className="flex h-8 w-8 items-center justify-center rounded-lg text-sm font-bold text-slate-700 transition hover:bg-white hover:shadow-2xs"
            >
              -
            </button>
          ) : (
            <span className="flex h-8 w-8 items-center justify-center text-xs text-slate-500">
              <i className="fas fa-spinner fa-spin" />
            </span>
          )}
          <span className="min-w-8 text-center text-sm font-semibold text-slate-900">
            {product.num}
          </span>
          {isUpdated ? (
            <button
              type="button"
              onClick={() => updateProduct(product.num + 1)}
              className="flex h-8 w-8 items-center justify-center rounded-lg text-sm font-bold text-slate-700 transition hover:bg-white hover:shadow-2xs"
            >
              +
            </button>
          ) : (
            <span className="flex h-8 w-8 items-center justify-center text-xs text-slate-500">
              <i className="fas fa-spinner fa-spin" />
            </span>
          )}
        </div>

        <div className="min-w-20 text-right text-sm font-bold text-slate-900">
          {formatCents(product.unit_price_cents * product.num)}
        </div>
      </div>
    </div>
  );
}
