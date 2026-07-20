import './App.css';
import { Toaster } from 'react-hot-toast';
import axios from 'axios';
import { RouterProvider, createHashRouter } from 'react-router-dom';
import Layout from './Components/Layout/Layout';
import Cart from './Components/Cart/Cart';
import Categories from './Components/Categories/Categories';
import Products from './Components/Products/Products';
import ProductDetails from './Components/ProductDetails/ProductDetails';
import Login from './Components/Login/Login';
import Register from './Components/Register/Register';
import Home from './Components/Home/Home';
import { useEffect, useState } from 'react';
import ProtectedRoute from './Components/ProtectedRoute/ProtectedRoute';
import { CartContextProvider } from './Context/CartContext/CartContext';
import CategoryProducts from './Components/CategoryProducts/CategoryProducts';
import { WishListContextProvider } from './Context/WishListContext/WishListContext';
import WishList from './Components/WishList/WishList';
import CashOrder from './Components/CashOrder/CashOrder';
import OnlinePay from './Components/OnlinePay/OnlinePay';
import AllOrders from './Components/AllOrders/AllOrders';
import OrderDetails from './Components/OrderDetails/OrderDetails';

import { UserContextProvider } from './Context/UserContext/UserContext';
import { ProductContextProvider } from './Context/ProductContext/ProductContext';

function App() {
  const [userData, setUserData] = useState<string | null>(null)
  const [hash, setHash] = useState<string | null>(null);

  function changeHref(value: string){
    setHash(value)
  }

  let routers = createHashRouter([
    {path:"" , element:<Layout hash = {hash} userData = {userData} deleteUserData = {deleteUserData}/> , children:[
      {index:true , element: <Home  changeHref={changeHref}/>},
      {path:"login" , element:<Login changeHref={changeHref} saveUserData = {saveUserData}/>},
      {path:"register" , element:< Register changeHref={changeHref}/>},

      {path:"cart" , element:<ProtectedRoute ><Cart  changeHref={changeHref}/> </ProtectedRoute>},
      {path:"categories" , element:<ProtectedRoute  ><Categories  changeHref={changeHref}/> </ProtectedRoute>},
      {path:"products" , element:<ProtectedRoute><Products changeHref={changeHref} /></ProtectedRoute>},

      {path:"allorders" , element:<ProtectedRoute ><AllOrders changeHref = {changeHref}/> </ProtectedRoute>},
      {path:"productDetails/:id" , element:<ProtectedRoute><ProductDetails/> </ProtectedRoute>},
      {path:"categoryproducts/:id" , element:<ProtectedRoute><CategoryProducts/> </ProtectedRoute>},
      {path:"orderdetails/:index" , element:<ProtectedRoute><OrderDetails/> </ProtectedRoute>},
      {path:"wishlist" , element:<ProtectedRoute><WishList  changeHref={changeHref}/></ProtectedRoute>},
      {path:"onlinepay" , element:<ProtectedRoute><OnlinePay/></ProtectedRoute>},
      {path:"cashorder" , element:<ProtectedRoute><CashOrder/></ProtectedRoute>},
    ]}
  ])

  function saveUserData(){
    const userId = localStorage.getItem("id")
    setUserData(userId);
  }

  useEffect(() => {
    if (!localStorage.getItem('access_token')) {
      return;
    }

    axios.get('/api/v1/users/me', { withCredentials: true })
      .then(({ data }) => {
        localStorage.setItem('id', String(data.id));
        localStorage.setItem('user_name', data.username);
        localStorage.setItem('email', data.email);
        saveUserData();
      })
      .catch(() => {
        deleteUserData(false);
      });
  },[])

  function deleteUserData(callBackend = true){
    if (callBackend) {
      axios.get('/api/v1/users/logout', { withCredentials: true }).catch(() => undefined);
    }
    setUserData(null);
    localStorage.removeItem('id');
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
  }
 
  return <>
    <UserContextProvider>
      <ProductContextProvider>
        <CartContextProvider userData={userData}>
          <WishListContextProvider userData={userData}>
            <Toaster/>
            <RouterProvider router={routers} />
          </WishListContextProvider>
        </CartContextProvider>
      </ProductContextProvider>
    </UserContextProvider>
  </> 
}

export default App;
