import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { newsletterAPI, type NewsletterArticle } from '../../config/api'
import './Newsletter.css'

function Newsletter() {
  const [author, setAuthor] = useState(false)
  const [items, setItems] = useState<NewsletterArticle[]>([])
  const [subs, setSubs] = useState(0)
  const [email, setEmail] = useState('')
  const [msg, setMsg] = useState('')
  const [form, setForm] = useState({ id: 0, title: '', body: '', excerpt: '', topic: '', paid: false })
  const [active, setActive] = useState<NewsletterArticle | null>(null)

  async function reload() {
    const r = await newsletterAPI.list(author)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setItems(r.items || [])
    setSubs(r.subscriber_count)
  }

  useEffect(() => {
    void reload()
  }, [author])

  async function onSave() {
    const r = await newsletterAPI.save({
      id: form.id || undefined,
      title: form.title,
      body: form.body,
      excerpt: form.excerpt,
      topic: form.topic,
      paid: form.paid,
    })
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存失败')
      return
    }
    setForm({ id: 0, title: '', body: '', excerpt: '', topic: '', paid: false })
    await reload()
  }

  async function onPublish(id: number) {
    const r = await newsletterAPI.publish(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '发布失败')
      return
    }
    await reload()
  }

  async function onSubscribe() {
    const r = await newsletterAPI.subscribe(email)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '订阅失败')
      return
    }
    setMsg('订阅成功')
    setEmail('')
    await reload()
  }

  async function openDetail(id: number) {
    const r = await newsletterAPI.detail(id, author)
    if (r.error_code !== 0 || !r.item) {
      setMsg(r.error_msg || '打开失败')
      return
    }
    setActive(r.item)
  }

  return (
    <div className="nl-root">
      <div className="nl-wrap">
        <Link to="/" className="nl-back">← 作品墙</Link>
        <header className="nl-header">
          <div>
            <h1>Newsletter</h1>
            <p>文章 CMS · RSS · 邮箱订阅 · 付费摘要门禁</p>
          </div>
          <label>
            <input type="checkbox" checked={author} onChange={(e) => setAuthor(e.target.checked)} /> 作者模式
          </label>
        </header>
        {msg && <div className="nl-msg">{msg}</div>}
        <section className="nl-sub">
          <input placeholder="email@example.com" value={email} onChange={(e) => setEmail(e.target.value)} />
          <button type="button" onClick={() => void onSubscribe()}>
            订阅
          </button>
          <span>订阅者 {subs}</span>
          <a href={newsletterAPI.rssURL()} target="_blank" rel="noreferrer">
            RSS
          </a>
        </section>
        {author && (
          <section className="nl-form">
            <h3>编辑器</h3>
            <input placeholder="标题" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
            <input placeholder="主题 topic" value={form.topic} onChange={(e) => setForm({ ...form, topic: e.target.value })} />
            <input
              placeholder="摘要（付费可见）"
              value={form.excerpt}
              onChange={(e) => setForm({ ...form, excerpt: e.target.value })}
            />
            <textarea
              rows={6}
              placeholder="正文"
              value={form.body}
              onChange={(e) => setForm({ ...form, body: e.target.value })}
            />
            <label>
              <input type="checkbox" checked={form.paid} onChange={(e) => setForm({ ...form, paid: e.target.checked })} />{' '}
              付费文章
            </label>
            <button type="button" onClick={() => void onSave()}>
              保存草稿
            </button>
          </section>
        )}
        <ul className="nl-list">
          {items.map((it) => (
            <li key={it.id}>
              <button type="button" className="nl-link" onClick={() => void openDetail(it.id)}>
                <strong>{it.title}</strong>
                <span>
                  {it.status} · {it.topic || '无主题'} {it.paid ? '· 付费' : ''}
                </span>
              </button>
              {author && it.status === 'draft' && (
                <button type="button" onClick={() => void onPublish(it.id)}>
                  发布
                </button>
              )}
            </li>
          ))}
        </ul>
        {active && (
          <article className="nl-detail">
            <h2>{active.title}</h2>
            {active.paywalled && <div className="nl-paywall">付费内容仅显示摘要，升级后可读全文</div>}
            <pre>{active.body}</pre>
          </article>
        )}
      </div>
    </div>
  )
}

export default Newsletter
