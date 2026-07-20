import axios from "axios";
import { createContext, ReactNode, useState } from "react";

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
    1: "https://images.unsplash.com/photo-1498049794561-7780e7231661?w=300", // Electronics
    2: "https://images.unsplash.com/photo-1544947950-fa07a98d237f?w=300", // Books
    3: "https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?w=300", // Smartphones
  };

  const mapProduct = (p: any): Product => ({
    id: p.product_id,
    boss_id: p.boss_id ?? 0,
    name: p.product_name,
    title: p.product_name,
    description: p.product_desc,
    price: p.product_price,
    img_path: p.product_image,
    ratingsAverage: 4.5,
    category_id: p.product_category_id,
    category: {
      id: p.product_category_id,
      category_name: p.product_category_name,
      name: p.product_category_name
    }
  });

  async function getCategories() {
    axios.get(`/api/v1/category/list`).then(({data}) => {
      const mapped = (data || []).map((c: any) => ({
        id: c.category_id,
        category_name: c.name,
        name: c.name,
        img_path: categoryImages[c.category_id] || "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=300",
        description: c.description
      }));
      setCategories(mapped);
    }).catch(err => console.error(err));
  }

  async function getCategoryProducts(id: number){
    try {
      let {data} = await axios.get(`/api/v1/product/list?category_id=${id}`);
      const mapped = (data || []).map(mapProduct);
      setCategoryProducts(mapped.filter((product: Product) => product.category_id === Number(id)));
    } catch(err) {
      console.error(err);
    }
  }

  function getProducts() {
    axios.get(`/api/v1/product/list`).then(({data})=>{
      const mapped = (data || []).map(mapProduct);
      setProducts(mapped);
    }).catch(err => console.error(err));
  }

  function getProductDetails(id: string){
    axios.get(`/api/v1/products/${id}`).then(({data})=>{
      const product = mapProduct(data);
      product.images = [data.product_image];
      setProductInfo(product);
    }).catch(err => console.error(err));
  }

  return <productContext.Provider value={{
    categories, getCategories, categoryProducts, getCategoryProducts,
    productInfo, setProductInfo, products, setProducts, getProducts, getProductDetails}}>
    {children}
  </productContext.Provider>
}
