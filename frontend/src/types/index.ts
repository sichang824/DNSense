// DNS Server types
export interface DNSServer {
  id: string;
  address: string;
  name: string;
  notes?: string;
  status: "online" | "slow" | "offline";
  avgRtt: number;
}

// Test configuration
export interface TestConfig {
  rounds: number;
  timeout: number;
  concurrency: number;
  domains: string[];
}

// Test result types
export interface TestResult {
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

// Recommendation types
export interface Recommendation {
  rank: number;
  address: string;
  name: string;
  score: number;
  metrics: {
    avg: number;
    p95: number;
    success: number;
  };
  reasons: string[];
}

// Network service types
export interface NetworkService {
  name: string;
  type: "wifi" | "ethernet" | "usb" | "other";
  active: boolean;
  currentDNS: string[];
}

// Scoring weights
export interface ScoringWeights {
  latency: number;
  stability: number;
  locality: number;
}

// Toast notification
export interface ToastMessage {
  id: string;
  type: "success" | "error" | "info";
  message: string;
  duration?: number;
}
