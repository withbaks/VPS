"use client";

export function Sparkline({
  values,
  stroke = "var(--foreground)",
}: {
  values: number[];
  stroke?: string;
}) {
  if (values.length < 2) {
    return (
      <div className="flex h-10 items-center font-mono text-[11px] text-muted-foreground">
        collecting…
      </div>
    );
  }
  const max = Math.max(...values, 0.01);
  const min = Math.min(...values, 0);
  const span = Math.max(max - min, 0.01);
  const w = 160;
  const h = 40;
  const pts = values
    .map((v, i) => {
      const x = (i / (values.length - 1)) * w;
      const y = h - ((v - min) / span) * (h - 4) - 2;
      return `${x},${y}`;
    })
    .join(" ");
  return (
    <svg viewBox={`0 0 ${w} ${h}`} className="h-10 w-40 overflow-visible" aria-hidden>
      <polyline
        fill="none"
        stroke={stroke}
        strokeWidth="2"
        strokeLinejoin="round"
        strokeLinecap="round"
        points={pts}
      />
    </svg>
  );
}
