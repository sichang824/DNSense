import { useEffect, useState } from "react";
import { Activity, TrendingUp, Settings, Moon, Sun } from "lucide-react";
import TestsTab from "./components/TestsTab";
import AnalysisTab from "./components/AnalysisTab";
import SystemTab from "./components/SystemTab";
import GlassCard from "./components/ui/GlassCard";
import { AppProvider, useAppContext } from "./context/AppContext";
import { GetDefaultServers, GetDefaultDomains } from "./wailsjs/go/app/App";

type Tab = "tests" | "analysis" | "system";

function DefaultsLoader() {
  const { setDefaultServers, setDefaultDomains } = useAppContext();
  useEffect(() => {
    GetDefaultServers()
      .then(setDefaultServers)
      .catch(() => {});
    GetDefaultDomains()
      .then(setDefaultDomains)
      .catch(() => {});
  }, [setDefaultServers, setDefaultDomains]);
  return null;
}

function App() {
  const [activeTab, setActiveTab] = useState<Tab>("tests");
  const [darkMode, setDarkMode] = useState(false);

  const tabs = [
    { id: "tests" as Tab, label: "Tests", icon: Activity },
    { id: "analysis" as Tab, label: "Analysis", icon: TrendingUp },
    { id: "system" as Tab, label: "System DNS", icon: Settings },
  ];

  return (
    <AppProvider>
      <DefaultsLoader />
      <div
        className={`h-screen flex flex-col overflow-hidden bg-gradient-to-br from-purple-500 via-indigo-500 to-purple-700 ${
          darkMode ? "dark" : ""
        }`}
      >
        {/* Title Bar with Navigation - 加高以避让 macOS 控制按钮 */}
        <div className="window-drag flex-shrink-0 backdrop-blur-2xl bg-white/30 dark:bg-gray-900/30 border-b border-white/30 h-20 flex items-end shadow-lg">
          <div className="w-full px-6 pb-3 flex items-center justify-between">
            <div className="flex items-center gap-6">
              {/* Logo 和标题 */}
              <div className="no-drag flex items-center gap-3">
                <div className="w-8 h-8 bg-gradient-to-br from-[var(--primary)] to-purple-600 rounded-lg flex items-center justify-center text-white font-bold shadow-lg">
                  DS
                </div>
                <h1 className="text-lg font-semibold text-white">DNSense</h1>
              </div>

              {/* Navigation Menu */}
              <div className="no-drag flex items-center gap-1">
                {tabs.map((tab) => {
                  const Icon = tab.icon;
                  return (
                    <button
                      key={tab.id}
                      onClick={() => setActiveTab(tab.id)}
                      className={`
                      px-4 py-2 rounded-lg font-medium transition-all flex items-center gap-2 text-sm
                      ${
                        activeTab === tab.id
                          ? "bg-white/30 text-white shadow-md"
                          : "text-white/70 hover:text-white hover:bg-white/20"
                      }
                    `}
                    >
                      <Icon className="w-4 h-4" />
                      {tab.label}
                    </button>
                  );
                })}
              </div>
            </div>

            {/* 右侧按钮 */}
            <div className="no-drag flex items-center gap-2">
              <button
                onClick={() => setDarkMode(!darkMode)}
                className="p-2 rounded-lg hover:bg-white/20 transition-colors text-white"
              >
                {darkMode ? (
                  <Sun className="w-5 h-5" />
                ) : (
                  <Moon className="w-5 h-5" />
                )}
              </button>
            </div>
          </div>
        </div>

        {/* Content Area */}
        <div className="flex-1 min-h-0 overflow-auto overscroll-none">
          {activeTab === "tests" && <TestsTab />}
          {activeTab === "analysis" && <AnalysisTab />}
          {activeTab === "system" && <SystemTab />}
        </div>
      </div>
    </AppProvider>
  );
}

export default App;
