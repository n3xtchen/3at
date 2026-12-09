import './App.css';
import { Toaster } from 'react-hot-toast';
import { RouterProvider, createHashRouter } from 'react-router-dom';
import Layout from './components/Layout/Layout';
import Cart from './pages/Cart/Cart';
import Categories from './pages/Categories/Categories';
import Products from './pages/Products/Products';
import ProductDetails from './pages/ProductDetails/ProductDetails';
import Login from './pages/Login/Login';
import Register from './pages/Register/Register';
import Home from './pages/Home/Home';
import { useEffect, useState } from 'react';
import ProtectedRoute from './components/ProtectedRoute/ProtectedRoute';
import { CartContextProvider } from './contexts/CartContext';
import CategoryProducts from './pages/CategoryProducts/CategoryProducts';
import { WishListContextProvider } from './contexts/WishListContext';
import WishList from './pages/WishList/WishList';
import CashOrder from './pages/CashOrder/CashOrder';
import OnlinePay from './pages/OnlinePay/OnlinePay';
import AllOrders from './pages/AllOrders/AllOrders';
import OrderDetails from './pages/OrderDetails/OrderDetails';

import { UserContextProvider } from './contexts/UserContext';
import { ProductContextProvider } from './contexts/ProductContext';
import { authApi } from './api/auth';
import { setUnauthorizedHandler } from './api/client';
import type { SessionUser } from './types/api';

function App() {
  const [userData, setUserData] = useState<SessionUser | null>(null)
  const [authChecked, setAuthChecked] = useState(false);
  const [hash, setHash] = useState<string | null>(null);

  function changeHref(value: string){
    setHash(value)
  }

  let routers = createHashRouter([
    {path:"" , element:<Layout hash = {hash} userData = {userData} deleteUserData = {deleteUserData}/> , children:[
      {index:true , element: <Home  changeHref={changeHref}/>},
      {path:"login" , element:<Login changeHref={changeHref} saveUserData = {saveUserData}/>},
      {path:"register" , element:< Register changeHref={changeHref}/>},

      {path:"cart" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><Cart changeHref={changeHref}/></ProtectedRoute>},
      {path:"categories" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><Categories changeHref={changeHref}/></ProtectedRoute>},
      {path:"products" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><Products changeHref={changeHref}/></ProtectedRoute>},

      {path:"allorders" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><AllOrders changeHref={changeHref}/></ProtectedRoute>},
      {path:"productDetails/:id" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><ProductDetails/></ProtectedRoute>},
      {path:"categoryproducts/:id" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><CategoryProducts/></ProtectedRoute>},
      {path:"orderdetails/:id" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><OrderDetails/></ProtectedRoute>},
      {path:"wishlist" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><WishList changeHref={changeHref}/></ProtectedRoute>},
      {path:"onlinepay" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><OnlinePay/></ProtectedRoute>},
      {path:"cashorder" , element:<ProtectedRoute isAuthenticated={Boolean(userData)} isChecking={!authChecked}><CashOrder/></ProtectedRoute>},
    ]}
  ])

  function saveUserData(user: SessionUser){
    setUserData(user);
    setAuthChecked(true);
  }

  useEffect(() => {
    const clearSession = () => {
      setUserData(null);
      setAuthChecked(true);
    };
    setUnauthorizedHandler(clearSession);
    authApi.me()
      .then(({ data }) => setUserData(data))
      .catch(() => setUserData(null))
      .finally(() => setAuthChecked(true));

    return () => setUnauthorizedHandler(null);
  },[])

  async function deleteUserData(callBackend = true){
    if (callBackend) {
      await authApi.logout().catch(() => undefined);
    }
    setUserData(null);
    setAuthChecked(true);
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
