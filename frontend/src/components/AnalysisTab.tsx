import { useEffect, useMemo, useState } from "react";
import { Award, TrendingUp, Zap, CheckCircle2, RefreshCw } from "lucide-react";
import GlassCard from "./ui/GlassCard";
import Button from "./ui/Button";
import { useAppContext } from "../context/AppContext";
import { GetRecommendations } from "../wailsjs/go/app/App";
import type { recommend } from "../wailsjs/go/models";

interface Recommendation {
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

export default function AnalysisTab() {
  const { statsMap } = useAppContext();
  const [weights, setWeights] = useState({
    latency: 80,
    stability: 100,
    locality: 40,
  });
  const [recommendations, setRecommendations] = useState<Recommendation[]>([]);

  const recalc = async () => {
    if (!statsMap) return;
    try {
      const wl = weights.latency / 100;
      const ws = weights.stability / 100;
      const wloc = weights.locality / 100;
      const recos = await GetRecommendations(statsMap, wl, ws, wloc);
      const mapped: Recommendation[] = (recos as any[]).map((rAny: any, idx: number) => {
        const r = rAny as any;
        const stats = r.stats ?? r.Stats ?? {};
        const server = stats.server ?? stats.Server ?? {};
        const num = (a: any, b: any, fallback = 0) => {
          const v = a ?? b ?? fallback;
          const n = typeof v === "string" ? Number(v) : v;
          return typeof n === "number" && !Number.isNaN(n) ? n : fallback;
        };

        const score = num(r.score, r.Score, 0);
        const avgMs = num(stats.avgMs, stats.avg_ms, 0);
        const p95Ms = num(stats.p95Ms, stats.p95_ms, 0);
        const successRate = num(stats.successRate, stats.success_rate, 0);
        const reason = (r.reason ?? r.Reason ?? "") as string;

        return {
          rank: idx + 1,
          address: server.address ?? "",
          name: server.name ?? "",
          score: Math.round(score),
          metrics: {
            avg: Math.round(avgMs),
            p95: Math.round(p95Ms),
            success: Math.round(successRate * 100),
          },
          reasons: reason ? [reason] : [],
        } as Recommendation;
      });
      setRecommendations(mapped);
    } catch {
      setRecommendations([]);
    }
  };

  useEffect(() => {
    if (statsMap) recalc();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [statsMap]);

  const getRankIcon = (rank: number) => {
    switch (rank) {
      case 1:
        return "🥇";
      case 2:
        return "🥈";
      case 3:
        return "🥉";
      default:
        return "🏅";
    }
  };

  const getRankLabel = (rank: number) => {
    switch (rank) {
      case 1:
        return "Primary Recommendation";
      case 2:
        return "Backup";
      case 3:
        return "Tertiary";
      default:
        return `Rank ${rank}`;
    }
  };

  return (
    <div className="flex flex-col gap-4 h-full p-4 overflow-auto">
      {/* Scoring Weights */}
      <GlassCard className="p-6">
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-lg font-semibold text-gray-900 dark:text-white">
            Scoring Weights
          </h2>
          <Button
            variant="secondary"
            size="sm"
            icon={<RefreshCw className="w-4 h-4" />}
            onClick={recalc}
          >
            Recalculate
          </Button>
        </div>

        <div className="space-y-4">
          <div>
            <div className="flex justify-between mb-2">
              <label className="text-sm font-medium text-gray-700 dark:text-gray-300 flex items-center gap-2">
                <Zap className="w-4 h-4" />
                Latency
              </label>
              <span className="text-sm font-semibold text-[var(--primary)]">
                {weights.latency}%
              </span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={weights.latency}
              onChange={(e) =>
                setWeights({ ...weights, latency: Number(e.target.value) })
              }
              className="w-full h-2 bg-white/30 dark:bg-gray-800/30 rounded-full appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:bg-[var(--primary)] [&::-webkit-slider-thumb]:cursor-pointer [&::-webkit-slider-thumb]:shadow-lg"
            />
          </div>

          <div>
            <div className="flex justify-between mb-2">
              <label className="text-sm font-medium text-gray-700 dark:text-gray-300 flex items-center gap-2">
                <TrendingUp className="w-4 h-4" />
                Stability
              </label>
              <span className="text-sm font-semibold text-[var(--primary)]">
                {weights.stability}%
              </span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={weights.stability}
              onChange={(e) =>
                setWeights({ ...weights, stability: Number(e.target.value) })
              }
              className="w-full h-2 bg-white/30 dark:bg-gray-800/30 rounded-full appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:bg-[var(--primary)] [&::-webkit-slider-thumb]:cursor-pointer [&::-webkit-slider-thumb]:shadow-lg"
            />
          </div>

          <div>
            <div className="flex justify-between mb-2">
              <label className="text-sm font-medium text-gray-700 dark:text-gray-300 flex items-center gap-2">
                <Award className="w-4 h-4" />
                Locality
              </label>
              <span className="text-sm font-semibold text-[var(--primary)]">
                {weights.locality}%
              </span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={weights.locality}
              onChange={(e) =>
                setWeights({ ...weights, locality: Number(e.target.value) })
              }
              className="w-full h-2 bg-white/30 dark:bg-gray-800/30 rounded-full appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:bg-[var(--primary)] [&::-webkit-slider-thumb]:cursor-pointer [&::-webkit-slider-thumb]:shadow-lg"
            />
          </div>
        </div>
      </GlassCard>

      {/* Recommendations */}
      <div className="space-y-4">
        {recommendations.length === 0 && (
          <GlassCard className="p-6">
            <div className="text-sm text-gray-700 dark:text-gray-300">
              No recommendations yet. Run a test in "Tests" and click Recalculate.
            </div>
          </GlassCard>
        )}
        {recommendations.map((rec) => (
          <GlassCard key={rec.address} className="p-6">
            <div className="flex items-start justify-between mb-4">
              <div className="flex items-center gap-3">
                <span className="text-3xl">{getRankIcon(rec.rank)}</span>
                <div>
                  <h3 className="text-lg font-semibold text-gray-900 dark:text-white">
                    {getRankLabel(rec.rank)}
                  </h3>
                  <div className="flex items-center gap-2 mt-1">
                    <span className="font-mono text-[var(--primary)]">
                      {rec.address}
                    </span>
                    <span className="text-sm text-gray-600 dark:text-gray-400">
                      ({rec.name})
                    </span>
                  </div>
                </div>
              </div>
              <div className="text-right">
                <div className="text-3xl font-bold text-[var(--primary)]">
                  {rec.score}
                </div>
                <div className="text-xs text-gray-600 dark:text-gray-400">
                  Score
                </div>
              </div>
            </div>

            <div className="grid grid-cols-3 gap-4 mb-4 p-4 rounded-lg bg-white/30 dark:bg-gray-800/30">
              <div>
                <div className="text-xs text-gray-600 dark:text-gray-400 mb-1">
                  Average
                </div>
                <div className="text-lg font-semibold text-gray-900 dark:text-white">
                  {rec.metrics.avg}ms
                </div>
              </div>
              <div>
                <div className="text-xs text-gray-600 dark:text-gray-400 mb-1">
                  P95
                </div>
                <div className="text-lg font-semibold text-gray-900 dark:text-white">
                  {rec.metrics.p95}ms
                </div>
              </div>
              <div>
                <div className="text-xs text-gray-600 dark:text-gray-400 mb-1">
                  Success
                </div>
                <div className="text-lg font-semibold text-[var(--success)]">
                  {rec.metrics.success}%
                </div>
              </div>
            </div>

            <div className="space-y-2 mb-4">
              {rec.reasons.map((reason, index) => (
                <div
                  key={index}
                  className="flex items-start gap-2 text-sm text-gray-700 dark:text-gray-300"
                >
                  <CheckCircle2 className="w-4 h-4 text-[var(--success)] mt-0.5 flex-shrink-0" />
                  <span>{reason}</span>
                </div>
              ))}
            </div>

            {rec.rank === 1 && (
              <Button variant="primary" className="w-full">
                Apply to System
              </Button>
            )}
          </GlassCard>
        ))}
      </div>
    </div>
  );
}
