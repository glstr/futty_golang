import type { MapLabel, MapPolygon, MapPolyline, Stamp, StampKind } from '../data/demoMap'

export const STAMP_LABEL: Record<StampKind, string> = {
  city: '城池',
  peak: '山峰',
  tree: '树',
  monster: '怪物',
  mark: '标记',
}

export function paintStamp(ctx: CanvasRenderingContext2D, s: Stamp) {
  ctx.save()
  ctx.translate(s.x, s.y)
  ctx.scale((s.flipX ? -1 : 1) * s.scale, s.scale)
  ctx.lineWidth = 2
  ctx.strokeStyle = '#1b2430'
  if (s.kind === 'city') {
    ctx.fillStyle = '#d7c4a3'
    ctx.fillRect(-10, -6, 20, 14)
    ctx.strokeRect(-10, -6, 20, 14)
    ctx.fillStyle = '#8b3a3a'
    ctx.beginPath()
    ctx.moveTo(-12, -6)
    ctx.lineTo(0, -16)
    ctx.lineTo(12, -6)
    ctx.fill()
  } else if (s.kind === 'peak') {
    ctx.fillStyle = '#9aa0a6'
    ctx.beginPath()
    ctx.moveTo(0, -16)
    ctx.lineTo(14, 10)
    ctx.lineTo(-14, 10)
    ctx.fill()
    ctx.stroke()
    ctx.fillStyle = '#f4f7fb'
    ctx.beginPath()
    ctx.moveTo(0, -16)
    ctx.lineTo(5, -6)
    ctx.lineTo(-5, -6)
    ctx.fill()
  } else if (s.kind === 'tree') {
    ctx.fillStyle = '#6b4a2b'
    ctx.fillRect(-2, 2, 4, 10)
    ctx.fillStyle = '#2f6b45'
    ctx.beginPath()
    ctx.arc(0, -2, 10, 0, Math.PI * 2)
    ctx.fill()
  } else if (s.kind === 'monster') {
    ctx.fillStyle = '#c45b5b'
    ctx.beginPath()
    ctx.arc(0, 0, 10, 0, Math.PI * 2)
    ctx.fill()
    ctx.fillStyle = '#1b2430'
    ctx.fillRect(-4, -3, 2, 2)
    ctx.fillRect(2, -3, 2, 2)
  } else {
    ctx.fillStyle = '#e0c87a'
    ctx.beginPath()
    ctx.moveTo(0, -12)
    ctx.lineTo(4, 0)
    ctx.lineTo(0, 10)
    ctx.lineTo(-4, 0)
    ctx.fill()
  }
  ctx.restore()
}

export function paintLabels(ctx: CanvasRenderingContext2D, labels: MapLabel[]) {
  for (const lb of labels) {
    ctx.save()
    ctx.fillStyle = '#f4efe4'
    ctx.font = `${lb.size}px sans-serif`
    ctx.fillText(lb.text, lb.x, lb.y)
    ctx.restore()
  }
}

export function paintVectors(ctx: CanvasRenderingContext2D, lines: MapPolyline[], polys: MapPolygon[]) {
  for (const p of polys) {
    if (p.points.length < 3) continue
    ctx.beginPath()
    ctx.moveTo(p.points[0].x, p.points[0].y)
    for (let i = 1; i < p.points.length; i++) ctx.lineTo(p.points[i].x, p.points[i].y)
    ctx.closePath()
    ctx.fillStyle = p.fill
    ctx.fill()
  }
  for (const line of lines) {
    if (line.points.length < 2) continue
    ctx.beginPath()
    ctx.moveTo(line.points[0].x, line.points[0].y)
    for (let i = 1; i < line.points.length; i++) ctx.lineTo(line.points[i].x, line.points[i].y)
    ctx.strokeStyle = line.color
    ctx.lineWidth = line.width
    ctx.setLineDash(line.dashed ? [6, 4] : [])
    ctx.stroke()
    ctx.setLineDash([])
  }
}
