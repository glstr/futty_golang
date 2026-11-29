import type { PetAction, PetMode } from './types'

export type BehaviorSnapshot = {
  x: number
  y: number
  facing: 1 | -1
  action: PetAction
  mode: PetMode
}

export type BehaviorOptions = {
  hit: number
  reducedMotion: boolean
  coarsePointer: boolean
  getMode: () => PetMode
  onChange: (s: BehaviorSnapshot) => void
}

type Phase =
  | 'chase'
  | 'flee'
  | 'stand'
  | 'yawn'
  | 'sleep'
  | 'rest'
  | 'drag'
  | 'fall'
  | 'land'

const SPEED = 220
const STOP_DIST = 28
const MARGIN = 8
const GRAVITY = 1800
const YAWN_AFTER = 4000
const YAWN_MS = 1500
const LAND_MS = 180
const DRAG_THRESH = 6
const CORNER_GAP = 24

/** 视口右下角默认落点（宠物左上角坐标） */
export function defaultPetPos(hit: number): { x: number; y: number } {
  const vv = typeof window !== 'undefined' ? window.visualViewport : null
  const w = vv?.width ?? (typeof window !== 'undefined' ? window.innerWidth : 800)
  const h = vv?.height ?? (typeof window !== 'undefined' ? window.innerHeight : 600)
  return {
    x: Math.max(MARGIN, w - hit - CORNER_GAP),
    y: Math.max(MARGIN, h - hit - CORNER_GAP),
  }
}

export class BehaviorController {
  private x = 0
  private y = 0
  private vx = 0
  private vy = 0
  private facing: 1 | -1 = 1
  private phase: Phase = 'stand'
  private action: PetAction = 'stand'
  private pointer = { x: 0, y: 0, movedAt: performance.now() }
  private raf = 0
  private lastTs = 0
  private yawnAt = 0
  private landUntil = 0
  private dragging = false
  private dragOrigin = { x: 0, y: 0 }
  private pointerSamples: { t: number; x: number; y: number }[] = []
  private grab = { dx: 0, dy: 0 }
  private opts: BehaviorOptions
  private hitEl: HTMLElement | null = null
  private paused = false

  constructor(opts: BehaviorOptions) {
    this.opts = opts
    const corner = defaultPetPos(opts.hit)
    this.x = corner.x
    this.y = corner.y
    // 指针初值对准宠物中心，避免一加载就朝 (0,0) 追过去
    this.pointer = {
      x: this.x + opts.hit / 2,
      y: this.y + opts.hit / 2,
      movedAt: performance.now(),
    }
  }

  attach(hitEl: HTMLElement) {
    this.hitEl = hitEl
    window.addEventListener('pointermove', this.onPointerMove, { passive: true })
    window.addEventListener('resize', this.onResize)
    hitEl.addEventListener('pointerdown', this.onPointerDown)
    this.raf = requestAnimationFrame(this.loop)
    this.emit()
  }

  setPaused(p: boolean) {
    this.paused = p
  }

  setHit(hit: number) {
    this.opts.hit = hit
    this.clamp()
    this.emit()
  }

  getSnapshot(): BehaviorSnapshot {
    return {
      x: this.x,
      y: this.y,
      facing: this.facing,
      action: this.action,
      mode: this.opts.getMode(),
    }
  }

  destroy() {
    cancelAnimationFrame(this.raf)
    window.removeEventListener('pointermove', this.onPointerMove)
    window.removeEventListener('resize', this.onResize)
    this.hitEl?.removeEventListener('pointerdown', this.onPointerDown)
    window.removeEventListener('pointermove', this.onDragMove)
    window.removeEventListener('pointerup', this.onPointerUp)
  }

  private emit() {
    this.opts.onChange(this.getSnapshot())
  }

  private setAction(a: PetAction) {
    if (this.action === a) return
    this.action = a
    this.emit()
  }

  private viewport() {
    const vv = window.visualViewport
    return {
      w: vv?.width ?? window.innerWidth,
      h: vv?.height ?? window.innerHeight,
    }
  }

  private clamp() {
    const { w, h } = this.viewport()
    const hit = this.opts.hit
    this.x = Math.min(w - hit - MARGIN, Math.max(MARGIN, this.x))
    this.y = Math.min(h - hit - MARGIN, Math.max(MARGIN, this.y))
  }

  private onResize = () => {
    this.clamp()
    this.emit()
  }

  private onPointerMove = (e: PointerEvent) => {
    const dx = e.clientX - this.pointer.x
    const dy = e.clientY - this.pointer.y
    this.pointer.x = e.clientX
    this.pointer.y = e.clientY
    if (Math.hypot(dx, dy) > 8) this.pointer.movedAt = performance.now()
  }

  private onPointerDown = (e: PointerEvent) => {
    if (e.button !== 0) return
    e.preventDefault()
    e.stopPropagation()
    this.dragOrigin = { x: e.clientX, y: e.clientY }
    this.grab = { dx: e.clientX - this.x, dy: e.clientY - this.y }
    this.pointerSamples = [{ t: performance.now(), x: e.clientX, y: e.clientY }]
    this.dragging = false
    ;(e.target as HTMLElement).setPointerCapture?.(e.pointerId)
    window.addEventListener('pointermove', this.onDragMove)
    window.addEventListener('pointerup', this.onPointerUp)
  }

