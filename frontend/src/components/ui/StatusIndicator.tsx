interface StatusIndicatorProps {
  status: "online" | "slow" | "offline";
  size?: "sm" | "md" | "lg";
}

export default function StatusIndicator({ status, size = "md" }: StatusIndicatorProps) {
  const colors = {
    online: "bg-[var(--success)]",
    slow: "bg-[var(--warning)]",
    offline: "bg-[var(--danger)]"
  };
  
  const sizes = {
    sm: "w-2 h-2",
    md: "w-3 h-3",
    lg: "w-4 h-4"
  };

  return (
    <div className="relative inline-flex">
      <div className={`${sizes[size]} ${colors[status]} rounded-full`} />
      <div className={`${sizes[size]} ${colors[status]} rounded-full absolute animate-ping opacity-75`} />
    </div>
  );
}
