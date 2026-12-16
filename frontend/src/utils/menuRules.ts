import type { Category, Product } from '../contexts/ProductContext';
import type { ModifierGroupDto, ProductVariantDto, StoreInfoDto } from '../types/api';
import { formatCents } from './currency';
import {
  formatLunchWindowLabel,
  isDateWithinLunchWindow,
  isScheduledIsoInLunchWindow,
} from './schedule';

export type FulfillmentMode = 'asap' | 'schedule';
export type VariantDisplayScope = 'default' | 'lunch' | 'dinner';
export type CategoryGroupKey = string;

export const NJ_SALES_TAX_RATE = 0.06625;
export const DEFAULT_DELIVERY_FEE_CENTS = 300;
export const DEFAULT_MIN_DELIVERY_SUBTOTAL_CENTS = 1500;
export const VIRTUAL_LUNCH_CATEGORY_ID = -1001;

export const CATEGORY_GROUP_LABELS: Record<string, string> = {
  meals: 'Meals & Deals',
  fried: 'Wings & Fried',
  alacarte: 'À la Carte',
  sides: 'Sides & Drinks',
  menu: 'Menu',
};

export interface OrderedCategory {
  category: Category;
  isLunch: boolean;
  isVirtualLunch?: boolean;
  disabled: boolean;
  defaultCollapsed?: boolean;
  preferredVariantScope: VariantDisplayScope;
  groupKey: CategoryGroupKey;
  groupLabel: string;
  products: Product[];
}

/**
 * 解析分类所属展示分组：完全由后端/Excel 的 `section_group` 字段驱动；
 * 若未配置则安全降级为通用分组 `menu`（不硬编码任何具体分类 slug 或名称）。
 */
function resolveCategoryGroup(
  category: Category,
  isLunchSection: boolean
): { groupKey: CategoryGroupKey; groupLabel: string } {
  const raw = (category.section_group || '').trim().toLowerCase();
  if (raw) {
    return {
      groupKey: raw,
      groupLabel: CATEGORY_GROUP_LABELS[raw] || category.section_group!.trim(),
    };
  }
  if (isLunchSection) {
    return { groupKey: 'meals', groupLabel: CATEGORY_GROUP_LABELS.meals };
  }
  return { groupKey: 'menu', groupLabel: CATEGORY_GROUP_LABELS.menu };
}

/**
 * 单选且仅有一个可用选项的修饰组视为只读固定组，不需要用户手工选择。
 */
export function isReadOnlyFixedModifierGroup(group: ModifierGroupDto): boolean {
  const availableOptions = (group.options || []).filter((o) => o.is_available);
  return group.min_select === 1 && group.max_select === 1 && availableOptions.length === 1;
}

/**
 * 判定单个规格是否为午市规格。
 */
export function isLunchVariant(variant: ProductVariantDto): boolean {
  return variant.schedule_key === 'lunch_window' || variant.unavailable_reason === 'LUNCH_ONLY';
}

/**
 * 判定单个规格在当前取餐模式与预约时间下是否可下单：
 * - 常规下架或库存为 0 不可下单；
 * - schedule 模式下：若已选定 scheduledAt，则严格按美东午市窗口判断 lunch_window 规格；
 *   若尚未传入 scheduledAt（仅预览/兼容无参调用），则允许解锁 lunch_window。
 */
export function isVariantOrderableInMode(
  variant: ProductVariantDto,
  fulfillmentMode: FulfillmentMode = 'asap',
  productAvailable = true,
  scheduledAt?: string | null,
  storeInfo?: StoreInfoDto | null
): boolean {
  if (!productAvailable || !variant.is_available) {
    return false;
  }
  if (variant.stock !== null && variant.stock !== undefined && variant.stock <= 0) {
    return false;
  }
  if (fulfillmentMode === 'schedule' && isLunchVariant(variant)) {
    if (scheduledAt) {
      return isScheduledIsoInLunchWindow(scheduledAt, storeInfo);
    }
    return true;
  }
  if (variant.is_orderable) {
    return true;
  }
  return false;
}

/**
 * 获取商品在当前取餐模式下可点的规格列表。
 */
