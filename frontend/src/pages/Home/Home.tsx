import { useContext, useEffect, useMemo, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import toast from 'react-hot-toast';
import { productContext, type Category, type Product } from '../../contexts/ProductContext';
import { cartContext, type CartItem } from '../../contexts/CartContext';
import type { CartModifierSelection, ServiceType } from '../../types/api';
import {
  getCategoryAnchorId,
  getFeaturedProducts,
  getLunchSpecialProducts,
  getMinLunchPriceCents,
  getOrderedCategories,
  getScopedVariants,
  isDirectAddProduct,
  isLunchWindowActive,
  isReadOnlyFixedModifierGroup,
  matchesMenuSearch,
  type FulfillmentMode,
  type VariantDisplayScope,
} from '../../utils/menuRules';
import { formatCents } from '../../utils/currency';
import {
  formatLunchStartTime,
  formatLunchWindowHours,
  formatLunchWindowLabel,
  generateScheduleSlots,
  getLunchBannerState,
} from '../../utils/schedule';
import StoreHeroHeader from '../../components/Menu/StoreHeroHeader';
import FeaturedCarousel from '../../components/Menu/FeaturedCarousel';
import { DesktopSidebar, MobileStickyCategoryBar } from '../../components/Menu/MenuCategoryNav';
import CategoryDrawer from '../../components/Menu/CategoryDrawer';
import MenuCategorySection from '../../components/Menu/MenuCategorySection';
import ItemDetailSheet from '../../components/Menu/ItemDetailSheet';
import MenuCartPanel from '../../components/Menu/MenuCartPanel';
import MobileStickyCartBar from '../../components/Menu/MobileStickyCartBar';

interface HomeProps {
  changeHref?: (value: string) => void;
  now?: Date;
}

export default function Home({ changeHref, now }: HomeProps) {
  const { categories, getCategories, products, getProducts } = useContext(productContext);
  const {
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
    storeInfo,
    quote,
    addToCart,
    updateItem,
    clearCart,
    getProductCartQty,
    findDirectCartItem,
  } = useContext(cartContext);

  const [searchParams, setSearchParams] = useSearchParams();
  const [searchQuery, setSearchQuery] = useState('');
  const [activeCategoryId, setActiveCategoryId] = useState<number | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [mobileCartOpen, setMobileCartOpen] = useState(false);
  const [detailState, setDetailState] = useState<{
    product: Product;
    scope: VariantDisplayScope;
  } | null>(null);
  const [busyProductId, setBusyProductId] = useState<number | null>(null);
  const [pendingScrollCategoryId, setPendingScrollCategoryId] = useState<number | null>(null);

  const sectionRefs = useRef<Record<number, HTMLElement | null>>({});

  useEffect(() => {
    changeHref?.('#/');
    getCategories?.();
    getProducts?.();
  }, []);

  // 从 /cart 重定向过来时自动打开移动端购物车抽屉并清理 query
  useEffect(() => {
    if (searchParams.get('openCart') === '1') {
      setMobileCartOpen(true);
      const next = new URLSearchParams(searchParams);
      next.delete('openCart');
      setSearchParams(next, { replace: true });
    }
  }, [searchParams, setSearchParams]);

  const allCategories: Category[] = Array.isArray(categories) ? categories : [];
  const allProducts: Product[] = Array.isArray(products) ? products : [];
  const activeServiceType: ServiceType = serviceType || 'pickup';
  const mode: FulfillmentMode = fulfillmentMode || 'asap';
  const referenceNow = useMemo(() => now || new Date(), [now]);

  const scheduleSlots = useMemo(
    () => generateScheduleSlots(referenceNow, storeInfo),
    [referenceNow, storeInfo]
  );

  // Schedule 模式下如果当前没有选中合法 slot，自动补选第一个合法 slot
  useEffect(() => {
    if (mode === 'schedule' && !scheduledAt && scheduleSlots.length > 0) {
      setScheduledAt?.(scheduleSlots[0].value);
    }
  }, [mode, scheduledAt, scheduleSlots, setScheduledAt]);

  const lunchProducts = useMemo(() => getLunchSpecialProducts(allProducts), [allProducts]);

  const lunchActive = useMemo(
    () => isLunchWindowActive(mode, lunchProducts, now, scheduledAt, storeInfo),
    [mode, lunchProducts, now, scheduledAt, storeInfo]
  );

  const lunchBannerState = useMemo(
    () => getLunchBannerState(referenceNow, storeInfo),
    [referenceNow, storeInfo]
  );

  const orderedCategories = useMemo(
    () => getOrderedCategories(allCategories, allProducts, lunchActive, storeInfo),
    [allCategories, allProducts, lunchActive, storeInfo]
  );

  const minLunchPriceCents = useMemo(
    () => getMinLunchPriceCents(lunchProducts),
    [lunchProducts]
  );
  const minLunchPriceLabel = minLunchPriceCents !== null ? formatCents(minLunchPriceCents) : null;
  const lunchWindowLabel = formatLunchWindowLabel(storeInfo);
  const lunchWindowHours = formatLunchWindowHours(storeInfo);
  const lunchStartTime = formatLunchStartTime(storeInfo);

  const filteredCategories = useMemo(() => {
    const q = searchQuery.trim();
    if (!q) {
      return orderedCategories;
    }
    return orderedCategories
      .map((entry) => ({
        ...entry,
        defaultCollapsed: false,
        products: entry.products.filter((p) => matchesMenuSearch(p, q)),
      }))
      .filter((entry) => entry.products.length > 0);
  }, [orderedCategories, searchQuery]);

  const featuredProducts = useMemo(() => {
    if (searchQuery.trim()) {
      return [];
    }
    return getFeaturedProducts(allProducts, 6);
  }, [allProducts, searchQuery]);

  const lunchCategoryEntry = useMemo(
    () => orderedCategories.find((entry) => entry.isLunch) || null,
    [orderedCategories]
  );

  // 初始化默认激活分类
  useEffect(() => {
    if (orderedCategories.length === 0) {
      return;
    }
    if (!activeCategoryId || !orderedCategories.some((c) => c.category.id === activeCategoryId)) {
      setActiveCategoryId(orderedCategories[0].category.id);
    }
  }, [orderedCategories, activeCategoryId]);

  // 滚动联动高亮当前分类
  useEffect(() => {
    if (typeof IntersectionObserver === 'undefined' || filteredCategories.length === 0) {
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries
          .filter((entry) => entry.isIntersecting)
          .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
        if (visible.length > 0) {
          const id = Number(visible[0].target.getAttribute('data-category-id'));
          if (!Number.isNaN(id)) {
            setActiveCategoryId(id);
          }
        }
      },
      { rootMargin: '-100px 0px -60% 0px', threshold: 0.05 }
    );

    for (const entry of filteredCategories) {
      const el = sectionRefs.current[entry.category.id];
      if (el) {
        observer.observe(el);
      }
    }
    return () => observer.disconnect();
  }, [filteredCategories]);

  function handleChangeServiceType(nextType: ServiceType) {
    setServiceType?.(nextType);
    toast.success(nextType === 'delivery' ? 'Switched to Delivery' : 'Switched to Pickup');
  }

  function handleChangeFulfillment(nextMode: FulfillmentMode) {
    setFulfillmentMode?.(nextMode);
    if (nextMode === 'schedule') {
      const preferredSlot =
        scheduleSlots.find((s) => s.isLunchSlot) || scheduleSlots[0];
      if (preferredSlot) {
        setScheduledAt?.(preferredSlot.value);
      }
      toast.success('Schedule mode enabled · Choose a time slot');
    } else {
      toast.success(`Switched to ${activeServiceType === 'delivery' ? 'Delivery' : 'Pickup'} ASAP`);
    }
  }

  function handleScheduleNextLunch() {
    const lunchSlot = scheduleSlots.find((s) => s.isLunchSlot) || scheduleSlots[0];
    setFulfillmentMode?.('schedule');
    if (lunchSlot) {
      setScheduledAt?.(lunchSlot.value);
    }
    if (lunchCategoryEntry) {
      setPendingScrollCategoryId(lunchCategoryEntry.category.id);
    }
  }

  // 等待切到 schedule 并把 Lunch Specials 重排到顶部后再滚动
  useEffect(() => {
    if (pendingScrollCategoryId === null) {
      return;
    }
    const targetId = pendingScrollCategoryId;
    setPendingScrollCategoryId(null);
    if (typeof window !== 'undefined' && typeof window.requestAnimationFrame === 'function') {
      window.requestAnimationFrame(() => {
        scrollToCategory(targetId);
      });
    } else {
      scrollToCategory(targetId);
    }
  }, [pendingScrollCategoryId, orderedCategories]);

  function scrollToCategory(categoryId: number) {
    setActiveCategoryId(categoryId);
    const entry = orderedCategories.find((c) => c.category.id === categoryId);
    const el =
      sectionRefs.current[categoryId] ||
      (entry ? document.getElementById(getCategoryAnchorId(entry.category)) : null);
    if (el && typeof el.scrollIntoView === 'function') {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  }

  async function handleQuickAdd(product: Product, scope: VariantDisplayScope = 'default') {
    if (!isDirectAddProduct(product, mode, scheduledAt, scope, storeInfo)) {
      setDetailState({ product, scope });
      return;
    }
    const scoped = getScopedVariants(product, scope);
    const soleVariant = scoped[0] || product.variants.find((v) => v.is_available) || product.variants[0];
    if (!soleVariant) {
      return;
    }
    const fixedMods: CartModifierSelection[] = [];
    for (const group of soleVariant.modifier_groups || []) {
      if (isReadOnlyFixedModifierGroup(group)) {
        const fixedOpt = group.options.find((o) => o.is_available);
        if (fixedOpt) {
          fixedMods.push({ group_id: group.id, option_id: fixedOpt.id });
        }
      }
    }

    setBusyProductId(product.id);
    try {
      await addToCart({
        variant_id: soleVariant.id,
        quantity: 1,
        selected_modifiers: fixedMods,
        special_instructions: '',
      });
      toast.success(`Added ${product.name}`);
    } catch (error: any) {
      toast.error(error?.response?.data?.error || error?.message || 'Failed to add item');
    } finally {
      setBusyProductId(null);
    }
  }

  async function handleStepDirect(cartItem: CartItem, delta: number) {
    setBusyProductId(cartItem.product_id);
    try {
      await updateItem(cartItem.id, cartItem.num + delta);
    } catch (error: any) {
      toast.error(error?.response?.data?.error || 'Failed to update quantity');
    } finally {
      setBusyProductId(null);
    }
  }

  return (
    <div className="mx-auto w-full max-w-[1320px] bg-[var(--bg-canvas)] lg:grid lg:grid-cols-[232px_minmax(0,1fr)_340px] lg:items-start lg:border-x lg:border-[var(--border-warm)]">
      {/* Left: PC Fixed Category Sidebar */}
      <DesktopSidebar
        orderedCategories={orderedCategories}
        activeCategoryId={activeCategoryId}
        searchQuery={searchQuery}
        storeInfo={storeInfo}
        onSearchChange={setSearchQuery}
        onSelectCategory={scrollToCategory}
      />

      {/* Center: Main Menu Stream */}
      <div className="min-w-0 pb-24 lg:pb-12">
        <StoreHeroHeader
          serviceType={activeServiceType}
          fulfillmentMode={mode}
          scheduledAt={scheduledAt || ''}
          scheduleSlots={scheduleSlots}
          storeInfo={storeInfo}
          now={referenceNow}
          onChangeServiceType={handleChangeServiceType}
          onChangeFulfillment={handleChangeFulfillment}
          onChangeScheduledAt={(iso) => setScheduledAt?.(iso)}
        />

        {/* Mobile Search Bar */}
        <div className="bg-[var(--bg-canvas)] px-3.5 pt-2.5 pb-2 lg:hidden">
          <div className="flex items-center gap-2 rounded-full border border-[var(--border-warm)] bg-[var(--bg-surface)] px-3.5 py-2 focus-within:border-[var(--brand-primary)]">
            <i className="fa-solid fa-magnifying-glass text-xs text-[var(--text-muted)]" />
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search dish, code, or keyword..."
              aria-label="Search menu mobile"
              className="w-full bg-transparent text-[13px] text-[var(--text-primary)] outline-none placeholder:text-[var(--text-muted)]"
            />
            {searchQuery && (
              <button
                type="button"
                onClick={() => setSearchQuery('')}
                aria-label="Clear mobile search"
                className="grid h-4.5 w-4.5 shrink-0 place-items-center rounded-full bg-[#E7E5E4] text-[11px] text-[var(--text-primary)]"
              >
                ✕
              </button>
            )}
          </div>
        </div>

        {/* 午市入口三态横幅：工作日午市前引导预约 / 午市强曝光（含倒计时） / 非午市弱提示 */}
        {lunchCategoryEntry && !searchQuery.trim() && (
          <div className="px-3.5 pt-1 pb-1 lg:px-6 lg:pt-3.5">
            {lunchActive ? (
              <button
                type="button"
                onClick={() => scrollToCategory(lunchCategoryEntry.category.id)}
                className="flex w-full items-center justify-between gap-2.5 rounded-[11px] border border-[var(--lunch-border)] bg-[var(--lunch-bg)] px-3.5 py-2.5 text-left text-[var(--lunch-text)] transition hover:bg-[#FEF3C7]"
              >
                <div>
                  <strong className="block text-[13px]">
                    🍱 {lunchCategoryEntry.category.category_name}
                    {minLunchPriceLabel ? ` · ${minLunchPriceLabel}` : ''} ·{' '}
                    {mode === 'schedule'
                      ? 'Scheduled Lunch Unlocked'
                      : lunchBannerState.mode === 'ending_soon' && lunchBannerState.minutesRemaining
                      ? `Ends in ${lunchBannerState.minutesRemaining} min`
                      : lunchWindowHours}
                  </strong>
                  <span className="text-[11.5px] text-[#B45309]">
                    {lunchWindowLabel} · Mix freely with regular menu
                  </span>
                </div>
                <span className="shrink-0 rounded-full bg-[#F59E0B] px-2.5 py-1 text-[11.5px] font-bold text-white">
                  View →
                </span>
              </button>
            ) : lunchBannerState.mode === 'pre_lunch' ? (
              <button
                type="button"
                onClick={handleScheduleNextLunch}
                className="flex w-full items-center justify-between gap-2.5 rounded-[11px] border border-[var(--lunch-border)] bg-[var(--lunch-bg)]/80 px-3.5 py-2.5 text-left text-[var(--lunch-text)] transition hover:bg-[#FEF3C7]"
              >
                <div>
                  <strong className="block text-[13px]">
                    🍱 {lunchCategoryEntry.category.category_name}
                    {minLunchPriceLabel ? ` from ${minLunchPriceLabel}` : ''} · Starts {lunchStartTime}
                  </strong>
                  <span className="text-[11.5px] text-[#B45309]">
                    Pre-order now for a {lunchWindowHours} pickup or delivery slot
                  </span>
                </div>
                <span className="shrink-0 rounded-full bg-[#F59E0B] px-2.5 py-1 text-[11.5px] font-bold text-white">
                  Schedule now →
                </span>
              </button>
            ) : (
              <div className="flex w-full items-center justify-between gap-2.5 rounded-[11px] border border-[var(--border-warm)] bg-[var(--bg-surface)] px-3.5 py-2 text-xs text-[var(--text-secondary)]">
                <span>
                  🍱 {lunchCategoryEntry.category.category_name} · {lunchWindowLabel}
                  {minLunchPriceLabel ? ` (from ${minLunchPriceLabel})` : ''}
                </span>
                <button
                  type="button"
                  onClick={handleScheduleNextLunch}
                  className="shrink-0 font-bold text-[var(--brand-primary)] hover:underline"
                >
                  Schedule lunch →
                </button>
              </div>
            )}
          </div>
        )}

        {/* Featured Items (Only items with real photos; auto-hidden when 0 photos or searching) */}
        <FeaturedCarousel
          products={featuredProducts}
          fulfillmentMode={mode}
          scheduledAt={scheduledAt}
          storeInfo={storeInfo}
          getProductCartQty={(id) => getProductCartQty?.(id) ?? 0}
          onOpenProduct={(p) => setDetailState({ product: p, scope: 'default' })}
          onQuickAdd={(p) => handleQuickAdd(p, 'default')}
        />

        {/* Mobile Sticky Category Bar (Drawer trigger + pills) */}
        <MobileStickyCategoryBar
          orderedCategories={orderedCategories}
          activeCategoryId={activeCategoryId}
          storeInfo={storeInfo}
          onSelectCategory={scrollToCategory}
          onOpenDrawer={() => setDrawerOpen(true)}
        />

        {/* Pure-Typography Categorized Menu */}
        <div className="flex flex-col gap-4 px-3.5 pt-2.5 pb-6 lg:gap-5 lg:px-6 lg:pt-4">
          {filteredCategories.length === 0 ? (
            <div className="rounded-xl border border-[var(--border-warm)] bg-[var(--bg-surface)] px-4 py-12 text-center text-[13.5px] text-[var(--text-muted)]">
              {allProducts.length === 0
                ? 'Loading menu...'
                : `No dishes match "${searchQuery}". Try another dish name, keyword, or item code.`}
            </div>
          ) : (
            filteredCategories.map((entry) => (
              <MenuCategorySection
                key={entry.category.id}
                entry={entry}
                fulfillmentMode={mode}
                scheduledAt={scheduledAt}
                storeInfo={storeInfo}
                busyProductId={busyProductId}
                getProductCartQty={(id) => getProductCartQty?.(id) ?? 0}
                findDirectCartItem={(pid, vid, fixedIds) =>
                  findDirectCartItem?.(pid, vid, fixedIds)
                }
                onOpenDetail={(p, scope) => setDetailState({ product: p, scope })}
                onQuickAdd={handleQuickAdd}
                onStepDirect={handleStepDirect}
                sectionRef={(el) => {
                  sectionRefs.current[entry.category.id] = el;
                }}
              />
            ))
          )}
        </div>
      </div>

      {/* Right: PC Sticky Cart Panel */}
      <MenuCartPanel
        variant="sidebar"
        items={Array.isArray(cartItems) ? cartItems : []}
        subtotalCents={Number(cartSubtotalCents ?? 0)}
        serviceType={activeServiceType}
        fulfillmentMode={mode}
        storeInfo={storeInfo}
        tipCents={Number(tipCents ?? 0)}
        onChangeTipCents={setTipCents}
        quote={quote}
        onUpdateItem={(id, qty) => updateItem(id, qty)}
        onClearCart={() => clearCart?.()}
      />

      {/* Mobile Sticky Bottom Cart Bar */}
      <MobileStickyCartBar
        totalCount={Number(numOfCartItems ?? 0)}
        subtotalCents={Number(cartSubtotalCents ?? 0)}
        onOpenCart={() => setMobileCartOpen(true)}
      />

      {/* Mobile Category Drawer */}
      <CategoryDrawer
        isOpen={drawerOpen}
        orderedCategories={orderedCategories}
        activeCategoryId={activeCategoryId}
        storeInfo={storeInfo}
        onSelectCategory={scrollToCategory}
        onClose={() => setDrawerOpen(false)}
      />

      {/* Mobile Cart Sheet */}
      {mobileCartOpen && (
        <MenuCartPanel
          variant="sheet"
          items={Array.isArray(cartItems) ? cartItems : []}
          subtotalCents={Number(cartSubtotalCents ?? 0)}
          serviceType={activeServiceType}
          fulfillmentMode={mode}
          storeInfo={storeInfo}
          tipCents={Number(tipCents ?? 0)}
          onChangeTipCents={setTipCents}
          quote={quote}
          onUpdateItem={(id, qty) => updateItem(id, qty)}
          onClearCart={() => clearCart?.()}
          onAfterCheckoutClick={() => setMobileCartOpen(false)}
          onCloseSheet={() => setMobileCartOpen(false)}
        />
      )}

      {/* Item Detail Bottom Sheet / Modal */}
      <ItemDetailSheet
        product={detailState?.product || null}
        preferredVariantScope={detailState?.scope || 'default'}
        allProducts={allProducts}
        fulfillmentMode={mode}
        scheduledAt={scheduledAt}
        storeInfo={storeInfo}
        onClose={() => setDetailState(null)}
        onAddToCart={addToCart}
      />
    </div>
  );
}
