import { createContext, ReactNode, useState } from "react";
import { authApi } from "../../api/auth";
import type { SessionUser } from "../../types/api";

interface LoginValues {
  user_name: string;
  password: string;
}

interface RegisterValues extends LoginValues {}

interface LoginOptions {
  values: LoginValues;
  saveUserData: (user: SessionUser) => void;
  navigate: (path: string) => void;
}

interface RegisterOptions {
  values: RegisterValues;
  navigate: (path: string) => void;
}

export const userContext = createContext<any>({});

export function UserContextProvider({ children }: { children: ReactNode }) {
  const [isLoading, setIsLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState("");

  async function handleLogin({ values, saveUserData, navigate }: LoginOptions) {
    setIsLoading(true);
    setErrorMsg("");
    try {
      const { data } = await authApi.login({
        username: values.user_name,
        password: values.password,
      });
      saveUserData(data.user);
      navigate("/");
    } catch (error: any) {
      setErrorMsg(error.response?.data?.error || error.response?.data?.message || "Login failed");
    } finally {
      setIsLoading(false);
    }
  }

  async function handleRegister({ values, navigate }: RegisterOptions) {
    setIsLoading(true);
    setErrorMsg("");
    try {
      await authApi.register({
        username: values.user_name,
        password: values.password,
        email: `${values.user_name}@example.com`,
      });
      navigate("/login");
    } catch (error: any) {
      setErrorMsg(error.response?.data?.error || error.response?.data?.message || "Registration failed");
    } finally {
      setIsLoading(false);
    }
  }

  return <userContext.Provider value={{
    isLoading,
    setIsLoading,
    errorMsg,
    setErrorMsg,
    handleLogin,
    handleRegister,
  }}>
    {children}
  </userContext.Provider>;
}
