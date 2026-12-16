import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import Home from '../../pages/Home/Home';
import { productContext, type Category, type Product } from '../../contexts/ProductContext';
import { cartContext, findDirectCartItemInList, type CartItem } from '../../contexts/CartContext';
import type { AddCartItemRequest, ServiceType } from '../../types/api';
import type { FulfillmentMode } from '../../utils/menuRules';

// Real backend contract fixture: combination_platters (with Lunch & Dinner variants), chefs_specialties, house_special, happy_meal, appetizers
const REAL_CATEGORIES: Category[] = [
  { id: 1, slug: 'appetizers', category_name: 'Appetizers', description: 'Crisp house-made starters' },
  { id: 12, slug: 'house_special', category_name: 'House Special', description: 'Plain or w. Fries / Fried Rice / Plantain' },
  { id: 13, slug: 'happy_meal', category_name: 'Happy Meal', description: '$8.50 Fixed Combo' },
  { id: 14, slug: 'chefs_specialties', category_name: "Our Chef's Specialties", description: 'w. White Rice' },
  {
    id: 16,
    slug: 'combination_platters',
    category_name: 'Combination Platters',
    description: 'Lunch Mon-Fri 11:00am-3:00pm (w. Fried Rice or Soda) | Dinner All Day (w. Pork Fried Rice & Egg Roll)',
  },
];

