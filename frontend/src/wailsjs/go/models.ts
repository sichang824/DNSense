// Wails Go bindings - models
export namespace probe {
  export class DNSServer {
    address: string;
    name: string;
    notes: string;

    constructor(address: string = "", name: string = "", notes: string = "") {
      this.address = address;
      this.name = name;
      this.notes = notes;
    }
  }

  export class ServerStats {
    server: DNSServer;
    count: number;
    success: number;
    successRate: number;
    avgMs: number;
    p50Ms: number;
    p95Ms: number;
    minMs: number;
    maxMs: number;
    jitterMs: number;
    tcpFallbackRate: number;
    nxdomainAvgMs: number;

    constructor() {
      this.server = new DNSServer();
      this.count = 0;
      this.success = 0;
      this.successRate = 0;
      this.avgMs = 0;
      this.p50Ms = 0;
      this.p95Ms = 0;
      this.minMs = 0;
      this.maxMs = 0;
      this.jitterMs = 0;
      this.tcpFallbackRate = 0;
      this.nxdomainAvgMs = 0;
    }
  }
}

export namespace recommend {
  export class ScoredServer {
    stats: probe.ServerStats;
    score: number;
    reason: string;

    constructor() {
      this.stats = new probe.ServerStats();
      this.score = 0;
      this.reason = "";
    }
  }
}

export namespace systemdns {
  export class ServiceConfig {
    service: string;
    nameservers: string[];

    constructor() {
      this.service = "";
      this.nameservers = [];
    }
  }

  export class Snapshot {
    timestamp: string;
    services: { [key: string]: ServiceConfig };

    constructor() {
      this.timestamp = "";
      this.services = {};
    }
  }
}

export namespace app {
  export class TestConfig {
    servers: probe.DNSServer[];
    domains: string[];
    rounds: number;
    timeout: number;

    constructor() {
      this.servers = [];
      this.domains = [];
      this.rounds = 3;
      this.timeout = 2000;
    }
  }
}
