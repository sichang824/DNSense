import type { probe } from "../wailsjs/go/models";

export type UiTestResult = {
  server: string;
  success: number;
  avg: number;
  p50: number;
  p95: number;
  jitter: number;
  tcpFallback: number;
  samples: number;
  sparklineData: number[];
};

export function statsMapToUiResults(statsMap: {
  [key: string]: probe.ServerStats;
}): UiTestResult[] {
  return Object.values(statsMap).map((sAny: any) => {
    const s = sAny as any;
    const num = (a: any, b: any, fallback = 0) => {
      const v = a ?? b ?? fallback;
      const n = typeof v === "string" ? Number(v) : v;
      return typeof n === "number" && !Number.isNaN(n) ? n : fallback;
    };

    const successRate = num(s.successRate, s.success_rate, 0);
    const avgMs = num(s.avgMs, s.avg_ms, 0);
    const p50Ms = num(s.p50Ms, s.p50_ms, 0);
    const p95Ms = num(s.p95Ms, s.p95_ms, 0);
    const jitterMs = num(s.jitterMs, s.jitter_ms, 0);
    const tcpFallbackRate = num(s.tcpFallbackRate, s.tcp_fallback_rate, 0);
    const count = num(s.count, s.samples, 0);

    return {
      server: s.server?.address ?? s.address ?? "",
      success: Math.round(successRate * 100),
      avg: Math.round(avgMs),
      p50: Math.round(p50Ms),
      p95: Math.round(p95Ms),
      jitter: Math.round(jitterMs),
      tcpFallback: Math.round(tcpFallbackRate * 100),
      samples: count,
      sparklineData: [],
    } as UiTestResult;
  });
}
