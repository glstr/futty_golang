import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { getToken, glstrAPI, type FavoriteItem } from '../config/api'

function playPath(it: FavoriteItem) {
  if (it.content_type === 'video') return `/play/video/${it.content_id}`
  if (it.content_type === 'comic') return `/play/comic/${it.content_id}`
  return `/play/novel/${it.content_id}`
}

export default function Favorites() {
  const [items, setItems] = useState<FavoriteItem[]>([])
  const [err, setErr] = useState('')

  useEffect(() => {
    if (!getToken()) {
      setErr('请先登录后再查看收藏')
      return
    }
    let cancelled = false
    ;(async () => {
      try {
        const r = await glstrAPI.favoriteList()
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
        我的收藏
      </h1>
      {err && (
        <p className="state error">
          {err} <Link to="/account">去登录</Link>
        </p>
      )}
      {!err && items.length === 0 && <p className="state">暂无收藏</p>}
      <ul className="list">
        {items.map((it) => (
          <li key={`${it.content_type}:${it.content_id}`}>
            <Link to={playPath(it)}>
              <strong>{it.title}</strong>
              <span>{it.content_type}</span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  )
}
