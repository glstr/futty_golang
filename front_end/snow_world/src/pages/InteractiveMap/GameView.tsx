import { useEffect, useRef, useState } from 'react'
import { DEMO_MAP, ITEM_DEFS, PLAY_MAP_KEY, type DemoMap } from './data/demoMap'
import { FOREST_MAIN_HOURS, FOREST_MAP } from './data/forestAdventure'
import { paintTerrain } from './engine/terrainDraw'
import { paintLabels, paintStamp, paintVectors } from './engine/stampDraw'
import { paintStrokes } from './engine/strokeDraw'
import {
  addNote,
  clearSave,
  clearWaypoint,
  combatAction,
  enemyAt,
  equipItem,
  fastTravel,
  isDiscovered,
  isRevealed,
  loadSave,
  moveTo,
  neighbors,
  allQuests,
  newGame,
  persist,
  pickupGround,
  placeOf,
  placeVisible,
  playerAtk,
  playerMaxHp,
  regionOf,
  setWaypoint,
  shortestPath,
  trackedTargetPlace,
  usePotionOutOfCombat,
} from './engine/gameEngine'
import type { GameState } from './engine/types'
import { imapAPI } from '../../config/api'

const COLORS = ['#e07a7a', '#7ab0e0', '#a7e0c4', '#e0c87a']

function resolvePlayMap(): DemoMap {
  try {
    const raw = sessionStorage.getItem(PLAY_MAP_KEY)
    if (!raw) return DEMO_MAP
    const m = JSON.parse(raw) as DemoMap
    if (!m?.regions?.length) return DEMO_MAP
    for (const r of m.regions) {
      if (!r.terrain) r.terrain = []
    }
    return m
  } catch {
    return DEMO_MAP
  }
}

