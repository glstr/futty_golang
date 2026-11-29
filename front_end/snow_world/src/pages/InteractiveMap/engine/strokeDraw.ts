import type { FreeStroke } from '../data/demoMap'

export function paintStrokes(ctx: CanvasRenderingContext2D, strokes: FreeStroke[]) {
  for (const s of strokes) {
    if (s.points.length < 2) continue
    ctx.beginPath()
    ctx.moveTo(s.points[0].x, s.points[0].y)
    for (let i = 1; i < s.points.length; i++) ctx.lineTo(s.points[i].x, s.points[i].y)
    ctx.strokeStyle = s.color
    ctx.lineWidth = s.width
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'
    ctx.stroke()
  }
}

export function hitStroke(strokes: FreeStroke[], x: number, y: number): FreeStroke | null {
  for (let i = strokes.length - 1; i >= 0; i--) {
    const s = strokes[i]
    const tol = Math.max(8, s.width)
    for (const pt of s.points) {
      if (Math.hypot(pt.x - x, pt.y - y) < tol) return s
    }
  }
  return null
}
