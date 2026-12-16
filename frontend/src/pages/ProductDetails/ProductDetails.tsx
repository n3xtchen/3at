import { useContext, useEffect, useLayoutEffect, useMemo, useState } from 'react';
import { useParams } from 'react-router-dom';
import Slider from 'react-slick';
import toast from 'react-hot-toast';
import { cartContext } from '../../contexts/CartContext';
import { productContext } from '../../contexts/ProductContext';
import type { CartModifierSelection, ModifierGroupDto, ProductVariantDto } from '../../types/api';
import SmartImage from '../../components/SmartImage/SmartImage';
import { formatCents } from '../../utils/currency';
import { formatLunchWindowLabel } from '../../utils/schedule';
import type { StoreInfoDto } from '../../types/api';

function isReadOnlyFixedGroup(group: ModifierGroupDto): boolean {
  const availableOptions = (group.options || []).filter((o) => o.is_available);
  return group.min_select === 1 && group.max_select === 1 && availableOptions.length === 1;
}

function getUnavailableLabel(reason?: string, storeInfo?: StoreInfoDto | null): string {
  switch (reason) {
    case 'LUNCH_ONLY':
      return `Lunch Only (${formatLunchWindowLabel(storeInfo)})`;
    case 'OUT_OF_STOCK':
      return 'Out of Stock';
    case 'SOLD_OUT':
      return 'Sold Out';
    case 'OUTSIDE_SCHEDULE':
      return 'Unavailable Now';
    default:
      return 'Unavailable';
  }
}

