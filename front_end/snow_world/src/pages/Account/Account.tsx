import { useState } from 'react'
import { accountAPI, IDENTITY_OPTIONS } from '../../config/api'
import { saveSession } from '../../utils/accountSession'
import './Account.css'

function AccountPage({ onLoggedIn }: { onLoggedIn: () => void }) {
  const [mode, setMode] = useState<'login' | 'create'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [identity, setIdentity] = useState(2)
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setBusy(true)
    setMsg('')
    try {
      if (mode === 'create') {
        const created = await accountAPI.register(username.trim(), identity, password)
        if (created.error_code !== 0 || !created.user_id) {
          setMsg(created.error_msg || '创建失败')
          return
        }
        setMsg(`账号已创建，ID ${created.user_id}`)
      }
      const logged = await accountAPI.login(username.trim(), password)
      if (logged.error_code !== 0 || !logged.token || !logged.user_id) {
        setMsg(logged.error_msg || '登录失败')
        return
      }
      saveSession({
        token: logged.token,
        userId: logged.user_id,
        username: logged.username || username.trim(),
        identity: logged.identity || identity,
      })
      onLoggedIn()
    } catch (err) {
      setMsg((err as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="acct-root">
      <form className="acct-card" onSubmit={onSubmit}>
        <h1>宝宝手账</h1>
        <p className="acct-sub">登录或创建账号后才能进入</p>
        <div className="acct-tabs">
          <button type="button" className={mode === 'login' ? 'on' : ''} onClick={() => setMode('login')}>登录</button>
          <button type="button" className={mode === 'create' ? 'on' : ''} onClick={() => setMode('create')}>创建账号</button>
        </div>
        <label>
          用户名
          <input value={username} onChange={(e) => setUsername(e.target.value)} required minLength={2} maxLength={32} />
        </label>
        {mode === 'create' && (
          <div className="acct-ident">
            <span>身份</span>
            <div>
              {IDENTITY_OPTIONS.map((o) => (
                <button
                  type="button"
                  key={o.id}
                  className={identity === o.id ? 'on' : ''}
                  onClick={() => setIdentity(o.id)}
                >
                  {o.label}
                </button>
              ))}
            </div>
          </div>
        )}
        <label>
          密码
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required minLength={8} />
        </label>
        {msg && <p className="acct-msg">{msg}</p>}
        <button className="acct-submit" type="submit" disabled={busy}>
          {busy ? '请稍等…' : mode === 'login' ? '登录' : '创建并登录'}
        </button>
      </form>
    </div>
  )
}

export default AccountPage
