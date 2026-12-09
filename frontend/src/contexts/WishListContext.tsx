import { createContext, ReactNode, useEffect, useState } from "react";
import { favoritesApi } from "../api/favorites";
import type { SessionUser } from "../types/api";

export interface FavoriteItem {
  id: number;
  favorite_id?: number;
  product_id: number;
  boss_id: number;
  name: string;
  title: string;
  description?: string;
  price: number;
  img_path: string;
  category_id: number;
  category?: {
    id: number;
    category_name: string;
  };
}

export const wishlistContext = createContext<any>({});
function normalizeFavorite(item: any): FavoriteItem {
  return {
    id: Number(item.id ?? item.product_id),
    favorite_id: item.favorite_id ? Number(item.favorite_id) : undefined,
    product_id: Number(item.product_id ?? item.id),
    boss_id: Number(item.boss_id ?? 0),
    name: item.name ?? item.title ?? "",
    title: item.title ?? item.name ?? "",
    description: item.description,
    price: Number(item.price ?? 0),
    img_path: item.img_path ?? item.image_url ?? "",
    category_id: Number(item.category_id ?? item.category?.id ?? 0),
    category: item.category,
  };
}

export function WishListContextProvider({ children, userData }: { children: ReactNode; userData: SessionUser | null }) {
  const [wishItems, setWishItems] = useState<FavoriteItem[]>([]);
  const [numOfWishListItems, setNumOfWishListItems] = useState(0);
  const [likedProducts, setLikedProducts] = useState<number[]>([]);

  async function getLoggedUserWishList() {
    if (!userData || userData.is_guest) {
      setWishItems([]);
      setLikedProducts([]);
      setNumOfWishListItems(0);
      return null;
    }

    const response = await favoritesApi.list();
    const payload = response.data;
    const rawItems = Array.isArray(payload)
      ? payload
      : payload?.items ?? payload?.data?.items ?? payload?.data?.item ?? [];
    const items = rawItems.map(normalizeFavorite);
    setWishItems(items);
    setNumOfWishListItems(Number(payload?.total ?? payload?.data?.total ?? items.length));
    setLikedProducts(items.map((item: FavoriteItem) => item.product_id));
    return response;
  }

  async function addToWishList(product_id: number) {
    if (!userData || userData.is_guest) {
      throw new Error("Please log in with a registered account to use wishlist");
    }
    const response = await favoritesApi.add(product_id);
    setLikedProducts((ids) => ids.includes(product_id) ? ids : ids.concat(product_id));
    await getLoggedUserWishList();
    return response;
  }

  async function deleteFromWishList(product_id: number) {
    if (!userData || userData.is_guest) {
      throw new Error("Please log in with a registered account to use wishlist");
    }
    const response = await favoritesApi.remove(product_id);
    setLikedProducts((ids) => ids.filter((id) => id !== product_id));
    await getLoggedUserWishList();
    return response;
  }

  useEffect(() => {
    if (!userData || userData.is_guest) {
      setWishItems([]);
      setLikedProducts([]);
      setNumOfWishListItems(0);
      return;
    }
    getLoggedUserWishList().catch(() => undefined);
  }, [userData]);

  return <wishlistContext.Provider value={{
    getLoggedUserWishList,
    wishItems, setWishItems,
    likedProducts, setLikedProducts,
    addToWishList, deleteFromWishList,
    numOfWishListItems, setNumOfWishListItems,
  }}>
    {children}
  </wishlistContext.Provider>;
}
