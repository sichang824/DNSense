// Wails Go bindings - App methods
import { probe, recommend, systemdns, app } from '../models';

export function RunDNSTest(config: app.TestConfig): Promise<{ [key: string]: probe.ServerStats }> {
  return window['go']['app']['App']['RunDNSTest'](config);
}

export function GetRecommendations(
  statsMap: { [key: string]: probe.ServerStats },
  latencyWeight: number,
  stabilityWeight: number,
  localityWeight: number
): Promise<recommend.ScoredServer[]> {
  return window['go']['app']['App']['GetRecommendations'](
    statsMap,
    latencyWeight,
    stabilityWeight,
    localityWeight
  );
}

export function GetSystemDNS(): Promise<{ [key: string]: string[] }> {
  return window['go']['app']['App']['GetSystemDNS']();
}

export function SetSystemDNS(service: string, servers: string[]): Promise<void> {
  return window['go']['app']['App']['SetSystemDNS'](service, servers);
}

export function CreateSnapshot(): Promise<systemdns.Snapshot> {
  return window['go']['app']['App']['CreateSnapshot']();
}

export function LoadSnapshot(): Promise<systemdns.Snapshot> {
  return window['go']['app']['App']['LoadSnapshot']();
}

export function RestoreSnapshot(): Promise<void> {
  return window['go']['app']['App']['RestoreSnapshot']();
}

export function GetDefaultServers(): Promise<probe.DNSServer[]> {
  return window['go']['app']['App']['GetDefaultServers']();
}

export function GetDefaultDomains(): Promise<string[]> {
  return window['go']['app']['App']['GetDefaultDomains']();
}
