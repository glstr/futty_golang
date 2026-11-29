import { useCallback, useEffect, useRef, useState } from 'react'
import type { NovelStoryMap as StoryMapDoc, NovelStoryStamp, NovelStoryTerrain } from '../../config/api'
import {
  clampCanvasSize,
  type FreeStroke,
  type GridMode,
  type MapLabel,
  type MapPolygon,
  type MapPolyline,
  type Stamp,
  type StampKind,
  type TerrainFeature,
  type TerrainKind,
} from '../InteractiveMap/data/demoMap'
import { generateContinent } from '../InteractiveMap/engine/continentGen'
import { paintLabels, paintStamp, paintVectors, STAMP_LABEL } from '../InteractiveMap/engine/stampDraw'
import { hitStroke, paintStrokes } from '../InteractiveMap/engine/strokeDraw'
import { paintTerrain } from '../InteractiveMap/engine/terrainDraw'

type Tool =
  | 'select'
  | 'stamp_city'
  | 'stamp_peak'
  | 'stamp_tree'
  | 'stamp_monster'
  | 'stamp_mark'
  | 'polyline'
  | 'polygon'
  | 'text'
  | 'free_draw'
  | 'eraser'

type LayerKey = 'terrain' | 'stamps' | 'vectors' | 'labels' | 'strokes'

const LAYER_LABEL: Record<LayerKey, string> = {
  terrain: '地形',
  stamps: '印章',
  vectors: '线面',
  labels: '文字',
  strokes: '自由画笔',
}

const TOOLS: { id: Tool; label: string }[] = [
  { id: 'select', label: '选择' },
  { id: 'stamp_city', label: '城' },
  { id: 'stamp_peak', label: '山' },
  { id: 'stamp_tree', label: '树' },
  { id: 'stamp_monster', label: '怪' },
  { id: 'stamp_mark', label: '标记' },
  { id: 'polyline', label: '折线' },
  { id: 'polygon', label: '色块' },
  { id: 'text', label: '文字' },
  { id: 'free_draw', label: '自由画' },
  { id: 'eraser', label: '橡皮' },
]

function uid(prefix: string) {
  return `${prefix}_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`
}

function draftKey(novelId: string) {
  return `snow_novel_map_draft_${novelId}`
}

export function emptyStoryMap(width = 900, height = 560): StoryMapDoc {
  return {
    width: clampCanvasSize(width),
    height: clampCanvasSize(height),
    grid: 'none',
    layers: {
      terrain: { visible: true, locked: false },
      stamps: { visible: true, locked: false },
      vectors: { visible: true, locked: false },
      labels: { visible: true, locked: false },
      strokes: { visible: true, locked: false },
    },
    terrain: [],
    stamps: [],
    polylines: [],
    polygons: [],
    labels: [],
    strokes: [],
  }
}

function normalizeMap(raw?: StoryMapDoc | null): StoryMapDoc {
  const base = emptyStoryMap(raw?.width, raw?.height)
  if (!raw) return base
  return {
    ...base,
    ...raw,
    width: clampCanvasSize(raw.width || 900),
    height: clampCanvasSize(raw.height || 560),
    grid: raw.grid || 'none',
    layers: Object.fromEntries(
      (['terrain', 'stamps', 'vectors', 'labels', 'strokes'] as LayerKey[]).map((k) => [
        k,
        {
          visible: raw.layers?.[k]?.visible !== false,
          locked: !!raw.layers?.[k]?.locked,
        },
      ]),
    ) as StoryMapDoc['layers'],
    terrain: raw.terrain || [],
    stamps: raw.stamps || [],
    polylines: raw.polylines || [],
    polygons: raw.polygons || [],
    labels: raw.labels || [],
    strokes: raw.strokes || [],
  }
}