function buildRealProducts(withPhotos: boolean, lunchOrderableNow: boolean): Product[] {
  return [
    {
      id: 10,
      item_code: 'C5',
      category_id: 14,
      category: REAL_CATEGORIES[3],
      name: "General Tso's Chicken",
      title: "General Tso's Chicken",
      default_price_cents: 875,
      img_path: withPhotos ? 'https://cdn.test/c5.jpg' : '/images/demo/placeholder.svg',
      raw_image_url: withPhotos ? 'https://cdn.test/c5.jpg' : null,
      is_featured: false,
      badge: 'Most Popular',
      is_spicy: true,
      is_available: true,
      sort_order: 1,
      ratingsAverage: 4.8,
      description: 'Crispy chicken in spicy garlic glaze',
      translations: { zh: { name: '左宗棠鸡' } },
      variants: [
        {
          id: 1001,
          sku_code: 'C5_pt',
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
          id: 1002,
          sku_code: 'C5_qt',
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
    },
    {
      id: 20,
      item_code: '1',
      category_id: 1,
      category: REAL_CATEGORIES[0],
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
      description: 'Hand-rolled crispy egg roll',
      variants: [
        {
          id: 2001,
          sku_code: '1_std',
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
    },
    {
      id: 30,
      item_code: 'L6',
      category_id: 16,
      category: REAL_CATEGORIES[4],
      name: 'Chicken w. Broccoli',
      title: 'Chicken w. Broccoli',
      default_price_cents: 1150,
      img_path: '/images/demo/placeholder.svg',
      raw_image_url: null,
      is_featured: false,
      is_spicy: false,
      is_available: true,
      sort_order: 1,
      ratingsAverage: 4.8,
      description: 'Classic chicken with fresh broccoli',
      variants: [
        {
          id: 3001,
          sku_code: 'L6_lunch',
          name: 'Lunch Platter',
          price_cents: 895,
          stock: null,
          is_default: false,
          is_available: true,
          schedule_key: 'lunch_window',
          sort_order: 1,
          is_orderable: lunchOrderableNow,
          unavailable_reason: lunchOrderableNow ? undefined : 'LUNCH_ONLY',
          modifier_groups: [],
        },
        {
          id: 3002,
          sku_code: 'L6_dinner',
          name: 'Dinner Platter',
          price_cents: 1150,
          stock: null,
          is_default: true,
          is_available: true,
          schedule_key: null,
          sort_order: 2,
          is_orderable: true,
          modifier_groups: [
            {
              id: 501,
              code: 'dinner_side_fixed',
              title: 'Included Side',
              min_select: 1,
              max_select: 1,
              selection_type: 'SINGLE_REQUIRED',
              sort_order: 1,
              options: [
                {
                  id: 5001,
                  code: 'pork_fried_rice_egg_roll',
                  name: 'w. Pork Fried Rice & Egg Roll',
                  extra_price_cents: 0,
                  is_available: true,
                  sort_order: 1,
                },
              ],
            },
          ],
        },
      ],
    },
  ];
}

function renderMenuPage({
  withPhotos = false,
  initialCart = [],
  now = new Date('2026-12-14T23:30:00Z'), // Mon 6:30 PM EST (Dinner)
  lunchOrderableNow = false,
  addToCartSpy = vi.fn(),
}: {
  withPhotos?: boolean;
  initialCart?: CartItem[];
  now?: Date;
  lunchOrderableNow?: boolean;
  addToCartSpy?: ReturnType<typeof vi.fn>;
} = {}) {
  const products = buildRealProducts(withPhotos, lunchOrderableNow);

  function Harness() {
    const [cartItems, setCartItems] = useState<CartItem[]>(initialCart);
    const [serviceType, setServiceType] = useState<ServiceType>('pickup');
    const [fulfillmentMode, setFulfillmentMode] = useState<FulfillmentMode>('asap');
    const [scheduledAt, setScheduledAt] = useState<string>('');
    const [tipCents, setTipCents] = useState<number>(0);

    const addToCart = async (req: AddCartItemRequest) => {
      addToCartSpy(req);
      const prod = products.find((p) => p.variants.some((v) => v.id === req.variant_id));
      const variant = prod?.variants.find((v) => v.id === req.variant_id);
      if (prod && variant) {
        setCartItems((prev) => [
          ...prev,
          {
            id: prev.length + 1,
            product_id: prod.id,
            variant_id: variant.id,
            item_code: prod.item_code,
            name: prod.name,
            title: prod.name,
            variant_name: variant.name,
            img_path: prod.img_path,
            options_hash: `${variant.id}-${prev.length}`,
            selected_modifiers: (req.selected_modifiers || []).map((m) => ({
              group_id: m.group_id,
              group_code: 'dinner_side_fixed',
              group_title: 'Included Side',
              option_id: m.option_id,
              option_name: 'w. Pork Fried Rice & Egg Roll',
              extra_price_cents: 0,
            })),
            special_instructions: req.special_instructions || '',
            base_price_cents: variant.price_cents,
            modifiers_price_cents: 0,
            unit_price_cents: variant.price_cents,
            num: req.quantity,
            subtotal_cents: variant.price_cents * req.quantity,
            is_orderable: true,
          },
        ]);
      }
      return { status: 201 };
    };

    const updateItem = async (id: number, qty: number) => {
      setCartItems((prev) =>
        qty <= 0
          ? prev.filter((item) => item.id !== id)
          : prev.map((item) =>
              item.id === id
                ? { ...item, num: qty, subtotal_cents: item.unit_price_cents * qty }
                : item
            )
      );
    };

    const cartSubtotalCents = cartItems.reduce((s, i) => s + i.subtotal_cents, 0);
    const numOfCartItems = cartItems.reduce((s, i) => s + i.num, 0);

    return (
      <MemoryRouter>
        <productContext.Provider
          value={{
            categories: REAL_CATEGORIES,
            products,
            getCategories: vi.fn(),
            getProducts: vi.fn(),
          }}
        >
          <cartContext.Provider
            value={{
              cartItems,
              numOfCartItems,
              cartSubtotalCents,
              serviceType,
              setServiceType,
              fulfillmentMode,
              setFulfillmentMode,
              scheduledAt,
              setScheduledAt,
              tipCents,
              setTipCents,
              storeInfo: null,
              quote: null,
              addToCart,
              updateItem,
              clearCart: () => setCartItems([]),
              getProductCartQty: (pid: number) =>
                cartItems.filter((c) => c.product_id === pid).reduce((s, c) => s + c.num, 0),
              findDirectCartItem: (pid: number, vid: number, fixedIds: number[] = []) =>
                findDirectCartItemInList(cartItems, pid, vid, fixedIds),
            }}
          >
            <Home now={now} />
          </cartContext.Provider>
        </productContext.Provider>
      </MemoryRouter>
    );
  }

  return render(<Harness />);
}

describe('MenuPage (real combination_platters contract)', () => {
  it('hides Featured Items completely when 0 real photos exist and renders category descriptions', () => {
    renderMenuPage({ withPhotos: false });

    expect(screen.queryByRole('region', { name: 'Featured Items' })).not.toBeInTheDocument();
    expect(screen.getByText(/Lunch Mon-Fri 11:00am-3:00pm/)).toBeInTheDocument();
    expect(screen.getByText('w. White Rice')).toBeInTheDocument();

    // Clicking text-only dish opens detail modal without image
    fireEvent.click(screen.getByText('Roast Pork Egg Roll'));
    const dialog = screen.getByRole('dialog', { name: 'Roast Pork Egg Roll' });
    expect(within(dialog).queryByRole('img')).not.toBeInTheDocument();
  });

  it('pins virtual Lunch Specials during weekday lunch with $8.95 inline price and pre-selects Lunch Platter in modal', () => {
    // Tue 12:00 PM EST (17:00 UTC)
    renderMenuPage({
      withPhotos: true,
      now: new Date('2026-12-15T17:00:00Z'),
      lunchOrderableNow: true,
    });

    // Lunch banner is active
    expect(screen.getByText(/Lunch Specials · \$8\.95/)).toBeInTheDocument();

    // Virtual Lunch Specials section exists and displays $8.95
    const lunchSection = document.getElementById('cat-lunch-specials')!;
    expect(lunchSection).toBeTruthy();
    expect(within(lunchSection).getByText('$8.95')).toBeInTheDocument();

    // Combination Platters displays Dinner price $11.50
    const comboSection = document.getElementById('cat-combination-platters')!;
    expect(within(comboSection).getByText('$11.50')).toBeInTheDocument();

    // Clicking L6 inside Lunch Specials opens modal with Lunch Platter ($8.95) pre-selected
    fireEvent.click(within(lunchSection).getByText('Chicken w. Broccoli'));
    const dialog = screen.getByRole('dialog', { name: 'Chicken w. Broccoli' });
    expect(within(dialog).getByRole('button', { name: /Add to Cart/i })).toHaveTextContent('$8.95');
  });

  it('expands inline stepper for direct-add item, shows Delivery minimum progress, and supports Schedule NY slots + Chinese search', async () => {
    const addSpy = vi.fn();
    renderMenuPage({ withPhotos: true, addToCartSpy: addSpy });

    // 1. Direct-add Egg Roll ($2.25) -> inline stepper
    fireEvent.click(screen.getByRole('button', { name: 'Add Roast Pork Egg Roll' }));
    await waitFor(() => {
      expect(addSpy).toHaveBeenCalledWith(expect.objectContaining({ variant_id: 2001, quantity: 1 }));
    });
    expect(screen.getByLabelText('Quantity controls for Roast Pork Egg Roll')).toBeInTheDocument();

    // 2. Switch to Delivery -> shows $15 delivery minimum progress and disables Checkout
    fireEvent.click(screen.getByRole('button', { name: 'Delivery' }));
    expect(screen.getByText(/Add \$12\.75 more for delivery/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Checkout/i })).toBeDisabled();

    // 3. Switch to Schedule -> opens NY timezone slot dropdown
    fireEvent.click(screen.getByRole('button', { name: 'Schedule' }));
    expect(screen.getByLabelText('Scheduled time slot')).toBeInTheDocument();

    // 4. Chinese search filters menu stream to General Tso's Chicken (Appetizers section filtered out)
    const searchInput = screen.getByRole('textbox', { name: 'Search menu' });
    fireEvent.change(searchInput, { target: { value: '左宗棠' } });
    expect(screen.getByText("General Tso's Chicken")).toBeInTheDocument();
    expect(document.getElementById('cat-appetizers')).toBeNull();
  });

  it('highlights unavailable cart items in red and disables Checkout', () => {
    renderMenuPage({
      initialCart: [
        {
          id: 99,
          product_id: 30,
          variant_id: 3001,
          item_code: 'L6',
          name: 'Chicken w. Broccoli',
          title: 'Chicken w. Broccoli',
          variant_name: 'Lunch Platter',
          img_path: '/images/demo/placeholder.svg',
          options_hash: 'h-l6',
          selected_modifiers: [],
          special_instructions: '',
          base_price_cents: 895,
          modifiers_price_cents: 0,
          unit_price_cents: 895,
          num: 1,
          subtotal_cents: 895,
          schedule_key: 'lunch_window',
          is_orderable: false,
          unavailable_reason: 'LUNCH_ONLY',
        },
      ],
    });

    expect(screen.getByRole('alert')).toHaveTextContent(/unavailable for the selected time/i);
    expect(screen.getByRole('button', { name: /Checkout/i })).toBeDisabled();
  });

  it('expands - 1 + inline stepper for Combination Platters Dinner Platter with dinner_side_fixed and shows variant qty', async () => {
    const addSpy = vi.fn();
    renderMenuPage({
      withPhotos: false,
      addToCartSpy: addSpy,
      initialCart: [
        {
          id: 88,
          product_id: 30,
          variant_id: 3001,
          item_code: 'L6',
          name: 'Chicken w. Broccoli',
          title: 'Chicken w. Broccoli',
          variant_name: 'Lunch Platter',
          img_path: '/images/demo/placeholder.svg',
          options_hash: 'h-l6-lunch',
          selected_modifiers: [],
          special_instructions: '',
          base_price_cents: 895,
          modifiers_price_cents: 0,
          unit_price_cents: 895,
          num: 2,
          subtotal_cents: 1790,
          schedule_key: 'lunch_window',
          is_orderable: true,
        },
      ],
    });

    const comboSection = document.getElementById('cat-combination-platters')!;
    expect(comboSection).toBeTruthy();

    fireEvent.click(within(comboSection).getByRole('button', { name: 'Add Chicken w. Broccoli' }));
    await waitFor(() => {
      expect(addSpy).toHaveBeenCalledWith(
        expect.objectContaining({
          variant_id: 3002,
          quantity: 1,
          selected_modifiers: [{ group_id: 501, option_id: 5001 }],
        })
      );
    });

    const stepper = within(comboSection).getByLabelText('Quantity controls for Chicken w. Broccoli');
    expect(stepper).toBeInTheDocument();
    // Shows Dinner Platter's own quantity (1), not combined Lunch+Dinner total (3)
    expect(stepper).toHaveTextContent('1');
  });
});
