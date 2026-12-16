import type { StoreInfoDto } from '../../types/api';
import type { OrderedCategory } from '../../utils/menuRules';
import { formatLunchWindowShort } from '../../utils/schedule';

interface CategoryDrawerProps {
  isOpen: boolean;
  orderedCategories: OrderedCategory[];
  activeCategoryId: number | null;
  storeInfo?: StoreInfoDto | null;
  onSelectCategory: (categoryId: number) => void;
  onClose: () => void;
}

export default function CategoryDrawer({
  isOpen,
  orderedCategories,
  activeCategoryId,
  storeInfo,
  onSelectCategory,
  onClose,
}: CategoryDrawerProps) {
  if (!isOpen) {
    return null;
  }
  const lunchShort = formatLunchWindowShort(storeInfo);

  return (
    <div
      className="fixed inset-0 z-50 flex items-end bg-[#1C1917]/50 backdrop-blur-[1px] lg:hidden"
      role="dialog"
      aria-modal="true"
      aria-label="Menu Categories"
      onClick={(e) => {
        if (e.target === e.currentTarget) {
          onClose();
        }
      }}
    >
      <div className="flex max-h-[82vh] w-full flex-col overflow-hidden rounded-t-[22px] bg-[var(--bg-surface)] shadow-2xl">
        <div className="flex items-start justify-between border-b border-[var(--border-warm)] px-4.5 py-4">
          <div>
            <h3 className="text-[17px] font-extrabold text-[var(--text-primary)]">
              Menu Categories
            </h3>
            <p className="mt-0.5 text-xs text-[var(--text-muted)]">
              Jump directly to any section
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close categories"
            className="grid h-8 w-8 place-items-center rounded-full bg-[#F5F5F4] text-sm font-bold text-[var(--text-primary)]"
          >
            ✕
          </button>
        </div>

        <div className="flex-1 overflow-y-auto">
          {orderedCategories.map((entry, idx) => {
            const isActive = activeCategoryId === entry.category.id;
            const prevGroup = idx > 0 ? orderedCategories[idx - 1].groupKey : null;
            const showGroupHeader = entry.groupKey !== prevGroup;
            return (
              <div key={entry.category.id}>
                {showGroupHeader && (
                  <div className="bg-[var(--bg-canvas)] px-4.5 py-1.5 text-[10.5px] font-bold tracking-wider text-[var(--text-muted)] uppercase">
                    {entry.groupLabel}
                  </div>
                )}
                <button
                  type="button"
                  onClick={() => {
                    onSelectCategory(entry.category.id);
                    onClose();
                  }}
                  className={`flex w-full items-center justify-between border-b border-[var(--border-divider)] px-4.5 py-3.5 text-left transition hover:bg-[var(--bg-canvas)] ${
                    entry.disabled ? 'opacity-55' : ''
                  } ${isActive ? 'bg-[var(--brand-soft)] text-[var(--brand-primary)]' : 'text-[var(--text-primary)]'}`}
                >
                  <span className="text-sm font-bold">{entry.category.category_name}</span>
                  <span className="text-xs font-semibold text-[var(--text-muted)]">
                    {entry.disabled ? `Available ${lunchShort}` : `${entry.products.length} items`}
                  </span>
                </button>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