function toTerrain(list: NovelStoryTerrain[]): TerrainFeature[] {
  return list.map((t) => {
    if (t.shape === 'path') {
      return { id: t.id, kind: 'river' as const, shape: 'path' as const, points: t.points, width: t.width }
    }
    return {
      id: t.id,
      kind: t.kind as Exclude<TerrainKind, 'river'>,
      shape: 'blob' as const,
      x: t.x,
      y: t.y,
      r: t.r,
    }
  })
}

function toStamps(list: NovelStoryStamp[]): Stamp[] {
  return list.map((s) => ({
    id: s.id,
    kind: s.kind,
    x: s.x,
    y: s.y,
    scale: s.scale || 1,
    flipX: !!s.flip_x,
    locked: !!s.locked,
    node_id: s.node_id,
  }))
}

function paintGrid(ctx: CanvasRenderingContext2D, grid: GridMode, w: number, h: number) {
  if (grid === 'none') return
  ctx.save()
  ctx.strokeStyle = 'rgba(42,36,28,0.18)'
  ctx.lineWidth = 1
  if (grid === 'square') {
    for (let x = 0; x <= w; x += 50) {
      ctx.beginPath()
      ctx.moveTo(x, 0)
      ctx.lineTo(x, h)
      ctx.stroke()
    }
    for (let y = 0; y <= h; y += 50) {
      ctx.beginPath()
      ctx.moveTo(0, y)
      ctx.lineTo(w, y)
      ctx.stroke()
    }
  } else {
    const r = 28
    for (let row = 0; row < Math.ceil(h / 60) + 1; row++) {
      for (let col = 0; col < Math.ceil(w / 70) + 1; col++) {
        const cx = 60 + col * 70 + (row % 2) * 35
        const cy = 50 + row * 60
        ctx.beginPath()
        for (let k = 0; k < 6; k++) {
          const a = (Math.PI / 3) * k
          const px = cx + Math.cos(a) * r
          const py = cy + Math.sin(a) * r
          if (k === 0) ctx.moveTo(px, py)
          else ctx.lineTo(px, py)
        }
        ctx.closePath()
        ctx.stroke()
      }
    }
  }
  ctx.restore()
}

function hitTerrain(terrain: NovelStoryTerrain[], x: number, y: number): NovelStoryTerrain | null {
  for (let i = terrain.length - 1; i >= 0; i--) {
    const t = terrain[i]
    if (t.shape === 'blob') {
      if (Math.hypot(t.x - x, t.y - y) <= t.r) return t
    } else {
      for (const pt of t.points) {
        if (Math.hypot(pt.x - x, pt.y - y) < Math.max(10, t.width)) return t
      }
    }
  }
  return null
}

function hitStamp(stamps: NovelStoryStamp[], x: number, y: number): NovelStoryStamp | null {
  for (let i = stamps.length - 1; i >= 0; i--) {
    const s = stamps[i]
    if (Math.hypot(s.x - x, s.y - y) < 18 * (s.scale || 1)) return s
  }
  return null
}

type Props = {
  novelId: string
  value?: StoryMapDoc | null
  nodes: { id: string; title: string }[]
  readOnly?: boolean
  onChange?: (next: StoryMapDoc) => void
}