export function getOrderableVariants(
  product: Product,
  fulfillmentMode: FulfillmentMode = 'asap',
  scheduledAt?: string | null,
  storeInfo?: StoreInfoDto | null
): ProductVariantDto[] {
  return (product.variants || []).filter((v) =>
    isVariantOrderableInMode(v, fulfillmentMode, product.is_available, scheduledAt, storeInfo)
  );
}

/**
 * 根据分区语义（lunch / dinner / default）筛选列表展示与弹窗预选的规格候选集。
 */
export function getScopedVariants(
  product: Product,
  scope: VariantDisplayScope = 'default'
): ProductVariantDto[] {
  const variants = product.variants || [];
  if (scope === 'lunch') {
    const lunch = variants.filter((v) => isLunchVariant(v) && v.is_available);
    if (lunch.length > 0) return lunch;
  }
  if (scope === 'dinner') {
    const dinner = variants.filter((v) => !isLunchVariant(v) && v.is_available);
    if (dinner.length > 0) return dinner;
  }
  return variants.filter((v) => v.is_available);
}

export function getReadOnlyFixedModifierOptionIds(
  variant?: ProductVariantDto | null
): number[] {
  if (!variant) {
    return [];
  }
  const ids: number[] = [];
  for (const group of variant.modifier_groups || []) {
    if (isReadOnlyFixedModifierGroup(group)) {
      const fixedOpt = group.options.find((o) => o.is_available);
      if (fixedOpt) {
        ids.push(fixedOpt.id);
      }
    }
  }
  return ids;
}

/**
 * 判定商品是否可走“单价直加”（原地展开 `- 1 +`）：
 * 当且仅当存在唯一可售规格，且该规格没有需要用户手动决策的必选修饰组（min_select > 0 且非只读固定组）。
 */
export function isDirectAddProduct(
  product: Product,
  fulfillmentMode: FulfillmentMode = 'asap',
  scheduledAt?: string | null,
  scope: VariantDisplayScope = 'default',
  storeInfo?: StoreInfoDto | null
): boolean {
  if (!product.is_available) {
    return false;
  }
  const availableVariants =
    scope === 'default'
      ? (product.variants || []).filter((v) => v.is_available)
      : getScopedVariants(product, scope);

  if (availableVariants.length !== 1) {
    return false;
  }
  const soleVariant = availableVariants[0];
  if (!isVariantOrderableInMode(soleVariant, fulfillmentMode, product.is_available, scheduledAt, storeInfo)) {
    return false;
  }
  const requiredInteractiveGroups = (soleVariant.modifier_groups || []).filter(
    (g) => g.min_select > 0 && !isReadOnlyFixedModifierGroup(g)
  );
  return requiredInteractiveGroups.length === 0;
}

/**
 * 获取菜品列表展示价格：
 * - 在虚拟 Lunch Specials 分区（scope='lunch'）：直接展示午市规格价；
 * - 在混合午/晚规格的常规分区（scope='dinner'）：直接展示非午市规格价；
 * - 常规分区严格按当前可点规格（getOrderableVariants）计算最低价，非午市不再展示不可点的午市价。
 */
export function getDisplayPriceLabel(
  product: Product,
  fulfillmentMode: FulfillmentMode = 'asap',
  scheduledAt?: string | null,
  scope: VariantDisplayScope = 'default',
  storeInfo?: StoreInfoDto | null
): string {
  const variants = product.variants || [];
  let priceSource: ProductVariantDto[];

  if (scope === 'lunch') {
    priceSource = getScopedVariants(product, 'lunch');
  } else if (scope === 'dinner') {
    priceSource = getScopedVariants(product, 'dinner');
  } else {
    const orderable = getOrderableVariants(product, fulfillmentMode, scheduledAt, storeInfo);
    priceSource = orderable.length > 0 ? orderable : variants.filter((v) => v.is_available);
  }

  if (priceSource.length === 0) {
    priceSource = variants;
  }

  let minPriceCents = product.default_price_cents || 0;
  if (priceSource.length > 0) {
    minPriceCents = Math.min(...priceSource.map((v) => v.price_cents));
  }

  const base = formatCents(minPriceCents);
  const hasMultiplePrices =
    priceSource.length > 1 &&
    new Set(priceSource.map((v) => v.price_cents)).size > 1;
  const hasRequiredPaidModifier = priceSource.some((v) =>
    (v.modifier_groups || []).some(
      (g) =>
        g.min_select > 0 &&
        !isReadOnlyFixedModifierGroup(g) &&
        (g.options || []).some((o) => o.is_available && o.extra_price_cents > 0)
    )
  );
  const hasRequiredInteractive = priceSource.some((v) =>
    (v.modifier_groups || []).some((g) => g.min_select > 0 && !isReadOnlyFixedModifierGroup(g))
  );

  if (scope === 'lunch' || scope === 'dinner') {
    return hasMultiplePrices || hasRequiredPaidModifier ? `${base}+` : base;
  }

  if (isDirectAddProduct(product, fulfillmentMode, scheduledAt, scope, storeInfo)) {
    return base;
  }
  if (hasMultiplePrices || priceSource.length > 1 || hasRequiredInteractive) {
    return `${base}+`;
  }
  return base;
}

