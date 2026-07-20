import axios from "axios";
import { createContext, ReactNode, useEffect, useState } from "react";

export interface CartItem {
  id: number,
  name: string,
  title: string,
  img_path: string,
  price: number,
  num: number,
  boss_id?: number,
  product_id?: number
}

export const cartContext = createContext<any>({});

export function CartContextProvider({ children }: { children: ReactNode }){
 
  const [url, setUrl] = useState(window.location.origin) ;
  const [numOfCartItems, setNumOfCartItems] = useState(0) ;
  const [cartItems, setCartItems] = useState<CartItem[]>([]);
  const [cartId, setCartId] = useState<number | null>(null);
  
  let headers = {
    access_token: localStorage.getItem("access_token"),
    refresh_token: localStorage.getItem("refresh_token"),
  }

  async function addToCart(bossId: number, productId: number, num: number) {
    const response = await axios.post(`/api/v1/carts/create` , {
      "product_id": productId,
			"boss_id": bossId,
			num
    }, {
      headers
    })

    // todo: 避免全量请求，使用追加和更新的方式修改 CartItems
    await getLoggedUserCart()

    return response
  }
  
  async function getLoggedUserCart() {
    return  axios.get(`/api/v1/carts/list`, {
      headers
    }).then((response) => {
      const payload = response.data;
      const items = Array.isArray(payload) ? payload : (payload?.data?.item ?? []);

      setCartItems(items);
      setNumOfCartItems(payload?.data?.total ?? items.length);
      setCartId(payload?.data?.cart_id ?? payload?.data?.id ?? null);
      return response;
    })
    .catch((error) => { throw error; });
  }
  
  async function deleteItem(id: number) {
    return axios.post(`/api/v1/carts/delete`, {
      id
    },{
      headers
    }).then((response)=> {
      setCartItems(cartItems.filter((item: CartItem) => item.id != id))
      setNumOfCartItems((count) => Math.max(0, count - 1));
      return response;
    })
    .catch((error) => { throw error; });
  }
  
  async function updateItem(id, num) {
    return axios.post(`/api/v1/carts/update`, {
      id,
      num
    },{
      headers
    }).then((response)=>response)
    .catch((error) => { throw error; });
  }
  
  async function payOnline() {
    throw new Error('gin-3at 尚未提供在线支付接口');
  }

  async function cashOrder(shippingAddress: { details: string; phone: string; city: string }) {
    const orderItems = cartItems.map((item) => ({
      product_id: item.product_id ?? item.id,
      quantity: item.num,
      price: item.price,
    }));
    const amount = orderItems.reduce((total, item) => total + item.price * item.quantity, 0);

    return axios.post('/api/v1/orders', {
      amount,
      address: {
        name: localStorage.getItem('user_name') || 'Guest',
        phone: shippingAddress.phone,
        address: `${shippingAddress.details}, ${shippingAddress.city}`,
      },
      order_items: orderItems,
    }, { headers });
  }

  async function getUserOrders() {
    return axios.get('/api/v1/orders', { withCredentials: true });
  }

  useEffect(()=>{
    getLoggedUserCart()
  },[])
  
  return <cartContext.Provider value={{
    cartItems, setCartItems, numOfCartItems, setNumOfCartItems,
    addToCart, getLoggedUserCart, deleteItem, updateItem, 
    payOnline, cashOrder, getUserOrders, cartId, url}}>
  {children}
  </cartContext.Provider>
}
