import { createContext, useContext, useState, useMemo } from "react";
import type { ReactNode } from "react";
import type { probe } from "../wailsjs/go/models";

export type StatsMap = { [key: string]: probe.ServerStats } | null;

type AppContextValue = {
  statsMap: StatsMap;
  setStatsMap: (value: StatsMap) => void;
  defaultServers: probe.DNSServer[];
  setDefaultServers: (servers: probe.DNSServer[]) => void;
  defaultDomains: string[];
  setDefaultDomains: (domains: string[]) => void;
};

const AppContext = createContext<AppContextValue | undefined>(undefined);

export function AppProvider({ children }: { children: ReactNode }) {
  const [statsMap, setStatsMap] = useState<StatsMap>(null);
  const [defaultServers, setDefaultServers] = useState<probe.DNSServer[]>([]);
  const [defaultDomains, setDefaultDomains] = useState<string[]>([]);

  const value = useMemo(
    () => ({
      statsMap,
      setStatsMap,
      defaultServers,
      setDefaultServers,
      defaultDomains,
      setDefaultDomains,
    }),
    [statsMap, defaultServers, defaultDomains]
  );

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useAppContext(): AppContextValue {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error("useAppContext must be used within AppProvider");
  return ctx;
}
