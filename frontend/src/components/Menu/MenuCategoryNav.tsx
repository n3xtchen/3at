import { useEffect, useRef } from 'react';
import type { StoreInfoDto } from '../../types/api';
import type { OrderedCategory } from '../../utils/menuRules';
import { formatLunchWindowShort } from '../../utils/schedule';

interface DesktopSidebarProps {
  orderedCategories: OrderedCategory[];
  activeCategoryId: number | null;
  searchQuery: string;
  storeInfo?: StoreInfoDto | null;
  onSearchChange: (value: string) => void;
  onSelectCategory: (categoryId: number) => void;
}

export function DesktopSidebar({
  orderedCategories,
  activeCategoryId,
  searchQuery,
  storeInfo,
  onSearchChange,
  onSelectCategory,
}: DesktopSidebarProps) {
  const storeName = storeInfo?.name?.trim() || 'Online Ordering';
  const storeAddress = storeInfo?.address?.trim() || '';
  const lunchShort = formatLunchWindowShort(storeInfo);

  return (
    <aside
      aria-label="Menu categories sidebar"
      className="sticky top-[57px] hidden h-[calc(100vh-57px)] flex-col overflow-y-auto border-r border-[var(--border-warm)] bg-[var(--bg-surface)] px-3.5 py-4 lg:flex"
    >
      <div className="mb-3 px-1.5">
        <div className="text-[15px] font-extrabold tracking-tight text-[var(--text-primary)]">
          {storeName}
        </div>
        {storeAddress && (
          <div className="mt-0.5 text-[11.5px] font-medium text-[var(--text-muted)]">
            {storeAddress}
          </div>
        )}
      </div>

      {/* Desktop Search Box */}
      <div className="flex items-center gap-2 rounded-full border border-[var(--border-warm)] bg-[var(--bg-canvas)] px-3 py-2 focus-within:border-[var(--brand-primary)] focus-within:bg-white">
        <i className="fa-solid fa-magnifying-glass text-xs text-[var(--text-muted)]" />
        <input
          type="text"
          value={searchQuery}
          onChange={(e) => onSearchChange(e.target.value)}
          placeholder="Search dish or code..."
          aria-label="Search menu"
          className="w-full bg-transparent text-[13px] text-[var(--text-primary)] outline-none placeholder:text-[var(--text-muted)]"
        />
        {searchQuery && (
          <button
            type="button"
            onClick={() => onSearchChange('')}
            aria-label="Clear search"
            className="grid h-4 w-4 shrink-0 place-items-center rounded-full bg-[#E7E5E4] text-[10px] text-[var(--text-primary)]"
          >
            ✕
          </button>
        )}
      </div>

      {/* Vertical Category List with Lightweight IA Group Headers */}
      <nav className="mt-3 flex flex-col gap-0.5" aria-label="Category directory">
        {orderedCategories.map((entry, idx) => {
          const isActive = activeCategoryId === entry.category.id;
          const prevGroup = idx > 0 ? orderedCategories[idx - 1].groupKey : null;
          const showGroupHeader = entry.groupKey !== prevGroup;

          return (
            <div key={entry.category.id}>
              {showGroupHeader && (
                <div className="mt-2.5 mb-1 px-2.5 text-[10.5px] font-bold tracking-wider text-[var(--text-muted)] uppercase first:mt-0">
                  {entry.groupLabel}
                </div>
              )}
              <button
                type="button"
                onClick={() => onSelectCategory(entry.category.id)}
                className={`flex w-full items-center justify-between rounded-[9px] px-2.5 py-2 text-left text-[13px] font-semibold transition ${
                  isActive
                    ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)]'
                    : 'text-[var(--text-secondary)] hover:bg-[var(--bg-canvas)] hover:text-[var(--text-primary)]'
                } ${entry.disabled ? 'opacity-55' : ''}`}
              >
                <span className="truncate pr-2">{entry.category.category_name}</span>
                <span
                  className={`shrink-0 text-[11px] font-semibold tabular-nums ${
                    isActive ? 'text-[var(--brand-primary)]' : 'text-[var(--text-muted)]'
                  }`}
                >
                  {entry.disabled ? lunchShort : entry.products.length}
                </span>
              </button>
            </div>
          );
        })}
      </nav>
    </aside>
  );
}

interface MobileStickyCategoryBarProps {
  orderedCategories: OrderedCategory[];
  activeCategoryId: number | null;
  storeInfo?: StoreInfoDto | null;
  onSelectCategory: (categoryId: number) => void;
  onOpenDrawer: () => void;
}

export function MobileStickyCategoryBar({
  orderedCategories,
  activeCategoryId,
  storeInfo,
  onSelectCategory,
  onOpenDrawer,
}: MobileStickyCategoryBarProps) {
  const pillRefs = useRef<Record<number, HTMLButtonElement | null>>({});
  const lunchShort = formatLunchWindowShort(storeInfo);

  useEffect(() => {
    if (activeCategoryId && pillRefs.current[activeCategoryId]) {
      const btn = pillRefs.current[activeCategoryId];
      if (btn && typeof btn.scrollIntoView === 'function') {
        btn.scrollIntoView({ behavior: 'smooth', inline: 'center', block: 'nearest' });
      }
    }
  }, [activeCategoryId]);

  if (orderedCategories.length === 0) {
    return null;
  }

  return (
    <div className="sticky top-[57px] z-20 flex items-center gap-2 border-y border-[var(--border-warm)] bg-[#FAF8F5]/95 px-3 py-2 backdrop-blur-md lg:hidden">
      <button
        type="button"
        onClick={onOpenDrawer}
        aria-label="Open all categories"
        title="All Categories"
        className="grid h-[34px] w-[34px] shrink-0 place-items-center rounded-[9px] border border-[var(--border-warm)] bg-[var(--bg-surface)] text-[15px] text-[var(--text-primary)]"
      >
        ☰
      </button>

      <div className="no-scrollbar flex flex-1 gap-1.5 overflow-x-auto">
        {orderedCategories.map((entry) => {
          const isActive = activeCategoryId === entry.category.id;
          return (
            <button
              key={entry.category.id}
              ref={(el) => {
                pillRefs.current[entry.category.id] = el;
              }}
              type="button"
              onClick={() => onSelectCategory(entry.category.id)}
              className={`shrink-0 rounded-full border px-3 py-1.5 text-xs font-bold transition ${
                isActive
                  ? 'border-[var(--text-primary)] bg-[var(--text-primary)] text-white'
                  : 'border-[var(--border-warm)] bg-[var(--bg-surface)] text-[var(--text-secondary)]'
              } ${entry.disabled ? 'opacity-55' : ''}`}
            >
              {entry.category.category_name}
              {entry.disabled ? ` (${lunchShort})` : ''}
            </button>
          );
        })}
      </div>
    </div>
  );
}
