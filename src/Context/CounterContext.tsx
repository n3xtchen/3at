import { createContext, ReactNode, useState } from "react";

export const counterContext = createContext<any>({});

export function CounterContextProvider({ children }: { children: ReactNode }) {
  const [counter, setCounter] = useState(0);

  function increaseCounter() {
    setCounter((value) => value + 1);
  }

  return (
    <counterContext.Provider value={{ counter, increaseCounter }}>
      {children}
    </counterContext.Provider>
  );
}