  private onDragMove = (e: PointerEvent) => {
    const dist = Math.hypot(e.clientX - this.dragOrigin.x, e.clientY - this.dragOrigin.y)
    if (!this.dragging && dist > DRAG_THRESH) {
      this.dragging = true
      this.phase = 'drag'
      this.setAction('drag')
    }
    if (this.dragging) {
      this.x = e.clientX - this.grab.dx
      this.y = e.clientY - this.grab.dy
      this.clamp()
      this.pointerSamples.push({ t: performance.now(), x: e.clientX, y: e.clientY })
      if (this.pointerSamples.length > 5) this.pointerSamples.shift()
      this.emit()
    }
  }

  private onPointerUp = (e: PointerEvent) => {
    window.removeEventListener('pointermove', this.onDragMove)
    window.removeEventListener('pointerup', this.onPointerUp)
    const dist = Math.hypot(e.clientX - this.dragOrigin.x, e.clientY - this.dragOrigin.y)
    const dt = performance.now() - (this.pointerSamples[0]?.t || performance.now())

    if (!this.dragging && dist <= DRAG_THRESH && dt < 400) {
      // short click → cycle mode (handled by UI via custom event)
      this.hitEl?.dispatchEvent(new CustomEvent('pet-tap', { bubbles: true }))
      return
    }

    if (this.dragging) {
      const samples = this.pointerSamples
      const last = samples[samples.length - 1]
      let prev = samples[0]
      for (let i = samples.length - 1; i >= 0; i--) {
        if (last.t - samples[i].t >= 80) {
          prev = samples[i]
          break
        }
      }
      const t = Math.max(16, last.t - prev.t)
      this.vx = ((last.x - prev.x) / t) * 1000
      this.vy = ((last.y - prev.y) / t) * 1000
      const speed = Math.hypot(this.vx, this.vy)
      if (speed > 1400) {
        const s = 1400 / speed
        this.vx *= s
        this.vy *= s
      }
      this.phase = 'fall'
      this.setAction('fall')
    }
    this.dragging = false
  }

  private loop = (ts: number) => {
    this.raf = requestAnimationFrame(this.loop)
    if (!this.lastTs) this.lastTs = ts
    const dt = Math.min(0.05, (ts - this.lastTs) / 1000)
    this.lastTs = ts

    if (this.paused || this.opts.reducedMotion) {
      this.setAction('stand')
      return
    }

    if (this.phase === 'drag') return

    if (this.phase === 'fall') {
      this.stepFall(dt)
      return
    }

    if (this.phase === 'land') {
      if (performance.now() >= this.landUntil) {
        this.phase = 'stand'
        this.setAction('stand')
      }
      return
    }

    if (this.phase === 'yawn') {
      if (performance.now() >= this.yawnAt) {
        this.phase = 'sleep'
        this.setAction('sleep')
      }
      return
    }

    const mode = this.opts.getMode()
    const now = performance.now()
    const idle = now - this.pointer.movedAt

    if (this.phase === 'sleep') {
      if (idle < 200) {
        this.phase = mode === 'rest' ? 'rest' : 'stand'
        this.setAction('stand')
      }
      return
    }

    if (mode === 'rest' || this.opts.coarsePointer) {
      this.phase = 'rest'
      if (idle >= YAWN_AFTER) {
        this.phase = 'yawn'
        this.yawnAt = now + YAWN_MS
        this.setAction('yawn')
      } else {
        this.setAction('stand')
      }
      this.emit()
      return
    }

    const cx = this.x + this.opts.hit / 2
    const cy = this.y + this.opts.hit / 2
    let tx = this.pointer.x
    let ty = this.pointer.y
    if (mode === 'flee') {
      tx = cx - (this.pointer.x - cx)
      ty = cy - (this.pointer.y - cy)
    }
    const dx = tx - cx
    const dy = ty - cy
    const dist = Math.hypot(dx, dy)

    if (dist > STOP_DIST) {
      const step = Math.min(dist, SPEED * dt)
      this.x += (dx / dist) * step
      this.y += (dy / dist) * step
      this.facing = dx < 0 ? -1 : 1
      this.clamp()
      this.phase = mode === 'flee' ? 'flee' : 'chase'
      this.setAction('walk')
      this.emit()
    } else {
      this.phase = 'stand'
      this.facing = this.pointer.x < cx ? -1 : 1
      if (idle >= YAWN_AFTER) {
        this.phase = 'yawn'
        this.yawnAt = now + YAWN_MS
        this.setAction('yawn')
      } else {
        this.setAction('stand')
      }
      this.emit()
    }
  }

  private stepFall(dt: number) {
    this.vx *= Math.pow(0.985, dt * 60)
    this.vy += GRAVITY * dt
    this.x += this.vx * dt
    this.y += this.vy * dt
    const { w, h } = this.viewport()
    const hit = this.opts.hit

    if (this.x < MARGIN) {
      this.x = MARGIN
      this.vx *= -0.45
    }
    if (this.x > w - hit - MARGIN) {
      this.x = w - hit - MARGIN
      this.vx *= -0.45
    }
    if (this.y < MARGIN) {
      this.y = MARGIN
      this.vy *= -0.45
    }
    if (this.y >= h - hit - MARGIN) {
      this.y = h - hit - MARGIN
      this.vy = 0
      this.vx *= 0.4
      this.phase = 'land'
      this.landUntil = performance.now() + LAND_MS
      this.setAction('land')
    } else {
      this.facing = this.vx < 0 ? -1 : 1
      this.setAction('fall')
    }
    this.emit()
  }
}
