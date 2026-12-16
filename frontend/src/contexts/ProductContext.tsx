import { createContext, ReactNode, useMemo, useState } from "react";
import { productsApi } from "../api/products";
import type { ProductDto, ProductVariantDto, TranslationsMap } from "../types/api";
import { DEFAULT_IMAGE_FALLBACK, resolveDemoImageSrc, resolveRealImageSrc } from "../utils/imageFallback";

export const productContext = createContext<any>({});

export interface Category {
  id: number;
  slug?: string;
  category_name: string;
  name?: string;
  img_path?: string;
  description?: string;
  translations?: TranslationsMap;
  section_group?: string;
  sort_order?: number;
}

export interface Product {
  id: number;
  item_code: string;
  category_id: number;
  category: Category;
  name: string;
  title: string;
  default_price_cents: number;
  img_path: string;
  raw_image_url: string | null;
  is_featured: boolean;
  badge?: string;
  is_upsell?: boolean;
  is_spicy: boolean;
  is_available: boolean;
  sort_order: number;
  ratingsAverage: number;
  description?: string;
  translations?: TranslationsMap;
  variants: ProductVariantDto[];
  images?: string[];
}

export function ProductContextProvider({ children }: { children: ReactNode }) {
  const [categories, setCategories] = useState<Category[]>([]);
  const [categoryProducts, setCategoryProducts] = useState<Product[] | null>(null);
  const [products, setProducts] = useState<Product[]>([]);
  const [productInfo, setProductInfo] = useState<Product | null>(null);

  const mapProduct = (p: ProductDto): Product => ({
    id: p.product_id,
    item_code: p.item_code || "",
    name: p.product_name,
    title: p.product_name,
    description: p.product_desc,
    translations: p.translations,
    default_price_cents: Number(p.default_price_cents ?? 0),
    img_path: resolveDemoImageSrc(p.product_image),
    raw_image_url: resolveRealImageSrc(p.product_image),
    is_featured: Boolean(p.is_featured),
    badge: p.badge?.trim() || undefined,
    is_upsell: Boolean(p.is_upsell),
    is_spicy: Boolean(p.is_spicy),
    is_available: p.is_available !== false,
    sort_order: Number(p.sort_order ?? 0),
    ratingsAverage: 4.8,
    category_id: p.product_category_id,
    category: {
      id: p.product_category_id,
      category_name: p.product_category_name,
      name: p.product_category_name,
    },
    variants: Array.isArray(p.variants) ? p.variants : [],
  });

  async function getCategories() {
    productsApi
      .listCategories()
      .then(({ data }) => {
        const mapped = (data || []).map((c) => ({
          id: c.category_id,
          slug: c.slug,
          category_name: c.name,
          name: c.name,
          img_path: DEFAULT_IMAGE_FALLBACK,
          description: c.description,
          translations: c.translations,
          section_group: c.section_group?.trim() || undefined,
          sort_order: Number(c.sort_order ?? 0),
        }));
        setCategories(mapped);
      })
      .catch((err) => console.error(err));
  }

  async function getCategoryProducts(id: number) {
    try {
      const { data } = await productsApi.listProducts(id);
      const mapped = (data || []).map(mapProduct);
      setCategoryProducts(mapped.filter((product: Product) => product.category_id === Number(id)));
    } catch (err) {
      console.error(err);
    }
  }

  function getProducts() {
    productsApi
      .listProducts()
      .then(({ data }) => {
        const mapped = (data || []).map(mapProduct);
        setProducts(mapped);
      })
      .catch((err) => console.error(err));
  }

  function getProductDetails(id: string) {
    productsApi
      .getProduct(id)
      .then(({ data }) => {
        const product = mapProduct(data);
        product.images = [resolveDemoImageSrc(data.product_image)];
        setProductInfo(product);
      })
      .catch((err) => console.error(err));
  }

  const enrichedProducts = useMemo(() => {
    if (!categories || categories.length === 0) {
      return products;
    }
    const byId = new Map(categories.map((c) => [c.id, c]));
    return products.map((product) => {
      const cat = byId.get(product.category_id);
      if (!cat) {
        return product;
      }
      return {
        ...product,
        category: {
          ...product.category,
          slug: cat.slug ?? product.category?.slug,
          section_group: cat.section_group ?? product.category?.section_group,
        },
      };
    });
  }, [products, categories]);

  return (
    <productContext.Provider
      value={{
        categories,
        getCategories,
        categoryProducts,
        getCategoryProducts,
        productInfo,
        setProductInfo,
        products: enrichedProducts,
        setProducts,
        getProducts,
        getProductDetails,
      }}
    >
      {children}
    </productContext.Provider>
  );
}
