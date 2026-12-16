import { useEffect, useMemo, useState } from 'react';
import toast from 'react-hot-toast';
import type { Product } from '../../contexts/ProductContext';
import type {
  AddCartItemRequest,
  CartModifierSelection,
  ModifierGroupDto,
  ProductVariantDto,
  StoreInfoDto,
} from '../../types/api';
import { formatCents } from '../../utils/currency';
import {
  getUpsellCandidates,
  isLunchVariant,
  isReadOnlyFixedModifierGroup,
  isVariantOrderableInMode,
  type FulfillmentMode,
  type VariantDisplayScope,
} from '../../utils/menuRules';
import { formatLunchWindowLabel } from '../../utils/schedule';
import { CART_COPY } from '../../copy/cart';

interface ItemDetailSheetProps {
  product: Product | null;
  allProducts: Product[];
  fulfillmentMode: FulfillmentMode;
  scheduledAt?: string | null;
  storeInfo?: StoreInfoDto | null;
  preferredVariantScope?: VariantDisplayScope;
  onClose: () => void;
  onAddToCart: (request: AddCartItemRequest) => Promise<any>;
}

function getUnavailableReasonText(reason?: string, storeInfo?: StoreInfoDto | null): string {
  switch (reason) {
    case 'LUNCH_ONLY':
      return `Lunch Only (${formatLunchWindowLabel(storeInfo)})`;
    case 'OUT_OF_STOCK':
      return 'Out of Stock';
    case 'SOLD_OUT':
      return 'Sold Out';
    default:
      return 'Unavailable';
  }
}

