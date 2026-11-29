import { useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { catalogAPI, glstrAPI, type CatalogItem, type Episode } from '../config/api'

function episodesOf(item: CatalogItem): Episode[] {
  if (item.episodes && item.episodes.length > 0) return item.episodes
  return [{ id: 'e1', title: '第 1 集', pages: item.pages || [] }]
}

export default function PlayComic() {
  const { id = '' } = useParams()
  const [item, setItem] = useState<CatalogItem | null>(null)
  const [ep, setEp] = useState(0)
  const [idx, setIdx] = useState(0)
  const [err, setErr] = useState('')
  const [gate, setGate] = useState('')

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      setErr('')
      setItem(null)
      try {
        await glstrAPI.ensureDevice()
        const r = await catalogAPI.detail('comic', id)
        if (cancelled) return
        if (r.error_code !== 0 || !r.item) throw new Error(r.error_msg || '加载失败')
        setItem(r.item)
        setEp(0)
        setIdx(0)
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [id])

  const episodes = useMemo(() => (item ? episodesOf(item) : []), [item])
  const episode = episodes[ep]
  const page = episode?.pages?.[idx]

  useEffect(() => {
    if (!item || !page) return
    void glstrAPI
      .historyUpsert({
        content_type: 'comic',
        content_id: id,
        unit_id: page.id,
        title: item.title,
        progress: ep + 1,
      })
      .catch(() => undefined)
  }, [id, item, page, ep])

  useEffect(() => {
    if (!item || !page) return
    let cancelled = false
    ;(async () => {
      setGate('')
      try {
        const t = await glstrAPI.playTicket('comic', id, page.id)
        if (cancelled) return
        if (t.error_code !== 0 || !t.allowed) setGate(t.error_msg || t.reason || '需要解锁后继续阅读')
      } catch (e) {
        if (!cancelled) setGate(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [item, page, id])

  const pageTotal = episode?.pages?.length || 0

  const unlock = async () => {
    if (!page) return
    setGate('')
    try {
      const r = await glstrAPI.unlockCoin(page.id, 'comic', id)
      if (r.error_code !== 0) throw new Error(r.error_msg || '解锁失败')
      const t = await glstrAPI.playTicket('comic', id, page.id)
      if (t.error_code !== 0 || !t.allowed) setGate(t.error_msg || '仍无法阅读')
    } catch (e) {
      setGate(e instanceof Error ? e.message : String(e))
    }
  }

  const pickEp = (i: number) => {
    setEp(i)
    setIdx(0)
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
              {episode?.title || '无集'} · {idx + 1}/{pageTotal || 0}
            </p>
            {episodes.length > 1 && (
              <div className="ep-row">
                {episodes.map((e, i) => (
                  <button key={e.id} type="button" className={i === ep ? 'on' : ''} onClick={() => pickEp(i)}>
                    {e.title}
                  </button>
                ))}
              </div>
            )}
          </header>
          {gate ? (
            <div className="gate">
              <p>{gate}</p>
              <div className="row-actions">
                {page?.access === 'coin' && (
                  <button type="button" onClick={() => void unlock()}>
                    金币解锁
                  </button>
                )}
                <Link to="/paywall">去付费墙</Link>
                <Link to="/rewards">去激励中心</Link>
              </div>
            </div>
          ) : page ? (
            <img className="comic-page" src={page.image_url} alt={page.title} />
          ) : (
            <p className="state">暂无页面</p>
          )}
          <div className="novel-nav">
            <button type="button" disabled={idx <= 0} onClick={() => setIdx((v) => Math.max(0, v - 1))}>
              上一页
            </button>
            <button
              type="button"
              disabled={idx >= pageTotal - 1}
              onClick={() => setIdx((v) => Math.min(pageTotal - 1, v + 1))}
            >
              下一页
            </button>
          </div>
        </>
      )}
    </div>
  )
}
