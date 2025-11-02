import { useEffect, useMemo, useState } from "react";
import { Play, Plus, Trash2, Upload, Download } from "lucide-react";
import GlassCard from "./ui/GlassCard";
import Button from "./ui/Button";
import StatusIndicator from "./ui/StatusIndicator";
import Sparkline from "./ui/Sparkline";
import AddServerModal from "./AddServerModal";
import { useAppContext } from "../context/AppContext";
import { RunDNSTest } from "../wailsjs/go/app/App";
import type { app as appModel, probe } from "../wailsjs/go/models";
import { statsMapToUiResults, type UiTestResult } from "../utils/transform";

interface DNSServer {
  id: string;
  address: string;
  name: string;
  status: "online" | "slow" | "offline";
  avgRtt: number;
}

interface TestResult {
  server: string;
  success: number;
  avg: number;
  p50: number;
  p95: number;
  jitter: number;
  tcpFallback: number;
  samples: number;
  sparklineData: number[];
}

export default function TestsTab() {
  const { defaultServers, defaultDomains, setStatsMap } = useAppContext();
  const [servers, setServers] = useState<DNSServer[]>([]);

  useEffect(() => {
    if (defaultServers.length) {
      setServers(
        defaultServers.map((s, idx) => ({
          id: String(idx + 1),
          address: s.address,
          name: s.name,
          status: "offline",
          avgRtt: 0,
        }))
      );
    }
  }, [defaultServers]);

  const [testResults, setTestResults] = useState<UiTestResult[]>([]);

  const [isRunning, setIsRunning] = useState(false);
  const [progress, setProgress] = useState(0);
  const [rounds, setRounds] = useState(10);
  const [timeout, setTimeout] = useState(2);
  const [concurrency, setConcurrency] = useState(4);
  const [showAddModal, setShowAddModal] = useState(false);

  type SortKey = "server" | "success" | "avg" | "p50" | "p95" | "jitter";
  const [sortKey, setSortKey] = useState<SortKey>("server");
  const [sortDir, setSortDir] = useState<"asc" | "desc">("asc");

  const sortedResults = useMemo(() => {
    const data = [...testResults];
    data.sort((a, b) => {
      const dir = sortDir === "asc" ? 1 : -1;
      const va = a[sortKey] as any;
      const vb = b[sortKey] as any;
      if (typeof va === "number" && typeof vb === "number")
        return (va - vb) * dir;
      return String(va).localeCompare(String(vb)) * dir;
    });
    return data;
  }, [testResults, sortKey, sortDir]);

  const toggleSort = (key: SortKey) => {
    if (sortKey === key) setSortDir((d) => (d === "asc" ? "desc" : "asc"));
    else {
      setSortKey(key);
      setSortDir("asc");
    }
  };

  const handleStartTest = async () => {
    setIsRunning(true);
    setProgress(0);
    try {
      const config: appModel.TestConfig = {
        servers: servers.map(
          (s) =>
            ({ address: s.address, name: s.name, notes: "" } as probe.DNSServer)
        ),
        domains: defaultDomains.length
          ? defaultDomains
          : ["apple.com", "cloudflare.com"],
        rounds,
        timeout: Math.max(500, timeout * 1000),
      } as appModel.TestConfig;

      // simple progress animation while awaiting backend
      const t = setInterval(
        () => setProgress((p) => (p >= 95 ? 95 : p + 5)),
        300
      );
      const stats = await RunDNSTest(config);
      clearInterval(t);
      setProgress(100);
      setStatsMap(stats);
      setTestResults(statsMapToUiResults(stats));
    } catch (e) {
      setProgress(0);
    } finally {
      setIsRunning(false);
    }
  };

  const handleAddServer = (server: {
    address: string;
    name: string;
    notes: string;
  }) => {
    const newServer = {
      id: String(servers.length + 1),
      address: server.address,
      name: server.name,
      status: "offline" as const,
      avgRtt: 0,
    };
    setServers([...servers, newServer]);
  };

  return (
    <div className="flex gap-4 h-full p-4 overflow-hidden">
      {/* Left Panel - DNS Servers */}
      <div className="w-80 flex flex-col gap-4">
        <GlassCard className="flex-1 flex flex-col p-4">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-semibold text-white">DNS Servers</h2>
            <div className="flex gap-1">
              <Button
                variant="ghost"
                size="sm"
                icon={<Upload className="w-4 h-4" />}
              />
              <Button
                variant="ghost"
                size="sm"
                icon={<Download className="w-4 h-4" />}
              />
            </div>
          </div>

          <div className="flex-1 overflow-y-auto space-y-2 mb-4">
            {servers.map((server) => (
              <div
                key={server.id}
                className="p-3 rounded-lg bg-white/20 dark:bg-gray-800/20 backdrop-blur-xl border border-white/30 hover:bg-white/30 dark:hover:bg-gray-800/30 hover:shadow-lg transition-all cursor-pointer"
              >
                <div className="flex items-start justify-between">
                  <div className="flex items-center gap-2">
                    <StatusIndicator status={server.status} />
                    <div>
                      <div className="font-medium text-white">
                        {server.address}
                      </div>
                      <div className="text-sm text-white/70">{server.name}</div>
                    </div>
                  </div>
                  <Button
                    variant="ghost"
                    size="sm"
                    icon={<Trash2 className="w-4 h-4" />}
                  />
                </div>
                {server.avgRtt > 0 && (
                  <div className="mt-2 text-xs text-white/70">
                    Avg: {server.avgRtt}ms
                  </div>
                )}
              </div>
            ))}
          </div>

          <Button
            variant="primary"
            icon={<Plus className="w-4 h-4" />}
            onClick={() => setShowAddModal(true)}
          >
            Add Server
          </Button>
        </GlassCard>
      </div>

      {/* Add Server Modal */}
      <AddServerModal
        isOpen={showAddModal}
        onClose={() => setShowAddModal(false)}
        onAdd={handleAddServer}
      />

      {/* Right Panel - Test Configuration & Results */}
      <div className="flex-1 flex flex-col gap-4">
        {/* Test Configuration */}
        <GlassCard className="p-6">
          <h2 className="text-lg font-semibold text-white mb-4">
            Test Configuration
          </h2>

          <div className="grid grid-cols-3 gap-4 mb-4">
            <div>
              <label className="block text-sm font-medium text-white/90 mb-2">
                Rounds
              </label>
              <input
                type="number"
                value={rounds}
                onChange={(e) => setRounds(Number(e.target.value))}
                className="w-full px-3 py-2 rounded-lg bg-white/40 dark:bg-gray-800/40 backdrop-blur-xl border border-white/40 focus:border-white/60 focus:bg-white/50 focus:outline-none focus:ring-2 focus:ring-white/30 transition-all text-gray-900 dark:text-white font-medium"
                min="1"
                max="100"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-white/90 mb-2">
                Timeout (s)
              </label>
              <input
                type="number"
                value={timeout}
                onChange={(e) => setTimeout(Number(e.target.value))}
                className="w-full px-3 py-2 rounded-lg bg-white/40 dark:bg-gray-800/40 backdrop-blur-xl border border-white/40 focus:border-white/60 focus:bg-white/50 focus:outline-none focus:ring-2 focus:ring-white/30 transition-all text-gray-900 dark:text-white font-medium"
                min="1"
                max="10"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-white/90 mb-2">
                Concurrency
              </label>
              <input
                type="number"
                value={concurrency}
                onChange={(e) => setConcurrency(Number(e.target.value))}
                className="w-full px-3 py-2 rounded-lg bg-white/40 dark:bg-gray-800/40 backdrop-blur-xl border border-white/40 focus:border-white/60 focus:bg-white/50 focus:outline-none focus:ring-2 focus:ring-white/30 transition-all text-gray-900 dark:text-white font-medium"
                min="1"
                max="16"
              />
            </div>
          </div>

          <Button
            variant="primary"
            size="lg"
            icon={<Play className="w-5 h-5" />}
            loading={isRunning}
            onClick={handleStartTest}
            className="w-full"
          >
            {isRunning ? "Testing..." : "Start Test"}
          </Button>

          {isRunning && (
            <div className="mt-4">
              <div className="flex justify-between text-sm text-white/90 mb-2">
                <span>Progress</span>
                <span>{progress}%</span>
              </div>
              <div className="h-2 bg-white/20 dark:bg-gray-800/20 rounded-full overflow-hidden backdrop-blur-xl border border-white/30">
                <div
                  className="h-full bg-gradient-to-r from-blue-400 to-purple-500 transition-all duration-300 rounded-full shadow-lg"
                  style={{ width: `${progress}%` }}
                />
              </div>
            </div>
          )}
        </GlassCard>

        {/* Test Results */}
        <GlassCard className="flex-1 p-6 overflow-hidden flex flex-col">
          <h2 className="text-lg font-semibold text-white mb-4">
            Test Results
          </h2>

          <div className="flex-1 overflow-auto">
            <table className="w-full">
              <thead className="sticky top-0 bg-white/40 dark:bg-gray-900/40 backdrop-blur-xl border-b-2 border-white/40">
                <tr>
                  <th
                    onClick={() => toggleSort("server")}
                    className="cursor-pointer select-none text-left py-3 px-4 text-sm font-semibold text-white"
                  >
                    Server
                    {sortKey === "server"
                      ? sortDir === "asc"
                        ? " ▲"
                        : " ▼"
                      : ""}
                  </th>
                  <th
                    onClick={() => toggleSort("success")}
                    className="cursor-pointer select-none text-left py-3 px-4 text-sm font-semibold text-white"
                  >
                    Success
                    {sortKey === "success"
                      ? sortDir === "asc"
                        ? " ▲"
                        : " ▼"
                      : ""}
                  </th>
                  <th
                    onClick={() => toggleSort("avg")}
                    className="cursor-pointer select-none text-left py-3 px-4 text-sm font-semibold text-white"
                  >
                    Avg
                    {sortKey === "avg" ? (sortDir === "asc" ? " ▲" : " ▼") : ""}
                  </th>
                  <th
                    onClick={() => toggleSort("p50")}
                    className="cursor-pointer select-none text-left py-3 px-4 text-sm font-semibold text-white"
                  >
                    P50
                    {sortKey === "p50" ? (sortDir === "asc" ? " ▲" : " ▼") : ""}
                  </th>
                  <th
                    onClick={() => toggleSort("p95")}
                    className="cursor-pointer select-none text-left py-3 px-4 text-sm font-semibold text-white"
                  >
                    P95
                    {sortKey === "p95" ? (sortDir === "asc" ? " ▲" : " ▼") : ""}
                  </th>
                  <th
                    onClick={() => toggleSort("jitter")}
                    className="cursor-pointer select-none text-left py-3 px-4 text-sm font-semibold text-white"
                  >
                    Jitter
                    {sortKey === "jitter"
                      ? sortDir === "asc"
                        ? " ▲"
                        : " ▼"
                      : ""}
                  </th>
                  <th className="text-left py-3 px-4 text-sm font-semibold text-white">
                    Chart
                  </th>
                </tr>
              </thead>
              <tbody>
                {sortedResults.map((result) => (
                  <tr
                    key={result.server}
                    className="border-b border-white/20 hover:bg-white/20 dark:hover:bg-gray-800/20 transition-all hover:shadow-lg"
                  >
                    <td className="py-3 px-4 font-medium text-white">
                      {result.server}
                    </td>
                    <td className="py-3 px-4">
                      <span
                        className={`${
                          result.success >= 95
                            ? "text-green-400"
                            : "text-yellow-400"
                        } font-medium`}
                      >
                        {result.success}%
                      </span>
                    </td>
                    <td className="py-3 px-4 text-white/90">{result.avg}ms</td>
                    <td className="py-3 px-4 text-white/90">{result.p50}ms</td>
                    <td className="py-3 px-4 text-white/90">{result.p95}ms</td>
                    <td className="py-3 px-4 text-white/90">
                      {result.jitter}ms
                    </td>
                    <td className="py-3 px-4">
                      <Sparkline data={result.sparklineData} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </GlassCard>
      </div>
    </div>
  );
}