export default function NovelStoryMap({ novelId, value, nodes, readOnly = false, onChange }: Props) {
  const [map, setMap] = useState<StoryMapDoc>(() => {
    if (!readOnly) {
      try {
        const raw = localStorage.getItem(draftKey(novelId))
        if (raw) return normalizeMap(JSON.parse(raw) as StoryMapDoc)
      } catch {
        /* ignore */
      }
    }
    return normalizeMap(value)
  })
  const [tool, setTool] = useState<Tool>('select')
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [msg, setMsg] = useState(readOnly ? '只读故事地图' : '选工具后在画布上操作')
  const [autoSave, setAutoSave] = useState(true)
  const [present, setPresent] = useState(false)
  const [strokeColor, setStrokeColor] = useState('#6b3a2a')
  const [strokeWidth, setStrokeWidth] = useState(4)
  const [chain, setChain] = useState<{ x: number; y: number }[]>([])
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const mapRef = useRef(map)
  mapRef.current = map
  const toolRef = useRef(tool)
  toolRef.current = tool
  const chainRef = useRef(chain)
  chainRef.current = chain
  const drawing = useRef<{ mode: 'stroke' | 'drag'; id?: string; points?: { x: number; y: number }[] } | null>(null)

  const commit = useCallback((next: StoryMapDoc, note?: string) => {
    const normalized = normalizeMap(next)
    setMap(normalized)
    mapRef.current = normalized
    onChange?.(normalized)
    if (note) setMsg(note)
  }, [onChange])

  useEffect(() => {
    if (readOnly) {
      setMap(normalizeMap(value))
    }
  }, [readOnly, value])

  useEffect(() => {
    if (readOnly || !autoSave || !novelId) return
    const t = window.setInterval(() => {
      try {
        localStorage.setItem(draftKey(novelId), JSON.stringify(mapRef.current))
        setMsg((m) => (m.includes('草稿') ? m : '本机草稿已自动保存'))
      } catch {
        /* ignore */
      }
    }, 30000)
    return () => window.clearInterval(t)
  }, [autoSave, novelId, readOnly])

  const finishChain = useCallback(() => {
    const pts = chainRef.current
    const t = toolRef.current
    setChain([])
    if (pts.length < 2) return
    if (mapRef.current.layers.vectors.locked) {
      setMsg('线面层已锁定')
      return
    }
    const next = structuredClone(mapRef.current)
    if (t === 'polygon' && pts.length >= 3) {
      next.polygons.push({ id: uid('g'), points: pts, fill: 'rgba(107,58,42,0.28)' })
      commit(next, '已添加色块')
    } else if (t === 'polyline') {
      next.polylines.push({ id: uid('l'), points: pts, color: '#6b3a2a', width: 2 })
      commit(next, '已添加折线')
    }
  }, [commit])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      if (chainRef.current.length) finishChain()
      setTool('select')
      setMsg('已停止放置')
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [finishChain])

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    const w = map.width
    const h = map.height
    canvas.width = w
    canvas.height = h
    ctx.fillStyle = '#d9e4f0'
    ctx.fillRect(0, 0, w, h)
    paintGrid(ctx, map.grid, w, h)
    if (map.layers.terrain.visible) paintTerrain(ctx, toTerrain(map.terrain))
    if (map.layers.strokes.visible) paintStrokes(ctx, map.strokes as FreeStroke[])
    if (map.layers.vectors.visible) {
      paintVectors(ctx, map.polylines as MapPolyline[], map.polygons as MapPolygon[])
    }
    if (map.layers.stamps.visible) {
      for (const s of toStamps(map.stamps)) {
        paintStamp(ctx, s)
        if (s.id === selectedId) {
          ctx.save()
          ctx.strokeStyle = '#6b3a2a'
          ctx.lineWidth = 2
          ctx.strokeRect(s.x - 16 * s.scale, s.y - 20 * s.scale, 32 * s.scale, 36 * s.scale)
          ctx.restore()
        }
      }
    }
    if (map.layers.labels.visible) paintLabels(ctx, map.labels as MapLabel[])
    if (chain.length > 1) {
      ctx.beginPath()
      ctx.moveTo(chain[0].x, chain[0].y)
      for (let i = 1; i < chain.length; i++) ctx.lineTo(chain[i].x, chain[i].y)
      ctx.strokeStyle = '#6b3a2a'
      ctx.setLineDash([4, 4])
      ctx.stroke()
      ctx.setLineDash([])
    }
  }, [map, selectedId, chain])

  function localPos(e: React.PointerEvent<HTMLCanvasElement>) {
    const rect = canvasRef.current!.getBoundingClientRect()
    const scaleX = map.width / rect.width
    const scaleY = map.height / rect.height
    return { x: (e.clientX - rect.left) * scaleX, y: (e.clientY - rect.top) * scaleY }
  }

  function onPointerDown(e: React.PointerEvent<HTMLCanvasElement>) {
    if (readOnly || present) return
    const { x, y } = localPos(e)
    const m = mapRef.current
    const t = toolRef.current

    if (t === 'eraser') {
      if (!m.layers.strokes.locked) {
        const hit = hitStroke(m.strokes as FreeStroke[], x, y)
        if (hit) {
          commit({ ...m, strokes: m.strokes.filter((s) => s.id !== hit.id) }, '已擦除笔触')
          return
        }
      }
      if (!m.layers.terrain.locked) {
        const hit = hitTerrain(m.terrain, x, y)
        if (hit) {
          commit({ ...m, terrain: m.terrain.filter((s) => s.id !== hit.id) }, '已擦除地形')
        }
      }
      return
    }

    if (t.startsWith('stamp_')) {
      if (m.layers.stamps.locked) {
        setMsg('印章层已锁定')
        return
      }
      const kind = t.replace('stamp_', '') as StampKind
      const stamp: NovelStoryStamp = { id: uid('s'), kind, x, y, scale: 1 }
      commit({ ...m, stamps: [...m.stamps, stamp] }, `已放置${STAMP_LABEL[kind]}`)
      setSelectedId(stamp.id)
      return
    }

    if (t === 'text') {
      if (m.layers.labels.locked) {
        setMsg('文字层已锁定')
        return
      }
      const text = window.prompt('注记文字', '地名') || ''
      if (!text.trim()) return
      commit({
        ...m,
        labels: [...m.labels, { id: uid('lb'), text: text.slice(0, 40), x, y, size: 16 }],
      }, '已添加文字')
      return
    }

    if (t === 'polyline' || t === 'polygon') {
      setChain((c) => [...c, { x, y }])
      return
    }

    if (t === 'free_draw') {
      if (m.layers.strokes.locked) {
        setMsg('自由画笔层已锁定')
        return
      }
      drawing.current = { mode: 'stroke', points: [{ x, y }] }
      ;(e.target as HTMLCanvasElement).setPointerCapture(e.pointerId)
      return
    }

    if (t === 'select' && m.layers.stamps.visible && !m.layers.stamps.locked) {
      const hit = hitStamp(m.stamps, x, y)
      if (hit && !hit.locked) {
        setSelectedId(hit.id)
        drawing.current = { mode: 'drag', id: hit.id }
        ;(e.target as HTMLCanvasElement).setPointerCapture(e.pointerId)
        return
      }
      setSelectedId(hit?.id || null)
    }
  }

  function onPointerMove(e: React.PointerEvent<HTMLCanvasElement>) {
    if (!drawing.current || readOnly) return
    const { x, y } = localPos(e)
    if (drawing.current.mode === 'stroke' && drawing.current.points) {
      drawing.current.points.push({ x, y })
      const canvas = canvasRef.current
      const ctx = canvas?.getContext('2d')
      if (ctx && drawing.current.points.length > 1) {
        const pts = drawing.current.points
        ctx.beginPath()
        ctx.moveTo(pts[pts.length - 2].x, pts[pts.length - 2].y)
        ctx.lineTo(x, y)
        ctx.strokeStyle = strokeColor
        ctx.lineWidth = strokeWidth
        ctx.lineCap = 'round'
        ctx.stroke()
      }
      return
    }
    if (drawing.current.mode === 'drag' && drawing.current.id) {
      const next = structuredClone(mapRef.current)
      const s = next.stamps.find((x) => x.id === drawing.current!.id)
      if (s && !s.locked) {
        s.x = x
        s.y = y
        setMap(next)
        mapRef.current = next
      }
    }
  }

  function onPointerUp() {
    if (!drawing.current) return
    if (drawing.current.mode === 'stroke' && drawing.current.points && drawing.current.points.length > 1) {
      const next = structuredClone(mapRef.current)
      next.strokes.push({
        id: uid('sk'),
        points: drawing.current.points,
        color: strokeColor,
        width: strokeWidth,
      })
      commit(next, '已添加笔触')
    } else if (drawing.current.mode === 'drag') {
      onChange?.(mapRef.current)
      setMsg('已移动印章')
    }
    drawing.current = null
  }

  function generateLand() {
    if (!window.confirm('生成大陆会整图重置当前地图，确定吗？')) return
    const region = generateContinent(map.width, map.height)
    const stamps: NovelStoryStamp[] = (region.stamps || []).map((s) => ({
      id: s.id,
      kind: s.kind,
      x: s.x,
      y: s.y,
      scale: s.scale || 1,
      flip_x: !!s.flipX,
      locked: !!s.locked,
    }))
    commit({
      ...emptyStoryMap(map.width, map.height),
      width: map.width,
      height: map.height,
      layers: map.layers,
      grid: map.grid,
      terrain: region.terrain as NovelStoryTerrain[],
      stamps,
    }, '已生成大陆')
    setSelectedId(null)
  }

  function exportPng() {
    const canvas = canvasRef.current
    if (!canvas) return
    canvas.toBlob((blob) => {
      if (!blob) return
      const a = document.createElement('a')
      a.href = URL.createObjectURL(blob)
      a.download = `novel-map-${novelId || 'draft'}.png`
      a.click()
      URL.revokeObjectURL(a.href)
      setMsg('已导出 PNG')
    })
  }

  function clearLayer(key: LayerKey) {
    if (!window.confirm(`清空「${LAYER_LABEL[key]}」层？`)) return
    const next = structuredClone(map)
    if (key === 'terrain') next.terrain = []
    if (key === 'stamps') next.stamps = []
    if (key === 'vectors') {
      next.polylines = []
      next.polygons = []
    }
    if (key === 'labels') next.labels = []
    if (key === 'strokes') next.strokes = []
    commit(next, `已清空${LAYER_LABEL[key]}`)
    setSelectedId(null)
  }

  function patchSelected(patch: Partial<NovelStoryStamp>) {
    if (!selectedId) return
    const next = structuredClone(map)
    const s = next.stamps.find((x) => x.id === selectedId)
    if (!s || s.locked) return
    Object.assign(s, patch)
    commit(next)
  }

  const selected = map.stamps.find((s) => s.id === selectedId)

  return (
    <div className={present ? 'nv-map nv-map-present' : 'nv-map'}>
      {present && (
        <button type="button" className="nv-btn" onClick={() => setPresent(false)}>退出展示</button>
      )}
      {!readOnly && !present && (
        <>
          <div className="nv-row">
            <button type="button" className="nv-btn" onClick={generateLand}>生成大陆</button>
            <button type="button" className="nv-btn ghost" onClick={exportPng}>导出 PNG</button>
            <button type="button" className="nv-btn ghost" onClick={() => setPresent(true)}>展示</button>
            <label>
              格网
              <select
                value={map.grid}
                onChange={(e) => commit({ ...map, grid: e.target.value as GridMode })}
              >
                <option value="none">无</option>
                <option value="square">方格</option>
                <option value="hex">六边格</option>
              </select>
            </label>
            <label>
              宽
              <input
                type="number"
                step={50}
                min={600}
                max={1600}
                value={map.width}
                onChange={(e) => commit({ ...map, width: clampCanvasSize(Number(e.target.value)) })}
              />
            </label>
            <label>
              高
              <input
                type="number"
                step={50}
                min={600}
                max={1600}
                value={map.height}
                onChange={(e) => commit({ ...map, height: clampCanvasSize(Number(e.target.value)) })}
              />
            </label>
            <label className="nv-check">
              <input type="checkbox" checked={autoSave} onChange={(e) => setAutoSave(e.target.checked)} />
              自动保存本机草稿
            </label>
            {!autoSave && <span className="nv-msg">自动保存已关</span>}
          </div>
          <div className="nv-row">
            {TOOLS.map((t) => (
              <button
                key={t.id}
                type="button"
                className={tool === t.id ? 'nv-btn' : 'nv-btn ghost'}
                onClick={() => {
                  if (chain.length) finishChain()
                  setTool(t.id)
                }}
              >
                {t.label}
              </button>
            ))}
            <label>
              笔色
              <input type="color" value={strokeColor} onChange={(e) => setStrokeColor(e.target.value)} />
            </label>
            <label>
              线宽
              <input
                type="number"
                min={1}
                max={24}
                value={strokeWidth}
                onChange={(e) => setStrokeWidth(Number(e.target.value) || 4)}
              />
            </label>
          </div>
          <div className="nv-map-layers">
            {(Object.keys(LAYER_LABEL) as LayerKey[]).map((key) => (
              <div key={key} className="nv-row">
                <span>{LAYER_LABEL[key]}</span>
                <label className="nv-check">
                  <input
                    type="checkbox"
                    checked={map.layers[key].visible}
                    onChange={(e) => {
                      const next = structuredClone(map)
                      next.layers[key].visible = e.target.checked
                      commit(next)
                    }}
                  />
                  显示
                </label>
                <label className="nv-check">
                  <input
                    type="checkbox"
                    checked={map.layers[key].locked}
                    onChange={(e) => {
                      const next = structuredClone(map)
                      next.layers[key].locked = e.target.checked
                      commit(next)
                    }}
                  />
                  锁定
                </label>
                <button type="button" className="nv-btn ghost" onClick={() => clearLayer(key)}>清空</button>
              </div>
            ))}
          </div>
          {selected && (
            <div className="nv-form">
              <h4>印章 · {STAMP_LABEL[selected.kind]}</h4>
              <label>
                缩放
                <input
                  type="number"
                  min={0.5}
                  max={3}
                  step={0.1}
                  value={selected.scale}
                  disabled={!!selected.locked}
                  onChange={(e) => patchSelected({ scale: Number(e.target.value) || 1 })}
                />
              </label>
              <label className="nv-check">
                <input
                  type="checkbox"
                  checked={!!selected.flip_x}
                  disabled={!!selected.locked}
                  onChange={(e) => patchSelected({ flip_x: e.target.checked })}
                />
                翻转
              </label>
              <label className="nv-check">
                <input
                  type="checkbox"
                  checked={!!selected.locked}
                  onChange={(e) => {
                    const next = structuredClone(map)
                    const s = next.stamps.find((x) => x.id === selectedId)
                    if (s) s.locked = e.target.checked
                    commit(next)
                  }}
                />
                锁定印章
              </label>
              <label>
                挂接剧情节点
                <select
                  value={selected.node_id || ''}
                  disabled={!!selected.locked}
                  onChange={(e) => patchSelected({ node_id: e.target.value })}
                >
                  <option value="">无</option>
                  {nodes.map((n) => (
                    <option key={n.id} value={n.id}>{n.title || n.id}</option>
                  ))}
                </select>
              </label>
              <div className="nv-row">
                <button
                  type="button"
                  className="nv-btn ghost"
                  disabled={!!selected.locked}
                  onClick={() => {
                    const copy = { ...structuredClone(selected), id: uid('s'), x: selected.x + 20, y: selected.y + 20 }
                    commit({ ...map, stamps: [...map.stamps, copy] }, '已复制印章')
                    setSelectedId(copy.id)
                  }}
                >
                  复制
                </button>
                <button
                  type="button"
                  className="nv-btn ghost"
                  disabled={!!selected.locked}
                  onClick={() => {
                    commit({ ...map, stamps: map.stamps.filter((s) => s.id !== selectedId) }, '已删除印章')
                    setSelectedId(null)
                  }}
                >
                  删除
                </button>
              </div>
            </div>
          )}
        </>
      )}
      <p className="nv-msg">{msg}{!readOnly && !present ? ' · Esc 结束折线/停止放置' : ''}</p>
      <canvas
        ref={canvasRef}
        className="nv-map-canvas"
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
      />
    </div>
  )
}
