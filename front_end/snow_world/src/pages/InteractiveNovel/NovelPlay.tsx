import { useEffect, useRef, useState } from 'react'
import type { NovelChoice, NovelCondition, NovelDoc, NovelNode, NovelPlayState, NovelSlot } from '../../config/api'
import { novelAPI } from '../../config/api'
import NovelStoryMapView from './NovelStoryMap'

const opLabel: Record<string, string> = { gte: '≥', lte: '≤', eq: '=' }
const MAX_CALL_DEPTH = 8

function meets(cond: NovelCondition | null | undefined, stats: Record<string, number>) {
  if (!cond?.stat_id) return true
  const cur = stats[cond.stat_id] ?? 0
  if (cond.op === 'gte') return cur >= cond.value
  if (cond.op === 'lte') return cur <= cond.value
  return cur === cond.value
}

function applyEffects(base: Record<string, number>, effects: NovelNode['effects']) {
  const next = { ...base }
  for (const ef of effects || []) {
    const cur = next[ef.stat_id] ?? 0
    if (ef.op === 'sub') next[ef.stat_id] = cur - ef.value
    else if (ef.op === 'set') next[ef.stat_id] = ef.value
    else next[ef.stat_id] = cur + ef.value
  }
  return next
}

function freshStats(novel: NovelDoc, carry: Record<string, number>) {
  const stats: Record<string, number> = {}
  for (const s of novel.stats) {
    stats[s.id] = s.new_game && carry[s.id] !== undefined ? carry[s.id] : s.initial
  }
  return stats
}

function emptyPlay(novel: NovelDoc): NovelPlayState {
  return {
    carry: novel.play_state?.carry || {},
    seen: novel.play_state?.seen || [],
    slots: novel.play_state?.slots || [],
  }
}

type Stage = { far: string; mid: string; fore: string; l: string; c: string; r: string }
const blankStage = (): Stage => ({ far: '', mid: '', fore: '', l: '', c: '', r: '' })

function mergeStage(prev: Stage, node: NovelNode): Stage {
  const pick = (old: string, next: string) => (node.inherit_visual && !next ? old : next)
  return {
    far: pick(prev.far, node.far_url || ''),
    mid: pick(prev.mid, node.image_url || ''),
    fore: pick(prev.fore, node.fore_url || ''),
    l: pick(prev.l, node.portrait_l || ''),
    c: pick(prev.c, node.portrait_c || ''),
    r: pick(prev.r, node.portrait_r || ''),
  }
}

