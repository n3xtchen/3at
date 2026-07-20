import axios from "axios";
import { createContext, ReactNode, useState } from "react";

export const userContext = createContext<any>({});

export function UserContextProvider({ children }: { children: ReactNode }) {

  const [isLoading, setIsLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState("")

  function handleLogin({values, saveUserData, navigate}){
    setIsLoading(true);
    const requestData = {
      username: values.user_name,
      password: values.password
    };
    axios.post(`/api/v1/users/login` , requestData, { withCredentials: true }).then(({data})=>{
      const user = data.user;
      const {id, username, email} = user;

      localStorage.setItem('id', String(id));
      localStorage.setItem('user_name', username);
      localStorage.setItem('nick_name', username);
      localStorage.setItem('avatar', "https://images.unsplash.com/photo-1535713875002-d1d0cf377fde?w=100");
      localStorage.setItem('email', email);
      // gin-3at 使用 Cookie Session；该标记仅供前端路由判断登录状态。
      localStorage.setItem("access_token", "session");
      saveUserData();
      setIsLoading(false);
      navigate("/");
    }).catch((error)=>{
      const msg = error.response?.data?.error || error.response?.data?.message || "Login failed";
      setErrorMsg(msg);
      setIsLoading(false);
    })
  }

  function handleRegister({values, navigate}){
    setIsLoading(true);
    const requestData = {
      username: values.user_name,
      password: values.password,
      email: `${values.user_name}@example.com`
    };
    axios.post(`/api/v1/users/register` , requestData, { withCredentials: true }).then(()=>{
      setIsLoading(false);
      navigate("/login")
    }).catch((error)=>{
      const msg = error.response?.data?.error || error.response?.data?.message || "Registration failed";
      setErrorMsg(msg);
      setIsLoading(false);
    })
  }

  return <userContext.Provider value={{isLoading, setIsLoading, errorMsg, setErrorMsg, handleLogin, handleRegister}}>
    {children}
  </userContext.Provider>
}