export default function ItemDetailSheet({
  product,
  allProducts,
  fulfillmentMode,
  scheduledAt,
  storeInfo,
  preferredVariantScope = 'default',
  onClose,
  onAddToCart,
}: ItemDetailSheetProps) {
  const [selectedVariantId, setSelectedVariantId] = useState<number | null>(null);
  const [selectedByGroup, setSelectedByGroup] = useState<Record<number, number[]>>({});
  const [selectedUpsellIds, setSelectedUpsellIds] = useState<number[]>([]);
  const [note, setNote] = useState('');
  const [qty, setQty] = useState(1);
  const [submitting, setSubmitting] = useState(false);

  const variants: ProductVariantDto[] = product?.variants || [];

  // 打开弹窗时初始化默认规格：
  // - 从虚拟 Lunch Specials 分区进入时优先预选可点的 Lunch 规格；
  // - 从 Combination Platters 进入时优先预选 Dinner 规格；
  // - 其余场景优先 is_default 且当前模式下可点。
  useEffect(() => {
    if (!product) {
      return;
    }
    const orderable = (v: ProductVariantDto) =>
      isVariantOrderableInMode(v, fulfillmentMode, product.is_available, scheduledAt, storeInfo);

    let preferred: ProductVariantDto | null = null;
    if (preferredVariantScope === 'lunch') {
      preferred =
        variants.find((v) => isLunchVariant(v) && orderable(v)) ||
        variants.find((v) => isLunchVariant(v)) ||
        null;
    } else if (preferredVariantScope === 'dinner') {
      preferred =
        variants.find((v) => !isLunchVariant(v) && orderable(v)) ||
        variants.find((v) => !isLunchVariant(v)) ||
        null;
    }
    if (!preferred) {
      preferred =
        variants.find((v) => v.is_default && orderable(v)) ||
        variants.find((v) => orderable(v)) ||
        variants.find((v) => v.is_default) ||
        variants[0] ||
        null;
    }
    setSelectedVariantId(preferred ? preferred.id : null);
    setSelectedUpsellIds([]);
    setNote('');
    setQty(1);
  }, [product?.id, fulfillmentMode, scheduledAt, preferredVariantScope]);

  const selectedVariant = useMemo(
    () => variants.find((v) => v.id === selectedVariantId) || variants[0] || null,
    [variants, selectedVariantId]
  );

  // 切换规格时默认预选固定组与必选组前 min_select 项
  useEffect(() => {
    if (!selectedVariant) {
      setSelectedByGroup({});
      return;
    }
    const initial: Record<number, number[]> = {};
    for (const group of selectedVariant.modifier_groups || []) {
      const availableOpts = (group.options || []).filter((o) => o.is_available);
      if (isReadOnlyFixedModifierGroup(group) && availableOpts.length === 1) {
        initial[group.id] = [availableOpts[0].id];
      } else if (group.min_select >= 1 && availableOpts.length > 0) {
        initial[group.id] = availableOpts.slice(0, group.min_select).map((o) => o.id);
      } else {
        initial[group.id] = [];
      }
    }
    setSelectedByGroup(initial);
  }, [selectedVariant?.id]);

  // ESC 关闭弹窗
  useEffect(() => {
    if (!product) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [product, onClose]);

  const upsellCandidates = useMemo(
    () =>
      product
        ? getUpsellCandidates(allProducts, product.id, fulfillmentMode, 3, scheduledAt, storeInfo)
        : [],
    [allProducts, product, fulfillmentMode, scheduledAt, storeInfo]
  );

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

  const upsellsTotalCents = useMemo(() => {
    let sum = 0;
    for (const up of upsellCandidates) {
      if (selectedUpsellIds.includes(up.id)) {
        const upVariant = up.variants.find((v) => v.is_available) || up.variants[0];
        sum += upVariant?.price_cents ?? up.default_price_cents;
      }
    }
    return sum;
  }, [upsellCandidates, selectedUpsellIds]);

  if (!product) {
    return null;
  }

  const baseUnitCents = (selectedVariant?.price_cents ?? product.default_price_cents) + modifiersExtraCents;
  const totalCents = baseUnitCents * qty + upsellsTotalCents;
  const canOrderSelected = Boolean(
    selectedVariant &&
      isVariantOrderableInMode(selectedVariant, fulfillmentMode, product.is_available, scheduledAt, storeInfo)
  );

  function toggleModifier(group: ModifierGroupDto, optionId: number) {
    if (isReadOnlyFixedModifierGroup(group)) return;
    setSelectedByGroup((prev) => {
      const current = prev[group.id] || [];
      const exists = current.includes(optionId);
      if (group.max_select === 1) {
        if (exists) {
          return group.min_select === 0 ? { ...prev, [group.id]: [] } : prev;
        }
        return { ...prev, [group.id]: [optionId] };
      }
      if (exists) {
        return { ...prev, [group.id]: current.filter((id) => id !== optionId) };
      }
      if (current.length >= group.max_select) {
        toast.error(`Select up to ${group.max_select} for ${group.title}`);
        return prev;
      }
      return { ...prev, [group.id]: [...current, optionId] };
    });
  }

  function toggleUpsell(productId: number) {
    setSelectedUpsellIds((prev) =>
      prev.includes(productId) ? prev.filter((id) => id !== productId) : [...prev, productId]
    );
  }

  async function handleSubmit() {
    if (!product || !selectedVariant || !canOrderSelected) {
      toast.error(getUnavailableReasonText(selectedVariant?.unavailable_reason, storeInfo));
      return;
    }

    const selections: CartModifierSelection[] = [];
    for (const group of selectedVariant.modifier_groups || []) {
      const chosen = selectedByGroup[group.id] || [];
      if (chosen.length < group.min_select) {
        toast.error(`Please select at least ${group.min_select} option(s) for ${group.title}`);
        return;
      }
      for (const optionId of chosen) {
        selections.push({ group_id: group.id, option_id: optionId });
      }
    }

    setSubmitting(true);
    try {
      // 1. 加入主菜
      await onAddToCart({
        variant_id: selectedVariant.id,
        quantity: qty,
        selected_modifiers: selections,
        special_instructions: note.trim(),
      });

      // 2. 顺手加购（Upsell）：按已确认决策作为独立购物车条目分别调用 addToCart
      const selectedUpsells = upsellCandidates.filter((u) => selectedUpsellIds.includes(u.id));
      for (const up of selectedUpsells) {
        const upVariant = up.variants.find((v) => v.is_available) || up.variants[0];
        if (!upVariant) continue;
        const fixedMods: CartModifierSelection[] = [];
        for (const g of upVariant.modifier_groups || []) {
          if (isReadOnlyFixedModifierGroup(g)) {
            const fixedOpt = g.options.find((o) => o.is_available);
            if (fixedOpt) {
              fixedMods.push({ group_id: g.id, option_id: fixedOpt.id });
            }
          }
        }
        await onAddToCart({
          variant_id: upVariant.id,
          quantity: 1,
          selected_modifiers: fixedMods,
          special_instructions: '',
        });
      }

      const extraMsg = selectedUpsells.length > 0 ? ` + ${selectedUpsells.length} add-on` : '';
      toast.success(`Added ${product.name}${extraMsg}`);
      onClose();
    } catch (error: any) {
      toast.error(error?.response?.data?.error || error?.message || 'Failed to add to cart');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={product.name}
      className="fixed inset-0 z-50 flex items-end justify-center bg-[#1C1917]/50 backdrop-blur-[1px] lg:items-center lg:p-6"
      onClick={(e) => {
        if (e.target === e.currentTarget) {
          onClose();
        }
      }}
    >
      <div className="flex max-h-[88vh] w-full flex-col overflow-hidden rounded-t-[22px] bg-[var(--bg-surface)] shadow-2xl lg:w-[500px] lg:rounded-[18px]">
        <div className="flex-1 overflow-y-auto">
          {/* 1. 可选大图区：仅 raw_image_url 非空时渲染，无图绝不留占位灰框 */}
          {product.raw_image_url && (
            <img
              src={product.raw_image_url}
              alt={product.name}
              className="block h-[180px] w-full bg-[#F3EFE9] object-cover"
            />
          )}

          {/* 2. 基础信息 */}
          <div className="flex items-start justify-between gap-3 px-4.5 pt-4 pb-2.5">
            <div className="min-w-0">
              <div className="mb-1 flex flex-wrap items-center gap-1.5">
                {product.item_code && (
                  <span className="rounded bg-[var(--code-bg)] px-1.5 py-0.5 text-[10.5px] font-bold tabular-nums text-[var(--code-text)]">
                    {product.item_code}
                  </span>
                )}
                {product.category?.category_name && (
                  <span className="text-[11.5px] font-semibold text-[var(--text-muted)]">
                    {product.category.category_name}
                  </span>
                )}
              </div>
              <h3 className="text-lg font-extrabold leading-snug text-[var(--text-primary)]">
                {product.name} {product.is_spicy ? '🌶' : ''}
              </h3>
              {product.translations?.zh?.name && (
                <div className="mt-0.5 text-xs font-medium text-[var(--text-muted)]">
                  {product.translations.zh.name}
                </div>
              )}
              {product.description && (
                <p className="mt-1.5 text-[12.5px] leading-relaxed text-[var(--text-secondary)]">
                  {product.description}
                </p>
              )}
            </div>

            <button
              type="button"
              onClick={onClose}
              aria-label="Close item details"
              className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-[#F5F5F4] text-sm font-bold text-[var(--text-primary)] hover:bg-[#E7E5E4]"
            >
              ✕
            </button>
          </div>

          <div className="px-4.5 pb-4.5">
            {/* 3. 规格区（多规格时渲染） */}
            {variants.length > 1 && (
              <div className="mt-4 border-t border-[var(--border-divider)] pt-3.5">
                <div className="mb-2 flex items-center justify-between">
                  <span className="text-[13.5px] font-extrabold text-[var(--text-primary)]">
                    Size / Option
                  </span>
                  <span className="rounded-full bg-[var(--brand-soft)] px-2 py-0.5 text-[10.5px] font-bold text-[var(--brand-primary)]">
                    Required
                  </span>
                </div>
                <div className="flex flex-col gap-2">
                  {variants.map((variant) => {
                    const orderable = isVariantOrderableInMode(
                      variant,
                      fulfillmentMode,
                      product.is_available,
                      scheduledAt,
                      storeInfo
                    );
                    const isSelected = selectedVariant?.id === variant.id;
                    return (
                      <button
                        key={variant.id}
                        type="button"
                        disabled={!orderable}
                        onClick={() => setSelectedVariantId(variant.id)}
                        className={`flex items-center justify-between rounded-[10px] border-[1.5px] px-3 py-2.5 text-left text-[13px] font-semibold transition ${
                          !orderable
                            ? 'cursor-not-allowed border-[var(--border-warm)] bg-[#F5F5F4] text-[var(--text-muted)] opacity-60'
                            : isSelected
                            ? 'border-[var(--brand-primary)] bg-[var(--brand-soft)] text-[var(--text-primary)]'
                            : 'border-[var(--border-warm)] bg-white text-[var(--text-primary)] hover:border-[#D6D3D1]'
                        }`}
                      >
                        <div>
                          <div>{variant.name}</div>
                          {!orderable && (
                            <div className="text-[11px] font-medium text-[var(--lunch-text)]">
                              {getUnavailableReasonText(variant.unavailable_reason, storeInfo)}
                            </div>
                          )}
                        </div>
                        <span className="font-bold tabular-nums text-[var(--text-secondary)]">
                          {formatCents(variant.price_cents)}
                        </span>
                      </button>
                    );
                  })}
                </div>
              </div>
            )}

            {/* 4. 修饰组区 */}
            {selectedVariant &&
              (selectedVariant.modifier_groups || []).map((group) => {
                const fixed = isReadOnlyFixedModifierGroup(group);
                const chosenIds = selectedByGroup[group.id] || [];
                const isRequired = group.min_select >= 1;

                return (
                  <div
                    key={group.id}
                    className="mt-4 border-t border-[var(--border-divider)] pt-3.5"
                  >
                    <div className="mb-2 flex items-center justify-between">
                      <span className="text-[13.5px] font-extrabold text-[var(--text-primary)]">
                        {group.title}
                      </span>
                      <span
                        className={`rounded-full px-2 py-0.5 text-[10.5px] font-bold ${
                          fixed
                            ? 'bg-[#F5F5F4] text-[var(--text-muted)]'
                            : isRequired
                            ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)]'
                            : 'bg-[#F5F5F4] text-[var(--text-muted)]'
                        }`}
                      >
                        {fixed
                          ? 'Included'
                          : isRequired
                          ? 'Required'
                          : `Optional${group.max_select > 1 ? ` (up to ${group.max_select})` : ''}`}
                      </span>
                    </div>

                    {fixed ? (
                      <div className="rounded-[10px] border border-[var(--border-warm)] bg-[var(--bg-canvas)] px-3 py-2 text-[13px] font-semibold text-[var(--text-secondary)]">
                        ✓ {group.options.find((o) => o.is_available)?.name}
                      </div>
                    ) : (
                      <div className="flex flex-col gap-2">
                        {(group.options || []).map((opt) => {
                          const isSelected = chosenIds.includes(opt.id);
                          return (
                            <button
                              key={opt.id}
                              type="button"
                              disabled={!opt.is_available}
                              onClick={() => toggleModifier(group, opt.id)}
                              className={`flex items-center justify-between rounded-[10px] border-[1.5px] px-3 py-2.5 text-left text-[13px] font-semibold transition ${
                                !opt.is_available
                                  ? 'cursor-not-allowed border-[var(--border-warm)] bg-[#F5F5F4] text-[var(--text-muted)] line-through opacity-60'
                                  : isSelected
                                  ? 'border-[var(--brand-primary)] bg-[var(--brand-soft)] text-[var(--text-primary)]'
                                  : 'border-[var(--border-warm)] bg-white text-[var(--text-primary)] hover:border-[#D6D3D1]'
                              }`}
                            >
                              <span>{opt.name}</span>
                              <span className="font-bold tabular-nums text-[var(--text-secondary)]">
                                {opt.extra_price_cents === 0
                                  ? 'Included'
                                  : opt.extra_price_cents > 0
                                  ? `+${formatCents(opt.extra_price_cents)}`
                                  : `-${formatCents(Math.abs(opt.extra_price_cents))}`}
                              </span>
                            </button>
                          );
                        })}
                      </div>
                    )}
                  </div>
                );
              })}

            {/* 5. 顺手加购区（独立购物车条目） */}
            {upsellCandidates.length > 0 && (
              <div className="mt-4 border-t border-[var(--border-divider)] pt-3.5">
                <div className="mb-2 flex items-center justify-between">
                  <span className="text-[13.5px] font-extrabold text-[var(--text-primary)]">
                    Frequently Added Together
                  </span>
                  <span className="rounded-full bg-[#F5F5F4] px-2 py-0.5 text-[10.5px] font-semibold text-[var(--text-muted)]">
                    Optional
                  </span>
                </div>
                <div className="flex flex-col gap-2">
                  {upsellCandidates.map((up) => {
                    const checked = selectedUpsellIds.includes(up.id);
                    const upVariant = up.variants.find((v) => v.is_available) || up.variants[0];
                    const price = upVariant?.price_cents ?? up.default_price_cents;
                    return (
                      <button
                        key={up.id}
                        type="button"
                        onClick={() => toggleUpsell(up.id)}
                        className={`flex items-center justify-between rounded-[10px] border-[1.5px] px-3 py-2.5 text-left text-[13px] font-semibold transition ${
                          checked
                            ? 'border-[var(--brand-primary)] bg-[var(--brand-soft)] text-[var(--text-primary)]'
                            : 'border-[var(--border-warm)] bg-white text-[var(--text-primary)] hover:border-[#D6D3D1]'
                        }`}
                      >
                        <span>
                          {checked ? '☑' : '☐'} {up.name}
                        </span>
                        <span className="font-bold tabular-nums text-[var(--text-secondary)]">
                          +{formatCents(price)}
                        </span>
                      </button>
                    );
                  })}
                </div>
              </div>
            )}

            {/* 6. 特殊备注 */}
            <div className="mt-4 border-t border-[var(--border-divider)] pt-3.5">
              <div className="mb-2 flex items-center justify-between">
                <label
                  htmlFor="item-sheet-note"
                  className="text-[13.5px] font-extrabold text-[var(--text-primary)]"
                >
                  Special Instructions
                </label>
                <span className="rounded-full bg-[#F5F5F4] px-2 py-0.5 text-[10.5px] font-semibold text-[var(--text-muted)]">
                  Optional
                </span>
              </div>
              <textarea
                id="item-sheet-note"
                rows={2}
                maxLength={255}
                value={note}
                onChange={(e) => setNote(e.target.value)}
                placeholder="e.g. No scallions, sauce on the side, extra crispy..."
                className="w-full resize-none rounded-[10px] border-[1.5px] border-[var(--border-warm)] px-3 py-2.5 text-[13px] text-[var(--text-primary)] outline-none focus:border-[var(--text-primary)]"
              />
            </div>
          </div>
        </div>

        {/* 7. 吸顶底部操作栏 */}
        <div className="flex items-center gap-2.5 border-t border-[var(--border-warm)] bg-[var(--bg-surface)] px-4.5 py-3.5">
          <div className="inline-flex h-11 items-center rounded-xl border border-[var(--border-warm)] bg-[var(--bg-canvas)] px-1">
            <button
              type="button"
              aria-label="Decrease quantity"
              onClick={() => setQty((prev) => Math.max(1, prev - 1))}
              className="grid h-8 w-8 place-items-center text-lg font-bold text-[var(--text-primary)]"
            >
              −
            </button>
            <span className="min-w-[24px] text-center text-sm font-bold tabular-nums text-[var(--text-primary)]">
              {qty}
            </span>
            <button
              type="button"
              aria-label="Increase quantity"
              onClick={() => setQty((prev) => prev + 1)}
              className="grid h-8 w-8 place-items-center text-lg font-bold text-[var(--text-primary)]"
            >
              +
            </button>
          </div>

          <button
            type="button"
            disabled={submitting || !canOrderSelected}
            onClick={handleSubmit}
            className="flex h-11 flex-1 items-center justify-between rounded-xl bg-[var(--brand-primary)] px-4 text-sm font-bold text-white transition hover:bg-[var(--brand-hover)] disabled:cursor-not-allowed disabled:opacity-50"
          >
            <span>{submitting ? 'Adding...' : CART_COPY.addToCart}</span>
            <span className="tabular-nums">{formatCents(totalCents)}</span>
          </button>
        </div>
      </div>
    </div>
  );
}
