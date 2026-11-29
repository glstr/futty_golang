import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { clipperAPI, type ClipItem } from '../../config/api'
import './WebClipper.css'

function WebClipper() {
  const [items, setItems] = useState<ClipItem[]>([])
  const [count, setCount] = useState(0)
  const [freeLimit, setFreeLimit] = useState(50)
  const [isPro, setIsPro] = useState(false)
  const [locked, setLocked] = useState(false)
  const [msg, setMsg] = useState('')
  const [form, setForm] = useState({ url: '', title: '', content: '' })

  async function reload() {
    const r = await clipperAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setItems(r.items || [])
    setCount(r.count)
    setFreeLimit(r.free_limit)
    setIsPro(r.is_pro)
    setLocked(r.locked)
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  async function onCreate() {
    const r = await clipperAPI.create(form)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存失败')
      return
    }
    setForm({ url: '', title: '', content: '' })
    await reload()
  }

  async function onDelete(id: number) {
    const r = await clipperAPI.remove(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败')
      return
    }
    await reload()
  }

  async function togglePro() {
    await clipperAPI.setPro(!isPro)
    await reload()
  }

  return (
    <div className="wc-root">
      <div className="wc-wrap">
        <Link to="/" className="wc-back">← 作品墙</Link>
        <header className="wc-header">
          <div>
            <h1>网页剪藏</h1>
            <p className="wc-sub">粘贴 URL / 标题 / 正文，本地列表；Pro 云同步（mock）</p>
          </div>
          <div className="wc-meta">
            <span>
              {count}/{isPro ? '∞' : freeLimit}
            </span>
            <label>
              <input type="checkbox" checked={isPro} onChange={() => void togglePro()} /> Pro 云同步
            </label>
          </div>
        </header>
        {locked && <div className="wc-gate">已达免费 50 条上限，请开启 Pro</div>}
        {msg && <div className="wc-msg">{msg}</div>}
        <section className="wc-form">
          <input placeholder="URL" value={form.url} onChange={(e) => setForm({ ...form, url: e.target.value })} />
          <input placeholder="标题" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
          <textarea
            placeholder="正文 / 摘录"
            rows={4}
            value={form.content}
            onChange={(e) => setForm({ ...form, content: e.target.value })}
          />
          <button type="button" disabled={locked} onClick={() => void onCreate()}>
            保存剪藏
          </button>
        </section>
        <ul className="wc-list">
          {items.map((it) => (
            <li key={it.id}>
              <div>
                <strong>{it.title}</strong>
                {it.url && (
                  <a href={it.url} target="_blank" rel="noreferrer">
                    {it.url}
                  </a>
                )}
                <p>{it.content}</p>
              </div>
              <button type="button" onClick={() => void onDelete(it.id)}>
                删除
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

export default WebClipper
