import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { familyAPI } from '../../config/api'
import '../Account/Account.css'

function InviteJoin() {
  const [params] = useSearchParams()
  const token = params.get('token') || ''
  const [code, setCode] = useState('')
  const [msg, setMsg] = useState(token ? '' : '邀请链接不完整')
  const [busy, setBusy] = useState(false)
  const navigate = useNavigate()

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!/^\d{6}$/.test(code)) {
      setMsg('请输入 6 位数字验证码')
      return
    }
    setBusy(true)
    setMsg('')
    try {
      const r = await familyAPI.join(token, code)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '加入失败')
        return
      }
      navigate('/baby')
    } catch (err) {
      setMsg((err as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="acct-root">
      <form className="acct-card" onSubmit={onSubmit}>
        <h1>加入手账</h1>
        <p className="acct-sub">输入家人发给你的 6 位验证码</p>
        <label>
          验证码
          <input value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, '').slice(0, 6))} inputMode="numeric" required minLength={6} maxLength={6} />
        </label>
        {msg && <p className="acct-msg">{msg}</p>}
        <button className="acct-submit" type="submit" disabled={busy || !token}>{busy ? '请稍等…' : '加入'}</button>
      </form>
    </div>
  )
}

export default InviteJoin
