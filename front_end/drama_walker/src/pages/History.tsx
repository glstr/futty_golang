import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { glstrAPI, type HistoryItem } from '../config/api'

function playPath(it: HistoryItem) {
  if (it.content_type === 'video') return `/play/video/${it.content_id}`
  if (it.content_type === 'comic') return `/play/comic/${it.content_id}`
  return `/play/novel/${it.content_id}`
}

export default function History() {
  const [items, setItems] = useState<HistoryItem[]>([])
  const [err, setErr] = useState('')

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      try {
        await glstrAPI.ensureDevice()
        const r = await glstrAPI.historyList()
        if (cancelled) return
        if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
        setItems(r.items || [])
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <div className="app-shell narrow">
      <Link className="back" to="/">
        ← 返回主页
      </Link>
      <h1 className="brand" style={{ fontSize: '1.8rem' }}>
        播放历史
      </h1>
      {err && <p className="state error">{err}</p>}
      {!err && items.length === 0 && <p className="state">暂无历史</p>}
      <ul className="list">
        {items.map((it) => (
          <li key={`${it.content_type}:${it.content_id}`}>
            <Link to={playPath(it)}>
              <strong>{it.title}</strong>
              <span>
                {it.content_type} · {it.unit_id} · 进度 {it.progress}
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  )
}