/**
 * 识别包含午市规格（schedule_key === 'lunch_window'）的分类，不依赖硬编码分类名。
 */
export function isLunchCategory(_category: Category, categoryProducts: Product[]): boolean {
  if (categoryProducts.length === 0) {
    return false;
  }
  return categoryProducts.some((p) => (p.variants || []).some((v) => isLunchVariant(v)));
}

/**
 * 判断某个分类是否为“纯午市分类”（所有菜品的所有规格均为午市规格）。
 */
function isDedicatedLunchCategory(categoryProducts: Product[]): boolean {
  if (categoryProducts.length === 0) {
    return false;
  }
  return categoryProducts.every(
    (p) => p.variants.length > 0 && p.variants.every((v) => isLunchVariant(v))
  );
}

/**
 * 从全量菜品中提取所有包含 lunch_window 规格的菜品。
 */
export function getLunchSpecialProducts(products: Product[]): Product[] {
  return products
    .filter((p) => p.is_available && (p.variants || []).some((v) => isLunchVariant(v) && v.is_available))
    .slice()
    .sort((a, b) => a.sort_order - b.sort_order || a.id - b.id);
}

/**
 * 动态计算午市菜品的最低起售价（美分），避免前端硬编码价格文案。
 */
export function getMinLunchPriceCents(lunchProducts: Product[]): number | null {
  let minCents: number | null = null;
  for (const product of lunchProducts) {
    for (const v of product.variants || []) {
      if (isLunchVariant(v) && v.is_available) {
        if (minCents === null || v.price_cents < minCents) {
          minCents = v.price_cents;
        }
      }
    }
  }
  return minCents;
}

/**
 * 按门店时区与午市配置（优先 /api/v1/store/info，缺省回退美东工作日 11:00–15:00）判断给定时刻是否处于午市窗口。
 */
export function isWithinNewYorkLunchWindow(date: Date, storeInfo?: StoreInfoDto | null): boolean {
  return isDateWithinLunchWindow(date, storeInfo);
}

/**
 * 判定当前是否处于午市可用状态：
 * - schedule 模式下：若已传入 scheduledAt 则严格按预约时间判断；未传时默认解锁；
 * - asap 模式下：若显式传入 now 则按 storeInfo（或默认美东午市窗口）判断；
 *   未传 now 时优先参考 /api/v1/store/info 的 lunch_window.is_active_now，再回退到后端返回的规格 is_orderable。
 */
export function isLunchWindowActive(
  fulfillment: FulfillmentMode,
  lunchProducts: Product[],
  now?: Date,
  scheduledAt?: string | null,
  storeInfo?: StoreInfoDto | null
): boolean {
  if (fulfillment === 'schedule') {
    if (scheduledAt) {
      return isScheduledIsoInLunchWindow(scheduledAt, storeInfo);
    }
    return true;
  }
  if (now) {
    return isWithinNewYorkLunchWindow(now, storeInfo);
  }
  if (storeInfo?.lunch_window) {
    return storeInfo.lunch_window.is_active_now;
  }
  const lunchVariants = lunchProducts.flatMap((p) =>
    (p.variants || []).filter((v) => isLunchVariant(v))
  );
  if (lunchVariants.length > 0) {
    return lunchVariants.some((v) => v.is_orderable);
  }
  return isWithinNewYorkLunchWindow(new Date(), storeInfo);
}

