import type { MemorySample } from '../../types';

export function MiniSparkline({ samples, emptyLabel }: { samples?: MemorySample[]; emptyLabel: string }) {
  if (!samples || samples.length < 2) {
    return (
      <div className="font-mono-tech text-[11px]" style={{ color: 'var(--text-muted)' }}>
        {emptyLabel}
      </div>
    );
  }
  const vals = samples.map((s) => s.mb);
  const min = Math.min(...vals);
  const max = Math.max(...vals);
  const span = Math.max(max - min, 1);
  const w = 240;
  const h = 36;
  const pts = vals
    .map((v, i) => {
      const x = (i / (vals.length - 1)) * w;
      const y = h - 4 - ((v - min) / span) * (h - 8);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(' ');

  return (
    <svg width="100%" height={h} viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none" className="overflow-visible">
      <polyline
        fill="none"
        stroke="var(--accent-signal)"
        strokeWidth="1.6"
        strokeLinecap="round"
        strokeLinejoin="round"
        points={pts}
      />
    </svg>
  );
}
