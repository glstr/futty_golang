import { useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { catalogAPI, getToken, glstrAPI, type CatalogItem } from '../config/api'

function progressKey(id: string) {
  return `glstr:novel:${id}:chapter`
}

export default function PlayNovel() {
  const { id = '' } = useParams()
  const [item, setItem] = useState<CatalogItem | null>(null)
  const [idx, setIdx] = useState(0)
  const [err, setErr] = useState('')
  const [gate, setGate] = useState('')
  const [favMsg, setFavMsg] = useState('')

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      setErr('')
      setItem(null)
      try {
        await glstrAPI.ensureDevice()
        const r = await catalogAPI.detail('novel', id)
        if (cancelled) return
        if (r.error_code !== 0 || !r.item) throw new Error(r.error_msg || '加载失败')
        setItem(r.item)
        const saved = localStorage.getItem(progressKey(id))
        const chapters = r.item.chapters || []
        const found = chapters.findIndex((c) => c.id === saved)
        setIdx(found >= 0 ? found : 0)
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [id])

  const chapter = useMemo(() => item?.chapters?.[idx], [item, idx])

  useEffect(() => {
    if (!item || !chapter) return
    localStorage.setItem(progressKey(id), chapter.id)
    void glstrAPI
      .historyUpsert({
        content_type: 'novel',
        content_id: id,
        unit_id: chapter.id,
        title: item.title,
        progress: idx + 1,
      })
      .catch(() => undefined)
  }, [id, item, chapter, idx])

  useEffect(() => {
    if (!item || !chapter) return
    let cancelled = false
    ;(async () => {
      setGate('')
      try {
        const t = await glstrAPI.playTicket('novel', id, chapter.id)
        if (cancelled) return
        if (t.error_code !== 0 || !t.allowed) {
          setGate(t.error_msg || t.reason || '需要解锁后继续阅读')
        }
      } catch (e) {
        if (!cancelled) setGate(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [item, chapter, id])

  const total = item?.chapters?.length || 0

  const unlock = async () => {
    if (!chapter) return
    setGate('')
    try {
      const r = await glstrAPI.unlockCoin(chapter.id, 'novel', id)
      if (r.error_code !== 0) throw new Error(r.error_msg || '解锁失败')
      const t = await glstrAPI.playTicket('novel', id, chapter.id)
      if (t.error_code !== 0 || !t.allowed) setGate(t.error_msg || '仍无法阅读')
    } catch (e) {
      setGate(e instanceof Error ? e.message : String(e))
    }
  }

  const fav = async () => {
    if (!getToken()) {
      setFavMsg('请先登录')
      return
    }
    try {
      const r = await glstrAPI.favoriteAdd('novel', id)
      if (r.error_code !== 0) throw new Error(r.error_msg || '收藏失败')
      setFavMsg('已收藏')
    } catch (e) {
      setFavMsg(e instanceof Error ? e.message : String(e))
    }
  }

  return (
    <div className="app-shell play-page">
      <Link className="back" to="/">
        ← 返回主页
      </Link>
      {err && <p className="state error">{err}</p>}
      {!err && !item && <p className="state">加载中…</p>}
      {item && (
        <>
          <header>
            <h1 className="brand" style={{ fontSize: '1.6rem' }}>
              {item.title}
            </h1>
            <p style={{ color: 'var(--muted)' }}>
              {item.genre === 'long' ? '长篇' : '短篇'} · {chapter?.title || '无章节'} · {idx + 1}/{total || 0}
            </p>
            <div className="row-actions">
              <button type="button" onClick={() => void fav()}>
                收藏
              </button>
              {favMsg && <span style={{ color: 'var(--muted)' }}>{favMsg}</span>}
            </div>
          </header>
          {gate ? (
            <div className="gate">
              <p>{gate}</p>
              <div className="row-actions">
                {chapter?.access === 'coin' && (
                  <button type="button" onClick={() => void unlock()}>
                    金币解锁
                  </button>
                )}
                <Link to="/paywall">去付费墙</Link>
                <Link to="/rewards">去激励中心</Link>
              </div>
            </div>
          ) : chapter ? (
            <article className="novel-body">{chapter.content}</article>
          ) : (
            <p className="state">暂无正文</p>
          )}
          <div className="novel-nav">
            <button type="button" disabled={idx <= 0} onClick={() => setIdx((v) => Math.max(0, v - 1))}>
              上一章
            </button>
            <button
              type="button"
              disabled={idx >= total - 1}
              onClick={() => setIdx((v) => Math.min(total - 1, v + 1))}
            >
              下一章
            </button>
          </div>
        </>
      )}
    </div>
  )
}
