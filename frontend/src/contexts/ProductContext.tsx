import { createContext, ReactNode, useState } from "react";
import { productsApi } from "../api/products";
import type { ProductDto, ProductVariantDto, TranslationsMap } from "../types/api";
import { DEFAULT_IMAGE_FALLBACK, resolveDemoImageSrc } from "../utils/imageFallback";

export const productContext = createContext<any>({});

export interface Category {
  id: number;
  slug?: string;
  category_name: string;
  name?: string;
  img_path?: string;
  description?: string;
  translations?: TranslationsMap;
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
  is_spicy: boolean;
  is_available: boolean;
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
    is_spicy: Boolean(p.is_spicy),
    is_available: p.is_available !== false,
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

  return (
    <productContext.Provider
      value={{
        categories,
        getCategories,
        categoryProducts,
        getCategoryProducts,
        productInfo,
        setProductInfo,
        products,
        setProducts,
        getProducts,
        getProductDetails,
      }}
    >
      {children}
    </productContext.Provider>
  );
}