export default function GameView({ resetSignal = 0 }: { resetSignal?: number }) {
  const [playMap, setPlayMap] = useState<DemoMap>(() => resolvePlayMap())
  const [state, setState] = useState<GameState>(() => {
    const map = resolvePlayMap()
    return loadSave(map) ?? newGame(map)
  })
  const [zoom, setZoom] = useState(1)
  const [selected, setSelected] = useState<string | null>(null)
  const [room, setRoom] = useState<{ code: string; playerId: string; nickname: string } | null>(null)
  const [peers, setPeers] = useState<{ id: string; nickname: string; place_id: string; color: string }[]>([])
  const [nick, setNick] = useState('旅人')
  const [joinCode, setJoinCode] = useState('')
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const drag = useRef<{ x: number; y: number; ox: number; oy: number; moved: boolean } | null>(null)
  const skipClick = useRef(false)
  const [offset, setOffset] = useState({ x: 40, y: 20 })

  function restartTrial(map?: DemoMap) {
    const m = map ?? resolvePlayMap()
    setPlayMap(m)
    clearSave()
    setState(newGame(m))
    setSelected(null)
    setZoom(1)
    setOffset({ x: 40, y: 20 })
  }

  useEffect(() => {
    if (resetSignal === 0) return
    restartTrial()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [resetSignal])

  const reg = regionOf(state)
  const here = placeOf(state)

  useEffect(() => {
    const c = canvasRef.current
    if (!c) return
    const ctx = c.getContext('2d')
    if (!ctx) return
    const w = playMap.width
    const h = playMap.height
    c.width = w
    c.height = h
    ctx.clearRect(0, 0, w, h)
    ctx.save()
    ctx.translate(offset.x, offset.y)
    ctx.scale(zoom, zoom)

    ctx.fillStyle = '#1c2838'
    ctx.fillRect(0, 0, w, h)
    if (state.layers.terrain) {
      paintTerrain(ctx, reg.terrain || [])
      paintStrokes(ctx, reg.strokes || [])
      paintVectors(ctx, reg.polylines || [], reg.polygons || [])
      for (const s of reg.stamps || []) paintStamp(ctx, s)
      paintLabels(ctx, reg.labels || [])
    }
    ctx.fillStyle = 'rgba(232, 226, 214, 0.55)'
    ctx.font = '18px sans-serif'
    ctx.fillText(`${playMap.name}`, 24, 36)

    // fog backdrop
    ctx.fillStyle = 'rgba(8,10,14,0.72)'
    ctx.fillRect(0, 0, w, h)

    // revealed soft clear
    for (const p of reg.places) {
      if (!isRevealed(state, p.id)) continue
      const g = ctx.createRadialGradient(p.x, p.y, 10, p.x, p.y, 90)
      g.addColorStop(0, 'rgba(40,70,55,0.95)')
      g.addColorStop(1, 'rgba(40,70,55,0)')
      ctx.fillStyle = g
      ctx.beginPath()
      ctx.arc(p.x, p.y, 90, 0, Math.PI * 2)
      ctx.fill()
    }

    // roads
    ctx.strokeStyle = 'rgba(200,180,140,0.45)'
    ctx.lineWidth = 3
    for (const r of reg.roads) {
      const a = reg.places.find((p) => p.id === r.from)
      const b = reg.places.find((p) => p.id === r.to)
      if (!a || !b) continue
      if (!isRevealed(state, a.id) && !isRevealed(state, b.id)) continue
      ctx.beginPath()
      ctx.moveTo(a.x, a.y)
      ctx.lineTo(b.x, b.y)
      ctx.stroke()
    }

    // track path
    const target = trackedTargetPlace(state)
    if (target && state.layers.main) {
      const path = shortestPath(state, state.placeId, target)
      if (path && path.length > 1) {
        ctx.setLineDash([6, 6])
        ctx.strokeStyle = '#e0c87a'
        ctx.lineWidth = 2
        ctx.beginPath()
        for (let i = 0; i < path.length; i++) {
          const p = reg.places.find((x) => x.id === path[i])!
          if (i === 0) ctx.moveTo(p.x, p.y)
          else ctx.lineTo(p.x, p.y)
        }
        ctx.stroke()
        ctx.setLineDash([])
      }
    }

    for (const p of reg.places) {
      if (!placeVisible(state, p, zoom)) continue
      const known = isDiscovered(state, p.id)
      const revealed = isRevealed(state, p.id)
      ctx.beginPath()
      ctx.fillStyle = p.kind === 'landmark' ? (known ? '#a7e0c4' : '#5a6a60') : '#7ab0e0'
      ctx.strokeStyle = selected === p.id ? '#fff' : 'rgba(0,0,0,0.4)'
      ctx.lineWidth = selected === p.id ? 3 : 1
      ctx.arc(p.x, p.y, p.kind === 'landmark' ? 10 : 7, 0, Math.PI * 2)
      ctx.fill()
      ctx.stroke()
      if (revealed) {
        ctx.fillStyle = '#e8e2d6'
        ctx.font = '12px sans-serif'
        ctx.fillText(known ? p.name : '？', p.x + 12, p.y + 4)
      }
    }

    for (const e of reg.enemies) {
      if (!state.layers.enemy || state.defeated.includes(e.id)) continue
      const p = reg.places.find((x) => x.id === e.placeId)
      if (!p || !isRevealed(state, p.id)) continue
      ctx.fillStyle = '#e07a7a'
      ctx.fillRect(p.x - 16, p.y - 22, 12, 12)
    }

    for (const n of reg.npcs) {
      if (!state.layers.npc) continue
      const p = reg.places.find((x) => x.id === n.placeId)
      if (!p || !isDiscovered(state, p.id)) continue
      ctx.fillStyle = '#c9a0e0'
      ctx.beginPath()
      ctx.arc(p.x + 14, p.y - 14, 5, 0, Math.PI * 2)
      ctx.fill()
    }

    if (state.layers.waypoint && state.waypoint) {
      ctx.strokeStyle = '#7ab0e0'
      ctx.beginPath()
      ctx.moveTo(state.waypoint.x, state.waypoint.y - 10)
      ctx.lineTo(state.waypoint.x, state.waypoint.y + 10)
      ctx.moveTo(state.waypoint.x - 10, state.waypoint.y)
      ctx.lineTo(state.waypoint.x + 10, state.waypoint.y)
      ctx.stroke()
    }

    if (state.layers.notes) {
      for (const note of state.notes) {
        ctx.fillStyle = '#e0c87a'
        ctx.fillRect(note.x - 4, note.y - 4, 8, 8)
      }
    }

    const me = reg.places.find((p) => p.id === state.placeId)
    if (me) {
      ctx.fillStyle = '#fff'
      ctx.beginPath()
      ctx.arc(me.x, me.y, 5, 0, Math.PI * 2)
      ctx.fill()
      ctx.strokeStyle = '#e07a7a'
      ctx.lineWidth = 2
      ctx.stroke()
    }

    for (const peer of peers) {
      if (peer.id === room?.playerId) continue
      const pp = reg.places.find((p) => p.id === peer.place_id)
      if (!pp) continue
      ctx.fillStyle = peer.color || '#7ab0e0'
      ctx.beginPath()
      ctx.arc(pp.x, pp.y - 18, 5, 0, Math.PI * 2)
      ctx.fill()
    }

    ctx.restore()
  }, [state, zoom, offset, selected, peers, room, reg, playMap])

  useEffect(() => {
    if (!room) return
    const t = setInterval(() => {
      void imapAPI.roomState(room.code, room.playerId).then((r) => {
        if (r.error_code !== 0) return
        setPeers(r.players || [])
        setState((s) => {
          const defeated = Array.from(new Set([...(s.defeated || []), ...(r.defeated_enemies || [])]))
          const groundTaken = [...s.groundTaken]
          const serverGround = new Set((r.ground_items || []).map((g) => g.id))
          for (const g of regionOf(s).items) {
            if (!serverGround.has(g.id) && !groundTaken.includes(g.id)) groundTaken.push(g.id)
          }
          return { ...s, defeated, groundTaken }
        })
      })
    }, 1500)
    return () => clearInterval(t)
  }, [room])

  function apply(next: GameState) {
    setState(next)
    if (room) {
      void imapAPI.roomSync({
        room_code: room.code,
        player_id: room.playerId,
        place_id: next.placeId,
        defeated_enemies: next.defeated,
        ground_taken: next.groundTaken,
        quest_step: next.questStep.main_port ?? 0,
      })
    }
  }

  function onCanvasClick(ev: React.MouseEvent) {
    if (skipClick.current) {
      skipClick.current = false
      return
    }
    const c = canvasRef.current
    if (!c) return
    const rect = c.getBoundingClientRect()
    const x = ((ev.clientX - rect.left) * (c.width / rect.width) - offset.x) / zoom
    const y = ((ev.clientY - rect.top) * (c.height / rect.height) - offset.y) / zoom
    let hit: string | null = null
    for (const p of reg.places) {
      if (!placeVisible(state, p, zoom)) continue
      const d = Math.hypot(p.x - x, p.y - y)
      if (d < 14) hit = p.id
    }
    if (hit) {
      setSelected(hit)
      if (neighbors(state, state.placeId).includes(hit)) apply(moveTo(state, hit))
      return
    }
    if (ev.altKey) {
      apply(setWaypoint(state, x, y))
    }
  }

  const target = trackedTargetPlace(state)
  const pathOk = target ? !!shortestPath(state, state.placeId, target) : true
  const compassX = (() => {
    if (!target || !here) return 90
    const t = reg.places.find((p) => p.id === target)
    if (!t) return 90
    const dx = t.x - here.x
    return Math.max(8, Math.min(172, 90 + dx * 0.15))
  })()

  const en = state.combat ? reg.enemies.find((e) => e.id === state.combat!.enemyId) : null

  return (
    <div className="imap-layout">
      <div className="imap-canvas-wrap">
        <div className="imap-hud">
          <div className="imap-pill">
            {reg.name} · {here?.name || '?'} · HP {state.hp}/{playerMaxHp(state)} · ATK {playerAtk(state)}
          </div>
          <div className="imap-compass" title="指南针">
            <div className="imap-compass-needle" style={{ left: compassX }} />
          </div>
          <canvas
            className="imap-minimap"
            width={140}
            height={100}
            onClick={() => setOffset({ x: 40, y: 20 })}
            ref={(el) => {
              if (!el) return
              const ctx = el.getContext('2d')
              if (!ctx) return
              ctx.fillStyle = '#0e141c'
              ctx.fillRect(0, 0, 140, 100)
              for (const p of reg.places) {
                if (!isRevealed(state, p.id)) continue
                ctx.fillStyle = p.id === state.placeId ? '#e07a7a' : '#a7e0c4'
                ctx.fillRect((p.x / playMap.width) * 140 - 2, (p.y / playMap.height) * 100 - 2, 4, 4)
              }
            }}
          />
        </div>
        <canvas
          className="imap-world"
          ref={canvasRef}
          onClick={onCanvasClick}
          onWheel={(e) => {
            e.preventDefault()
            setZoom((z) => Math.max(0.7, Math.min(1.8, z + (e.deltaY > 0 ? -0.08 : 0.08))))
          }}
          onMouseDown={(e) => {
            drag.current = { x: e.clientX, y: e.clientY, ox: offset.x, oy: offset.y, moved: false }
          }}
          onMouseMove={(e) => {
            if (!drag.current) return
            const dx = e.clientX - drag.current.x
            const dy = e.clientY - drag.current.y
            if (Math.hypot(dx, dy) < 4) return
            drag.current.moved = true
            setOffset({
              x: drag.current.ox + dx,
              y: drag.current.oy + dy,
            })
          }}
          onMouseUp={() => {
            skipClick.current = !!drag.current?.moved
            drag.current = null
          }}
          onMouseLeave={() => {
            drag.current = null
          }}
        />
      </div>

      <aside className="imap-side">
        <div className="imap-trial">
          <h2>
            {playMap.id === DEMO_MAP.id ? '测试地图' : playMap.id === FOREST_MAP.id ? '长线' : '自定义图'} · {playMap.name}
          </h2>
          <p>
            {playMap.id === FOREST_MAP.id
              ? `主线「寻回森之心」穿过 8 片林区。挡路的敌人不退开，就不能继续走。按读完地点说明并打完这些敌人来算，大约 ${FOREST_MAIN_HOURS} 小时，岔路另计。进度记在这台浏览器，和测试地图共用一个存档。`
              : playMap.id === DEMO_MAP.id
                ? '从出生营地点「前往」走到木桥，打完强盗后去河谷镇，主线是到港口报到。图上有森林、河流与山脉底纹。'
                : '正在试玩编辑器保存的地图。地形只影响观感，移动仍沿道路。'}
          </p>
          <button
            type="button"
            onClick={() => {
              sessionStorage.setItem(PLAY_MAP_KEY, JSON.stringify(FOREST_MAP))
              restartTrial(FOREST_MAP)
            }}
          >
            开始森林冒险
          </button>
          <button
            type="button"
            className="ghost"
            onClick={() => {
              sessionStorage.removeItem(PLAY_MAP_KEY)
              restartTrial(DEMO_MAP)
            }}
          >
            回到测试地图
          </button>
          <button type="button" className="ghost" onClick={() => restartTrial()}>
            重新开始本图
          </button>
        </div>
        <p className="imap-msg">{state.msg}</p>
        <p className="imap-msg">{!pathOk && target ? '还没找到路' : ''}</p>

        <h2>图例</h2>
        <ul className="imap-list">
          <li>绿点：地标 · 蓝点：兴趣点 · 红方：敌人 · 白心：你</li>
          <li>Alt+点击空白：放路点 · 滚轮缩放 · 拖动画布</li>
        </ul>

        <h3>相邻地点</h3>
        <ul className="imap-list">
          {neighbors(state, state.placeId).map((id) => {
            const p = reg.places.find((x) => x.id === id)!
            const blocked = !!enemyAt(state, id)
            return (
              <li key={id}>
                {p.name}
                {blocked ? '（有敌人）' : ''}
                <button type="button" onClick={() => apply(moveTo(state, id))}>
                  前往
                </button>
              </li>
            )
          })}
        </ul>

        {selected && (
          <>
            <h3>选中</h3>
            {(() => {
              const p = reg.places.find((x) => x.id === selected)
              if (!p) return null
              const known = isDiscovered(state, p.id)
              return (
                <div>
                  <p>{known ? p.name : '未命名地点'}</p>
                  <p>{known ? p.desc : '到达后才能看介绍'}</p>
                  {known && p.fastTravel && p.kind === 'landmark' && (
                    <button type="button" onClick={() => apply(fastTravel(state, p.id))}>
                      快速旅行
                    </button>
                  )}
                  {reg.npcs
                    .filter((n) => n.placeId === p.id && known)
                    .map((n) => (
                      <p key={n.id}>
                        {n.name}：{n.line}
                      </p>
                    ))}
                  {reg.items
                    .filter((g) => g.placeId === p.id && p.id === state.placeId && !state.groundTaken.includes(g.id))
                    .map((g) => (
                      <button key={g.id} type="button" onClick={() => apply(pickupGround(state, g.id))}>
                        捡起 {ITEM_DEFS[g.itemKey]?.name || g.itemKey}
                      </button>
                    ))}
                </div>
              )
            })()}
          </>
        )}

        <h3>任务</h3>
        <ul className="imap-list">
          {allQuests(state).map((q) => {
            const step = state.questStep[q.id] ?? 0
            const done = step >= q.steps.length
            return (
              <li key={q.id}>
                [{q.kind === 'main' ? '主线' : '支线'}] {q.title} {done ? '✓' : `${step}/${q.steps.length}`}
                {!done && (
                  <button
                    type="button"
                    className={state.trackQuestId === q.id ? '' : 'ghost'}
                    onClick={() => {
                      const next = { ...state, trackQuestId: q.id, msg: `追踪：${q.title}` }
                      persist(next)
                      setState(next)
                    }}
                  >
                    追踪
                  </button>
                )}
              </li>
            )
          })}
        </ul>

        <h3>背包</h3>
        <ul className="imap-list">
          {state.inventory.length === 0 && <li>空</li>}
          {state.inventory.map((it) => (
            <li key={it.key}>
              {ITEM_DEFS[it.key]?.name || it.key} ×{it.qty}
              {ITEM_DEFS[it.key]?.kind === 'weapon' || ITEM_DEFS[it.key]?.kind === 'armor' ? (
                <button type="button" onClick={() => apply(equipItem(state, it.key))}>
                  装备
                </button>
              ) : null}
              {it.key === 'potion_small' ? (
                <button type="button" onClick={() => apply(usePotionOutOfCombat(state))}>
                  使用
                </button>
              ) : null}
            </li>
          ))}
        </ul>
        <p>
          武器：{state.equipped.weapon ? ITEM_DEFS[state.equipped.weapon]?.name : '无'} · 防具：
          {state.equipped.armor ? ITEM_DEFS[state.equipped.armor]?.name : '无'}
        </p>

        <h3>图层</h3>
        <div className="imap-layers">
          {(Object.keys(state.layers) as (keyof GameState['layers'])[]).map((k) => (
            <label key={k}>
              <input
                type="checkbox"
                checked={state.layers[k]}
                onChange={() => setState((s) => ({ ...s, layers: { ...s.layers, [k]: !s.layers[k] } }))}
              />{' '}
              {k}
            </label>
          ))}
        </div>

        <h3>图鉴</h3>
        <ul className="imap-list">
          {reg.places
            .filter((p) => p.kind === 'landmark')
            .map((p) => (
              <li key={p.id}>{isDiscovered(state, p.id) ? p.name : '？？？'}</li>
            ))}
          <li>
            已发现 {reg.places.filter((p) => p.kind === 'landmark' && isDiscovered(state, p.id)).length} /{' '}
            {reg.places.filter((p) => p.kind === 'landmark').length}
          </li>
        </ul>

        <h3>笔记 / 路点</h3>
        <button
          type="button"
          onClick={() => {
            if (!here) return
            apply(addNote(state, here.x + 20, here.y + 20, '备忘', '在这里留个记号'))
          }}
        >
          在当前位置加笔记
        </button>
        {state.waypoint && (
          <button type="button" className="ghost" onClick={() => apply(clearWaypoint(state))}>
            删除路点
          </button>
        )}

        <h3>多人（最多 4 人）</h3>
        <input value={nick} onChange={(e) => setNick(e.target.value.slice(0, 12))} placeholder="昵称" />
        <button
          type="button"
          onClick={() => {
            void imapAPI.roomCreate(nick || '旅人', playMap.id).then((r) => {
              if (r.error_code !== 0) {
                setState((s) => ({ ...s, msg: r.error_msg || '创建失败' }))
                return
              }
              setRoom({ code: r.room_code!, playerId: r.player_id!, nickname: nick })
              setState((s) => ({ ...s, msg: `房间 ${r.room_code}` }))
            })
          }}
        >
          创建房间
        </button>
        <input value={joinCode} onChange={(e) => setJoinCode(e.target.value.toUpperCase())} placeholder="房间码" />
        <button
          type="button"
          className="ghost"
          onClick={() => {
            void imapAPI.roomJoin(joinCode, nick || '旅人').then((r) => {
              if (r.error_code !== 0) {
                setState((s) => ({ ...s, msg: r.error_msg || '加入失败' }))
                return
              }
              setRoom({ code: r.room_code!, playerId: r.player_id!, nickname: nick })
              setState((s) => ({ ...s, msg: `已加入 ${r.room_code}` }))
            })
          }}
        >
          加入
        </button>
        {room && (
          <p>
            房间 {room.code} · 同伴 {peers.length}
            {peers.map((p, i) => (
              <span key={p.id} style={{ color: COLORS[i % COLORS.length] }}>
                {' '}
                {p.nickname}
              </span>
            ))}
          </p>
        )}

        <h3>存档</h3>
        <button type="button" className="ghost" onClick={() => persist(state)}>
          立即保存
        </button>
        <button
          type="button"
          className="danger"
          onClick={() => {
            if (!window.confirm('确认重新开始？进度会清空。')) return
            restartTrial()
          }}
        >
          重新开始
        </button>
      </aside>

      {state.combat && en && (
        <div className="imap-modal">
          <div className="imap-modal-card">
            <h2>{en.name}</h2>
            <p>
              敌人 HP {state.combat.enemyHp} · 你 HP {state.hp}/{playerMaxHp(state)} · ATK {playerAtk(state)}
            </p>
            <p>{state.combat.log}</p>
            <button type="button" onClick={() => apply(combatAction(state, 'attack'))}>
              攻击
            </button>
            <button type="button" className="ghost" onClick={() => apply(combatAction(state, 'defend'))}>
              防守
            </button>
            <button type="button" className="ghost" onClick={() => apply(combatAction(state, 'potion'))}>
              用药
            </button>
            <button type="button" className="danger" onClick={() => apply(combatAction(state, 'flee'))}>
              逃跑
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
