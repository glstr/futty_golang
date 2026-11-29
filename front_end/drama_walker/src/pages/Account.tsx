import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { glstrAPI, setToken } from '../config/api'

export default function Account() {
  const nav = useNavigate()
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [nickname, setNickname] = useState('')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setErr('')
    try {
      await glstrAPI.ensureDevice()
      if (mode === 'register') {
        const r = await glstrAPI.register(username, password, nickname || username)
        if (r.error_code !== 0) throw new Error(r.error_msg || '注册失败')
      }
      const login = await glstrAPI.login(username, password)
      if (login.error_code !== 0 || !login.token) throw new Error(login.error_msg || '登录失败')
      setToken(login.token)
      nav('/me')
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : String(ex))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="app-shell narrow">
      <Link className="back" to="/">
        ← 返回主页
      </Link>
      <h1 className="brand" style={{ fontSize: '1.8rem' }}>
        {mode === 'login' ? '登录' : '注册'}
      </h1>
      <p style={{ color: 'var(--muted)' }}>drama_walker 账号 · 同步历史与权益</p>
      <form className="form" onSubmit={(e) => void submit(e)}>
        <label>
          用户名
          <input value={username} onChange={(e) => setUsername(e.target.value)} required minLength={2} />
        </label>
        {mode === 'register' && (
          <label>
            昵称
            <input value={nickname} onChange={(e) => setNickname(e.target.value)} placeholder="可选" />
          </label>
        )}
        <label>
          密码
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={6}
          />
        </label>
        {err && <p className="state error">{err}</p>}
        <button type="submit" disabled={busy}>
          {busy ? '提交中…' : mode === 'login' ? '登录' : '注册并登录'}
        </button>
      </form>
      <div className="row-actions" style={{ marginTop: 16 }}>
        <button
          type="button"
          disabled={busy}
          onClick={() => {
            void (async () => {
              setBusy(true)
              setErr('')
              try {
                await glstrAPI.ensureGuest()
                const r = await glstrAPI.oauthMock('google', `acct-${Date.now()}`)
                if (r.error_code !== 0 || !r.token) throw new Error(r.error_msg || '失败')
                setToken(r.token)
                nav('/me')
              } catch (ex) {
                setErr(ex instanceof Error ? ex.message : String(ex))
              } finally {
                setBusy(false)
              }
            })()
          }}
        >
          Google（mock）
        </button>
        <button
          type="button"
          disabled={busy}
          onClick={() => {
            void (async () => {
              setBusy(true)
              setErr('')
              try {
                await glstrAPI.ensureGuest()
                const r = await glstrAPI.oauthMock('meta', `acct-${Date.now()}`)
                if (r.error_code !== 0 || !r.token) throw new Error(r.error_msg || '失败')
                setToken(r.token)
                nav('/me')
              } catch (ex) {
                setErr(ex instanceof Error ? ex.message : String(ex))
              } finally {
                setBusy(false)
              }
            })()
          }}
        >
          Meta（mock）
        </button>
        <button
          type="button"
          disabled={busy}
          onClick={() => {
            void (async () => {
              setBusy(true)
              setErr('')
              try {
                await glstrAPI.ensureGuest()
                const r = await glstrAPI.oauthMock('tiktok', `acct-${Date.now()}`)
                if (r.error_code !== 0 || !r.token) throw new Error(r.error_msg || '失败')
                setToken(r.token)
                nav('/me')
              } catch (ex) {
                setErr(ex instanceof Error ? ex.message : String(ex))
              } finally {
                setBusy(false)
              }
            })()
          }}
        >
          TikTok（mock）
        </button>
      </div>
      <p className="switch-mode">
        {mode === 'login' ? (
          <>
            没有账号？{' '}
            <button type="button" className="linkish" onClick={() => setMode('register')}>
              去注册
            </button>
          </>
        ) : (
          <>
            已有账号？{' '}
            <button type="button" className="linkish" onClick={() => setMode('login')}>
              去登录
            </button>
          </>
        )}
      </p>
    </div>
  )
}
