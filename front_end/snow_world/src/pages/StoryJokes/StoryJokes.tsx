import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { storyJokesAPI, type StoryJokeItem, type StoryJokesPage } from '../../config/api'
import './StoryJokes.css'

const CATS = [
  { id: 'story', label: '短故事' },
  { id: 'joke', label: '笑话' },
] as const

function StoryJokes() {
  const [category, setCategory] = useState<string>('story')
  const [page, setPage] = useState<StoryJokesPage | null>(null)
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)
  const [mode, setMode] = useState('off')

  async function reload(cat = category) {
    const r = await storyJokesAPI.list(cat)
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
      const r = await storyJokesAPI.run(category)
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
      const r = await storyJokesAPI.schedule(category, next)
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

  const items: StoryJokeItem[] = page?.items || []
  const stats = page?.stats

  return (
    <div className="sj-root">
      <div className="sj-wrap">
        <Link className="sj-back" to="/">
          ← 返回作品墙
        </Link>
        <div className="sj-header">
          <div>
            <h1>短故事笑话抓取</h1>
            <p className="sj-sub">
              从公开 API / 公域源抓取短故事与笑话，本地分类存储；可立即获取或定时再抓，并查看进度与统计。
            </p>
          </div>
          <div className="sj-actions">
            <button className="sj-btn" type="button" disabled={busy} onClick={() => void onRun()}>
              {busy ? '处理中…' : '立即获取'}
            </button>
            <select
              className="sj-select"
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

        <div className="sj-tabs">
          {CATS.map((c) => (
            <button
              key={c.id}
              type="button"
              className={`sj-tab${category === c.id ? ' active' : ''}`}
              onClick={() => setCategory(c.id)}
            >
              {c.label}
            </button>
          ))}
        </div>

        {stats && (
          <div className="sj-sum">
            <span>本类条数 {stats.count}</span>
            <span>内容字符 {stats.chars}</span>
          </div>
        )}

        {page?.run && (
          <p className="sj-status">
            最近获取：{page.run.ok ? '成功' : '失败'} · 新增 {page.run.added} · 跳过 {page.run.skipped}
            {page.run.message ? ` · ${page.run.message}` : ''}
            {page.run.ran_at ? ` · ${page.run.ran_at}` : ''}
          </p>
        )}
        {msg && <p className="sj-err">{msg}</p>}

        <div className="sj-grid">
          {items.length === 0 && (
            <div className="sj-empty">本类暂无条目。点「立即获取」拉取公开源（最多约 10 条）。</div>
          )}
          {items.map((it) => (
            <article key={it.id} className="sj-card">
              <h2 className="sj-card-title">{it.title}</h2>
              <p className="sj-meta">
                {it.source_name} · {it.fetched_at}
              </p>
              <p className="sj-content">{it.content}</p>
              {it.source_url && (
                <a className="sj-link" href={it.source_url} target="_blank" rel="noreferrer">
                  来源链接 →
                </a>
              )}
            </article>
          ))}
        </div>
      </div>
    </div>
  )
}

export default StoryJokes