export default function ProductDetails() {
  const { addToCart, storeInfo } = useContext(cartContext);
  const { productInfo, getProductDetails } = useContext(productContext);
  const [isLoading, setIsLoading] = useState(false);
  const [selectedVariantId, setSelectedVariantId] = useState<number | null>(null);
  const [selectedByGroup, setSelectedByGroup] = useState<Record<number, number[]>>({});
  const [specialInstructions, setSpecialInstructions] = useState('');
  const [quantity, setQuantity] = useState(1);
  const { id } = useParams();

  const settings = {
    dots: true,
    infinite: true,
    speed: 500,
    slidesToShow: 1,
    slidesToScroll: 1,
  };

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    setSelectedVariantId(null);
    setSelectedByGroup({});
    setSpecialInstructions('');
    setQuantity(1);
    getProductDetails(id);
  }, [id]);

  const variants: ProductVariantDto[] = productInfo?.variants || [];

  // 商品加载完成后默认选中 is_default 且可售的规格
  useEffect(() => {
    if (!variants.length) return;
    const preferred =
      variants.find((v) => v.is_default && v.is_orderable) ||
      variants.find((v) => v.is_orderable) ||
      variants.find((v) => v.is_default) ||
      variants[0];
    setSelectedVariantId(preferred.id);
  }, [productInfo?.id]);

  const selectedVariant = useMemo(
    () => variants.find((v) => v.id === selectedVariantId) || variants[0] || null,
    [variants, selectedVariantId]
  );

  // 切换规格时初始化该规格下的必选/固定修饰项默认值
  useEffect(() => {
    if (!selectedVariant) {
      setSelectedByGroup({});
      return;
    }
    const initial: Record<number, number[]> = {};
    for (const group of selectedVariant.modifier_groups || []) {
      const availableOpts = (group.options || []).filter((o) => o.is_available);
      if (isReadOnlyFixedGroup(group) && availableOpts.length === 1) {
        initial[group.id] = [availableOpts[0].id];
      } else if (group.min_select >= 1 && availableOpts.length > 0) {
        initial[group.id] = availableOpts.slice(0, group.min_select).map((o) => o.id);
      } else {
        initial[group.id] = [];
      }
    }
    setSelectedByGroup(initial);
  }, [selectedVariant?.id]);

  const modifiersExtraCents = useMemo(() => {
    if (!selectedVariant) return 0;
    let sum = 0;
    for (const group of selectedVariant.modifier_groups || []) {
      const chosenIds = selectedByGroup[group.id] || [];
      for (const opt of group.options || []) {
        if (chosenIds.includes(opt.id)) {
          sum += opt.extra_price_cents;
        }
      }
    }
    return sum;
  }, [selectedVariant, selectedByGroup]);

  const unitPriceCents = (selectedVariant?.price_cents ?? productInfo?.default_price_cents ?? 0) + modifiersExtraCents;
  const totalPriceCents = unitPriceCents * quantity;

  function toggleModifierOption(group: ModifierGroupDto, optionId: number) {
    if (isReadOnlyFixedGroup(group)) return;
    setSelectedByGroup((prev) => {
      const current = prev[group.id] || [];
      const exists = current.includes(optionId);
      if (group.max_select === 1) {
        if (exists) {
          if (group.min_select === 0) {
            return { ...prev, [group.id]: [] };
          }
          return prev;
        }
        return { ...prev, [group.id]: [optionId] };
      }
      if (exists) {
        return { ...prev, [group.id]: current.filter((idVal) => idVal !== optionId) };
      }
      if (current.length >= group.max_select) {
        toast.error(`Select up to ${group.max_select} option(s) for ${group.title}`);
        return prev;
      }
      return { ...prev, [group.id]: [...current, optionId] };
    });
  }

  async function handleAddToCart() {
    if (!selectedVariant) {
      toast.error('Please select a variant');
      return;
    }
    if (!selectedVariant.is_orderable) {
      toast.error(getUnavailableLabel(selectedVariant.unavailable_reason, storeInfo));
      return;
    }

    const selections: CartModifierSelection[] = [];
    for (const group of selectedVariant.modifier_groups || []) {
      const chosen = selectedByGroup[group.id] || [];
      if (chosen.length < group.min_select) {
        toast.error(`Please select at least ${group.min_select} option(s) for ${group.title}`);
        return;
      }
      for (const optId of chosen) {
        selections.push({ group_id: group.id, option_id: optId });
      }
    }

    setIsLoading(true);
    try {
      const response = await addToCart({
        variant_id: selectedVariant.id,
        quantity,
        selected_modifiers: selections,
        special_instructions: specialInstructions.trim(),
      });
      if (response?.status >= 200 && response.status < 300) {
        toast.success('Added to cart');
      } else {
        toast.error('加入购物车失败');
      }
    } catch (error: any) {
      toast.error(error?.response?.data?.error || error?.message || '加入购物车失败');
    } finally {
      setIsLoading(false);
    }
  }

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
          <div className="mb-2 flex flex-wrap items-center gap-2">
            {productInfo.item_code && (
              <span className="inline-block rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-bold text-slate-700">
                #{productInfo.item_code}
              </span>
            )}
            {productInfo.category?.category_name && (
              <span className="inline-block rounded-full bg-emerald-50 px-3 py-0.5 text-xs font-semibold text-emerald-700">
                {productInfo.category.category_name}
              </span>
            )}
            {productInfo.is_spicy && (
              <span className="inline-flex items-center gap-1 rounded-full bg-rose-50 px-2.5 py-0.5 text-xs font-semibold text-rose-600">
                <i className="fa-solid fa-pepper-hot" />
                Spicy
              </span>
            )}
          </div>

          <h1 className="text-2xl font-bold tracking-tight text-slate-900 sm:text-3xl">
            {productInfo.title}
          </h1>
          {productInfo.translations?.zh?.name && (
            <p className="mt-1 text-base font-medium text-slate-500">
              {productInfo.translations.zh.name}
            </p>
          )}
          {productInfo.description && (
            <p className="mt-2 text-sm leading-relaxed text-slate-600">
              {productInfo.description}
            </p>
          )}

          <div className="mt-4 flex items-center justify-between border-y border-slate-100 py-3">
            <span className="text-2xl font-bold text-slate-900">{formatCents(unitPriceCents)}</span>
            {selectedVariant?.stock !== null && selectedVariant?.stock !== undefined && (
              <span className="text-xs font-medium text-amber-700">
                Limited: {selectedVariant.stock} left
              </span>
            )}
          </div>

          {/* 规格选择 */}
          {variants.length > 0 && (
            <div className="mt-5">
              <h2 className="mb-2 text-xs font-bold uppercase tracking-wide text-slate-500">
                Size / Option
              </h2>
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                {variants.map((variant) => {
                  const isSelected = selectedVariant?.id === variant.id;
                  const disabled = !variant.is_orderable;
                  return (
                    <button
                      key={variant.id}
                      type="button"
                      disabled={disabled}
                      onClick={() => setSelectedVariantId(variant.id)}
                      className={`flex items-center justify-between rounded-xl border px-3.5 py-2.5 text-left text-sm transition ${
                        disabled
                          ? 'cursor-not-allowed border-slate-200 bg-slate-50 text-slate-400'
                          : isSelected
                          ? 'border-emerald-600 bg-emerald-50/70 text-emerald-900 ring-1 ring-emerald-600'
                          : 'border-slate-200 bg-white text-slate-800 hover:border-emerald-300'
                      }`}
                    >
                      <div className="min-w-0 pr-2">
                        <div className="font-semibold">{variant.name}</div>
                        {disabled && (
                          <div className="mt-0.5 text-[11px] font-medium text-amber-600">
                            {getUnavailableLabel(variant.unavailable_reason, storeInfo)}
                          </div>
                        )}
                      </div>
                      <span className="shrink-0 font-bold">{formatCents(variant.price_cents)}</span>
                    </button>
                  );
                })}
              </div>
            </div>
          )}

          {/* 修饰项选择 */}
          {selectedVariant && (selectedVariant.modifier_groups || []).length > 0 && (
            <div className="mt-5 space-y-4">
              {selectedVariant.modifier_groups.map((group) => {
                const readOnlyFixed = isReadOnlyFixedGroup(group);
                const chosenIds = selectedByGroup[group.id] || [];

                return (
                  <div key={group.id} className="rounded-xl border border-slate-200/80 bg-slate-50/60 p-3.5">
                    <div className="mb-2 flex items-center justify-between">
                      <span className="text-sm font-bold text-slate-800">
                        {group.title}
                        {group.translations?.zh?.title ? ` (${group.translations.zh.title})` : ''}
                      </span>
                      <span
                        className={`rounded-full px-2 py-0.5 text-[11px] font-semibold ${
                          readOnlyFixed
                            ? 'bg-slate-200 text-slate-700'
                            : group.min_select >= 1
                            ? 'bg-rose-50 text-rose-700'
                            : 'bg-slate-100 text-slate-600'
                        }`}
                      >
                        {readOnlyFixed
                          ? 'Included'
                          : group.min_select >= 1
                          ? `Required (${group.min_select === group.max_select ? group.min_select : `${group.min_select}-${group.max_select}`})`
                          : `Optional (up to ${group.max_select})`}
                      </span>
                    </div>

                    {readOnlyFixed ? (
                      <div className="rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-700">
                        <i className="fa-solid fa-check mr-1.5 text-emerald-600" />
                        {group.options.find((o) => o.is_available)?.name}
                      </div>
                    ) : (
                      <div className="flex flex-wrap gap-2">
                        {(group.options || []).map((opt) => {
                          const isChosen = chosenIds.includes(opt.id);
                          const optDisabled = !opt.is_available;
                          return (
                            <button
                              key={opt.id}
                              type="button"
                              disabled={optDisabled}
                              onClick={() => toggleModifierOption(group, opt.id)}
                              className={`rounded-lg border px-3 py-1.5 text-xs font-semibold transition ${
                                optDisabled
                                  ? 'cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400 line-through'
                                  : isChosen
                                  ? 'border-emerald-600 bg-emerald-600 text-white'
                                  : 'border-slate-200 bg-white text-slate-700 hover:border-emerald-400'
                              }`}
                            >
                              <span>{opt.name}</span>
                              {opt.extra_price_cents > 0 && (
                                <span className="ml-1 opacity-90">
                                  +{formatCents(opt.extra_price_cents)}
                                </span>
                              )}
                            </button>
                          );
                        })}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}

          {/* 特殊备注 */}
          <div className="mt-5">
            <label htmlFor="special-instructions" className="mb-1.5 block text-xs font-bold uppercase tracking-wide text-slate-500">
              Special Instructions (Optional)
            </label>
            <input
              id="special-instructions"
              type="text"
              maxLength={255}
              value={specialInstructions}
              onChange={(e) => setSpecialInstructions(e.target.value)}
              placeholder="e.g. No onion, sauce on the side..."
              className="w-full rounded-xl border border-slate-200 px-3.5 py-2 text-sm text-slate-800 outline-none focus:border-emerald-500"
            />
          </div>

          {/* 数量与加入购物车 */}
          <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center">
            <div className="inline-flex items-center justify-between rounded-xl border border-slate-200 bg-slate-50 p-1 sm:w-32">
              <button
                type="button"
                onClick={() => setQuantity((q) => Math.max(1, q - 1))}
                className="flex h-9 w-9 items-center justify-center rounded-lg text-base font-bold text-slate-700 hover:bg-white"
              >
                -
              </button>
              <span className="text-sm font-bold text-slate-900">{quantity}</span>
              <button
                type="button"
                onClick={() => setQuantity((q) => q + 1)}
                className="flex h-9 w-9 items-center justify-center rounded-lg text-base font-bold text-slate-700 hover:bg-white"
              >
                +
              </button>
            </div>

            <button
              type="button"
              disabled={isLoading || !selectedVariant || !selectedVariant.is_orderable}
              onClick={handleAddToCart}
              className="flex flex-1 items-center justify-center gap-2 rounded-xl bg-emerald-600 px-6 py-3 text-sm font-semibold text-white shadow-xs transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {isLoading ? (
                <i className="fas fa-spinner fa-spin" />
              ) : (
                <>
                  <i className="fa-solid fa-cart-plus" />
                  <span>Add to Cart · {formatCents(totalPriceCents)}</span>
                </>
              )}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
