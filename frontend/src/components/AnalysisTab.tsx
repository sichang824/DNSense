import { useState } from "react";
import { Award, TrendingUp, Zap, CheckCircle2, RefreshCw } from "lucide-react";
import GlassCard from "./ui/GlassCard";
import Button from "./ui/Button";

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
  const [weights, setWeights] = useState({
    latency: 80,
    stability: 100,
    locality: 40,
  });

  const [recommendations] = useState<Recommendation[]>([
    {
      rank: 1,
      address: "1.1.1.1",
      name: "Cloudflare",
      score: 95,
      metrics: { avg: 12, p95: 18, success: 100 },
      reasons: [
        "Low jitter, excellent stability",
        "Excellent CDN affinity for global content",
        "Zero TCP fallback rate",
      ],
    },
    {
      rank: 2,
      address: "8.8.8.8",
      name: "Google",
      score: 92,
      metrics: { avg: 15, p95: 22, success: 98 },
      reasons: [
        "Consistent performance across tests",
        "Good CDN coverage",
        "Minimal packet loss",
      ],
    },
    {
      rank: 3,
      address: "119.29.29.29",
      name: "DNSPod",
      score: 88,
      metrics: { avg: 18, p95: 28, success: 97 },
      reasons: [
        "Excellent locality for China region",
        "Low latency to domestic sites",
        "Good stability under load",
      ],
    },
  ]);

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
          <h2 className="text-lg font-semibold text-gray-900 dark:text-white">Scoring Weights</h2>
          <Button variant="secondary" size="sm" icon={<RefreshCw className="w-4 h-4" />}>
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
              <span className="text-sm font-semibold text-[var(--primary)]">{weights.latency}%</span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={weights.latency}
              onChange={(e) => setWeights({ ...weights, latency: Number(e.target.value) })}
              className="w-full h-2 bg-white/30 dark:bg-gray-800/30 rounded-full appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:bg-[var(--primary)] [&::-webkit-slider-thumb]:cursor-pointer [&::-webkit-slider-thumb]:shadow-lg"
            />
          </div>

          <div>
            <div className="flex justify-between mb-2">
              <label className="text-sm font-medium text-gray-700 dark:text-gray-300 flex items-center gap-2">
                <TrendingUp className="w-4 h-4" />
                Stability
              </label>
              <span className="text-sm font-semibold text-[var(--primary)]">{weights.stability}%</span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={weights.stability}
              onChange={(e) => setWeights({ ...weights, stability: Number(e.target.value) })}
              className="w-full h-2 bg-white/30 dark:bg-gray-800/30 rounded-full appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:bg-[var(--primary)] [&::-webkit-slider-thumb]:cursor-pointer [&::-webkit-slider-thumb]:shadow-lg"
            />
          </div>

          <div>
            <div className="flex justify-between mb-2">
              <label className="text-sm font-medium text-gray-700 dark:text-gray-300 flex items-center gap-2">
                <Award className="w-4 h-4" />
                Locality
              </label>
              <span className="text-sm font-semibold text-[var(--primary)]">{weights.locality}%</span>
            </div>
            <input
              type="range"
              min="0"
              max="100"
              value={weights.locality}
              onChange={(e) => setWeights({ ...weights, locality: Number(e.target.value) })}
              className="w-full h-2 bg-white/30 dark:bg-gray-800/30 rounded-full appearance-none cursor-pointer [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:w-4 [&::-webkit-slider-thumb]:h-4 [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:bg-[var(--primary)] [&::-webkit-slider-thumb]:cursor-pointer [&::-webkit-slider-thumb]:shadow-lg"
            />
          </div>
        </div>
      </GlassCard>

      {/* Recommendations */}
      <div className="flex-1 overflow-y-auto space-y-4">
        {recommendations.map((rec) => (
          <GlassCard key={rec.address} hover className="p-6">
            <div className="flex items-start justify-between mb-4">
              <div className="flex items-center gap-3">
                <span className="text-3xl">{getRankIcon(rec.rank)}</span>
                <div>
                  <h3 className="text-lg font-semibold text-gray-900 dark:text-white">
                    {getRankLabel(rec.rank)}
                  </h3>
                  <div className="flex items-center gap-2 mt-1">
                    <span className="font-mono text-[var(--primary)]">{rec.address}</span>
                    <span className="text-sm text-gray-600 dark:text-gray-400">({rec.name})</span>
                  </div>
                </div>
              </div>
              <div className="text-right">
                <div className="text-3xl font-bold text-[var(--primary)]">{rec.score}</div>
                <div className="text-xs text-gray-600 dark:text-gray-400">Score</div>
              </div>
            </div>

            <div className="grid grid-cols-3 gap-4 mb-4 p-4 rounded-lg bg-white/30 dark:bg-gray-800/30">
              <div>
                <div className="text-xs text-gray-600 dark:text-gray-400 mb-1">Average</div>
                <div className="text-lg font-semibold text-gray-900 dark:text-white">{rec.metrics.avg}ms</div>
              </div>
              <div>
                <div className="text-xs text-gray-600 dark:text-gray-400 mb-1">P95</div>
                <div className="text-lg font-semibold text-gray-900 dark:text-white">{rec.metrics.p95}ms</div>
              </div>
              <div>
                <div className="text-xs text-gray-600 dark:text-gray-400 mb-1">Success</div>
                <div className="text-lg font-semibold text-[var(--success)]">{rec.metrics.success}%</div>
              </div>
            </div>

            <div className="space-y-2 mb-4">
              {rec.reasons.map((reason, index) => (
                <div key={index} className="flex items-start gap-2 text-sm text-gray-700 dark:text-gray-300">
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
