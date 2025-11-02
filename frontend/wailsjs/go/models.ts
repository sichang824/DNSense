export namespace app {
	
	export class TestConfig {
	    servers: probe.DNSServer[];
	    domains: string[];
	    rounds: number;
	    timeout: number;
	
	    static createFrom(source: any = {}) {
	        return new TestConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.servers = this.convertValues(source["servers"], probe.DNSServer);
	        this.domains = source["domains"];
	        this.rounds = source["rounds"];
	        this.timeout = source["timeout"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace probe {
	
	export class DNSServer {
	    address: string;
	    name: string;
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new DNSServer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.address = source["address"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	    }
	}
	export class ServerStats {
	    server: DNSServer;
	    count: number;
	    success: number;
	    success_rate: number;
	    avg_ms: number;
	    p50_ms: number;
	    p95_ms: number;
	    min_ms: number;
	    max_ms: number;
	    jitter_ms: number;
	    tcp_fallback_rate: number;
	    nxdomain_avg_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new ServerStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.server = this.convertValues(source["server"], DNSServer);
	        this.count = source["count"];
	        this.success = source["success"];
	        this.success_rate = source["success_rate"];
	        this.avg_ms = source["avg_ms"];
	        this.p50_ms = source["p50_ms"];
	        this.p95_ms = source["p95_ms"];
	        this.min_ms = source["min_ms"];
	        this.max_ms = source["max_ms"];
	        this.jitter_ms = source["jitter_ms"];
	        this.tcp_fallback_rate = source["tcp_fallback_rate"];
	        this.nxdomain_avg_ms = source["nxdomain_avg_ms"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace recommend {
	
	export class ScoredServer {
	    Stats: probe.ServerStats;
	    Score: number;
	    Reason: string;
	
	    static createFrom(source: any = {}) {
	        return new ScoredServer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Stats = this.convertValues(source["Stats"], probe.ServerStats);
	        this.Score = source["Score"];
	        this.Reason = source["Reason"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace systemdns {
	
	export class ServiceConfig {
	    service: string;
	    nameservers: string[];
	
	    static createFrom(source: any = {}) {
	        return new ServiceConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.service = source["service"];
	        this.nameservers = source["nameservers"];
	    }
	}
	export class Snapshot {
	    // Go type: time
	    timestamp: any;
	    services: Record<string, ServiceConfig>;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.services = this.convertValues(source["services"], ServiceConfig, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