/**
 * 构建菜单分类展示列表：
 * - 常规分类严格按后端/Excel 维护的 `sort_order` 排序（缺失时保持接口原始顺序），不再硬编码分类权重表；
 * - 分组由后端/Excel 维护的 `section_group` 驱动（未配置时安全降级为通用分组）；
 * - 若不存在纯午市分类但存在 `schedule_key === 'lunch_window'` 的规格，自动构建虚拟 Lunch Specials 分区（午市置顶，非午市沉底且默认折叠）；
 * - 混合午/晚规格的常规分类默认按 dinner 视图展示，避免非午市价格混淆。
 */
export function getOrderedCategories(
  categories: Category[],
  products: Product[],
  lunchActive: boolean,
  storeInfo?: StoreInfoDto | null
): OrderedCategory[] {
  const byCategory = new Map<number, Product[]>();
  for (const p of products) {
    const list = byCategory.get(p.category_id) || [];
    list.push(p);
    byCategory.set(p.category_id, list);
  }

  let hasDedicatedLunch = false;
  const lunchEntries: OrderedCategory[] = [];
  const regularEntriesWithSort: Array<{ entry: OrderedCategory; sortOrder: number; origIdx: number }> = [];

  categories.forEach((cat, idx) => {
    const items = (byCategory.get(cat.id) || [])
      .slice()
      .sort((a, b) => a.sort_order - b.sort_order || a.id - b.id);
    if (items.length === 0) {
      return;
    }

    const dedicatedLunch = isDedicatedLunchCategory(items);
    if (dedicatedLunch) {
      hasDedicatedLunch = true;
      const { groupKey, groupLabel } = resolveCategoryGroup(cat, true);
      lunchEntries.push({
        category: cat,
        isLunch: true,
        isVirtualLunch: false,
        disabled: !lunchActive,
        defaultCollapsed: !lunchActive,
        preferredVariantScope: 'lunch',
        groupKey,
        groupLabel,
        products: items,
      });
      return;
    }

    // 混合了午/晚规格的分类：普通区展示非午市规格价
    const hasMixedLunchVariants = items.some(
      (p) =>
        (p.variants || []).some((v) => isLunchVariant(v)) &&
        (p.variants || []).some((v) => !isLunchVariant(v))
    );
    const { groupKey, groupLabel } = resolveCategoryGroup(cat, false);
    const sortOrder =
      typeof cat.sort_order === 'number' && !Number.isNaN(cat.sort_order)
        ? cat.sort_order
        : Number.MAX_SAFE_INTEGER;
    regularEntriesWithSort.push({
      entry: {
        category: cat,
        isLunch: false,
        isVirtualLunch: false,
        disabled: false,
        defaultCollapsed: false,
        preferredVariantScope: hasMixedLunchVariants ? 'dinner' : 'default',
        groupKey,
        groupLabel,
        products: items,
      },
      sortOrder,
      origIdx: idx,
    });
  });

  // 如果没有纯午市分类，但存在规格级 lunch_window 菜品，构建虚拟 Lunch Specials 分区
  if (!hasDedicatedLunch) {
    const virtualLunchProducts = getLunchSpecialProducts(products);
    if (virtualLunchProducts.length > 0) {
      const lunchLabel = formatLunchWindowLabel(storeInfo);
      const virtualCat: Category = {
        id: VIRTUAL_LUNCH_CATEGORY_ID,
        slug: 'lunch_specials',
        name: 'Lunch Specials',
        category_name: 'Lunch Specials',
        description: lunchLabel,
        section_group: 'meals',
        sort_order: 0,
      };
      const { groupKey, groupLabel } = resolveCategoryGroup(virtualCat, true);
      lunchEntries.push({
        category: virtualCat,
        isLunch: true,
        isVirtualLunch: true,
        disabled: !lunchActive,
        defaultCollapsed: !lunchActive,
        preferredVariantScope: 'lunch',
        groupKey,
        groupLabel,
        products: virtualLunchProducts,
      });
    }
  }

  regularEntriesWithSort.sort(
    (a, b) => a.sortOrder - b.sortOrder || a.origIdx - b.origIdx
  );
  const regularEntries = regularEntriesWithSort.map((item) => item.entry);

  if (lunchActive) {
    return [...lunchEntries, ...regularEntries];
  }
  return [...regularEntries, ...lunchEntries];
}

