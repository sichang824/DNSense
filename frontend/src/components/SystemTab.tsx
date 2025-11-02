import { useEffect, useState } from "react";
import {
  Wifi,
  Cable,
  Smartphone,
  Save,
  RotateCcw,
  Lock,
  AlertTriangle,
} from "lucide-react";
import GlassCard from "./ui/GlassCard";
import Button from "./ui/Button";
import {
  GetSystemDNS,
  SetSystemDNS,
  CreateSnapshot,
  RestoreSnapshot,
} from "../wailsjs/go/app/App";

interface NetworkService {
  name: string;
  type: "wifi" | "ethernet" | "usb";
  active: boolean;
  currentDNS: string[];
}

export default function SystemTab() {
  const [services, setServices] = useState<NetworkService[]>([]);

  const [selectedService, setSelectedService] = useState("");
  const [dnsServers, setDnsServers] = useState({
    primary: "",
    secondary: "",
    tertiary: "",
  });

  const [isAuthorized, setIsAuthorized] = useState(false);

  const getServiceIcon = (type: string) => {
    switch (type) {
      case "wifi":
        return <Wifi className="w-5 h-5" />;
      case "ethernet":
        return <Cable className="w-5 h-5" />;
      case "usb":
        return <Smartphone className="w-5 h-5" />;
      default:
        return null;
    }
  };

  useEffect(() => {
    GetSystemDNS()
      .then((m) => {
        const list: NetworkService[] = Object.entries(m).map(
          ([name, addrs]) => ({
            name,
            type: name.toLowerCase().includes("wi-fi")
              ? "wifi"
              : name.toLowerCase().includes("ethernet")
              ? "ethernet"
              : "usb",
            active: true,
            currentDNS: addrs,
          })
        );
        setServices(list);
        if (list.length) setSelectedService(list[0].name);
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    const svc = services.find((s) => s.name === selectedService);
    if (svc) {
      setDnsServers({
        primary: svc.currentDNS[0] || "",
        secondary: svc.currentDNS[1] || "",
        tertiary: svc.currentDNS[2] || "",
      });
    }
  }, [selectedService, services]);

  return (
    <div className="flex flex-col gap-4 h-full p-4 overflow-auto">
      {/* Network Services */}
      <GlassCard className="p-6">
        <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
          Network Services
        </h2>

        <div className="space-y-2">
          {services.map((service) => (
            <div
              key={service.name}
              onClick={() => setSelectedService(service.name)}
              className={`
                p-4 rounded-lg border transition-all cursor-pointer
                ${
                  selectedService === service.name
                    ? "bg-[var(--primary)]/10 border-[var(--primary)]"
                    : "bg-white/30 dark:bg-gray-800/30 border-white/20 hover:bg-white/40 dark:hover:bg-gray-800/40"
                }
              `}
            >
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div
                    className={
                      service.active ? "text-[var(--success)]" : "text-gray-400"
                    }
                  >
                    {getServiceIcon(service.type)}
                  </div>
                  <div>
                    <div className="font-medium text-gray-900 dark:text-white flex items-center gap-2">
                      {service.name}
                      {service.active && (
                        <span className="px-2 py-0.5 text-xs bg-[var(--success)]/20 text-[var(--success)] rounded-full">
                          Active
                        </span>
                      )}
                    </div>
                    <div className="text-sm text-gray-600 dark:text-gray-400 mt-1">
                      {service.currentDNS.length > 0
                        ? service.currentDNS.join(", ")
                        : service.active
                        ? "DHCP"
                        : "Inactive"}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          ))}
        </div>
      </GlassCard>

      {/* DNS Configuration */}
      <GlassCard className="p-6">
        <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
          DNS Configuration - {selectedService}
        </h2>

        <div className="space-y-4 mb-6">
          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Primary DNS
            </label>
            <input
              type="text"
              value={dnsServers.primary}
              onChange={(e) =>
                setDnsServers({ ...dnsServers, primary: e.target.value })
              }
              className="w-full px-4 py-2 rounded-lg bg-white/50 dark:bg-gray-800/50 border border-white/30 focus:border-[var(--primary)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]/20 transition-all font-mono"
              placeholder="e.g., 1.1.1.1"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Secondary DNS
            </label>
            <input
              type="text"
              value={dnsServers.secondary}
              onChange={(e) =>
                setDnsServers({ ...dnsServers, secondary: e.target.value })
              }
              className="w-full px-4 py-2 rounded-lg bg-white/50 dark:bg-gray-800/50 border border-white/30 focus:border-[var(--primary)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]/20 transition-all font-mono"
              placeholder="e.g., 8.8.8.8"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Tertiary DNS (Optional)
            </label>
            <input
              type="text"
              value={dnsServers.tertiary}
              onChange={(e) =>
                setDnsServers({ ...dnsServers, tertiary: e.target.value })
              }
              className="w-full px-4 py-2 rounded-lg bg-white/50 dark:bg-gray-800/50 border border-white/30 focus:border-[var(--primary)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]/20 transition-all font-mono"
              placeholder="e.g., 119.29.29.29"
            />
          </div>
        </div>

        <div className="flex gap-3">
          <Button
            variant="primary"
            icon={<Save className="w-4 h-4" />}
            className="flex-1"
            onClick={async () => {
              const servers = [
                dnsServers.primary,
                dnsServers.secondary,
                dnsServers.tertiary,
              ].filter(Boolean);
              if (!selectedService || servers.length === 0) return;
              try {
                await SetSystemDNS(selectedService, servers);
              } catch {}
            }}
          >
            Apply
          </Button>
          <Button
            variant="secondary"
            icon={<RotateCcw className="w-4 h-4" />}
            onClick={async () => {
              try {
                await RestoreSnapshot();
                const m = await GetSystemDNS();
                const list: NetworkService[] = Object.entries(m).map(
                  ([name, addrs]) => ({
                    name,
                    type: name.toLowerCase().includes("wi-fi")
                      ? "wifi"
                      : name.toLowerCase().includes("ethernet")
                      ? "ethernet"
                      : "usb",
                    active: true,
                    currentDNS: addrs,
                  })
                );
                setServices(list);
              } catch {}
            }}
          >
            Restore Backup
          </Button>
          <Button
            variant="secondary"
            icon={<Save className="w-4 h-4" />}
            onClick={async () => {
              try {
                await CreateSnapshot();
              } catch {}
            }}
          >
            Snapshot
          </Button>
        </div>
      </GlassCard>

      {/* Authorization Warning */}
      {!isAuthorized && (
        <GlassCard className="p-6 border-[var(--warning)]/50">
          <div className="flex items-start gap-4">
            <div className="p-3 bg-[var(--warning)]/20 rounded-lg">
              <AlertTriangle className="w-6 h-6 text-[var(--warning)]" />
            </div>
            <div className="flex-1">
              <h3 className="font-semibold text-gray-900 dark:text-white mb-2">
                Administrator Privileges Required
              </h3>
              <p className="text-sm text-gray-600 dark:text-gray-400 mb-4">
                Changing system DNS settings requires administrator privileges.
                Click the button below to authorize.
              </p>
              <Button
                variant="primary"
                icon={<Lock className="w-4 h-4" />}
                onClick={() => setIsAuthorized(true)}
              >
                Authorize
              </Button>
            </div>
          </div>
        </GlassCard>
      )}

      {/* Quick Actions */}
      <GlassCard className="p-6">
        <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">
          Quick Actions
        </h2>

        <div className="grid grid-cols-2 gap-3">
          <Button variant="secondary">Apply Recommended</Button>
          <Button variant="secondary">Reset to DHCP</Button>
          <Button variant="secondary">Flush DNS Cache</Button>
          <Button variant="secondary">Run Quick Test</Button>
        </div>
      </GlassCard>
    </div>
  );
}
