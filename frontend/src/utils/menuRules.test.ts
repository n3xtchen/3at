import { describe, expect, it } from 'vitest';
import type { Category, Product } from '../contexts/ProductContext';
import {
  calculateEstimatedTaxCents,
  getDisplayPriceLabel,
  getFeaturedProducts,
  getMinLunchPriceCents,
  getOrderedCategories,
  getUpsellCandidates,
  isDirectAddProduct,
  isLunchCategory,
  isLunchWindowActive,
  matchesMenuSearch,
} from './menuRules';
import { resolveRealImageSrc } from './imageFallback';
import { isValidUSPhone, normalizeUSPhone } from './phone';
import { generateScheduleSlots, getLunchBannerState } from './schedule';

function makeProduct(overrides: Partial<Product> = {}): Product {
  return {
    id: 1,
    item_code: 'A1',
    category_id: 1,
    category: { id: 1, category_name: 'Appetizers', slug: 'appetizers' },
    name: 'Roast Pork Egg Roll',
    title: 'Roast Pork Egg Roll',
    default_price_cents: 225,
    img_path: '/images/demo/placeholder.svg',
    raw_image_url: null,
    is_featured: false,
    is_spicy: false,
    is_available: true,
    sort_order: 1,
    ratingsAverage: 4.8,
    description: 'Crispy hand-rolled egg roll',
    variants: [
      {
        id: 101,
        sku_code: 'A1_1pc',
        name: '1 pc',
        price_cents: 225,
        stock: null,
        is_default: true,
        is_available: true,
        schedule_key: null,
        sort_order: 1,
        is_orderable: true,
        modifier_groups: [],
      },
    ],
    ...overrides,
  };
}

