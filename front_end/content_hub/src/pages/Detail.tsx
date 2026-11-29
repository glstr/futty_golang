import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import TabBar from '../components/TabBar'
import { catalogAPI, glstrAPI, type CatalogItem, type ContentType } from '../config/api'

export default function Detail() {
  const { type = 'video', id = '' } = useParams()
  const [item, setItem] = useState<CatalogItem | null>(null)
  const [contentURL, setContentURL] = useState('')
  const [playURL, setPlayURL] = useState('')
  const [lockReason, setLockReason] = useState('')
  const [err, setErr] = useState('')

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      try {
        await glstrAPI.ensureGuest()
        const r = await catalogAPI.detail(type as ContentType, id)
        if (cancelled) return
        if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
        setItem(r.item)
        setContentURL(r.content_url || `/detail/${type}/${id}`)
        setPlayURL(r.play_url || '')
        setLockReason(r.lock_reason || '')
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [type, id])

  const share = async () => {
    const url = `${window.location.origin}${contentURL || `/detail/${type}/${id}`}`
    try {
      await navigator.clipboard.writeText(url)
      await glstrAPI.rewardShare()
      alert('已复制分享链接')
    } catch {
      alert(url)
    }
  }

  const playTo =
    type === 'video' ? `/play/video/${id}` : type === 'comic' ? `/play/comic/${id}` : `/play/novel/${id}`

  return (
    <div className="app-shell has-tab narrow">
      <h1 className="brand" style={{ fontSize: '1.5rem' }}>
        详情
      </h1>
      {err && <p className="state error">{err}</p>}
      {item && (
        <div className="profile">
          <img src={item.cover_url} alt={item.title} style={{ width: '100%', borderRadius: 8 }} />
          <h2>{item.title}</h2>
          <p>{item.summary}</p>
          <ul className="kv">
            <li>
              <span>content_url</span>
              <span>{contentURL}</span>
            </li>
            <li>
              <span>play_url</span>
              <span>{playURL || '（需解锁）'}</span>
            </li>
            {lockReason && (
              <li>
                <span>锁因</span>
                <span>{lockReason}</span>
              </li>
            )}
          </ul>
          <div className="row-actions">
            <Link className="tab-cta" to={playTo}>
              去播放
            </Link>
            <button type="button" onClick={share}>
              分享
            </button>
          </div>
        </div>
      )}
      <TabBar />
    </div>
  )
}
