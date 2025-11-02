import { CheckCircle2, AlertCircle, Info, X } from "lucide-react";
import type { ReactNode } from "react";

interface ToastProps {
  type?: "success" | "error" | "info";
  message: string;
  onClose?: () => void;
}

export default function Toast({ type = "info", message, onClose }: ToastProps) {
  const icons: Record<string, ReactNode> = {
    success: <CheckCircle2 className="w-5 h-5 text-[var(--success)]" />,
    error: <AlertCircle className="w-5 h-5 text-[var(--danger)]" />,
    info: <Info className="w-5 h-5 text-[var(--primary)]" />,
  };

  const colors = {
    success: "border-[var(--success)]/50",
    error: "border-[var(--danger)]/50",
    info: "border-[var(--primary)]/50",
  };

  return (
    <div
      className={`
        backdrop-blur-xl bg-white/90 dark:bg-gray-900/90
        border ${colors[type]} rounded-xl shadow-2xl
        p-4 flex items-center gap-3 min-w-[300px] max-w-md
        animate-in slide-in-from-top-5 duration-300
      `}
    >
      {icons[type]}
      <p className="flex-1 text-sm text-gray-900 dark:text-white">{message}</p>
      {onClose && (
        <button
          onClick={onClose}
          className="p-1 rounded-lg hover:bg-white/20 dark:hover:bg-gray-800/20 transition-colors"
        >
          <X className="w-4 h-4 text-gray-600 dark:text-gray-400" />
        </button>
      )}
    </div>
  );
}