/**
 * 筛选顶部 Featured Items（最多 maxCount 道）：
 * 1. 仅收录有真实实拍图（raw_image_url !== null）且在售的菜品；
 * 2. 完全由后端/Excel 的 `is_featured` 驱动（按 sort_order / id 排序）；
 * 3. 若全库尚未配置 `is_featured`，安全降级为按 `badge` 非空优先 + `sort_order` 顺序挑选有图菜品（不硬编码任何具体菜号或分类名）；
 * 4. 若全库 0 张真实图，返回空数组（前端自动隐藏 Featured 区）。
 */
export function getFeaturedProducts(products: Product[], maxCount = 6): Product[] {
  const withRealPhoto = products
    .filter((p) => Boolean(p.raw_image_url) && p.is_available)
    .slice()
    .sort((a, b) => a.sort_order - b.sort_order || a.id - b.id);
  if (withRealPhoto.length === 0) {
    return [];
  }
  const explicitlyFeatured = withRealPhoto.filter((p) => p.is_featured);
  if (explicitlyFeatured.length > 0) {
    return explicitlyFeatured.slice(0, maxCount);
  }

  const withBadge = withRealPhoto.filter((p) => Boolean(p.badge));
  const withoutBadge = withRealPhoto.filter((p) => !p.badge);
  return [...withBadge, ...withoutBadge].slice(0, maxCount);
}

/**
 * 支持菜号、英文名、中文翻译名及中英文描述的实时模糊匹配。
 */
export function matchesMenuSearch(product: Product, query: string): boolean {
  const q = query.trim().toLowerCase();
  if (!q) {
    return true;
  }
  const fields = [
    product.item_code,
    product.name,
    product.description,
    product.translations?.zh?.name,
    product.translations?.zh?.description,
    product.category?.category_name,
  ];
  return fields.some((field) => (field || '').toLowerCase().includes(q));
}

/**
 * 按税率计算预估税额（默认 NJ 6.625%，四舍五入到美分）。
 */
export function calculateEstimatedTaxCents(
  subtotalCents: number,
  taxRate = NJ_SALES_TAX_RATE
): number {
  if (subtotalCents <= 0 || taxRate <= 0) {
    return 0;
  }
  return Math.round(subtotalCents * taxRate);
}

/**
 * 为详情弹窗的「Frequently Added Together」挑选最多 maxCount 个直加单品（排除当前菜品）：
 * 1. 优先由后端/Excel 的 `is_upsell === true` 驱动；
 * 2. 若未配置 `is_upsell`，安全降级为优先 `section_group === 'sides'` 的直加单品，再按价格升序兜底（不硬编码具体菜名或分类关键词）。
 */
export function getUpsellCandidates(
  allProducts: Product[],
  currentProductId: number,
  fulfillmentMode: FulfillmentMode = 'asap',
  maxCount = 3,
  scheduledAt?: string | null,
  storeInfo?: StoreInfoDto | null
): Product[] {
  const eligible = allProducts.filter(
    (p) => p.id !== currentProductId && isDirectAddProduct(p, fulfillmentMode, scheduledAt, 'default', storeInfo)
  );
  if (eligible.length === 0) {
    return [];
  }

  const explicitUpsells = eligible
    .filter((p) => Boolean(p.is_upsell))
    .sort((a, b) => a.sort_order - b.sort_order || a.default_price_cents - b.default_price_cents);
  if (explicitUpsells.length > 0) {
    return explicitUpsells.slice(0, maxCount);
  }

  return eligible
    .slice()
    .sort((a, b) => {
      const aSide = (a.category?.section_group || '').toLowerCase() === 'sides' ? 0 : 1;
      const bSide = (b.category?.section_group || '').toLowerCase() === 'sides' ? 0 : 1;
      return aSide - bSide || a.default_price_cents - b.default_price_cents || a.id - b.id;
    })
    .slice(0, maxCount);
}

export function getCategoryAnchorId(category: Category): string {
  const raw = category.slug || category.category_name || String(category.id);
  return 'cat-' + raw.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
}
