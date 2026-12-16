import './App.css';
import { Toaster } from 'react-hot-toast';
import { HashRouter, Navigate, Route, Routes } from 'react-router-dom';
import Layout from './components/Layout/Layout';
import ProductDetails from './pages/ProductDetails/ProductDetails';
import Login from './pages/Login/Login';
import Register from './pages/Register/Register';
import Home from './pages/Home/Home';
import { useCallback, useEffect, useState } from 'react';
import ProtectedRoute from './components/ProtectedRoute/ProtectedRoute';
import { CartContextProvider } from './contexts/CartContext';
import CategoryProducts from './pages/CategoryProducts/CategoryProducts';
import { WishListContextProvider } from './contexts/WishListContext';
import WishList from './pages/WishList/WishList';
import Checkout from './pages/Checkout/Checkout';
import AllOrders from './pages/AllOrders/AllOrders';
import OrderDetails from './pages/OrderDetails/OrderDetails';
import UpgradeAccount from './pages/UpgradeAccount/UpgradeAccount';

import { UserContextProvider } from './contexts/UserContext';
import { ProductContextProvider } from './contexts/ProductContext';
import { StoreContextProvider } from './contexts/StoreContext';
import { authApi } from './api/auth';
import { setUnauthorizedHandler } from './api/client';
import type { SessionUser } from './types/api';

function App() {
  const [userData, setUserData] = useState<SessionUser | null>(null);
  const [authChecked, setAuthChecked] = useState(false);
  const [hash, setHash] = useState<string | null>(null);

  const changeHref = useCallback((value: string) => {
    setHash(value);
  }, []);

  const saveUserData = useCallback((user: SessionUser) => {
    setUserData(user);
    setAuthChecked(true);
  }, []);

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
  }, []);

  const deleteUserData = useCallback(async (callBackend = true) => {
    if (callBackend) {
      await authApi.logout().catch(() => undefined);
    }
    setUserData(null);
    setAuthChecked(true);
  }, []);

  return (
    <StoreContextProvider>
      <UserContextProvider>
        <ProductContextProvider>
          <CartContextProvider userData={userData} onGuestSession={saveUserData}>
            <WishListContextProvider userData={userData}>
              <Toaster />
              <HashRouter>
                <Routes>
                  <Route
                    path="/"
                    element={<Layout hash={hash} userData={userData} deleteUserData={deleteUserData} />}
                  >
                    <Route index element={<Home changeHref={changeHref} />} />
                    <Route path="login" element={<Login changeHref={changeHref} saveUserData={saveUserData} />} />
                    <Route path="register" element={<Register changeHref={changeHref} />} />
                    <Route
                      path="upgrade"
                      element={
                        <UpgradeAccount
                          changeHref={changeHref}
                          userData={userData}
                          saveUserData={saveUserData}
                        />
                      }
                    />
                    <Route path="cart" element={<Navigate to="/?openCart=1" replace />} />
                    <Route path="categories" element={<Navigate to="/" replace />} />
                    <Route path="products" element={<Navigate to="/" replace />} />
                    <Route path="allorders" element={<AllOrders changeHref={changeHref} />} />
                    <Route path="productDetails/:id" element={<ProductDetails />} />
                    <Route path="categoryproducts/:id" element={<CategoryProducts />} />
                    <Route path="orderdetails/:id" element={<OrderDetails />} />
                    <Route
                      path="wishlist"
                      element={
                        <ProtectedRoute
                          isAuthenticated={Boolean(userData && !userData.is_guest)}
                          isChecking={!authChecked}
                        >
                          <WishList changeHref={changeHref} />
                        </ProtectedRoute>
                      }
                    />
                    <Route path="onlinepay" element={<Navigate to="/checkout" replace />} />
                    <Route path="cashorder" element={<Navigate to="/checkout" replace />} />
                    <Route path="checkout" element={<Checkout />} />
                    <Route path="*" element={<Navigate to="/" replace />} />
                  </Route>
                </Routes>
              </HashRouter>
            </WishListContextProvider>
          </CartContextProvider>
        </ProductContextProvider>
      </UserContextProvider>
    </StoreContextProvider>
  );
}

export default App;
