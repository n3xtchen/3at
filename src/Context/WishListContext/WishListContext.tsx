import axios from "axios";
import { createContext, ReactNode, useEffect, useState } from "react";

export const wishlistContext = createContext<any>({});

export function WishListContextProvider({ children }: { children: ReactNode }){

    const [wishItems, setWishItems] = useState<any[]>([]);
    const [numOfWishListItems, setNumOfWishListItems] = useState(0);
    const [likedProducts, setLikedProducts] = useState<number[]>([]);

    let headers = {
      access_token: localStorage.getItem("access_token"),
      refresh_token: localStorage.getItem("refresh_token"),
    }

    async function getLoggedUserWishList(){
       return axios.get(`/api/v1/favorites/list` ,{
            headers
        }).then((response)=> {
          const payload = response.data;
          const items = Array.isArray(payload) ? payload : (payload?.data?.item ?? []);

          setWishItems(items);
          setNumOfWishListItems(payload?.data?.total ?? items.length);
          setLikedProducts(items.map((item: any) => item.product_id));
          return response;
        })
        .catch((error) => { throw error; });
    }

    async function addToWishList(product_id: number, boss_id: number) {
      return  await axios.post(`/api/v1/favorites/create`, {
        product_id,
        boss_id
      },{
        headers
      }).then((response)=> {
        setLikedProducts((ids) => ids.concat(product_id));
        return response
      })
      .catch((error) => { throw error; });
    }

    function deleteFromWishList(product_id: number){

      const product = wishItems.find((item) => item.product_id === product_id);
      if (!product) return Promise.resolve(null);
      const id = product.id;

      return axios.post(`/api/v1/favorites/delete`, {
        id
      }, {
        headers
      }).then((response)=> {
        setLikedProducts((ids) => ids.filter((id) => id !== product_id));
        return response
      })
      .catch((error) => { throw error; });
    }

    useEffect(()=>{
      getLoggedUserWishList()
    },[])

    return <wishlistContext.Provider value={{
      getLoggedUserWishList,
      wishItems, setWishItems,
      likedProducts, setLikedProducts,
      addToWishList, deleteFromWishList, 
      numOfWishListItems, setNumOfWishListItems}}>
      {children}
    </wishlistContext.Provider>
 }
