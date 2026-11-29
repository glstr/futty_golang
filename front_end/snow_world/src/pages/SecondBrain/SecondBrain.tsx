import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { secondBrainAPI, type BrainNote } from '../../config/api'
import './SecondBrain.css'

function ShareView() {
  const { token } = useParams()
  const [item, setItem] = useState<BrainNote | null>(null)
  const [msg, setMsg] = useState('')
  useEffect(() => {
    if (!token) return
    void secondBrainAPI.getShare(token).then((r) => {
      if (r.error_code !== 0 || !r.item) setMsg(r.error_msg || '无效链接')
      else setItem(r.item)
    })
  }, [token])
  return (
    <div className="sb-root">
      <div className="sb-wrap">
        <Link to="/second-brain" className="sb-back">← 第二大脑</Link>
        <h1>只读分享</h1>
        {msg && <div className="sb-msg">{msg}</div>}
        {item && (
          <article className="sb-card">
            <h2>{item.title}</h2>
            <div className="sb-tags">{(item.tags || []).join(' · ')}</div>
            <pre>{item.body}</pre>
          </article>
        )}
      </div>
    </div>
  )
}

function SecondBrainHome() {
  const [items, setItems] = useState<BrainNote[]>([])
  const [credits, setCredits] = useState(0)
  const [q, setQ] = useState('')
  const [tag, setTag] = useState('')
  const [form, setForm] = useState({ title: '', body: '', tags: '' })
  const [msg, setMsg] = useState('')
  const [ask, setAsk] = useState('')

  async function reload(nextQ = q, nextTag = tag) {
    const r = await secondBrainAPI.list(nextQ, nextTag)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setItems(r.items || [])
    setCredits(r.credits)
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  async function onCreate() {
    const tags = form.tags
      .split(',')
      .map((t) => t.trim())
      .filter(Boolean)
    const r = await secondBrainAPI.create({ title: form.title, body: form.body, tags })
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '创建失败')
      return
    }
    setForm({ title: '', body: '', tags: '' })
    await reload()
  }

  async function onDelete(id: number) {
    await secondBrainAPI.remove(id)
    await reload()
  }

  async function onShare(id: number) {
    const r = await secondBrainAPI.share(id)
    if (r.error_code !== 0 || !r.item?.share_token) {
      setMsg(r.error_msg || '分享失败')
      return
    }
    const url = `${window.location.origin}/second-brain/s/${r.item.share_token}`
    await navigator.clipboard.writeText(url)
    setMsg(`分享链接已复制：${url}`)
    await reload()
  }

  return (
    <div className="sb-root">
      <div className="sb-wrap">
        <Link to="/" className="sb-back">← 作品墙</Link>
        <h1>第二大脑</h1>
        <p className="sb-sub">Markdown 笔记 · 标签 · 搜索 · 只读分享；AI Q&A 占位（积分门禁 UI）</p>
        {msg && <div className="sb-msg">{msg}</div>}
        <div className="sb-toolbar">
          <input placeholder="关键词" value={q} onChange={(e) => setQ(e.target.value)} />
          <input placeholder="标签" value={tag} onChange={(e) => setTag(e.target.value)} />
          <button type="button" onClick={() => void reload()}>
            搜索
          </button>
        </div>
        <section className="sb-form">
          <input placeholder="标题" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
          <textarea
            rows={5}
            placeholder="正文 Markdown"
            value={form.body}
            onChange={(e) => setForm({ ...form, body: e.target.value })}
          />
          <input
            placeholder="标签，逗号分隔"
            value={form.tags}
            onChange={(e) => setForm({ ...form, tags: e.target.value })}
          />
          <button type="button" onClick={() => void onCreate()}>
            新建笔记
          </button>
        </section>
        <section className="sb-ai">
          <h3>AI Q&A（占位）</h3>
          <p>剩余积分：{credits}</p>
          <input placeholder="向笔记提问…" value={ask} onChange={(e) => setAsk(e.target.value)} />
          <button
            type="button"
            disabled={credits <= 0}
            onClick={() => setMsg(credits <= 0 ? '积分不足，请升级' : 'AI 能力即将上线（占位）')}
          >
            提问
          </button>
        </section>
        <ul className="sb-list">
          {items.map((it) => (
            <li key={it.id} className="sb-card">
              <h3>{it.title}</h3>
              <div className="sb-tags">{(it.tags || []).join(' · ')}</div>
              <pre>{it.body}</pre>
              <div className="sb-actions">
                <button type="button" onClick={() => void onShare(it.id)}>
                  分享
                </button>
                <button type="button" onClick={() => void onDelete(it.id)}>
                  删除
                </button>
              </div>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

export function SecondBrainShare() {
  return <ShareView />
}

export default function SecondBrain() {
  return <SecondBrainHome />
}
