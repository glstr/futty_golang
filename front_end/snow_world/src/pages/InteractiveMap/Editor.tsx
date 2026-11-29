import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  CUSTOM_DRAFT_KEY,
  PLAY_MAP_KEY,
  clampCanvasSize,
  defaultLayers,
  draftToDemoMap,
  emptyRegion,
  ensureRegionArt,
  type Enemy,
  type FreeStroke,
  type GridMode,
  type LayerFlags,
  type LayerKey,
  type MapLabel,
  type Place,
  type PlaceKind,
  type Region,
  type Road,
  type Stamp,
  type StampKind,
  type TerrainFeature,
  type TerrainKind,
} from './data/demoMap'
import { TERRAIN_FILL, TERRAIN_LABEL, paintTerrain } from './engine/terrainDraw'
import { STAMP_LABEL, paintLabels, paintStamp, paintVectors } from './engine/stampDraw'
import { generateContinent } from './engine/continentGen'
import { hitStroke, paintStrokes } from './engine/strokeDraw'

type Tool =
  | 'select'
  | 'place_landmark'
  | 'place_poi'
  | 'road'
  | 'enemy'
  | 'terrain_plain'
  | 'terrain_forest'
  | 'terrain_water'
  | 'terrain_hills'
  | 'terrain_mountain'
  | 'terrain_snow'
  | 'terrain_river'
  | 'stamp_city'
  | 'stamp_peak'
  | 'stamp_tree'
  | 'stamp_monster'
  | 'stamp_mark'
  | 'text'
  | 'polyline'
  | 'polygon'
  | 'free_draw'
  | 'eraser'

type Draft = {
  name: string
  region: Region
  width: number
  height: number
  layers: LayerFlags
  autoSave: boolean
}

const LAYER_LABEL: Record<LayerKey, string> = {
  terrain: '地形',
  stamps: '印章',
  vectors: '线面',
  labels: '文字',
  places: '地点',
  strokes: '自由画',
}

const TOOLS: { id: Tool; label: string; tip: string }[] = [
  { id: 'select', label: '选择', tip: '选中、拖动、改属性；Delete 删除' },
  { id: 'place_landmark', label: '地标', tip: '点击空白放地标' },
  { id: 'place_poi', label: '兴趣点', tip: '点击空白放兴趣点' },
  { id: 'road', label: '道路', tip: '依次点两个地点连线；Esc 取消' },
  { id: 'enemy', label: '敌人', tip: '点一个地点放敌人' },
  { id: 'terrain_plain', label: '平原', tip: '拖动画平原色块' },
  { id: 'terrain_forest', label: '森林', tip: '拖动画森林' },
  { id: 'terrain_water', label: '水域', tip: '拖动画水域' },
  { id: 'terrain_hills', label: '丘陵', tip: '拖动画丘陵' },
  { id: 'terrain_mountain', label: '山脉', tip: '拖动画山脉' },
  { id: 'terrain_river', label: '河流', tip: '拖出折线河流；松手结束' },
  { id: 'terrain_snow', label: '雪地', tip: '拖动画雪地' },
  { id: 'free_draw', label: '自由画', tip: '按住拖出笔触；可改颜色与线宽' },
  { id: 'stamp_city', label: '城池', tip: '点击放置城池印章，Esc 停止；+/- 调缩放' },
  { id: 'stamp_peak', label: '山峰', tip: '点击放置山峰；+/- 调缩放' },
  { id: 'stamp_tree', label: '树', tip: '点击放置树；+/- 调缩放' },
  { id: 'stamp_monster', label: '怪物', tip: '点击放置怪物；+/- 调缩放' },
  { id: 'stamp_mark', label: '标记', tip: '点击放置标记；+/- 调缩放' },
  { id: 'polyline', label: '折线', tip: '连续点击，Esc 结束' },
  { id: 'polygon', label: '色块', tip: '连续点击围面，Esc 结束' },
  { id: 'text', label: '文字', tip: '点击落下注记' },
  { id: 'eraser', label: '橡皮', tip: '先擦自由笔触，再擦地形' },
]

function uid(prefix: string) {
  return `${prefix}_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`
}

function cloneDraft(d: Draft): Draft {
  return JSON.parse(JSON.stringify(d)) as Draft
}

function normalizeDraft(raw: Partial<Draft> & { name?: string; region?: Region }): Draft {
  const region = ensureRegionArt(raw.region ? { ...raw.region } : emptyRegion())
  return {
    name: (raw.name || '我的地图').slice(0, 20),
    region,
    width: clampCanvasSize(raw.width ?? 900),
    height: clampCanvasSize(raw.height ?? 560),
    layers: raw.layers ? { ...defaultLayers(), ...raw.layers } : defaultLayers(),
    autoSave: raw.autoSave !== false,
  }
}

function loadDraft(): Draft {
  try {
    const raw = localStorage.getItem(CUSTOM_DRAFT_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as Draft | { name: string; places: Place[]; roads: Road[] }
      if ('region' in parsed && parsed.region) {
        return normalizeDraft(parsed as Draft)
      }
      const old = parsed as { name: string; places: Place[]; roads: Road[] }
      const region = emptyRegion()
      region.places = old.places || []
      region.roads = old.roads || []
      return normalizeDraft({ name: old.name || '我的地图', region })
    }
  } catch {
    /* ignore */
  }
  const region = emptyRegion()
  region.places = [
    { id: 'spawn', name: '出生点', x: 200, y: 280, kind: 'landmark', desc: '起点', spawn: true, fastTravel: true },
  ]
  return normalizeDraft({ name: '我的地图', region })
}

