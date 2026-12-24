import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import TabBar from '../components/TabBar'
import { glstrAPI, setToken, type MeInfo } from '../config/api'

const DEFAULT_AVATAR = '/images/default-avatar.svg'

function accountLabel(accountType?: string): string {
  const t = accountType || 'guest'
  if (t === 'guest') return '游客'
  if (t === 'password') return '账密'
  if (t === 'google' || t === 'oauth_google') return 'Google'
  if (t === 'meta' || t === 'oauth_meta') return 'Meta'
  if (t === 'tiktok' || t === 'oauth_tiktok') return 'TikTok'
  return t
}

function isGuest(me: MeInfo | null): boolean {
  return !me || !me.account_type || me.account_type === 'guest'
}

function formatCoins(n: number): string {
  return n.toLocaleString('en-US')
}

function formatDay(ms: number): string {
  const d = new Date(ms)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function vipActive(me: MeInfo): boolean {
  return !!me.vip && me.vip_expire_at > Date.now()
}

export default function Me() {
  const nav = useNavigate()
  const [me, setMe] = useState<MeInfo | null>(null)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    setLoading(true)
    setErr('')
    try {
      await glstrAPI.ensureGuest()
      const r = await glstrAPI.me()
      if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
      setMe(r)
    } catch (e) {
      setMe(null)
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const oauth = async (provider: 'google' | 'meta' | 'tiktok') => {
    setErr('')
    try {
      await glstrAPI.ensureGuest()
      const r = await glstrAPI.oauthMock(provider, `web-${Date.now()}`)
      if (r.error_code !== 0 || !r.token) throw new Error(r.error_msg || '升级失败')
      setToken(r.token)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const logout = async () => {
    if (!window.confirm('确认退出登录？')) return
    try {
      await glstrAPI.logout()
    } catch {
      /* 退出失败仍清除本地登录态 */
    }
    setToken('')
    setMe(null)
    await load()
  }

  const guest = isGuest(me)
  const bindings = me?.bindings || []

  return (
    <div className="app-shell has-tab narrow">
      <h1 className="brand me-title">我的</h1>
      {loading && <p className="state">加载中…</p>}
      {!loading && err && !me && (
        <div className="me-fail">
          <p className="state error">{err}</p>
          <button type="button" onClick={() => void load()}>
            重试
          </button>
        </div>
      )}
      {!loading && me && (
        <div className="me-page">
          <section className="me-card user-card">
            <img
              className="user-avatar"
              src={me.avatar_url || DEFAULT_AVATAR}
              alt="头像"
            />
            <div className="user-meta">
              <strong>{me.nickname || me.username || '游客'}</strong>
              <span className="account-tag">{accountLabel(me.account_type)}</span>
              <span className="user-id">ID：{String(me.user_id)}</span>
            </div>
            <Link className="edit-entry" to="/me/edit">
              编辑资料 &gt;
            </Link>
          </section>

          <section className="asset-row">
            <button type="button" className="asset-card" onClick={() => nav('/paywall')}>
              <span className="asset-label">金币</span>
              <strong>{formatCoins(me.coins)}</strong>
              <span className="asset-hint">去充值 &gt;</span>
            </button>
            <button type="button" className="asset-card" onClick={() => nav('/paywall')}>
              <span className="asset-label">VIP</span>
              {vipActive(me) ? (
                <>
                  <strong>已开通</strong>
                  <span className="asset-hint">到期 {formatDay(me.vip_expire_at)} &gt;</span>
                </>
              ) : (
                <>
                  <strong>未开通</strong>
                  <span className="asset-hint">去开通 &gt;</span>
                </>
              )}
            </button>
          </section>

          <section className="me-card">
            <div className="entry-grid">
              <Link to="/history">播放历史</Link>
              <Link to="/favorites">我的收藏</Link>
              <Link to="/paywall">付费墙</Link>
              <Link to="/rewards">激励中心</Link>
            </div>
          </section>

          <section className="me-card account-block">
            {guest ? (
              <>
                <p className="block-title">未绑定任何账号</p>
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
                </div>
                <Link className="account-login" to="/account">
                  账密登录 &gt;
                </Link>
              </>
            ) : (
              <>
                <p className="block-title">已绑定账号</p>
                <ul className="bind-list">
                  {bindings.map((b) => (
                    <li key={b.method}>
                      <span>{b.method === 'password' ? '账密' : accountLabel(b.method)}</span>
                      <span>{b.method === 'password' ? `用户名 ${b.username || me.username}` : '已绑定'}</span>
                    </li>
                  ))}
                </ul>
                <button type="button" className="danger" onClick={() => void logout()}>
                  退出登录
                </button>
              </>
            )}
          </section>

          <Link className="settings-row" to="/settings">
            <span>⚙ 设置</span>
            <span>&gt;</span>
          </Link>
        </div>
      )}
      {err && me && <p className="state error">{err}</p>}
      <TabBar />
    </div>
  )
}
