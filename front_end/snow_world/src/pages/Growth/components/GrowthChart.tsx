import type { CurveLine, GrowthPoint } from '../../../config/api'

const COLORS: Record<string, string> = { p3: '#E7C36A', p15: '#C9B59A', p50: '#7DB89A', p85: '#C9B59A', p97: '#E7C36A' }

export default function GrowthChart({
  lines,
  points,
}: {
  lines: { key: string; data: CurveLine[] }[]
  points: GrowthPoint[]
}) {
  const w = 640
  const h = 280
  const pad = { l: 36, r: 12, t: 12, b: 28 }
  const all = lines.flatMap((l) => l.data.map((d) => d.value)).concat(points.map((p) => p.value))
  if (all.length === 0) return <p className="gr-empty">还没有曲线数据</p>
  const minY = Math.min(...all)
  const maxY = Math.max(...all)
  const maxX = Math.max(24, ...lines.flatMap((l) => l.data.map((d) => d.month)), ...points.map((p) => p.month))
  const x = (m: number) => pad.l + (m / maxX) * (w - pad.l - pad.r)
  const y = (v: number) => pad.t + (1 - (v - minY) / (maxY - minY || 1)) * (h - pad.t - pad.b)
  return (
    <svg className="gr-chart" viewBox={`0 0 ${w} ${h}`} role="img" aria-label="成长曲线">
      {lines.map((line) => (
        <polyline
          key={line.key}
          fill="none"
          stroke={COLORS[line.key] || '#ccc'}
          strokeWidth={line.key === 'p50' ? 2.4 : 1.2}
          points={line.data.map((d) => `${x(d.month)},${y(d.value)}`).join(' ')}
        />
      ))}
      {points.map((p) => (
        <circle key={p.date} cx={x(p.month)} cy={y(p.value)} r={4} fill="#F6C6C6" stroke="#5A4B43" />
      ))}
    </svg>
  )
}
