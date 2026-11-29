import type { TerrainFeature, TerrainKind } from '../data/demoMap'

export const TERRAIN_LABEL: Record<TerrainKind, string> = {
  plain: '平原',
  forest: '森林',
  water: '水域',
  river: '河流',
  mountain: '山脉',
  hills: '丘陵',
  snow: '雪地',
}

export const TERRAIN_FILL: Record<TerrainKind, string> = {
  plain: 'rgba(120, 150, 90, 0.45)',
  forest: 'rgba(40, 90, 55, 0.55)',
  water: 'rgba(55, 110, 170, 0.5)',
  river: 'rgba(70, 140, 200, 0.85)',
  mountain: 'rgba(110, 105, 100, 0.55)',
  hills: 'rgba(130, 140, 90, 0.45)',
  snow: 'rgba(230, 236, 242, 0.55)',
}

export function paintTerrain(
  ctx: CanvasRenderingContext2D,
  features: TerrainFeature[],
  opts?: { alpha?: number },
) {
  const a = opts?.alpha ?? 1
  for (const f of features) {
    ctx.save()
    ctx.globalAlpha = a
    if (f.shape === 'blob') {
      ctx.fillStyle = TERRAIN_FILL[f.kind]
      ctx.beginPath()
      ctx.ellipse(f.x, f.y, f.r, f.r * (f.kind === 'mountain' ? 0.7 : 0.85), 0, 0, Math.PI * 2)
      ctx.fill()
      if (f.kind === 'mountain') {
        ctx.strokeStyle = 'rgba(60,55,50,0.45)'
        ctx.lineWidth = 2
        ctx.beginPath()
        ctx.moveTo(f.x - f.r * 0.6, f.y + f.r * 0.2)
        ctx.lineTo(f.x, f.y - f.r * 0.55)
        ctx.lineTo(f.x + f.r * 0.6, f.y + f.r * 0.2)
        ctx.stroke()
      }
      if (f.kind === 'forest') {
        ctx.fillStyle = 'rgba(20, 70, 40, 0.35)'
        for (let i = 0; i < 5; i++) {
          const ang = (i / 5) * Math.PI * 2
          const px = f.x + Math.cos(ang) * f.r * 0.45
          const py = f.y + Math.sin(ang) * f.r * 0.35
          ctx.beginPath()
          ctx.arc(px, py, f.r * 0.18, 0, Math.PI * 2)
          ctx.fill()
        }
      }
    } else {
      if (f.points.length < 2) {
        ctx.restore()
        continue
      }
      ctx.strokeStyle = TERRAIN_FILL.river
      ctx.lineWidth = f.width
      ctx.lineCap = 'round'
      ctx.lineJoin = 'round'
      ctx.beginPath()
      ctx.moveTo(f.points[0].x, f.points[0].y)
      for (let i = 1; i < f.points.length; i++) ctx.lineTo(f.points[i].x, f.points[i].y)
      ctx.stroke()
    }
    ctx.restore()
  }
}

export function terrainSvgFill(kind: TerrainKind): string {
  return TERRAIN_FILL[kind]
}
