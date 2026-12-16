import { createContext, ReactNode, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { storeApi } from '../api/store';
import type { StoreInfoDto } from '../types/api';

interface StoreContextValue {
  storeInfo: StoreInfoDto | null;
  refreshStoreInfo: () => Promise<void>;
}

export const storeContext = createContext<StoreContextValue>({
  storeInfo: null,
  refreshStoreInfo: async () => undefined,
});

export function useStoreInfo() {
  return useContext(storeContext);
}

export function StoreContextProvider({ children }: { children: ReactNode }) {
  const [storeInfo, setStoreInfo] = useState<StoreInfoDto | null>(null);

  const refreshStoreInfo = useCallback(async () => {
    try {
      const { data } = await storeApi.getInfo();
      if (data && typeof data === 'object' && 'name' in data) {
        setStoreInfo(data);
      }
    } catch {
      // Keep null if store info endpoint is unavailable
    }
  }, []);

  useEffect(() => {
    refreshStoreInfo();
  }, [refreshStoreInfo]);

  useEffect(() => {
    const storeName = storeInfo?.name?.trim();
    if (storeName) {
      document.title = `${storeName} — Direct Online Ordering`;
    }
  }, [storeInfo?.name]);

  const value = useMemo(
    () => ({
      storeInfo,
      refreshStoreInfo,
    }),
    [storeInfo, refreshStoreInfo]
  );

  return <storeContext.Provider value={value}>{children}</storeContext.Provider>;
}
