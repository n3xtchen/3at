import type { Product } from '../../contexts/ProductContext';
import type { StoreInfoDto } from '../../types/api';
import {
  getDisplayPriceLabel,
  type FulfillmentMode,
} from '../../utils/menuRules';

interface FeaturedCarouselProps {
  products: Product[];
  fulfillmentMode: FulfillmentMode;
  scheduledAt?: string | null;
  storeInfo?: StoreInfoDto | null;
  getProductCartQty: (productId: number) => number;
  onOpenProduct: (product: Product) => void;
  onQuickAdd: (product: Product) => void;
}

export default function FeaturedCarousel({
  products,
  fulfillmentMode,
  scheduledAt,
  storeInfo,
  getProductCartQty,
  onOpenProduct,
  onQuickAdd,
}: FeaturedCarouselProps) {
  if (products.length === 0) {
    return null;
  }

  return (
    <section className="px-3.5 pt-3 pb-1.5 lg:px-6 lg:pt-5 lg:pb-2" aria-label="Featured Items">
      <div className="mb-2.5 flex items-baseline justify-between">
        <h2 className="text-[17px] font-extrabold tracking-tight text-[var(--text-primary)]">
          Featured Items
        </h2>
        <span className="text-[11.5px] font-semibold text-[var(--text-muted)]">
          {products.length} signature {products.length === 1 ? 'photo' : 'photos'}
        </span>
      </div>

      <div className="no-scrollbar flex gap-2.5 overflow-x-auto pb-1.5 lg:grid lg:grid-cols-4 lg:gap-3.5 lg:overflow-visible">
        {products.map((product) => {
          const qty = getProductCartQty(product.id);
          const priceLabel = getDisplayPriceLabel(product, fulfillmentMode, scheduledAt, 'default', storeInfo);

          return (
            <div
              key={product.id}
              role="button"
              tabIndex={0}
              onClick={() => onOpenProduct(product)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  onOpenProduct(product);
                }
              }}
              className="group flex w-[152px] shrink-0 cursor-pointer flex-col overflow-hidden rounded-xl border border-[var(--border-warm)] bg-[var(--bg-surface)] transition hover:-translate-y-0.5 hover:shadow-md lg:w-auto"
            >
              <div className="relative aspect-[4/3] w-full overflow-hidden bg-[#F3EFE9]">
                {product.raw_image_url && (
                  <img
                    src={product.raw_image_url}
                    alt={product.name}
                    loading="lazy"
                    className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
                  />
                )}
                {product.badge && (
                  <span className="absolute top-1.5 left-1.5 rounded-full bg-[#1C1917]/85 px-2 py-0.5 text-[10px] font-bold text-white">
                    {product.badge}
                  </span>
                )}
                <button
                  type="button"
                  aria-label={`Quick add ${product.name}`}
                  onClick={(e) => {
                    e.stopPropagation();
                    onQuickAdd(product);
                  }}
                  className={`absolute right-1.5 bottom-1.5 grid h-[30px] w-[30px] place-items-center rounded-full shadow-md transition ${
                    qty > 0
                      ? 'bg-[var(--brand-primary)] text-xs font-extrabold text-white'
                      : 'bg-white text-lg font-bold text-[var(--text-primary)] hover:bg-[var(--brand-soft)] hover:text-[var(--brand-primary)]'
                  }`}
                >
                  {qty > 0 ? qty : '+'}
                </button>
              </div>

              <div className="flex flex-1 flex-col gap-1 px-2.5 py-2.5">
                <div className="line-clamp-2 text-[13px] font-bold leading-snug text-[var(--text-primary)]">
                  {product.name}
                </div>
                <div className="mt-auto text-[12.5px] font-bold tabular-nums text-[var(--text-secondary)]">
                  {priceLabel}
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}
