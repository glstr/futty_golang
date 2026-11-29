import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import TabBar from '../components/TabBar'
import { getToken, glstrAPI, setToken, type MeInfo } from '../config/api'
import { getLang, setLang, t, type Lang } from '../i18n'

export default function Me() {
  const [me, setMe] = useState<MeInfo | null>(null)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(true)
  const [lang, setLangState] = useState<Lang>(getLang())
  const [note, setNote] = useState('')
  const loggedIn = !!getToken()

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      try {
        await glstrAPI.ensureGuest()
        const r = await glstrAPI.me()
        if (cancelled) return
        if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
        setMe(r)
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      } finally {
        if (!cancelled) setLoading(false)
      }
    })()
    return () => {
      cancelled = true
    }
  }, [loggedIn])

  const oauth = async (provider: 'google' | 'meta' | 'tiktok') => {
    setErr('')
    try {
      await glstrAPI.ensureGuest()
      const r = await glstrAPI.oauthMock(provider, `web-${Date.now()}`)
      if (r.error_code !== 0 || !r.token) throw new Error(r.error_msg || '升级失败')
      setToken(r.token)
      const fresh = await glstrAPI.me()
      if (fresh.error_code === 0) setMe(fresh)
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const switchLang = (next: Lang) => {
    setLang(next)
    setLangState(next)
  }

  const enableNotify = async () => {
    setNote('')
    setErr('')
    try {
      const r = await glstrAPI.rewardPush()
      if (r.error_code !== 0) throw new Error(r.error_msg || '已领取')
      setNote(`+${r.reward}`)
      const fresh = await glstrAPI.me()
      if (fresh.error_code === 0) setMe(fresh)
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const logout = async () => {
    try {
      await glstrAPI.logout()
    } catch {
      /* ignore */
    }
    setToken('')
    setMe(null)
  }

  return (
    <div className="app-shell has-tab narrow">
      <h1 className="brand" style={{ fontSize: '1.8rem' }}>
        Profile
      </h1>
      {loading && <p className="state">加载中…</p>}
      {err && <p className="state error">{err}</p>}
      {me && (
        <div className="profile">
          <p>
            <strong>{me.nickname || me.username || '游客'}</strong>
            <span style={{ color: 'var(--muted)' }}> · {me.account_type || 'guest'}</span>
          </p>
          <ul className="kv">
            <li>
              <span>金币</span>
              <span>{me.coins}</span>
            </li>
            <li>
              <span>会员</span>
              <span>{me.vip ? `VIP · 至 ${new Date(me.vip_expire_at).toLocaleDateString()}` : '未开通'}</span>
            </li>
          </ul>
          {(me.account_type === 'guest' || !me.account_type) && (
            <div className="row-actions">
              <button type="button" onClick={() => void oauth('google')}>
                Google 升级
              </button>
              <button type="button" onClick={() => void oauth('meta')}>
                Meta 升级
              </button>
              <button type="button" onClick={() => void oauth('tiktok')}>
                TikTok 升级
              </button>
              <Link className="tab-cta" to="/account">
                账密登录
              </Link>
            </div>
          )}
          <div className="row-actions">
            <Link to="/history">播放历史</Link>
            <Link to="/favorites">我的收藏</Link>
            <Link to="/paywall">付费墙</Link>
            <Link to="/rewards">激励中心</Link>
            <Link to="/ops">运营配置</Link>
          </div>
          <div className="row-actions">
            <button type="button" className={lang === 'zh' ? 'on' : ''} onClick={() => switchLang('zh')}>
              中文
            </button>
            <button type="button" className={lang === 'en' ? 'on' : ''} onClick={() => switchLang('en')}>
              English
            </button>
            {me.account_type !== 'guest' && (
              <button type="button" onClick={() => void enableNotify()}>
                {t('notify')}
              </button>
            )}
          </div>
          {note && <p className="state ok">{note}</p>}
          {me.account_type !== 'guest' && (
            <button type="button" className="danger" onClick={() => void logout()}>
              退出登录
            </button>
          )}
        </div>
      )}
      <TabBar />
    </div>
  )
}