export default function NovelPlay({
  novel,
  live = false,
  entryNodeId,
}: {
  novel: NovelDoc
  live?: boolean
  entryNodeId?: string
}) {
  const start = novel.nodes.find((n) => n.is_start)
  const [screen, setScreen] = useState<'title' | 'play' | 'saves' | 'gallery' | 'map'>(entryNodeId ? 'play' : 'title')
  const [nodeId, setNodeId] = useState('')
  const [stats, setStats] = useState<Record<string, number>>({})
  const [play, setPlay] = useState<NovelPlayState>(() => emptyPlay(novel))
  const [stage, setStage] = useState<Stage>(blankStage)
  const [bgm, setBgm] = useState('')
  const [reason, setReason] = useState('')
  const [showText, setShowText] = useState(true)
  const [fx, setFx] = useState({ flash: false, shake: false, shakeLevel: 3, flashColor: '#ffffff' })
  const [effectsOff, setEffectsOff] = useState(false)
  const [broken, setBroken] = useState<Record<string, boolean>>({})
  const [canSave, setCanSave] = useState(false)
  const [callStack, setCallStack] = useState<string[]>([])
  const [forceHint, setForceHint] = useState('')
  const bag = useRef({
    stats: {} as Record<string, number>,
    play: emptyPlay(novel),
    stage: blankStage(),
    bgm: '',
    callStack: [] as string[],
  })
  const timer = useRef(0)

  const node = novel.nodes.find((n) => n.id === nodeId)
  const chapter = novel.chapters.find((c) => c.id === node?.chapter_id)
  const speaker = novel.characters.find((c) => c.id === node?.speaker_id)

  function remember(nextStats: Record<string, number>, nextPlay: NovelPlayState, nextStage: Stage, nextBgm: string) {
    bag.current = { ...bag.current, stats: nextStats, play: nextPlay, stage: nextStage, bgm: nextBgm }
    setStats(nextStats)
    setPlay(nextPlay)
    setStage(nextStage)
    setBgm(nextBgm)
    if (live) void novelAPI.playstate(novel.id, nextPlay)
  }

  function enter(id: string, baseStats: Record<string, number>, why = '', settle = true) {
    const n = novel.nodes.find((x) => x.id === id)
    if (!n) return
    const nextStats = settle ? applyEffects(baseStats, n.effects) : { ...baseStats }
    const carry = { ...bag.current.play.carry }
    for (const s of novel.stats) {
      if (s.new_game) carry[s.id] = nextStats[s.id] ?? s.initial
    }
    const seen = bag.current.play.seen.includes(n.id) ? bag.current.play.seen : [...bag.current.play.seen, n.id]
    const nextStage = mergeStage(bag.current.stage, n)
    let nextBgm = bag.current.bgm
    if (n.stop_bgm) nextBgm = ''
    else if (n.bgm) nextBgm = n.bgm
    if (n.sfx) {
      const audio = new Audio(n.sfx)
      void audio.play().catch(() => undefined)
    }
    const level = Math.min(9, Math.max(1, n.shake_level || 3))
    setFx({
      flash: !effectsOff && n.flash,
      shake: !effectsOff && n.shake,
      shakeLevel: level,
      flashColor: n.flash_color || '#ffffff',
    })
    const wait = effectsOff ? 0 : Math.min(3000, Math.max(0, n.pause_ms || 0))
    setShowText(wait === 0)
    window.clearTimeout(timer.current)
    timer.current = window.setTimeout(() => setShowText(true), wait)
    setReason(why)
    setNodeId(n.id)
    setCanSave(true)
    remember(nextStats, { ...bag.current.play, carry, seen }, nextStage, nextBgm)
    if (n.force_save) {
      setForceHint('请先存档，再继续剧情')
      setScreen('saves')
    } else {
      setForceHint('')
      setScreen('play')
    }
  }

  function begin() {
    if (!start) return
    const base = freshStats(novel, bag.current.play.carry)
    bag.current.stage = blankStage()
    bag.current.bgm = ''
    bag.current.callStack = []
    setCallStack([])
    setStage(blankStage())
    setBgm('')
    enter(start.id, base)
  }

  useEffect(() => {
    if (!entryNodeId) return
    const target = novel.nodes.find((n) => n.id === entryNodeId)
    if (!target) return
    const base = freshStats(novel, bag.current.play.carry)
    bag.current.stage = blankStage()
    bag.current.bgm = ''
    bag.current.callStack = []
    setCallStack([])
    setStage(blankStage())
    setBgm('')
    enter(target.id, base)
    // 仅在指定入口节点变化时分段开玩
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [entryNodeId, novel.id, novel.updated_at])

  function toTitle() {
    window.clearTimeout(timer.current)
    setCanSave(false)
    setReason('')
    setForceHint('')
    bag.current.callStack = []
    setCallStack([])
    setScreen('title')
  }

  function pick(choice: NovelChoice) {
    if (!meets(choice.condition, bag.current.stats)) return
    const next = applyEffects(bag.current.stats, choice.effects)
    const carry = { ...bag.current.play.carry }
    for (const s of novel.stats) {
      if (s.new_game) carry[s.id] = next[s.id] ?? s.initial
    }
    bag.current.stats = next
    bag.current.play = { ...bag.current.play, carry }
    enter(choice.target_id, next)
  }

  function enterCall() {
    if (!node?.call_id) return
    if (bag.current.callStack.length >= MAX_CALL_DEPTH) {
      setReason(`子剧情嵌套不能超过 ${MAX_CALL_DEPTH} 层`)
      return
    }
    const nextStack = [...bag.current.callStack, node.id]
    bag.current.callStack = nextStack
    setCallStack(nextStack)
    enter(node.call_id, bag.current.stats, '进入子剧情')
  }

  function finishCallOrEnding() {
    if (!node) return
    const stack = bag.current.callStack
    if (stack.length > 0 && (node.end_call || node.is_ending)) {
      const caller = stack[stack.length - 1]
      const nextStack = stack.slice(0, -1)
      bag.current.callStack = nextStack
      setCallStack(nextStack)
      enter(caller, bag.current.stats, '子剧情结束，已返回呼叫点')
      return
    }
    if (node.is_ending) {
      begin()
    }
  }

  function saveSlot(index: number) {
    if (!node) return
    const slot: NovelSlot = {
      index,
      node_id: node.id,
      title: node.is_ending ? node.ending_name : node.title,
      stats: bag.current.stats,
      seen: bag.current.play.seen,
      saved_at: Date.now(),
    }
    const slots = [...(bag.current.play.slots || []).filter((s) => s.index !== index), slot]
    remember(bag.current.stats, { ...bag.current.play, slots }, bag.current.stage, bag.current.bgm)
  }

  function loadSlot(slot: NovelSlot) {
    bag.current.play = { ...bag.current.play, seen: slot.seen || bag.current.play.seen }
    bag.current.stage = blankStage()
    bag.current.bgm = ''
    bag.current.callStack = []
    setCallStack([])
    enter(slot.node_id, { ...slot.stats }, '', false)
  }

  const weather = !effectsOff && node && node.weather && node.weather !== 'none' ? node.weather : ''
  const cg = novel.nodes.filter((n) => n.unlock_cg && n.image_url && play.seen.includes(n.id))
  const tracks = novel.nodes.filter((n) => n.unlock_bgm && n.bgm && !n.stop_bgm && play.seen.includes(n.id))
  const inCall = callStack.length > 0
  const endingReturns = !!(node && node.is_ending && inCall)
  const endCallReturns = !!(node && node.end_call && inCall)

  return (
    <div
      className={`nv-play${fx.shake ? ' shake' : ''}${fx.flash ? ' flash' : ''}`}
      style={{
        ['--nv-shake' as string]: `${fx.shakeLevel}px`,
        ['--nv-flash' as string]: fx.flashColor,
      }}
    >
      {bgm && <audio src={bgm} autoPlay loop />}
      <div className="nv-playbar">
        <label className="nv-check">
          <input type="checkbox" checked={effectsOff} onChange={(e) => setEffectsOff(e.target.checked)} />
          关闭画面效果
        </label>
        <button type="button" className="nv-text" onClick={() => setScreen('saves')}>存读档</button>
        {screen !== 'title' && <button type="button" className="nv-text" onClick={toTitle}>标题</button>}
      </div>

      {screen === 'title' && (
        <div className="nv-title">
          <p className="nv-kicker">{novel.tone}</p>
          <h2>{novel.title}</h2>
          <p>{novel.summary}</p>
          {start ? (
            <button type="button" className="nv-btn" onClick={begin}>开始</button>
          ) : (
            <p className="nv-empty">还没有起点，先回到编写指定一个起点。</p>
          )}
          <button type="button" className="nv-btn ghost" onClick={() => setScreen('saves')}>读档</button>
          <button type="button" className="nv-btn ghost" onClick={() => setScreen('gallery')}>鉴赏</button>
          {novel.story_map && (
            <button type="button" className="nv-btn ghost" onClick={() => setScreen('map')}>故事地图</button>
          )}
        </div>
      )}

      {screen === 'map' && novel.story_map && (
        <div>
          <div className="nv-row">
            <h2>故事地图</h2>
            <button type="button" className="nv-btn ghost" onClick={() => setScreen('title')}>返回标题</button>
          </div>
          <NovelStoryMapView
            novelId={novel.id}
            value={novel.story_map}
            nodes={novel.nodes.map((n) => ({ id: n.id, title: n.title }))}
            readOnly
          />
        </div>
      )}

      {screen === 'gallery' && (
        <div>
          <h2>鉴赏</h2>
          {cg.length === 0 && tracks.length === 0 && <p className="nv-empty">还没有经过可回看的画面或曲子。</p>}
          <div className="nv-gallery">
            {cg.map((n) => <img key={n.id} src={n.image_url} alt={n.title} />)}
          </div>
          <ul className="nv-edges">
            {tracks.map((n) => (
              <li key={n.id}><audio controls src={n.bgm} /> {n.title}</li>
            ))}
          </ul>
        </div>
      )}

      {screen === 'saves' && (
        <div className="nv-saves">
          <h2>存读档</h2>
          {forceHint && <p className="nv-msg">{forceHint}</p>}
          {Array.from({ length: 6 }, (_, index) => {
            const slot = (play.slots || []).find((s) => s.index === index)
            return (
              <div key={index} className="nv-row">
                <span>槽 {index + 1}</span>
                <span>{slot ? `${slot.title} · ${new Date(slot.saved_at).toLocaleString()}` : '空'}</span>
                {canSave && node && <button type="button" onClick={() => saveSlot(index)}>存档</button>}
                {slot && <button type="button" onClick={() => loadSlot(slot)}>读档</button>}
              </div>
            )
          })}
          {node && (
            <button type="button" className="nv-btn ghost" onClick={() => { setForceHint(''); setScreen('play') }}>
              继续看正文
            </button>
          )}
        </div>
      )}

      {screen === 'play' && node && (
        <div className={`nv-stage ${weather}`}>
          {stage.far && <img className="nv-layer far" src={stage.far} alt="" />}
          {stage.mid && <img className="nv-layer mid" src={stage.mid} alt="" />}
          <div className="nv-portraits">
            {stage.l && <img src={stage.l} alt="" />}
            {stage.c && <img src={stage.c} alt="" />}
            {stage.r && <img src={stage.r} alt="" />}
          </div>
          {stage.fore && <img className="nv-layer fore" src={stage.fore} alt="" />}
          {showText && (
            <div className="nv-dialog">
              <p className="nv-kicker">
                {novel.title}
                {chapter ? ` · ${chapter.title}` : ''}
                {inCall ? ' · 子剧情中' : ''}
              </p>
              {speaker && <strong className="nv-speaker">{speaker.name}</strong>}
              <h2>{node.is_ending && !inCall ? node.ending_name : node.title}</h2>
              <p className="nv-body">{node.body || '（这一段还没有正文）'}</p>
              {reason && <p className="nv-log">{reason}</p>}
              {novel.stats.length > 0 && (
                <ul className="nv-stats">
                  {novel.stats.map((s) => <li key={s.id}>{s.name} {stats[s.id] ?? s.initial}</li>)}
                </ul>
              )}
              {node.is_ending && !inCall && (
                <button type="button" className="nv-btn" onClick={begin}>重新从起点开始</button>
              )}
              {(endingReturns || endCallReturns) && (
                <button type="button" className="nv-btn" onClick={finishCallOrEnding}>结束子剧情并返回</button>
              )}
              {node.return_title && <button type="button" className="nv-btn" onClick={toTitle}>返回标题</button>}
              {node.jump_id && <button type="button" className="nv-btn" onClick={() => enter(node.jump_id, bag.current.stats)}>继续</button>}
              {node.call_id && <button type="button" className="nv-btn" onClick={enterCall}>进入支线</button>}
              {node.branch && (
                <button type="button" className="nv-btn" onClick={() => {
                  const ok = meets(node.branch!.condition, bag.current.stats)
                  const stat = novel.stats.find((s) => s.id === node.branch!.condition.stat_id)
                  const word = ok ? '满足' : '除此之外'
                  enter(ok ? node.branch!.then_id : node.branch!.else_id, bag.current.stats, `${stat?.name || '数值'}${opLabel[node.branch!.condition.op] || ''}${node.branch!.condition.value}，${word}`)
                }}>继续</button>
              )}
              {!node.is_ending && !node.return_title && !node.jump_id && !node.branch && !node.call_id && !endCallReturns && (
                <div className="nv-choices">
                  {(node.choices || []).map((ch) => {
                    const ok = meets(ch.condition, bag.current.stats)
                    const cond = ch.condition
                    const stat = novel.stats.find((s) => s.id === cond?.stat_id)
                    const label = ch.text || '图片选项'
                    return (
                      <button key={ch.id || label} type="button" disabled={!ok} onClick={() => pick(ch)}>
                        {ch.image_url && !broken[ch.id] && (
                          <img src={ch.image_url} alt="" onError={() => setBroken((b) => ({ ...b, [ch.id]: true }))} />
                        )}
                        {(ch.text || broken[ch.id] || !ch.image_url) && <span>{label}</span>}
                        {cond && stat ? `（需要${stat.name}${opLabel[cond.op] || cond.op}${cond.value}）` : ''}
                      </button>
                    )
                  })}
                </div>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
