import { createContext, ReactNode, useState } from "react";
import { productsApi } from "../api/products";
import { DEFAULT_IMAGE_FALLBACK, resolveDemoImageSrc } from "../utils/imageFallback";

export const productContext = createContext<any>({});

export interface Category {
  id: number,
  category_name: string,
  name?: string,
  img_path?: string,
  description?: string
}

export interface Product {
  id: number,
  boss_id: number,
  category_id: number,
  category: Category,
  name: string,
  title: string,
  price: number,
  img_path: string,
  ratingsAverage: number,
  description?: string,
  images?: string[]
}

export function ProductContextProvider({ children }: { children: ReactNode }) {

  const [categories, setCategories] = useState<Category[]>([]);
  const [categoryProducts, setCategoryProducts] = useState<Product[] | null>(null);
  const [products, setProducts] = useState<Product[]>([])
  const [productInfo, setProductInfo] = useState<Product | null>(null);

  const categoryImages: Record<number, string> = {
    1: "/images/demo/category-salads.svg", // Fresh Salads
    2: "/images/demo/category-bakery.svg", // Artisan Bakery
    3: "/images/demo/category-beverages.svg", // Craft Beverages
    4: "/images/demo/category-meals.svg", // Hot Meals
  };

  const mapProduct = (p: any): Product => ({
    id: p.product_id,
    boss_id: p.boss_id ?? 0,
    name: p.product_name,
    title: p.product_name,
    description: p.product_desc,
    price: p.product_price,
    img_path: resolveDemoImageSrc(p.product_image),
    ratingsAverage: 4.5,
    category_id: p.product_category_id,
    category: {
      id: p.product_category_id,
      category_name: p.product_category_name,
      name: p.product_category_name
    }
  });

  async function getCategories() {
    productsApi.listCategories().then(({data}) => {
      const mapped = (data || []).map((c: any) => ({
        id: c.category_id,
        category_name: c.name,
        name: c.name,
        img_path: categoryImages[c.category_id] || DEFAULT_IMAGE_FALLBACK,
        description: c.description
      }));
      setCategories(mapped);
    }).catch(err => console.error(err));
  }

  async function getCategoryProducts(id: number){
    try {
      let {data} = await productsApi.listProducts(id);
      const mapped = (data || []).map(mapProduct);
      setCategoryProducts(mapped.filter((product: Product) => product.category_id === Number(id)));
    } catch(err) {
      console.error(err);
    }
  }

  function getProducts() {
    productsApi.listProducts().then(({data})=>{
      const mapped = (data || []).map(mapProduct);
      setProducts(mapped);
    }).catch(err => console.error(err));
  }

  function getProductDetails(id: string){
    productsApi.getProduct(id).then(({data})=>{
      const product = mapProduct(data);
      product.images = [resolveDemoImageSrc(data.product_image)];
      setProductInfo(product);
    }).catch(err => console.error(err));
  }

  return <productContext.Provider value={{
    categories, getCategories, categoryProducts, getCategoryProducts,
    productInfo, setProductInfo, products, setProducts, getProducts, getProductDetails}}>
    {children}
  </productContext.Provider>
}
