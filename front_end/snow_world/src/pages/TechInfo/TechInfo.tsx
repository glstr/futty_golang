import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { techInfoAPI, type TechInfoItem, type TechInfoPage } from '../../config/api'
import './TechInfo.css'

const CATS = [
  { id: 'compute', label: '计算' },
  { id: 'network', label: '网络' },
  { id: 'storage', label: '存储' },
  { id: 'ai', label: 'AI' },
] as const

function IconCompute() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <rect x="3" y="4" width="18" height="12" rx="2" />
      <path d="M8 20h8M12 16v4" />
    </svg>
  )
}

function IconNetwork() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <circle cx="12" cy="12" r="3" />
      <path d="M12 5v2M12 17v2M5 12h2M17 12h2M7.05 7.05l1.4 1.4M15.55 15.55l1.4 1.4M7.05 16.95l1.4-1.4M15.55 8.45l1.4-1.4" />
    </svg>
  )
}

function IconStorage() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <ellipse cx="12" cy="6" rx="7" ry="3" />
      <path d="M5 6v6c0 1.7 3.1 3 7 3s7-1.3 7-3V6" />
      <path d="M5 12v6c0 1.7 3.1 3 7 3s7-1.3 7-3v-6" />
    </svg>
  )
}

function IconAI() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M12 3l2.2 4.6L19 9l-3.5 3.2.9 5.1L12 15.4 7.6 17.3l.9-5.1L5 9l4.8-1.4L12 3z" />
    </svg>
  )
}

function IconScene() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M4 19V5h10l6 6v8H4z" />
      <path d="M14 5v6h6" />
    </svg>
  )
}

function IconPrinciple() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <circle cx="12" cy="12" r="8" />
      <circle cx="12" cy="12" r="3" />
      <path d="M12 4v3M12 17v3M4 12h3M17 12h3" />
    </svg>
  )
}

function IconMetrics() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M4 19h16M7 16V9M12 16V5M17 16v-4" />
    </svg>
  )
}

function IconLimits() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M12 3l9 16H3L12 3z" />
      <path d="M12 10v4M12 17h.01" />
    </svg>
  )
}

function catIcon(id: string) {
  switch (id) {
    case 'compute':
      return <IconCompute />
    case 'network':
      return <IconNetwork />
    case 'storage':
      return <IconStorage />
    default:
      return <IconAI />
  }
}

function sideLabel(side: string) {
  return side === 'academic' ? '学术' : '工业'
}

function TechInfo() {
  const [category, setCategory] = useState<string>('compute')
  const [page, setPage] = useState<TechInfoPage | null>(null)
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)
  const [mode, setMode] = useState('off')

  async function reload(cat = category) {
    const r = await techInfoAPI.list(cat)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setPage(r)
    setMode(r.schedule?.mode || 'off')
    setMsg('')
  }

  useEffect(() => {
    void reload(category)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [category])

  async function onRun() {
    setBusy(true)
    try {
      const r = await techInfoAPI.run(category)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '获取失败')
        return
      }
      setMsg(`新增 ${r.added} 条；跳过 ${r.skipped}${r.message ? `；${r.message}` : ''}`)
      await reload(category)
    } finally {
      setBusy(false)
    }
  }

  async function onSchedule(next: string) {
    setBusy(true)
    try {
      const r = await techInfoAPI.schedule(category, next)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '调度失败')
        return
      }
      setMode(next)
      await reload(category)
    } finally {
      setBusy(false)
    }
  }

  const items: TechInfoItem[] = page?.items || []

  return (
    <div className="ti-root">
      <div className="ti-wrap">
        <Link className="ti-back" to="/">
          ← 返回作品墙
        </Link>
        <div className="ti-header">
          <div>
            <h1>技术信息雷达</h1>
            <p className="ti-sub">
              计算 / 网络 / 存储 / AI 最小集抓取；五维摘要由 Cursor Agent 写入。每次每块最多 5
              条新条目。
            </p>
          </div>
          <div className="ti-actions">
            <button className="ti-btn" type="button" disabled={busy} onClick={() => void onRun()}>
              {busy ? '处理中…' : '立即获取'}
            </button>
            <select
              className="ti-select"
              value={mode}
              disabled={busy}
              onChange={(e) => void onSchedule(e.target.value)}
              aria-label="定期获取"
            >
              <option value="off">定期：关闭</option>
              <option value="24h">定期：每 24 小时</option>
              <option value="7d">定期：每 7 天</option>
            </select>
          </div>
        </div>

        <div className="ti-tabs">
          {CATS.map((c) => (
            <button
              key={c.id}
              type="button"
              className={`ti-tab${category === c.id ? ' active' : ''}`}
              onClick={() => setCategory(c.id)}
            >
              {catIcon(c.id)}
              {c.label}
            </button>
          ))}
        </div>

        {page?.run && (
          <p className="ti-status">
            最近获取：{page.run.ok ? '成功' : '失败'} · 新增 {page.run.added} · 跳过 {page.run.skipped}
            {page.run.message ? ` · ${page.run.message}` : ''}
            {page.run.ran_at ? ` · ${page.run.ran_at}` : ''}
          </p>
        )}
        {msg && <p className="ti-err">{msg}</p>}

        <div className="ti-grid">
          {items.length === 0 && (
            <div className="ti-empty">本块暂无条目。点「立即获取」拉取最小集（最多 5 条）。</div>
          )}
          {items.map((it) => (
            <article key={it.id} className="ti-card">
              <div className="ti-card-top">
                <h2 className="ti-card-title">{it.title}</h2>
                <span className={`ti-badge${it.side === 'academic' ? ' academic' : ''}`}>
                  {sideLabel(it.side)}
                </span>
              </div>
              <p className="ti-meta">
                {it.source_name} · {it.fetched_at}
              </p>
              {it.summary_status === 'done' ? (
                <div className="ti-dims">
                  <div className="ti-dim">
                    <IconScene />
                    <div>
                      <strong>应用场景</strong>
                      {it.application}
                    </div>
                  </div>
                  <div className="ti-dim">
                    <IconPrinciple />
                    <div>
                      <strong>核心原理</strong>
                      {it.principle}
                    </div>
                  </div>
                  <div className="ti-dim">
                    <IconMetrics />
                    <div>
                      <strong>评价指标</strong>
                      {it.metrics}
                    </div>
                  </div>
                  <div className="ti-dim">
                    <IconLimits />
                    <div>
                      <strong>局限性</strong>
                      {it.limits}
                    </div>
                  </div>
                </div>
              ) : (
                <p className="ti-pending">待 Agent 摘要 — 在 Cursor 中 Invoke「技术信息摘要」Skill</p>
              )}
              {it.source_url && (
                <a className="ti-link" href={it.source_url} target="_blank" rel="noreferrer">
                  原文链接 →
                </a>
              )}
            </article>
          ))}
        </div>
      </div>
    </div>
  )
}

export default TechInfo
