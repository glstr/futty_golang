import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { catalogAPI, getToken, glstrAPI, type CatalogItem } from '../config/api'
import { t } from '../i18n'

export default function PlayVideo() {
  const { id = '' } = useParams()
  const [params] = useSearchParams()
  const unitQuery = params.get('unit') || ''
  const [item, setItem] = useState<CatalogItem | null>(null)
  const [ep, setEp] = useState(0)
  const [err, setErr] = useState('')
  const [gate, setGate] = useState('')
  const [allowed, setAllowed] = useState(false)
  const [price, setPrice] = useState(0)
  const [balance, setBalance] = useState<number | null>(null)
  const [opened, setOpened] = useState<Record<string, boolean>>({})
  const [picker, setPicker] = useState(false)
  const [hint, setHint] = useState('')
  const [favMsg, setFavMsg] = useState('')
  const [paused, setPaused] = useState(false)
  const [pos, setPos] = useState(0)
  const [dur, setDur] = useState(0)
  const [splash, setSplash] = useState(false)
  const [speed, setSpeed] = useState(1)
  const [pack, setPack] = useState<{ unit_count: number; sum_price: number; pack_price: number } | null>(null)
  const startY = useRef(0)
  const videoRef = useRef<HTMLVideoElement | null>(null)
  const speeds = [1, 1.25, 1.5, 2] as const

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      setErr('')
      setItem(null)
      setEp(0)
      setOpened({})
      try {
        await glstrAPI.ensureDevice()
        const r = await catalogAPI.detail('video', id)
        if (cancelled) return
        if (r.error_code !== 0 || !r.item) throw new Error(r.error_msg || '加载失败')
        const eps = r.item.episodes || []
        const found = unitQuery ? eps.findIndex((e) => e.id === unitQuery) : -1
        setEp(found >= 0 ? found : 0)
        setItem(r.item)
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [id, unitQuery])

  useEffect(() => {
    if (!item) return
    const day = new Date().toISOString().slice(0, 10)
    const key = `glstr:splash:${day}`
    if (localStorage.getItem(key)) return
    let cancelled = false
    ;(async () => {
      if (getToken()) {
        const m = await glstrAPI.me()
        if (cancelled || (m.error_code === 0 && m.vip)) return
      }
      if (!cancelled) setSplash(true)
    })()
    return () => {
      cancelled = true
    }
  }, [item])

  const episode = useMemo(() => item?.episodes?.[ep], [item, ep])
  const unitId = episode?.id || 'main'
  const playURL = episode?.play_url || item?.play_url || ''
  const total = item?.episodes?.length || 0

  useEffect(() => {
    if (!item) return
    let cancelled = false
    ;(async () => {
      setGate('')
      setAllowed(false)
      setPaused(false)
      void glstrAPI
        .historyUpsert({
          content_type: 'video',
          content_id: id,
          unit_id: unitId,
          title: item.title,
          progress: ep + 1,
        })
        .catch(() => undefined)
      try {
        if (getToken()) {
          const w = await glstrAPI.walletBalance()
          if (!cancelled && w.error_code === 0) setBalance(w.balance)
        } else if (!cancelled) {
          setBalance(null)
        }
        const t = await glstrAPI.playTicket('video', id, unitId)
        if (cancelled) return
        const p = t.coin_price || episode?.coin_price || 0
        setPrice(p)
        if (t.error_code !== 0 || !t.allowed) {
          setGate(t.error_msg || t.reason || '需要解锁后继续播放')
          if (getToken()) {
            const q = await glstrAPI.remainingPackQuote('video', id)
            if (!cancelled && q.error_code === 0 && q.quote && q.quote.unit_count > 0) {
              setPack({
                unit_count: q.quote.unit_count,
                sum_price: q.quote.sum_price,
                pack_price: q.quote.pack_price,
              })
            } else if (!cancelled) setPack(null)
          }
          return
        }
        setAllowed(true)
        setPack(null)
        if (episode?.access === 'coin') {
          setOpened((prev) => ({ ...prev, [unitId]: true }))
        }
      } catch (e) {
        if (!cancelled) setGate(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [item, id, unitId, ep, episode?.access, episode?.coin_price])

  useEffect(() => {
    const v = videoRef.current
    if (v && allowed) v.playbackRate = speed
  }, [speed, allowed, playURL])

  const go = (dir: number) => {
    if (dir < 0 && ep <= 0) return
    if (dir > 0 && ep >= total - 1) {
      setHint('已是最后一集')
      return
    }
    setHint('')
    setEp((v) => v + dir)
  }

  const unlock = async () => {
    setGate('')
    try {
      const r = await glstrAPI.unlockCoin(unitId, 'video', id)
      if (r.error_code !== 0) throw new Error(r.error_msg || '解锁失败')
      setBalance(r.balance)
      const t = await glstrAPI.playTicket('video', id, unitId)
      if (t.error_code !== 0 || !t.allowed) {
        setGate(t.error_msg || t.reason || '仍无法播放')
        return
      }
      setAllowed(true)
      setPack(null)
      setOpened((prev) => ({ ...prev, [unitId]: true }))
    } catch (e) {
      setGate(e instanceof Error ? e.message : String(e))
    }
  }

  const unlockPack = async () => {
    setGate('')
    try {
      const r = await glstrAPI.unlockRemainingPack('video', id)
      if (r.error_code !== 0) throw new Error(r.error_msg || '打包解锁失败')
      setBalance(r.balance)
      setHint(`已解锁 ${r.unlocked} 集 · 扣 ${r.charged} 币`)
      const openedNext: Record<string, boolean> = { ...opened }
      ;(item?.episodes || []).forEach((e) => {
        if (e.access === 'coin') openedNext[e.id] = true
      })
      setOpened(openedNext)
      const t = await glstrAPI.playTicket('video', id, unitId)
      if (t.error_code === 0 && t.allowed) {
        setAllowed(true)
        setPack(null)
        setGate('')
      }
    } catch (e) {
      setGate(e instanceof Error ? e.message : String(e))
    }
  }

  const watchAd = async () => {
    setGate('')
    try {
      const r = await glstrAPI.rewardAdUnlock('video', id, unitId)
      if (r.error_code !== 0) throw new Error(r.error_msg || '今日次数已用完')
      const ticket = await glstrAPI.playTicket('video', id, unitId)
      if (ticket.error_code !== 0 || !ticket.allowed) {
        setGate(ticket.error_msg || ticket.reason || '仍无法播放')
        return
      }
      setAllowed(true)
      setOpened((prev) => ({ ...prev, [unitId]: true }))
    } catch (e) {
      setGate(e instanceof Error ? e.message : String(e))
    }
  }

  const share = async () => {
    const link = window.location.href
    try {
      await navigator.clipboard.writeText(link)
    } catch {
      setHint(link)
    }
    if (!getToken()) {
      setHint('链接已复制')
      return
    }
    try {
      const r = await glstrAPI.rewardShare()
      setHint(r.error_code === 0 ? `已复制 +${r.reward}` : r.error_msg || '今日已分享')
    } catch (e) {
      setHint(e instanceof Error ? e.message : String(e))
    }
  }

  const replay = () => {
    const v = videoRef.current
    if (!v) return
    v.currentTime = 0
    void v.play()
    setPaused(false)
    setPos(0)
  }

  const fav = async () => {
    if (!getToken()) {
      setFavMsg('请先登录')
      return
    }
    try {
      const r = await glstrAPI.favoriteAdd('video', id)
      if (r.error_code !== 0) throw new Error(r.error_msg || '收藏失败')
      setFavMsg('已收藏')
    } catch (e) {
      setFavMsg(e instanceof Error ? e.message : String(e))
    }
  }

  const onPointerUp = (e: React.PointerEvent) => {
    const target = e.target as HTMLElement
    if (target.closest('button, a')) return
    const dy = e.clientY - startY.current
    if (dy <= -48) go(1)
    else if (dy >= 48) go(-1)
  }

  const shortOfCoins = balance !== null && price > 0 && balance < price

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
              短剧 · {episode?.title || ''} · {ep + 1}/{total || 1}
              {item.free_count ? ` · 前 ${item.free_count} 集免费` : ''}
            </p>
            <div className="row-actions">
              <button type="button" onClick={() => setPicker((v) => !v)}>
                {picker ? '收起选集' : t('episodes')}
              </button>
              <button type="button" onClick={() => void fav()}>
                收藏
              </button>
              <button type="button" onClick={() => void share()}>
                {t('share')}
              </button>
              {allowed && (
                <button type="button" onClick={replay}>
                  {t('replay')}
                </button>
              )}
              {allowed && (
                <label>
                  {t('speed')}{' '}
                  <select
                    value={speed}
                    onChange={(e) => setSpeed(Number(e.target.value))}
                    aria-label={t('speed')}
                  >
                    {speeds.map((s) => (
                      <option key={s} value={s}>
                        {s.toFixed(2).replace(/\.00$/, '.0')}x
                      </option>
                    ))}
                  </select>
                </label>
              )}
              {favMsg && <span style={{ color: 'var(--muted)' }}>{favMsg}</span>}
            </div>
            {picker && total > 0 && (
              <div className="ep-row">
                {item.episodes!.map((e, i) => {
                  const paid = e.access === 'coin'
                  const open = !paid || opened[e.id]
                  return (
                    <button
                      key={e.id}
                      type="button"
                      className={`${i === ep ? 'on' : ''} ${open ? '' : 'lock'}`}
                      onClick={() => {
                        setHint('')
                        setEp(i)
                      }}
                    >
                      {open ? e.title : `${e.title} · 锁 ${e.coin_price || 10}`}
                    </button>
                  )
                })}
              </div>
            )}
          </header>
          <div
            className="stage"
            onPointerDown={(e) => {
              startY.current = e.clientY
            }}
            onPointerUp={onPointerUp}
          >
            {allowed && playURL ? (
              <video
                ref={videoRef}
                key={playURL}
                className="stage-video"
                playsInline
                autoPlay
                src={playURL}
                poster={item.cover_url}
                onEnded={() => go(1)}
                onLoadedMetadata={(e) => setDur(e.currentTarget.duration || 0)}
                onTimeUpdate={(e) => setPos(e.currentTarget.currentTime || 0)}
                onClick={() => {
                  const v = videoRef.current
                  if (!v) return
                  if (v.paused) {
                    void v.play()
                    setPaused(false)
                  } else {
                    v.pause()
                    setPaused(true)
                  }
                }}
              />
            ) : (
              <img className="stage-video" src={item.cover_url} alt="" />
            )}
            {paused && allowed && <span className="stage-hint">已暂停</span>}
            {hint && <span className="stage-hint">{hint}</span>}
            {allowed && dur > 0 && (
              <div className="stage-bar">
                <input
                  type="range"
                  min={0}
                  max={dur}
                  step={0.1}
                  value={Math.min(pos, dur)}
                  aria-label="进度"
                  onChange={(e) => {
                    const next = Number(e.target.value)
                    const v = videoRef.current
                    if (v) v.currentTime = next
                    setPos(next)
                  }}
                />
              </div>
            )}
            {gate && (
              <div className="stage-gate">
                <p>{gate}</p>
                {balance !== null && <p>余额 {balance} {t('coins')}{price > 0 ? ` · 本集 ${price}` : ''}</p>}
                <div className="row-actions">
                  {!getToken() && <Link to="/account">{t('login')}</Link>}
                  {getToken() && shortOfCoins && <Link to="/paywall">{t('recharge')}</Link>}
                  {getToken() && !shortOfCoins && price > 0 && (
                    <button type="button" onClick={() => void unlock()}>
                      {t('unlock')}
                    </button>
                  )}
                  {getToken() && pack && pack.unit_count > 0 && (
                    <button type="button" onClick={() => void unlockPack()}>
                      {t('unlockPack')} · {pack.pack_price}/{pack.sum_price}
                    </button>
                  )}
                  {getToken() && price > 0 && (
                    <button type="button" onClick={() => void watchAd()}>
                      {t('watchAd')}
                    </button>
                  )}
                  <Link to="/paywall">{t('vip')}</Link>
                </div>
              </div>
            )}
            {splash && (
              <div className="stage-gate">
                <p>{t('splash')}</p>
                <button
                  type="button"
                  onClick={() => {
                    const day = new Date().toISOString().slice(0, 10)
                    localStorage.setItem(`glstr:splash:${day}`, '1')
                    setSplash(false)
                  }}
                >
                  {t('close')}
                </button>
              </div>
            )}
          </div>
        </>
      )}
    </div>
  )
}