describe('menuRules', () => {
  it('distinguishes direct-add products from multi-variant or required-modifier products', () => {
    const directItem = makeProduct();
    expect(isDirectAddProduct(directItem)).toBe(true);
    expect(getDisplayPriceLabel(directItem)).toBe('$2.25');

    const multiVariantItem = makeProduct({
      id: 2,
      item_code: 'C1',
      name: "General Tso's Chicken",
      default_price_cents: 875,
      variants: [
        {
          id: 201,
          sku_code: 'C1_pt',
          name: 'Pt',
          price_cents: 875,
          stock: null,
          is_default: true,
          is_available: true,
          schedule_key: null,
          sort_order: 1,
          is_orderable: true,
          modifier_groups: [],
        },
        {
          id: 202,
          sku_code: 'C1_qt',
          name: 'Qt',
          price_cents: 1425,
          stock: null,
          is_default: false,
          is_available: true,
          schedule_key: null,
          sort_order: 2,
          is_orderable: true,
          modifier_groups: [],
        },
      ],
    });
    expect(isDirectAddProduct(multiVariantItem)).toBe(false);
    expect(getDisplayPriceLabel(multiVariantItem)).toBe('$8.75+');

    const requiredModItem = makeProduct({
      id: 3,
      item_code: 'L1',
      variants: [
        {
          id: 301,
          sku_code: 'L1_plate',
          name: 'Lunch Plate',
          price_cents: 950,
          stock: null,
          is_default: true,
          is_available: true,
          schedule_key: 'lunch_window',
          sort_order: 1,
          is_orderable: true,
          modifier_groups: [
            {
              id: 10,
              code: 'rice_choice',
              title: 'Choice of Rice',
              min_select: 1,
              max_select: 1,
              selection_type: 'SINGLE_REQUIRED',
              sort_order: 1,
              options: [
                { id: 1, code: 'pfr', name: 'Pork Fried Rice', extra_price_cents: 0, is_available: true, sort_order: 1 },
                { id: 2, code: 'wr', name: 'White Rice', extra_price_cents: 0, is_available: true, sort_order: 2 },
              ],
            },
          ],
        },
      ],
    });
    expect(isDirectAddProduct(requiredModItem)).toBe(false);
    expect(getDisplayPriceLabel(requiredModItem)).toBe('$9.50+');
  });

  it('orders Lunch Specials first during lunch/schedule and sinks & disables it at dinner', () => {
    const cats: Category[] = [
      { id: 1, slug: 'chefs_specials', category_name: "Chef's Specials" },
      { id: 2, slug: 'lunch_specials', category_name: 'Lunch Specials' },
      { id: 3, slug: 'appetizers', category_name: 'Appetizers' },
    ];
    const prods: Product[] = [
      makeProduct({ id: 1, category_id: 1, category: cats[0] }),
      makeProduct({
        id: 2,
        category_id: 2,
        category: cats[1],
        variants: [
          {
            id: 201,
            sku_code: 'L1',
            name: 'Lunch Plate',
            price_cents: 950,
            stock: null,
            is_default: true,
            is_available: true,
            schedule_key: 'lunch_window',
            sort_order: 1,
            is_orderable: false,
            unavailable_reason: 'LUNCH_ONLY',
            modifier_groups: [],
          },
        ],
      }),
      makeProduct({ id: 3, category_id: 3, category: cats[2] }),
    ];

    expect(isLunchCategory(cats[1], [prods[1]])).toBe(true);
    expect(isLunchCategory(cats[0], [prods[0]])).toBe(false);

    // Mon 12:30 PM EST (UTC-5 -> 17:30 UTC)
    const monLunch = new Date('2026-12-14T17:30:00Z');
    // Mon 6:30 PM EST (UTC-5 -> 23:30 UTC)
    const monDinner = new Date('2026-12-14T23:30:00Z');

    expect(isLunchWindowActive('asap', [prods[1]], monLunch)).toBe(true);
    expect(isLunchWindowActive('asap', [prods[1]], monDinner)).toBe(false);
    expect(isLunchWindowActive('schedule', [prods[1]], monDinner)).toBe(true);

    const lunchOrdered = getOrderedCategories(cats, prods, true);
    expect(lunchOrdered[0].category.category_name).toBe('Lunch Specials');
    expect(lunchOrdered[0].disabled).toBe(false);

    const dinnerOrdered = getOrderedCategories(cats, prods, false);
    expect(dinnerOrdered[dinnerOrdered.length - 1].category.category_name).toBe('Lunch Specials');
    expect(dinnerOrdered[dinnerOrdered.length - 1].disabled).toBe(true);
  });

  it('supports Featured fallback and 0-photo auto-hide', () => {
    const noPhoto = [makeProduct({ id: 1, raw_image_url: null, is_featured: true })];
    expect(getFeaturedProducts(noPhoto)).toHaveLength(0);

    const withPhotosNoFlag = [
      makeProduct({ id: 1, raw_image_url: 'https://cdn.test/1.jpg', is_featured: false }),
      makeProduct({ id: 2, raw_image_url: 'https://cdn.test/2.jpg', is_featured: false }),
    ];
    expect(getFeaturedProducts(withPhotosNoFlag)).toHaveLength(2);

    const withExplicitFlag = [
      makeProduct({ id: 1, raw_image_url: 'https://cdn.test/1.jpg', is_featured: false }),
      makeProduct({ id: 2, raw_image_url: 'https://cdn.test/2.jpg', is_featured: true }),
    ];
    const featured = getFeaturedProducts(withExplicitFlag);
    expect(featured).toHaveLength(1);
    expect(featured[0].id).toBe(2);
  });

  it('matches dish code, English name, Chinese translation, and description', () => {
    const item = makeProduct({
      item_code: 'C1',
      name: "General Tso's Chicken",
      description: 'Crispy white-meat chicken in sweet garlic glaze',
      translations: { zh: { name: '左宗棠鸡' } },
    });

    expect(matchesMenuSearch(item, 'c1')).toBe(true);
    expect(matchesMenuSearch(item, '左宗棠')).toBe(true);
    expect(matchesMenuSearch(item, 'garlic glaze')).toBe(true);
    expect(matchesMenuSearch(item, 'lo mein')).toBe(false);
  });

  it('calculates NJ 6.625% sales tax rounded to cents and resolves real images without placeholder fallback', () => {
    expect(calculateEstimatedTaxCents(1000)).toBe(66);
    expect(calculateEstimatedTaxCents(1500)).toBe(99);
    expect(calculateEstimatedTaxCents(2000)).toBe(133);
    expect(calculateEstimatedTaxCents(0)).toBe(0);

    expect(resolveRealImageSrc('')).toBeNull();
    expect(resolveRealImageSrc('https://example.com/missing.jpg')).toBeNull();
    expect(resolveRealImageSrc('/images/demo/placeholder.svg')).toBeNull();
    expect(resolveRealImageSrc('https://cdn.test/dish.jpg')).toBe('https://cdn.test/dish.jpg');
  });

  it('builds virtual Lunch Specials from schedule_key=lunch_window, follows category sort_order/section_group, and uses is_featured/is_upsell without hardcoded codes', () => {
    const realCategories: Category[] = [
      { id: 1, slug: 'appetizers', category_name: 'Appetizers', description: 'Crisp starters', section_group: 'alacarte', sort_order: 5 },
      { id: 12, slug: 'house_special', category_name: 'House Special', description: 'Plain or w. Fries / Fried Rice / Plantain', section_group: 'fried', sort_order: 4 },
      { id: 13, slug: 'happy_meal', category_name: 'Happy Meal', description: '$8.50 Fixed Combo', section_group: 'meals', sort_order: 2 },
      { id: 14, slug: 'chefs_specialties', category_name: "Our Chef's Specialties", description: 'w. White Rice', section_group: 'meals', sort_order: 3 },
      {
        id: 16,
        slug: 'combination_platters',
        category_name: 'Combination Platters',
        description: 'Lunch Mon-Fri 11:00am-3:00pm (w. Fried Rice or Soda) | Dinner All Day (w. Pork Fried Rice & Egg Roll)',
        section_group: 'meals',
        sort_order: 1,
      },
    ];

    const l6DinnerOnlyAvailable = makeProduct({
      id: 106,
      item_code: 'L6',
      category_id: 16,
      category: realCategories[4],
      name: 'Chicken w. Broccoli',
      default_price_cents: 1150,
      variants: [
        {
          id: 601,
          sku_code: 'L6_lunch',
          name: 'Lunch Platter',
          price_cents: 895,
          stock: null,
          is_default: false,
          is_available: true,
          schedule_key: 'lunch_window',
          sort_order: 1,
          is_orderable: false,
          unavailable_reason: 'LUNCH_ONLY',
          modifier_groups: [],
        },
        {
          id: 602,
          sku_code: 'L6_dinner',
          name: 'Dinner Platter',
          price_cents: 1150,
          stock: null,
          is_default: true,
          is_available: true,
          schedule_key: null,
          sort_order: 2,
          is_orderable: true,
          modifier_groups: [],
        },
      ],
    });

    const l20DinnerOnly = makeProduct({
      id: 120,
      item_code: 'L20',
      category_id: 16,
      category: realCategories[4],
      name: 'Hunan Shrimp Combo',
      default_price_cents: 1295,
      variants: [
        {
          id: 620,
          sku_code: 'L20_dinner',
          name: 'Dinner Platter',
          price_cents: 1295,
          stock: null,
          is_default: true,
          is_available: true,
          schedule_key: null,
          sort_order: 1,
          is_orderable: true,
          modifier_groups: [],
        },
      ],
    });

    const realProducts: Product[] = [
      makeProduct({ id: 10, item_code: '1', category_id: 1, category: realCategories[0], raw_image_url: 'https://cdn.test/a1.jpg', is_upsell: true, sort_order: 1 }),
      makeProduct({ id: 20, item_code: 'H2', category_id: 12, category: realCategories[1], name: 'Fried Chicken Wings', raw_image_url: 'https://cdn.test/h2.jpg', is_featured: true, badge: 'Fan Favorite', sort_order: 2 }),
      makeProduct({ id: 30, item_code: 'HM1', category_id: 13, category: realCategories[2], name: 'Happy Meal A', sort_order: 3 }),
      makeProduct({ id: 40, item_code: 'C5', category_id: 14, category: realCategories[3], name: "General Tso's Chicken", raw_image_url: 'https://cdn.test/c5.jpg', is_featured: true, badge: 'Most Popular', sort_order: 1 }),
      l6DinnerOnlyAvailable,
      l20DinnerOnly,
    ];

    // 1. isLunchCategory recognizes lunch_window variants without hardcoded slugs
    expect(isLunchCategory(realCategories[4], [l6DinnerOnlyAvailable, l20DinnerOnly])).toBe(true);
    expect(getMinLunchPriceCents([l6DinnerOnlyAvailable])).toBe(895);

    // 2. Lunch active -> virtual Lunch Specials is pinned #1, followed by categories sorted strictly by sort_order
    const lunchOrdered = getOrderedCategories(realCategories, realProducts, true);
    expect(lunchOrdered[0].category.category_name).toBe('Lunch Specials');
    expect(lunchOrdered[0].isVirtualLunch).toBe(true);
    expect(lunchOrdered[0].products.map((p) => p.item_code)).toEqual(['L6']);
    expect(lunchOrdered[0].preferredVariantScope).toBe('lunch');
    expect(lunchOrdered[1].category.category_name).toBe('Combination Platters');
    expect(lunchOrdered[1].groupKey).toBe('meals');
    expect(lunchOrdered[1].preferredVariantScope).toBe('dinner');
    expect(lunchOrdered[2].category.category_name).toBe('Happy Meal');
    expect(lunchOrdered[3].category.category_name).toBe("Our Chef's Specialties");
    expect(lunchOrdered[4].category.category_name).toBe('House Special');
    expect(lunchOrdered[4].groupKey).toBe('fried');
    expect(lunchOrdered[5].category.category_name).toBe('Appetizers');
    expect(lunchOrdered[5].groupKey).toBe('alacarte');

    // 3. Dinner -> virtual Lunch Specials sinks to bottom and defaults to collapsed
    const dinnerOrdered = getOrderedCategories(realCategories, realProducts, false);
    const last = dinnerOrdered[dinnerOrdered.length - 1];
    expect(last.category.category_name).toBe('Lunch Specials');
    expect(last.disabled).toBe(true);
    expect(last.defaultCollapsed).toBe(true);

    // 4. Price labels: lunch scope -> $8.95; dinner scope / non-lunch default -> $11.50
    expect(getDisplayPriceLabel(l6DinnerOnlyAvailable, 'asap', null, 'lunch')).toBe('$8.95');
    expect(getDisplayPriceLabel(l6DinnerOnlyAvailable, 'asap', null, 'dinner')).toBe('$11.50');
    expect(getDisplayPriceLabel(l6DinnerOnlyAvailable, 'asap', null, 'default')).toBe('$11.50');

    // 5. Featured is strictly driven by is_featured + sort_order (no hardcoded item codes)
    const featured = getFeaturedProducts(realProducts, 2);
    expect(featured.map((p) => p.item_code)).toEqual(['C5', 'H2']);

    // 6. Upsell is strictly driven by is_upsell (no hardcoded dish/category keywords)
    const upsells = getUpsellCandidates(realProducts, 40, 'asap', 3);
    expect(upsells.map((p) => p.item_code)).toEqual(['1']);
  });

  it('validates US 10-digit phone formats and generates NY timezone schedule slots & 3-state lunch banner', () => {
    expect(isValidUSPhone('(973) 555-0188')).toBe(true);
    expect(normalizeUSPhone('973-555-0188')).toBe('+19735550188');
    expect(normalizeUSPhone('+1 973 555 0188')).toBe('+19735550188');
    expect(isValidUSPhone('13800138000')).toBe(false);
    expect(isValidUSPhone('12345')).toBe(false);

    // Weekday 10:00 AM EST -> pre_lunch
    const tueMorning = new Date('2026-12-15T15:00:00Z');
    expect(getLunchBannerState(tueMorning).mode).toBe('pre_lunch');
    // Weekday 12:00 PM EST -> active
    const tueNoon = new Date('2026-12-15T17:00:00Z');
    expect(getLunchBannerState(tueNoon).mode).toBe('active');
    // Weekday 2:50 PM EST -> ending_soon (10 min left)
    const tueEnding = new Date('2026-12-15T19:50:00Z');
    expect(getLunchBannerState(tueEnding).mode).toBe('ending_soon');
    // Saturday noon EST -> inactive
    const satNoon = new Date('2026-12-19T17:00:00Z');
    expect(getLunchBannerState(satNoon).mode).toBe('inactive');

    const slots = generateScheduleSlots(tueMorning, null, 2);
    expect(slots.length).toBeGreaterThan(10);
    expect(slots.some((s) => s.isLunchSlot)).toBe(true);
  });
});
