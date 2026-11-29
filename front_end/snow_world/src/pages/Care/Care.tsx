import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { giftAPI, type CareItem } from '../../config/api'
import '../Gift/gift.css'

const TABS = [
  { id: 'feeding', label: '🍼 喂养' },
  { id: 'sleep', label: '😴 睡眠' },
  { id: 'diaper', label: '💩 尿布' },
] as const

const FEED = [
  { id: 'breast', label: '母乳' },
  { id: 'formula', label: '配方' },
  { id: 'solid', label: '辅食' },
]
const DIAPER = [
  { id: 'dry', label: '干' },
  { id: 'wet', label: '湿' },
  { id: 'stool', label: '便' },
]

function today() {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

function label(kind: string, subtype: string) {
  const map: Record<string, string> = {
    'feeding/breast': '母乳',
    'feeding/formula': '配方',
    'feeding/solid': '辅食',
    'sleep/sleep': '睡眠',
    'diaper/dry': '干',
    'diaper/wet': '湿',
    'diaper/stool': '便',
  }
  return map[`${kind}/${subtype}`] || `${kind} ${subtype}`
}

function hm(ms: number) {
  if (!ms) return ''
  const d = new Date(ms)
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

export default function CarePage() {
  const id = Number(useParams().babyId)
  const [tab, setTab] = useState<(typeof TABS)[number]['id']>('feeding')
  const [sub, setSub] = useState('breast')
  const [running, setRunning] = useState(0)
  const [tick, setTick] = useState(0)
  const [items, setItems] = useState<CareItem[]>([])
  const [msg, setMsg] = useState('')
  const timer = useRef(0)

  async function load() {
    const res = await giftAPI.listCare(id, today())
    if (res.error_code === 0) setItems(res.items || [])
  }

  useEffect(() => {
    void load()
    return () => window.clearInterval(timer.current)
  }, [id])

  function startTimer() {
    setRunning(Date.now())
    setTick(0)
    window.clearInterval(timer.current)
    timer.current = window.setInterval(() => setTick((n) => n + 1), 1000)
  }

  async function stopTimer() {
    window.clearInterval(timer.current)
    const started = running
    setRunning(0)
    if (!started) return
    const res = await giftAPI.addCare({
      baby_id: id,
      kind: tab === 'sleep' ? 'sleep' : 'feeding',
      subtype: tab === 'sleep' ? 'sleep' : sub,
      started_at: started,
      ended_at: Date.now(),
    })
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '保存失败')
      return
    }
    setMsg('')
    await load()
  }

  async function tapDiaper(subtype: string) {
    const res = await giftAPI.addCare({ baby_id: id, kind: 'diaper', subtype, started_at: Date.now() })
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '保存失败')
      return
    }
    await load()
  }

  async function download() {
    const res = await giftAPI.careReport(id, today())
    if (res.error_code !== 0 || !res.markdown) {
      setMsg(res.error_msg || '导出失败')
      return
    }
    const blob = new Blob([res.markdown], { type: 'text/markdown;charset=utf-8' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = `儿保日报-${today()}.md`
    a.click()
    URL.revokeObjectURL(a.href)
  }

  const secs = running ? Math.floor((Date.now() - running) / 1000) : 0
  void tick

  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>喂养 / 睡眠 / 尿布</h1>
      <div className="care-tabs">
        {TABS.map((t) => (
          <button key={t.id} type="button" className={`gift-btn care-tab${tab === t.id ? ' on' : ''}`} onClick={() => setTab(t.id)}>
            {t.label}
          </button>
        ))}
      </div>
      <div className="gift-card">
        {tab === 'feeding' && (
          <div className="gift-row">
            {FEED.map((f) => (
              <button key={f.id} type="button" className={`gift-btn${sub === f.id ? '' : ' ghost'}`} onClick={() => setSub(f.id)}>
                {f.label}
              </button>
            ))}
          </div>
        )}
        {tab !== 'diaper' && (
          <div className="gift-row" style={{ marginTop: 12 }}>
            {!running ? (
              <button className="gift-btn pink" type="button" onClick={startTimer}>开始计时</button>
            ) : (
              <button className="gift-btn pink" type="button" onClick={() => void stopTimer()}>
                结束 {Math.floor(secs / 60)}:{String(secs % 60).padStart(2, '0')}
              </button>
            )}
          </div>
        )}
        {tab === 'diaper' && (
          <div className="gift-row">
            {DIAPER.map((d) => (
              <button key={d.id} className="gift-btn pink" type="button" onClick={() => void tapDiaper(d.id)}>
                {d.label}
              </button>
            ))}
          </div>
        )}
      </div>
      <div className="gift-row" style={{ marginTop: 12 }}>
        <button className="gift-btn" type="button" onClick={() => void download()}>导出今日儿保报告</button>
      </div>
      {msg && <p className="gift-msg">{msg}</p>}
      <div className="gift-card">
        <strong>今天</strong>
        {items.length === 0 && <p className="gift-muted">还没有记录</p>}
        {items.map((it) => (
          <p key={it.id}>
            {hm(it.started_at)} {label(it.kind, it.subtype)}
            {it.minutes ? ` ${it.minutes} 分钟` : ''} {it.note}
          </p>
        ))}
      </div>
    </div>
  )
}
