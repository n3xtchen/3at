import { useEffect, useState } from 'react';
import type { Product } from '../../contexts/ProductContext';
import type { CartItem } from '../../contexts/CartContext';
import type { StoreInfoDto } from '../../types/api';
import {
  getCategoryAnchorId,
  getReadOnlyFixedModifierOptionIds,
  getScopedVariants,
  type FulfillmentMode,
  type OrderedCategory,
  type VariantDisplayScope,
} from '../../utils/menuRules';
import { formatLunchWindowLabel } from '../../utils/schedule';
import MenuItemRow from './MenuItemRow';

interface MenuCategorySectionProps {
  entry: OrderedCategory;
  fulfillmentMode: FulfillmentMode;
  scheduledAt?: string | null;
  storeInfo?: StoreInfoDto | null;
  busyProductId: number | null;
  getProductCartQty: (productId: number) => number;
  findDirectCartItem: (
    productId: number,
    variantId: number,
    expectedFixedOptionIds?: number[]
  ) => CartItem | undefined;
  onOpenDetail: (product: Product, scope: VariantDisplayScope) => void;
  onQuickAdd: (product: Product, scope: VariantDisplayScope) => void;
  onStepDirect: (cartItem: CartItem, delta: number) => void;
  sectionRef?: (el: HTMLElement | null) => void;
}

export default function MenuCategorySection({
  entry,
  fulfillmentMode,
  scheduledAt,
  storeInfo,
  busyProductId,
  getProductCartQty,
  findDirectCartItem,
  onOpenDetail,
  onQuickAdd,
  onStepDirect,
  sectionRef,
}: MenuCategorySectionProps) {
  const { category, products, disabled, defaultCollapsed, preferredVariantScope } = entry;
  const anchorId = getCategoryAnchorId(category);
  const [collapsed, setCollapsed] = useState(Boolean(defaultCollapsed));

  useEffect(() => {
    setCollapsed(Boolean(defaultCollapsed));
  }, [defaultCollapsed, category.id]);

  return (
    <section
      id={anchorId}
      ref={sectionRef}
      data-category-id={category.id}
      className={`scroll-mt-28 lg:scroll-mt-20 ${disabled ? 'opacity-70' : ''}`}
    >
      <div className="mb-2.5 flex flex-wrap items-baseline justify-between gap-2">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <h2 className="text-[17px] font-extrabold tracking-tight text-[var(--text-primary)]">
              {category.category_name}
            </h2>
            {defaultCollapsed && (
              <button
                type="button"
                onClick={() => setCollapsed((prev) => !prev)}
                aria-expanded={!collapsed}
                className="rounded-full border border-[var(--border-warm)] bg-[var(--bg-surface)] px-2.5 py-0.5 text-[11px] font-bold text-[var(--text-secondary)] transition hover:border-[var(--brand-primary)] hover:text-[var(--brand-primary)]"
              >
                {collapsed ? `Show (${products.length})` : 'Hide'}
              </button>
            )}
          </div>
          {category.description && (
            <p className="mt-0.5 text-xs text-[var(--text-secondary)]">
              {category.description}
            </p>
          )}
        </div>
        <span className="shrink-0 text-[11.5px] font-semibold text-[var(--text-muted)]">
          {disabled
            ? `${formatLunchWindowLabel(storeInfo)} (Schedule for lunch)`
            : `${products.length} ${products.length === 1 ? 'item' : 'items'}`}
        </span>
      </div>

      {!collapsed && (
        <div className="rounded-xl border border-[var(--border-warm)] bg-[var(--bg-surface)] px-3.5 lg:grid lg:grid-cols-2 lg:gap-x-6 lg:px-4.5 lg:py-1">
          {products.map((product) => {
            const scopedVariants = getScopedVariants(product, preferredVariantScope);
            const soleVariant = scopedVariants[0] || product.variants[0];
            const expectedFixedIds = getReadOnlyFixedModifierOptionIds(soleVariant);
            const directCartItem = soleVariant
              ? findDirectCartItem(product.id, soleVariant.id, expectedFixedIds)
              : undefined;

            return (
              <MenuItemRow
                key={`${category.id}-${product.id}`}
                product={product}
                fulfillmentMode={fulfillmentMode}
                scheduledAt={scheduledAt}
                storeInfo={storeInfo}
                variantScope={preferredVariantScope}
                categoryDisabled={disabled}
                totalCartQty={getProductCartQty(product.id)}
                directCartItem={directCartItem}
                busy={busyProductId === product.id}
                onOpenDetail={(p) => onOpenDetail(p, preferredVariantScope)}
                onQuickAdd={(p) => onQuickAdd(p, preferredVariantScope)}
                onStepDirect={onStepDirect}
              />
            );
          })}
        </div>
      )}
    </section>
  );
}
