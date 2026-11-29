import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import TabBar from '../components/TabBar'
import { glstrAPI, type SearchHit } from '../config/api'

function playPath(hit: SearchHit) {
  if (hit.type === 'video') return `/play/video/${hit.id}`
  if (hit.type === 'comic') return `/play/comic/${hit.id}`
  return `/play/novel/${hit.id}`
}

function Highlight({ html }: { html: string }) {
  return <span dangerouslySetInnerHTML={{ __html: html }} />
}

export default function Search() {
  const [params, setParams] = useSearchParams()
  const q0 = params.get('q') || ''
  const [draft, setDraft] = useState(q0)
  const [items, setItems] = useState<SearchHit[]>([])
  const [err, setErr] = useState('')

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      if (!q0.trim()) {
        setItems([])
        return
      }
      try {
        await glstrAPI.ensureGuest()
        const r = await glstrAPI.search(q0.trim())
        if (cancelled) return
        if (r.error_code !== 0) throw new Error(r.error_msg || '搜索失败')
        setItems(r.items || [])
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [q0])

  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    setParams(draft.trim() ? { q: draft.trim() } : {})
  }

  return (
    <div className="app-shell has-tab">
      <h1 className="brand" style={{ fontSize: '1.6rem' }}>
        搜索
      </h1>
      <form className="search-bar" onSubmit={submit}>
        <input value={draft} onChange={(e) => setDraft(e.target.value)} placeholder="剧名 / 标签" />
        <button type="submit">搜索</button>
      </form>
      {err && <p className="state error">{err}</p>}
      <div className="feed-grid">
        {items.map((it) => (
          <Link className="card" key={`${it.type}-${it.id}`} to={playPath(it)}>
            <img src={it.cover_url} alt={it.title} loading="lazy" />
            <div className="meta">
              <h3>
                <Highlight html={it.title_highlight || it.title} />
              </h3>
              <p className="muted">
                <Highlight html={it.summary_highlight || it.summary} />
              </p>
            </div>
          </Link>
        ))}
      </div>
      {!err && q0 && items.length === 0 && <p className="state">无结果</p>}
      <TabBar />
    </div>
  )
}
