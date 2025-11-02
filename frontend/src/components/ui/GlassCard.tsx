import type { ReactNode } from "react";

interface GlassCardProps {
  children: ReactNode;
  className?: string;
  hover?: boolean;
}

export default function GlassCard({ children, className = "", hover = false }: GlassCardProps) {
  return (
    <div
      className={`
        backdrop-blur-2xl bg-white/30 dark:bg-gray-900/30
        border border-white/30 dark:border-white/20
        rounded-xl shadow-2xl
        ${hover ? "transition-all duration-300 hover:shadow-[0_20px_60px_rgba(0,0,0,0.3)] hover:scale-[1.02] hover:bg-white/40" : ""}
        ${className}
      `}
    >
      {children}
    </div>
  );
}
