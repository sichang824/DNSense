import { statsMapToUiResults } from "./transform";

// Simple test stub; run with vitest if configured
it("converts statsMap to UI results", () => {
  const statsMap = {
    "1.1.1.1": {
      server: { address: "1.1.1.1", name: "Cloudflare", notes: "" },
      count: 10,
      success: 10,
      successRate: 1,
      avgMs: 12.4,
      p50Ms: 11.8,
      p95Ms: 18.1,
      minMs: 8,
      maxMs: 22,
      jitterMs: 7.2,
      tcpFallbackRate: 0,
      nxdomainAvgMs: 0,
    },
  } as any;

  const ui = statsMapToUiResults(statsMap);
  expect(ui[0]).toMatchObject({
    server: "1.1.1.1",
    success: 100,
    avg: 12,
    p50: 12,
    p95: 18,
    jitter: 7,
    tcpFallback: 0,
    samples: 10,
  });
});
