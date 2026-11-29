import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import './CasualGame.css'

const STORAGE_KEY = 'casual-game-state-v1'
const SIZE = 4

type Skin = 'classic' | 'ocean' | 'sunset'
type Persisted = {
  board: number[][]
  score: number
  best: number
  adsRemoved: boolean
  unlockedSkins: Skin[]
  skin: Skin
  checkInDate: string
  streak: number
}

function emptyBoard(): number[][] {
  return Array.from({ length: SIZE }, () => Array(SIZE).fill(0))
}

function spawn(board: number[][]): number[][] {
  const next = board.map((r) => [...r])
  const empties: [number, number][] = []
  for (let r = 0; r < SIZE; r++) {
    for (let c = 0; c < SIZE; c++) {
      if (next[r][c] === 0) empties.push([r, c])
    }
  }
  if (!empties.length) return next
  const [r, c] = empties[Math.floor(Math.random() * empties.length)]
  next[r][c] = Math.random() < 0.9 ? 2 : 4
  return next
}

function slideRow(row: number[]): { row: number[]; gained: number } {
  const nums = row.filter((n) => n !== 0)
  const out: number[] = []
  let gained = 0
  for (let i = 0; i < nums.length; i++) {
    if (i + 1 < nums.length && nums[i] === nums[i + 1]) {
      const v = nums[i] * 2
      out.push(v)
      gained += v
      i++
    } else {
      out.push(nums[i])
    }
  }
  while (out.length < SIZE) out.push(0)
  return { row: out, gained }
}

function rotate(board: number[][]): number[][] {
  const n = board.length
  const out = emptyBoard()
  for (let r = 0; r < n; r++) for (let c = 0; c < n; c++) out[c][n - 1 - r] = board[r][c]
  return out
}

function move(board: number[][], dir: 'left' | 'right' | 'up' | 'down'): { board: number[][]; gained: number; moved: boolean } {
  let b = board.map((r) => [...r])
  let rot = 0
  if (dir === 'up') rot = 3
  if (dir === 'right') rot = 2
  if (dir === 'down') rot = 1
  for (let i = 0; i < rot; i++) b = rotate(b)
  let gained = 0
  let next = b.map((row) => {
    const s = slideRow(row)
    gained += s.gained
    return s.row
  })
  for (let i = 0; i < (4 - rot) % 4; i++) next = rotate(next)
  const moved = JSON.stringify(next) !== JSON.stringify(board)
  return { board: next, gained, moved }
}

function today(): string {
  return new Date().toISOString().slice(0, 10)
}

function loadState(): Persisted {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) return JSON.parse(raw) as Persisted
  } catch {
    /* ignore */
  }
  return {
    board: spawn(spawn(emptyBoard())),
    score: 0,
    best: 0,
    adsRemoved: false,
    unlockedSkins: ['classic'],
    skin: 'classic',
    checkInDate: '',
    streak: 0,
  }
}

function CasualGame() {
  const [st, setSt] = useState<Persisted>(() => loadState())
  const [msg, setMsg] = useState('')

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(st))
  }, [st])

  const applyMove = useCallback(
    (dir: 'left' | 'right' | 'up' | 'down') => {
      setSt((prev) => {
        const r = move(prev.board, dir)
        if (!r.moved) return prev
        const board = spawn(r.board)
        const score = prev.score + r.gained
        return { ...prev, board, score, best: Math.max(prev.best, score) }
      })
    },
    [],
  )

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const map: Record<string, 'left' | 'right' | 'up' | 'down'> = {
        ArrowLeft: 'left',
        ArrowRight: 'right',
        ArrowUp: 'up',
        ArrowDown: 'down',
      }
      const d = map[e.key]
      if (d) {
        e.preventDefault()
        applyMove(d)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [applyMove])

  function reset() {
    setSt((p) => ({
      ...p,
      board: spawn(spawn(emptyBoard())),
      score: 0,
    }))
  }

  function checkIn() {
    const d = today()
    if (st.checkInDate === d) {
      setMsg('今日已签到')
      return
    }
    const yesterday = new Date()
    yesterday.setDate(yesterday.getDate() - 1)
    const y = yesterday.toISOString().slice(0, 10)
    const streak = st.checkInDate === y ? st.streak + 1 : 1
    setSt((p) => ({ ...p, checkInDate: d, streak }))
    setMsg(`签到成功，连续 ${streak} 天`)
  }

  function unlockSkin(skin: Skin) {
    if (st.unlockedSkins.includes(skin)) {
      setSt((p) => ({ ...p, skin }))
      return
    }
    if (!st.adsRemoved && skin !== 'classic') {
      setMsg('请先「去广告」假 IAP 解锁皮肤')
      return
    }
    setSt((p) => ({
      ...p,
      unlockedSkins: [...p.unlockedSkins, skin],
      skin,
    }))
    setMsg(`已解锁皮肤 ${skin}`)
  }

  return (
    <div className={`cg-root skin-${st.skin}`}>
      <div className="cg-wrap">
        <Link to="/" className="cg-back">
          ← 作品墙
        </Link>
        <header className="cg-header">
          <div>
            <h1>超休闲小游戏</h1>
            <p>2048 合并 · 一局约 3 分钟 · 进度本地保存</p>
          </div>
          <div className="cg-scores">
            <span>分数 {st.score}</span>
            <span>最高 {st.best}</span>
          </div>
        </header>
        {!st.adsRemoved && <div className="cg-ad">假广告位 · 开启「去广告」可关闭</div>}
        {msg && <div className="cg-msg">{msg}</div>}
        <div className={`cg-board skin-${st.skin}`}>
          {st.board.map((row, ri) =>
            row.map((v, ci) => (
              <div key={`${ri}-${ci}`} className={`cg-cell v-${v}`}>
                {v || ''}
              </div>
            )),
          )}
        </div>
        <div className="cg-controls">
          <button type="button" onClick={() => applyMove('up')}>
            ↑
          </button>
          <div>
            <button type="button" onClick={() => applyMove('left')}>
              ←
            </button>
            <button type="button" onClick={() => applyMove('down')}>
              ↓
            </button>
            <button type="button" onClick={() => applyMove('right')}>
              →
            </button>
          </div>
          <button type="button" onClick={reset}>
            新局
          </button>
        </div>
        <section className="cg-panel">
          <h2>假 IAP / 签到</h2>
          <label>
            <input
              type="checkbox"
              checked={st.adsRemoved}
              onChange={(e) => setSt((p) => ({ ...p, adsRemoved: e.target.checked }))}
            />{' '}
            去广告（localStorage）
          </label>
          <div className="cg-skins">
            {(['classic', 'ocean', 'sunset'] as Skin[]).map((s) => (
              <button key={s} type="button" className={st.skin === s ? 'on' : ''} onClick={() => unlockSkin(s)}>
                {s}
                {st.unlockedSkins.includes(s) ? '' : ' 🔒'}
              </button>
            ))}
          </div>
          <button type="button" onClick={checkIn}>
            每日签到（连续 {st.streak} 天）
          </button>
        </section>
      </div>
    </div>
  )
}

export default CasualGame
