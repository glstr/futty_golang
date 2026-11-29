import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { templatesAPI, type TemplateItem } from '../../config/api'
import './Templates.css'

function Templates() {
  const [items, setItems] = useState<TemplateItem[]>([])
  const [hasPack, setHasPack] = useState(false)
  const [detailId, setDetailId] = useState<string | null>(null)
  const [preview, setPreview] = useState('')
  const [msg, setMsg] = useState('')

  async function reload() {
    const r = await templatesAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setItems(r.items || [])
    setHasPack(r.has_pack)
  }

  useEffect(() => {
    void reload()
  }, [])

  async function openDetail(id: string) {
    const r = await templatesAPI.detail(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '详情失败')
      return
    }
    setDetailId(id)
    setPreview(r.preview || '')
  }

  async function unlock(id: string, full = false) {
    const r = await templatesAPI.unlock(id, full)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '解锁失败')
      return
    }
    await reload()
    if (detailId) await openDetail(detailId)
  }

  async function download(id: string) {
    const r = await templatesAPI.download(id)
    if (r.error_code !== 0 || !r.content) {
      setMsg(r.error_msg || '下载失败')
      return
    }
    const blob = new Blob([r.content], { type: 'text/markdown;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = r.filename || `${id}.md`
    a.click()
    URL.revokeObjectURL(url)
  }

  return (
    <div className="tp-root">
      <div className="tp-wrap">
        <Link to="/" className="tp-back">← 作品墙</Link>
        <header className="tp-header">
          <div>
            <h1>效率模板商店</h1>
            <p>目录浏览、模拟购买解锁、下载 Markdown</p>
          </div>
          <button type="button" onClick={() => void unlock('', true)}>
            {hasPack ? '已开通完整包' : '模拟购买完整包'}
          </button>
        </header>
        {msg && <div className="tp-msg">{msg}</div>}
        <div className="tp-grid">
          {items.map((it) => (
            <article key={it.id} className="tp-card">
              <h3>{it.title}</h3>
              <p>{it.description}</p>
              <div className="tp-tags">
                <span>{it.tier === 'free' ? '免费' : '付费'}</span>
                <span>{it.unlocked ? '已解锁' : '未解锁'}</span>
              </div>
              <div className="tp-actions">
                <button type="button" onClick={() => void openDetail(it.id)}>
                  详情
                </button>
                {!it.unlocked && (
                  <button type="button" onClick={() => void unlock(it.id)}>
                    解锁
                  </button>
                )}
                {it.unlocked && (
                  <button type="button" onClick={() => void download(it.id)}>
                    下载
                  </button>
                )}
              </div>
            </article>
          ))}
        </div>
        {detailId && (
          <section className="tp-preview">
            <h2>预览 · {detailId}</h2>
            <pre>{preview}</pre>
          </section>
        )}
      </div>
    </div>
  )
}

export default Templates