function paintGrid(ctx: CanvasRenderingContext2D, grid: GridMode, w: number, h: number) {
  if (grid === 'none') return
  ctx.save()
  ctx.strokeStyle = 'rgba(232,226,214,0.2)'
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

export default function Editor({
  onPlayCustom,
  onPlayDemo,
}: {
  onPlayCustom?: () => void
  onPlayDemo?: () => void
}) {
  const [draft, setDraft] = useState<Draft>(() => loadDraft())
  const [tool, setTool] = useState<Tool>('select')
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [roadFrom, setRoadFrom] = useState<string | null>(null)
  const [msg, setMsg] = useState('选工具后在画布上操作。拖动画布空白处可平移。')
  const [history, setHistory] = useState<Draft[]>([])
  const [future, setFuture] = useState<Draft[]>([])
  const [brushR, setBrushR] = useState(48)
  const [strokeColor, setStrokeColor] = useState('#e8d7a8')
  const [strokeWidth, setStrokeWidth] = useState(4)
  const [placeScale, setPlaceScale] = useState(1)
  const [cursor, setCursor] = useState<{ x: number; y: number } | null>(null)
  const [pan, setPan] = useState({ x: 0, y: 0 })
  const [riverDraft, setRiverDraft] = useState<{ x: number; y: number }[] | null>(null)
  const [strokeDraft, setStrokeDraft] = useState<{ x: number; y: number }[] | null>(null)
  const [chain, setChain] = useState<{ x: number; y: number }[]>([])
  const [present, setPresent] = useState(false)
  const svgRef = useRef<SVGSVGElement>(null)
  const draftRef = useRef(draft)
  draftRef.current = draft
  const toolRef = useRef(tool)
  toolRef.current = tool
  const chainRef = useRef(chain)
  chainRef.current = chain
  const ptr = useRef<{
    mode: 'idle' | 'pan' | 'drag_place' | 'brush' | 'river' | 'stroke'
    sx: number
    sy: number
    ox: number
    oy: number
    placeId?: string
    startX?: number
    startY?: number
    moved: boolean
  } | null>(null)

  const W = draft.width
  const H = draft.height
  const layers = draft.layers
  const spawnCount = useMemo(() => draft.region.places.filter((p) => p.spawn).length, [draft.region.places])
  const tip = TOOLS.find((t) => t.id === tool)?.tip || ''

  const commit = useCallback((next: Draft, note?: string) => {
    setHistory((h) => [...h.slice(-29), cloneDraft(draftRef.current)])
    setFuture([])
    setDraft(next)
    draftRef.current = next
    if (note) setMsg(note)
  }, [])

  const undo = useCallback(() => {
    setHistory((h) => {
      if (!h.length) return h
      const prev = h[h.length - 1]
      setFuture((f) => [cloneDraft(draft), ...f].slice(0, 30))
      setDraft(prev)
      setMsg('已撤销')
      return h.slice(0, -1)
    })
  }, [draft])

  const redo = useCallback(() => {
    setFuture((f) => {
      if (!f.length) return f
      const [next, ...rest] = f
      setHistory((h) => [...h, cloneDraft(draft)].slice(-30))
      setDraft(next)
      setMsg('已重做')
      return rest
    })
  }, [draft])

  function finishChain() {
    const pts = chainRef.current
    const t = toolRef.current
    if (pts.length < 2) {
      setChain([])
      return
    }
    if (draftRef.current.layers.vectors.locked) {
      setChain([])
      setMsg('线面层已锁定')
      return
    }
    const next = cloneDraft(draftRef.current)
    if (t === 'polygon' && pts.length >= 3) {
      next.region.polygons.push({ id: uid('g'), points: pts, fill: 'rgba(180,140,70,0.35)' })
      commit(next, '已添加色块')
    } else if (t === 'polyline') {
      next.region.polylines.push({ id: uid('l'), points: pts, color: '#e8d7a8', width: 3 })
      commit(next, '已添加折线')
    }
    setChain([])
  }

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLSelectElement) {
        return
      }
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'z') {
        e.preventDefault()
        if (e.shiftKey) redo()
        else undo()
        return
      }
      if (e.key === 'Escape') {
        setRoadFrom(null)
        setRiverDraft(null)
        setStrokeDraft(null)
        finishChain()
        if (toolRef.current.startsWith('stamp_')) setTool('select')
        setMsg('已结束当前绘制')
      }
      if ((e.key === '+' || e.key === '=') && toolRef.current.startsWith('stamp_')) {
        setPlaceScale((s) => Math.min(2.5, Math.round((s + 0.1) * 10) / 10))
        setMsg(`下一枚缩放 ${Math.min(2.5, placeScale + 0.1).toFixed(1)}`)
      }
      if ((e.key === '-' || e.key === '_') && toolRef.current.startsWith('stamp_')) {
        setPlaceScale((s) => Math.max(0.5, Math.round((s - 0.1) * 10) / 10))
        setMsg(`下一枚缩放 ${Math.max(0.5, placeScale - 0.1).toFixed(1)}`)
      }
      if ((e.key === 'Delete' || e.key === 'Backspace') && selectedId) {
        e.preventDefault()
        deleteSelected()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [undo, redo, selectedId, placeScale])

  useEffect(() => {
    if (!draft.autoSave) return
    const t = window.setInterval(() => {
      localStorage.setItem(CUSTOM_DRAFT_KEY, JSON.stringify(draftRef.current))
      setMsg('已自动保存到本机')
    }, 30000)
    return () => window.clearInterval(t)
  }, [draft.autoSave])

  function layerLocked(key: LayerKey) {
    return draftRef.current.layers[key].locked
  }

  function layerVisible(key: LayerKey) {
    return draft.layers[key].visible
  }

  function deleteSelected() {
    if (!selectedId) return
    const next = cloneDraft(draft)
    const id = selectedId
    if (next.region.places.some((p) => p.id === id)) {
      if (layerLocked('places')) {
        setMsg('地点层已锁定')
        return
      }
      next.region.places = next.region.places.filter((p) => p.id !== id)
      next.region.roads = next.region.roads.filter((r) => r.from !== id && r.to !== id)
      next.region.enemies = next.region.enemies.filter((e) => e.placeId !== id)
    } else if (next.region.terrain.some((t) => t.id === id)) {
      if (layerLocked('terrain')) {
        setMsg('地形层已锁定')
        return
      }
      next.region.terrain = next.region.terrain.filter((t) => t.id !== id)
    } else if (next.region.stamps.some((s) => s.id === id)) {
      const s = next.region.stamps.find((x) => x.id === id)!
      if (layerLocked('stamps') || s.locked) {
        setMsg('印章已锁定')
        return
      }
      next.region.stamps = next.region.stamps.filter((x) => x.id !== id)
    } else if (next.region.labels.some((s) => s.id === id)) {
      const s = next.region.labels.find((x) => x.id === id)!
      if (layerLocked('labels') || s.locked) {
        setMsg('文字层已锁定')
        return
      }
      next.region.labels = next.region.labels.filter((x) => x.id !== id)
    } else if (next.region.polylines.some((s) => s.id === id) || next.region.polygons.some((s) => s.id === id)) {
      if (layerLocked('vectors')) {
        setMsg('线面层已锁定')
        return
      }
      const line = next.region.polylines.find((s) => s.id === id)
      const poly = next.region.polygons.find((s) => s.id === id)
      if (line?.locked || poly?.locked) {
        setMsg('该项已锁定')
        return
      }
      next.region.polylines = next.region.polylines.filter((s) => s.id !== id)
      next.region.polygons = next.region.polygons.filter((s) => s.id !== id)
    } else if (next.region.strokes.some((s) => s.id === id)) {
      if (layerLocked('strokes')) {
        setMsg('自由画层已锁定')
        return
      }
      next.region.strokes = next.region.strokes.filter((s) => s.id !== id)
    }
    commit(next, '已删除')
    setSelectedId(null)
  }

  function clientToMap(clientX: number, clientY: number) {
    const svg = svgRef.current
    if (!svg) return { x: 0, y: 0 }
    const rect = svg.getBoundingClientRect()
    const x = ((clientX - rect.left) / rect.width) * W - pan.x
    const y = ((clientY - rect.top) / rect.height) * H - pan.y
    return { x, y }
  }

  function hitPlace(x: number, y: number): Place | null {
    if (!layerVisible('places')) return null
    let best: Place | null = null
    let bestD = 16
    for (const p of draft.region.places) {
      const d = Math.hypot(p.x - x, p.y - y)
      if (d < bestD) {
        bestD = d
        best = p
      }
    }
    return best
  }

  function hitTerrain(x: number, y: number): TerrainFeature | null {
    if (!layerVisible('terrain')) return null
    for (let i = draft.region.terrain.length - 1; i >= 0; i--) {
      const t = draft.region.terrain[i]
      if (t.shape === 'blob' && Math.hypot(t.x - x, t.y - y) < t.r) return t
      if (t.shape === 'path') {
        for (const pt of t.points) {
          if (Math.hypot(pt.x - x, pt.y - y) < t.width) return t
        }
      }
    }
    return null
  }

  function onPointerDown(e: React.PointerEvent) {
    const { x, y } = clientToMap(e.clientX, e.clientY)
    setCursor({ x, y })
    ;(e.target as Element).setPointerCapture?.(e.pointerId)

    if (tool === 'free_draw' && !layerLocked('strokes')) {
      ptr.current = { mode: 'stroke', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, moved: false }
      setStrokeDraft([{ x, y }])
      return
    }

    if (tool.startsWith('terrain_') && tool !== 'terrain_river' && !layerLocked('terrain')) {
      ptr.current = { mode: 'brush', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, startX: x, startY: y, moved: false }
      return
    }
    if (tool === 'terrain_river' && !layerLocked('terrain')) {
      ptr.current = { mode: 'river', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, moved: false }
      setRiverDraft([{ x, y }])
      return
    }

    if (tool === 'select') {
      if (layerVisible('stamps') && !layerLocked('stamps')) {
        const stamp = [...draft.region.stamps].reverse().find((s) => Math.hypot(s.x - x, s.y - y) < 16 * s.scale)
        if (stamp) {
          setSelectedId(stamp.id)
          if (!stamp.locked) {
            ptr.current = { mode: 'drag_place', sx: e.clientX, sy: e.clientY, ox: stamp.x, oy: stamp.y, placeId: stamp.id, moved: false }
          } else {
            ptr.current = { mode: 'idle', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, moved: false }
          }
          return
        }
      }
      if (layerVisible('labels') && !layerLocked('labels')) {
        const lb = [...draft.region.labels].reverse().find((s) => Math.hypot(s.x - x, s.y - y) < 20)
        if (lb) {
          setSelectedId(lb.id)
          if (!lb.locked) {
            ptr.current = { mode: 'drag_place', sx: e.clientX, sy: e.clientY, ox: lb.x, oy: lb.y, placeId: lb.id, moved: false }
          } else {
            ptr.current = { mode: 'idle', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, moved: false }
          }
          return
        }
      }
      const place = hitPlace(x, y)
      if (place && !layerLocked('places')) {
        setSelectedId(place.id)
        ptr.current = {
          mode: 'drag_place',
          sx: e.clientX,
          sy: e.clientY,
          ox: place.x,
          oy: place.y,
          placeId: place.id,
          moved: false,
        }
        return
      }
      const terr = hitTerrain(x, y)
      if (terr && !layerLocked('terrain')) {
        setSelectedId(terr.id)
        ptr.current = { mode: 'idle', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, moved: false }
        return
      }
      setSelectedId(null)
      ptr.current = { mode: 'pan', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, moved: false }
      return
    }

    ptr.current = { mode: 'idle', sx: e.clientX, sy: e.clientY, ox: pan.x, oy: pan.y, moved: false }
  }

  function onPointerMove(e: React.PointerEvent) {
    const { x, y } = clientToMap(e.clientX, e.clientY)
    setCursor({ x, y })
    const p = ptr.current
    if (!p) return
    const dx = e.clientX - p.sx
    const dy = e.clientY - p.sy
    if (Math.hypot(dx, dy) > 4) p.moved = true

    if (p.mode === 'pan' && p.moved) {
      setPan({
        x: p.ox + (dx / (svgRef.current?.clientWidth || 1)) * W,
        y: p.oy + (dy / (svgRef.current?.clientHeight || 1)) * H,
      })
      return
    }
    if (p.mode === 'drag_place' && p.placeId && p.moved) {
      setDraft((d) => {
        const next = cloneDraft(d)
        const pl = next.region.places.find((q) => q.id === p.placeId)
        if (pl) {
          pl.x = Math.max(20, Math.min(W - 20, x))
          pl.y = Math.max(20, Math.min(H - 20, y))
        }
        const st = next.region.stamps.find((q) => q.id === p.placeId)
        if (st && !st.locked) {
          st.x = x
          st.y = y
        }
        const lb = next.region.labels.find((q) => q.id === p.placeId)
        if (lb && !lb.locked) {
          lb.x = x
          lb.y = y
        }
        draftRef.current = next
        return next
      })
      return
    }
    if (p.mode === 'river' && riverDraft) {
      const last = riverDraft[riverDraft.length - 1]
      if (Math.hypot(last.x - x, last.y - y) > 12) setRiverDraft([...riverDraft, { x, y }])
    }
    if (p.mode === 'stroke' && strokeDraft) {
      const last = strokeDraft[strokeDraft.length - 1]
      if (Math.hypot(last.x - x, last.y - y) > 4) setStrokeDraft([...strokeDraft, { x, y }])
    }
  }

  function onPointerUp(e: React.PointerEvent) {
    const { x, y } = clientToMap(e.clientX, e.clientY)
    const p = ptr.current
    ptr.current = null

    if (p?.mode === 'stroke' && strokeDraft && strokeDraft.length >= 2) {
      const stroke: FreeStroke = {
        id: uid('sk'),
        points: strokeDraft,
        color: strokeColor,
        width: strokeWidth,
      }
      const next = cloneDraft(draft)
      next.region.strokes = [...next.region.strokes, stroke]
      commit(next, '已添加笔触')
      setStrokeDraft(null)
      return
    }
    setStrokeDraft(null)

    if (p?.mode === 'brush' && p.startX != null && p.startY != null) {
      const kind = tool.replace('terrain_', '') as Exclude<TerrainKind, 'river'>
      const r = Math.max(brushR * 0.5, Math.hypot(x - p.startX, y - p.startY) || brushR)
      const feature: TerrainFeature = {
        id: uid('t'),
        kind,
        shape: 'blob',
        x: p.startX,
        y: p.startY,
        r: Math.min(180, Math.max(24, r)),
      }
      const next = cloneDraft(draft)
      next.region.terrain = [...next.region.terrain, feature]
      commit(next, `已画${TERRAIN_LABEL[kind]}`)
      return
    }

    if (p?.mode === 'river' && riverDraft && riverDraft.length >= 2) {
      const feature: TerrainFeature = {
        id: uid('t'),
        kind: 'river',
        shape: 'path',
        points: riverDraft,
        width: Math.max(8, brushR / 4),
      }
      const next = cloneDraft(draft)
      next.region.terrain = [...next.region.terrain, feature]
      commit(next, '已画河流')
      setRiverDraft(null)
      return
    }
    setRiverDraft(null)

    if (p?.mode === 'drag_place' && p.moved) {
      commit(cloneDraft(draftRef.current), '已移动')
      return
    }

    if (p?.moved || p?.mode === 'pan') return

    if (tool === 'place_landmark' || tool === 'place_poi') {
      if (layerLocked('places')) {
        setMsg('地点层已锁定')
        return
      }
      const kind: PlaceKind = tool === 'place_landmark' ? 'landmark' : 'poi'
      const place: Place = {
        id: uid('p'),
        name: kind === 'landmark' ? '新地标' : '新兴趣点',
        x,
        y,
        kind,
        desc: '编辑器放置',
        fastTravel: kind === 'landmark',
      }
      const next = cloneDraft(draft)
      next.region.places.push(place)
      commit(next, `已添加 ${place.name}`)
      setSelectedId(place.id)
      setTool('select')
      return
    }

    if (tool === 'road') {
      if (layerLocked('places')) {
        setMsg('地点层已锁定')
        return
      }
      const hit = hitPlace(x, y)
      if (!hit) {
        setMsg('请点在地点上连路')
        return
      }
      if (!roadFrom) {
        setRoadFrom(hit.id)
        setMsg(`已选「${hit.name}」，再点另一个地点`)
        return
      }
      if (roadFrom === hit.id) {
        setRoadFrom(null)
        return
      }
      const exists = draft.region.roads.some(
        (r) => (r.from === roadFrom && r.to === hit.id) || (r.from === hit.id && r.to === roadFrom),
      )
      if (exists) {
        setMsg('这条路已存在')
        setRoadFrom(null)
        return
      }
      const next = cloneDraft(draft)
      next.region.roads.push({ from: roadFrom, to: hit.id })
      commit(next, '已连道路')
      setRoadFrom(null)
      return
    }

    if (tool.startsWith('stamp_')) {
      if (layerLocked('stamps')) {
        setMsg('印章层已锁定')
        return
      }
      const kind = tool.replace('stamp_', '') as StampKind
      const stamp: Stamp = { id: uid('s'), kind, x, y, scale: placeScale }
      const next = cloneDraft(draft)
      next.region.stamps.push(stamp)
      commit(next, `已放置${STAMP_LABEL[kind]}`)
      setSelectedId(stamp.id)
      return
    }

    if (tool === 'text') {
      if (layerLocked('labels')) {
        setMsg('文字层已锁定')
        return
      }
      const label: MapLabel = { id: uid('lb'), text: '注记', x, y, size: 18 }
      const next = cloneDraft(draft)
      next.region.labels.push(label)
      commit(next, '已添加文字')
      setSelectedId(label.id)
      setTool('select')
      return
    }

    if (tool === 'polyline' || tool === 'polygon') {
      if (layerLocked('vectors')) {
        setMsg('线面层已锁定')
        return
      }
      setChain((pts) => [...pts, { x, y }])
      setMsg(tool === 'polyline' ? '继续点折线，Esc 结束' : '继续点色块，Esc 结束')
      return
    }

    if (tool === 'eraser') {
      const next = cloneDraft(draft)
      if (!layerLocked('strokes') && layerVisible('strokes')) {
        const hit = hitStroke(next.region.strokes, x, y)
        if (hit) {
          next.region.strokes = next.region.strokes.filter((s) => s.id !== hit.id)
          commit(next, '已擦除笔触')
          return
        }
      }
      if (!layerLocked('terrain') && layerVisible('terrain')) {
        const before = next.region.terrain.length
        next.region.terrain = next.region.terrain.filter((t) => {
          if (t.shape === 'blob') return Math.hypot(t.x - x, t.y - y) > t.r * 0.6
          return !t.points.some((pt) => Math.hypot(pt.x - x, pt.y - y) < 18)
        })
        if (next.region.terrain.length !== before) {
          commit(next, '已擦除地形')
          return
        }
      }
      setMsg('这里没有可擦内容')
      return
    }

    if (tool === 'enemy') {
      if (layerLocked('places')) {
        setMsg('地点层已锁定')
        return
      }
      const hit = hitPlace(x, y)
      if (!hit) {
        setMsg('请点在地点上放敌人')
        return
      }
      if (draft.region.enemies.some((en) => en.placeId === hit.id)) {
        setMsg('该地点已有敌人')
        return
      }
      const enemy: Enemy = { id: uid('e'), placeId: hit.id, name: '巡逻兵', hp: 6, atk: 2, drop: 'potion_small' }
      const next = cloneDraft(draft)
      next.region.enemies.push(enemy)
      commit(next, `在「${hit.name}」放置敌人`)
      return
    }
  }

  function updateSelectedPlace(patch: Partial<Place>) {
    if (!selectedId || layerLocked('places')) return
    const next = cloneDraft(draft)
    const pl = next.region.places.find((p) => p.id === selectedId)
    if (!pl) return
    Object.assign(pl, patch)
    if (patch.spawn) {
      for (const p of next.region.places) {
        if (p.id !== selectedId) p.spawn = false
      }
    }
    commit(next, '已更新属性')
  }

  function save() {
    if (spawnCount !== 1) {
      setMsg('必须恰好有 1 个出生点才能保存')
      return
    }
    localStorage.setItem(CUSTOM_DRAFT_KEY, JSON.stringify(draft))
    setMsg('已保存到本机')
  }

  function playCustom() {
    if (spawnCount !== 1) {
      setMsg('必须恰好有 1 个出生点才能试玩')
      return
    }
    save()
    const map = draftToDemoMap(draft.name, draft.region, draft.width, draft.height)
    sessionStorage.setItem(PLAY_MAP_KEY, JSON.stringify(map))
    onPlayCustom?.()
  }

  function playDemo() {
    sessionStorage.removeItem(PLAY_MAP_KEY)
    onPlayDemo?.()
  }

  function doGenerate() {
    if (!window.confirm('生成新大陆会替换当前地形、印章和地点。继续？')) return
    const region = generateContinent(draft.width, draft.height)
    commit({ ...draft, name: draft.name || '架空大陆', region }, '已生成大陆，可用橡皮和笔刷再改')
  }

  function setGrid(grid: GridMode) {
    const next = cloneDraft(draft)
    next.region.grid = grid
    commit(next, grid === 'none' ? '已关闭格网' : grid === 'square' ? '方格' : '六边格')
  }

  function exportPng() {
    const w = draft.width
    const h = draft.height
    const c = document.createElement('canvas')
    c.width = w
    c.height = h
    const ctx = c.getContext('2d')
    if (!ctx) return
    ctx.fillStyle = '#1c2838'
    ctx.fillRect(0, 0, w, h)
    paintGrid(ctx, draft.region.grid, w, h)
    if (layers.terrain.visible) paintTerrain(ctx, draft.region.terrain)
    if (layers.strokes.visible) paintStrokes(ctx, draft.region.strokes)
    if (layers.vectors.visible) paintVectors(ctx, draft.region.polylines, draft.region.polygons)
    if (layers.stamps.visible) for (const s of draft.region.stamps) paintStamp(ctx, s)
    if (layers.labels.visible) paintLabels(ctx, draft.region.labels)
    if (layers.places.visible) {
      ctx.fillStyle = '#a7e0c4'
      for (const p of draft.region.places) {
        ctx.beginPath()
        ctx.arc(p.x, p.y, p.kind === 'landmark' ? 8 : 6, 0, Math.PI * 2)
        ctx.fill()
        ctx.fillStyle = '#e8e2d6'
        ctx.font = '12px sans-serif'
        ctx.fillText(p.name, p.x + 10, p.y + 4)
        ctx.fillStyle = '#a7e0c4'
      }
    }
    const a = document.createElement('a')
    a.href = c.toDataURL('image/png')
    a.download = `${draft.name || 'map'}.png`
    a.click()
    setMsg('已导出 PNG')
  }

  function tweakStamp(patch: Partial<Stamp>) {
    if (!selectedId || layerLocked('stamps')) return
    const next = cloneDraft(draft)
    const s = next.region.stamps.find((x) => x.id === selectedId)
    if (!s) return
    if (s.locked && !('locked' in patch)) {
      setMsg('印章已锁定')
      return
    }
    Object.assign(s, patch)
    commit(next, '已更新印章')
  }

  function copyStamp() {
    if (!selectedStamp || layerLocked('stamps')) return
    const next = cloneDraft(draft)
    const copy: Stamp = {
      ...selectedStamp,
      id: uid('s'),
      x: selectedStamp.x + 24,
      y: selectedStamp.y + 24,
      locked: false,
    }
    next.region.stamps.push(copy)
    commit(next, '已复制印章')
    setSelectedId(copy.id)
  }

  function tweakLabel(patch: Partial<MapLabel>) {
    if (!selectedId || layerLocked('labels')) return
    const next = cloneDraft(draft)
    const s = next.region.labels.find((x) => x.id === selectedId)
    if (!s || (s.locked && !('locked' in patch))) {
      setMsg('文字已锁定')
      return
    }
    Object.assign(s, patch)
    commit(next, '已更新文字')
  }

  function setLayerFlag(key: LayerKey, field: 'visible' | 'locked', value: boolean) {
    const next = cloneDraft(draft)
    next.layers[key][field] = value
    commit(next, `${LAYER_LABEL[key]}已${field === 'visible' ? (value ? '显示' : '隐藏') : value ? '锁定' : '解锁'}`)
  }

  function clearLayer(key: LayerKey) {
    if (!window.confirm(`清空「${LAYER_LABEL[key]}」层？此操作可撤销。`)) return
    const next = cloneDraft(draft)
    if (key === 'terrain') next.region.terrain = []
    if (key === 'stamps') next.region.stamps = []
    if (key === 'vectors') {
      next.region.polylines = []
      next.region.polygons = []
    }
    if (key === 'labels') next.region.labels = []
    if (key === 'places') {
      next.region.places = []
      next.region.roads = []
      next.region.enemies = []
    }
    if (key === 'strokes') next.region.strokes = []
    commit(next, `已清空${LAYER_LABEL[key]}层`)
    setSelectedId(null)
  }

  function setCanvasSize(field: 'width' | 'height', value: number) {
    const next = cloneDraft(draft)
    next[field] = clampCanvasSize(value)
    commit(next, `画布${field === 'width' ? '宽' : '高'}已设为 ${next[field]}`)
  }

  function clearAll() {
    if (!window.confirm('清空当前编辑图？')) return
    const region = emptyRegion()
    region.places = [
      { id: 'spawn', name: '出生点', x: 200, y: 280, kind: 'landmark', desc: '起点', spawn: true, fastTravel: true },
    ]
    commit({ ...draft, region, layers: defaultLayers() }, '已清空')
    setSelectedId(null)
  }

  const selectedPlace = draft.region.places.find((p) => p.id === selectedId) || null
  const roadPreview = roadFrom && cursor ? draft.region.places.find((p) => p.id === roadFrom) : null
  const selectedStamp = draft.region.stamps.find((s) => s.id === selectedId) || null
  const selectedLabel = draft.region.labels.find((s) => s.id === selectedId) || null

  return (
    <div className={present ? 'imap-editor imap-present' : 'imap-editor'}>
      {present && (
        <button type="button" className="imap-present-exit" onClick={() => setPresent(false)}>
          退出展示
        </button>
      )}
      <aside className="imap-editor-tools-col">
        <h3>工具</h3>
        {TOOLS.map((t) => (
          <button
            key={t.id}
            type="button"
            className={tool === t.id ? 'active' : 'ghost'}
            title={t.tip}
            onClick={() => {
              setTool(t.id)
              setRoadFrom(null)
              setMsg(t.tip)
            }}
          >
            {t.label}
          </button>
        ))}
        <label className="imap-editor-brush">
          笔刷大小
          <input type="range" min={24} max={120} value={brushR} onChange={(e) => setBrushR(Number(e.target.value))} />
        </label>
        {tool === 'free_draw' && (
          <>
            <label className="imap-editor-brush">
              笔触颜色
              <input type="color" value={strokeColor} onChange={(e) => setStrokeColor(e.target.value)} />
            </label>
            <label className="imap-editor-brush">
              笔触线宽
              <input
                type="range"
                min={2}
                max={20}
                value={strokeWidth}
                onChange={(e) => setStrokeWidth(Number(e.target.value))}
              />
            </label>
          </>
        )}
        {tool.startsWith('stamp_') && (
          <label className="imap-editor-brush">
            放置缩放 {placeScale.toFixed(1)}（+/-）
            <input
              type="range"
              min={0.5}
              max={2.5}
              step={0.1}
              value={placeScale}
              onChange={(e) => setPlaceScale(Number(e.target.value))}
            />
          </label>
        )}
        <div className="imap-editor-actions">
          <button type="button" className="ghost" onClick={undo} disabled={!history.length}>
            撤销
          </button>
          <button type="button" className="ghost" onClick={redo} disabled={!future.length}>
            重做
          </button>
          <button type="button" onClick={save}>
            保存
          </button>
          <button type="button" onClick={playCustom}>
            试玩当前图
          </button>
          <button type="button" className="ghost" onClick={playDemo}>
            试玩测试地图
          </button>
          <button type="button" onClick={doGenerate}>
            生成大陆
          </button>
          <button
            type="button"
            className="ghost"
            onClick={() =>
              setGrid(draft.region.grid === 'square' ? 'hex' : draft.region.grid === 'hex' ? 'none' : 'square')
            }
          >
            格网：{draft.region.grid === 'none' ? '关' : draft.region.grid === 'square' ? '方格' : '六边'}
          </button>
          <button type="button" onClick={exportPng}>
            导出 PNG
          </button>
          <button type="button" className="ghost" onClick={() => setPresent(true)}>
            展示
          </button>
          <button type="button" className="danger" onClick={clearAll}>
            清空
          </button>
        </div>
      </aside>

      <div className="imap-editor-canvas-wrap">
        <div className="imap-editor-statusbar">
          <input
            value={draft.name}
            onChange={(e) => setDraft({ ...draft, name: e.target.value.slice(0, 20) })}
            aria-label="地图名"
          />
          <label>
            宽
            <input
              type="number"
              min={600}
              max={1600}
              step={50}
              value={draft.width}
              onChange={(e) => setCanvasSize('width', Number(e.target.value))}
            />
          </label>
          <label>
            高
            <input
              type="number"
              min={600}
              max={1600}
              step={50}
              value={draft.height}
              onChange={(e) => setCanvasSize('height', Number(e.target.value))}
            />
          </label>
          <label>
            <input
              type="checkbox"
              checked={draft.autoSave}
              onChange={(e) => {
                const next = cloneDraft(draft)
                next.autoSave = e.target.checked
                commit(next, e.target.checked ? '已开启自动保存' : '自动保存已关')
              }}
            />{' '}
            自动保存
          </label>
          {!draft.autoSave && <span className="imap-msg">自动保存已关</span>}
          <span>
            {tip} · 地点 {draft.region.places.length} · 道路 {draft.region.roads.length} · 笔触{' '}
            {draft.region.strokes.length} · 出生点 {spawnCount}
            {spawnCount === 1 ? ' ✓' : '（需=1）'}
          </span>
          <span className="imap-msg">{msg}</span>
        </div>
        <svg
          ref={svgRef}
          className="imap-editor-svg"
          viewBox={`${-pan.x} ${-pan.y} ${W} ${H}`}
          onPointerDown={onPointerDown}
          onPointerMove={onPointerMove}
          onPointerUp={onPointerUp}
          onPointerLeave={() => {
            ptr.current = null
            setCursor(null)
          }}
        >
          <rect x={0} y={0} width={W} height={H} fill="#121820" />
          {draft.region.grid === 'square' &&
            Array.from({ length: Math.ceil(W / 50) + 1 }, (_, i) => (
              <line key={`vx${i}`} x1={i * 50} y1={0} x2={i * 50} y2={H} stroke="rgba(232,226,214,0.15)" />
            ))}
          {draft.region.grid === 'square' &&
            Array.from({ length: Math.ceil(H / 50) + 1 }, (_, i) => (
              <line key={`hy${i}`} x1={0} y1={i * 50} x2={W} y2={i * 50} stroke="rgba(232,226,214,0.15)" />
            ))}
          {draft.region.grid === 'hex' &&
            Array.from({ length: Math.ceil((W * H) / 3500) }, (_, i) => {
              const cols = Math.ceil(W / 70)
              const col = i % cols
              const row = Math.floor(i / cols)
              const cx = 60 + col * 70 + (row % 2) * 35
              const cy = 50 + row * 60
              if (cy > H + 40) return null
              const r = 28
              const pts = Array.from({ length: 6 }, (_, k) => {
                const a = (Math.PI / 3) * k
                return `${cx + Math.cos(a) * r},${cy + Math.sin(a) * r}`
              }).join(' ')
              return <polygon key={`hex${i}`} points={pts} fill="none" stroke="rgba(232,226,214,0.2)" />
            })}
          {layerVisible('vectors') &&
            draft.region.polygons.map((p) => (
              <polygon
                key={p.id}
                points={p.points.map((pt) => `${pt.x},${pt.y}`).join(' ')}
                fill={p.fill}
                stroke={selectedId === p.id ? '#fff' : 'transparent'}
              />
            ))}
          {layerVisible('vectors') &&
            draft.region.polylines.map((p) => (
              <polyline
                key={p.id}
                points={p.points.map((pt) => `${pt.x},${pt.y}`).join(' ')}
                fill="none"
                stroke={p.color}
                strokeWidth={p.width}
              />
            ))}
          {chain.length > 1 && (
            <polyline
              points={chain.map((pt) => `${pt.x},${pt.y}`).join(' ')}
              fill="none"
              stroke="#e0c87a"
              strokeDasharray="4 3"
            />
          )}
          {layerVisible('terrain') &&
            draft.region.terrain.map((t) =>
              t.shape === 'blob' ? (
                <ellipse
                  key={t.id}
                  cx={t.x}
                  cy={t.y}
                  rx={t.r}
                  ry={t.r * (t.kind === 'mountain' ? 0.7 : 0.85)}
                  fill={TERRAIN_FILL[t.kind]}
                  stroke={selectedId === t.id ? '#fff' : 'transparent'}
                  strokeWidth={2}
                />
              ) : (
                <polyline
                  key={t.id}
                  points={t.points.map((pt) => `${pt.x},${pt.y}`).join(' ')}
                  fill="none"
                  stroke={TERRAIN_FILL.river}
                  strokeWidth={t.width}
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  opacity={0.9}
                />
              ),
            )}
          {riverDraft && riverDraft.length > 1 && (
            <polyline
              points={riverDraft.map((pt) => `${pt.x},${pt.y}`).join(' ')}
              fill="none"
              stroke={TERRAIN_FILL.river}
              strokeWidth={Math.max(8, brushR / 4)}
              strokeLinecap="round"
              opacity={0.7}
            />
          )}
          {layerVisible('strokes') &&
            draft.region.strokes.map((s) => (
              <polyline
                key={s.id}
                points={s.points.map((pt) => `${pt.x},${pt.y}`).join(' ')}
                fill="none"
                stroke={s.color}
                strokeWidth={s.width}
                strokeLinecap="round"
                strokeLinejoin="round"
                opacity={selectedId === s.id ? 1 : 0.95}
              />
            ))}
          {strokeDraft && strokeDraft.length > 1 && (
            <polyline
              points={strokeDraft.map((pt) => `${pt.x},${pt.y}`).join(' ')}
              fill="none"
              stroke={strokeColor}
              strokeWidth={strokeWidth}
              strokeLinecap="round"
              opacity={0.8}
            />
          )}
          {layerVisible('places') &&
            draft.region.roads.map((r, i) => {
              const a = draft.region.places.find((p) => p.id === r.from)
              const b = draft.region.places.find((p) => p.id === r.to)
              if (!a || !b) return null
              return <line key={i} x1={a.x} y1={a.y} x2={b.x} y2={b.y} stroke="#c8b48c" strokeWidth={3} />
            })}
          {roadPreview && cursor && (
            <line
              x1={roadPreview.x}
              y1={roadPreview.y}
              x2={cursor.x}
              y2={cursor.y}
              stroke="#e0c87a"
              strokeWidth={2}
              strokeDasharray="6 4"
            />
          )}
          {layerVisible('places') &&
            draft.region.places.map((p) => (
              <g key={p.id}>
                <circle
                  cx={p.x}
                  cy={p.y}
                  r={p.kind === 'landmark' ? 11 : 8}
                  fill={p.spawn ? '#e07a7a' : p.kind === 'landmark' ? '#a7e0c4' : '#7ab0e0'}
                  stroke={selectedId === p.id ? '#fff' : 'rgba(0,0,0,0.35)'}
                  strokeWidth={selectedId === p.id ? 3 : 1}
                />
                <text x={p.x + 14} y={p.y + 4} fill="#e8e2d6" fontSize={12}>
                  {p.name}
                </text>
              </g>
            ))}
          {layerVisible('stamps') &&
            draft.region.stamps.map((s) => (
              <g
                key={s.id}
                transform={`translate(${s.x} ${s.y}) scale(${(s.flipX ? -1 : 1) * s.scale} ${s.scale})`}
              >
                <circle r={12} fill={selectedId === s.id ? '#fff' : '#243044'} stroke="#e8e2d6" />
                <text y={4} textAnchor="middle" fontSize={10} fill="#e8e2d6">
                  {STAMP_LABEL[s.kind].slice(0, 1)}
                </text>
              </g>
            ))}
          {layerVisible('labels') &&
            draft.region.labels.map((lb) => (
              <text
                key={lb.id}
                x={lb.x}
                y={lb.y}
                fill={selectedId === lb.id ? '#fff' : '#f4efe4'}
                fontSize={lb.size}
              >
                {lb.text}
              </text>
            ))}
          {layerVisible('places') &&
            draft.region.enemies.map((en) => {
              const pl = draft.region.places.find((p) => p.id === en.placeId)
              if (!pl) return null
              return <rect key={en.id} x={pl.x - 16} y={pl.y - 22} width={12} height={12} fill="#e07a7a" />
            })}
          {cursor && tool.startsWith('terrain_') && tool !== 'terrain_river' && (
            <ellipse
              cx={cursor.x}
              cy={cursor.y}
              rx={brushR}
              ry={brushR * 0.85}
              fill="none"
              stroke="rgba(232,226,214,0.5)"
              strokeDasharray="4 3"
            />
          )}
        </svg>
      </div>

      <aside className="imap-editor-props">
        <h3>图层</h3>
        <ul className="imap-layer-panel">
          {(Object.keys(LAYER_LABEL) as LayerKey[]).map((key) => (
            <li key={key}>
              <span>{LAYER_LABEL[key]}</span>
              <label title="显示">
                <input
                  type="checkbox"
                  checked={layers[key].visible}
                  onChange={(e) => setLayerFlag(key, 'visible', e.target.checked)}
                />
                显
              </label>
              <label title="锁定">
                <input
                  type="checkbox"
                  checked={layers[key].locked}
                  onChange={(e) => setLayerFlag(key, 'locked', e.target.checked)}
                />
                锁
              </label>
              <button type="button" className="ghost" onClick={() => clearLayer(key)}>
                清空
              </button>
            </li>
          ))}
        </ul>

        <h3>属性</h3>
        {!selectedPlace && !selectedStamp && !selectedLabel && (
          <p className="imap-msg">选中地点、印章或文字后可改属性</p>
        )}
        {selectedPlace && (
          <>
            <label>
              名字
              <input
                value={selectedPlace.name}
                onChange={(e) => updateSelectedPlace({ name: e.target.value.slice(0, 12) })}
              />
            </label>
            <label>
              类型
              <select
                value={selectedPlace.kind}
                onChange={(e) => updateSelectedPlace({ kind: e.target.value as PlaceKind })}
              >
                <option value="landmark">地标</option>
                <option value="poi">兴趣点</option>
              </select>
            </label>
            <label>
              介绍
              <input
                value={selectedPlace.desc}
                onChange={(e) => updateSelectedPlace({ desc: e.target.value.slice(0, 40) })}
              />
            </label>
            <label>
              <input
                type="checkbox"
                checked={!!selectedPlace.spawn}
                onChange={(e) => updateSelectedPlace({ spawn: e.target.checked })}
              />{' '}
              出生点
            </label>
            <label>
              <input
                type="checkbox"
                checked={!!selectedPlace.fastTravel}
                onChange={(e) => updateSelectedPlace({ fastTravel: e.target.checked })}
              />{' '}
              快速旅行
            </label>
            <button type="button" className="danger" onClick={deleteSelected}>
              删除选中
            </button>
          </>
        )}
        {selectedStamp && (
          <>
            <p>
              印章：{STAMP_LABEL[selectedStamp.kind]}
              {selectedStamp.locked ? '（已锁定）' : ''}
            </p>
            <label>
              缩放
              <input
                type="range"
                min={0.5}
                max={2.5}
                step={0.1}
                value={selectedStamp.scale}
                disabled={!!selectedStamp.locked}
                onChange={(e) => tweakStamp({ scale: Number(e.target.value) })}
              />
            </label>
            <label>
              <input
                type="checkbox"
                checked={!!selectedStamp.flipX}
                disabled={!!selectedStamp.locked}
                onChange={(e) => tweakStamp({ flipX: e.target.checked })}
              />{' '}
              水平翻转
            </label>
            <label>
              <input
                type="checkbox"
                checked={!!selectedStamp.locked}
                onChange={(e) => tweakStamp({ locked: e.target.checked })}
              />{' '}
              锁定
            </label>
            <button type="button" className="ghost" onClick={copyStamp} disabled={!!selectedStamp.locked}>
              复制
            </button>
            <button type="button" className="danger" onClick={deleteSelected} disabled={!!selectedStamp.locked}>
              删除印章
            </button>
          </>
        )}
        {selectedLabel && (
          <>
            <label>
              文字
              <input
                value={selectedLabel.text}
                disabled={!!selectedLabel.locked}
                onChange={(e) => tweakLabel({ text: e.target.value.slice(0, 40) })}
              />
            </label>
            <label>
              字号
              <input
                type="number"
                min={10}
                max={48}
                value={selectedLabel.size}
                disabled={!!selectedLabel.locked}
                onChange={(e) => tweakLabel({ size: Number(e.target.value) || 18 })}
              />
            </label>
            <label>
              <input
                type="checkbox"
                checked={!!selectedLabel.locked}
                onChange={(e) => tweakLabel({ locked: e.target.checked })}
              />{' '}
              锁定
            </label>
            <button type="button" className="danger" onClick={deleteSelected} disabled={!!selectedLabel.locked}>
              删除文字
            </button>
          </>
        )}
        <h3>地点列表</h3>
        <ul className="imap-list">
          {draft.region.places.map((p) => (
            <li key={p.id}>
              <button type="button" className={selectedId === p.id ? '' : 'ghost'} onClick={() => setSelectedId(p.id)}>
                {p.spawn ? '★ ' : ''}
                {p.name}
              </button>
            </li>
          ))}
        </ul>
        <h3>地形</h3>
        <ul className="imap-list">
          {draft.region.terrain.length === 0 && <li>无</li>}
          {draft.region.terrain.map((t) => (
            <li key={t.id}>
              <button
                type="button"
                className={selectedId === t.id ? '' : 'ghost'}
                onClick={() => setSelectedId(t.id)}
              >
                {TERRAIN_LABEL[t.kind]}
              </button>
            </li>
          ))}
        </ul>
      </aside>
    </div>
  )
}
