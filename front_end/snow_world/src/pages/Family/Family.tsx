import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { familyAPI } from '../../config/api'
import type { FamilyMember } from '../../config/api'
import '../Account/Account.css'

const ROLE_LABEL: Record<number, string> = { 1: '创建者', 2: '可写', 3: '只读' }

function FamilyPage() {
  const [role, setRole] = useState(0)
  const [list, setList] = useState<FamilyMember[]>([])
  const [inviteRole, setInviteRole] = useState(2)
  const [link, setLink] = useState('')
  const [code, setCode] = useState('')
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)

  async function load() {
    const r = await familyAPI.members()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setRole(r.role || 0)
    setList(r.list || [])
  }

  useEffect(() => {
    void load().catch((e) => setMsg((e as Error).message))
  }, [])

  async function onInvite() {
    setBusy(true)
    setMsg('')
    try {
      const r = await familyAPI.invite(inviteRole)
      if (r.error_code !== 0 || !r.token) {
        setMsg(r.error_msg || '邀请失败')
        return
      }
      setLink(`${window.location.origin}${r.invite_url || ''}`)
      setCode(r.verify_code || '')
    } catch (e) {
      setMsg((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  async function onRemove(userId: number) {
    if (!window.confirm('确认把这位家人移出这本手账？')) return
    const r = await familyAPI.updateMember(userId, 'remove')
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '移除失败')
      return
    }
    await load()
  }

  return (
    <div className="acct-root">
      <div className="acct-card">
        <h1>家人</h1>
        <p className="acct-sub">邀请后登录，看到的是同一本手账</p>
        <p><Link to="/baby">返回手账</Link></p>
        {role === 1 && (
          <>
            <div className="acct-ident">
              <span>邀请身份</span>
              <div>
                <button type="button" className={inviteRole === 2 ? 'on' : ''} onClick={() => setInviteRole(2)}>协同成员</button>
                <button type="button" className={inviteRole === 3 ? 'on' : ''} onClick={() => setInviteRole(3)}>只读访客</button>
              </div>
            </div>
            <button className="acct-submit" type="button" disabled={busy} onClick={() => void onInvite()}>
              {busy ? '请稍等…' : '生成邀请'}
            </button>
            {code && (
              <div className="acct-invite">
                <p>验证码（24 小时、用一次）</p>
                <strong>{code}</strong>
                <p>{link}</p>
              </div>
            )}
          </>
        )}
        <ul className="acct-members">
          {list.map((m) => (
            <li key={m.user_id}>
              <span>{m.nickname} · {ROLE_LABEL[m.role] || '家人'}</span>
              {role === 1 && m.role !== 1 && (
                <button type="button" onClick={() => void onRemove(m.user_id)}>移除</button>
              )}
            </li>
          ))}
        </ul>
        {msg && <p className="acct-msg">{msg}</p>}
      </div>
    </div>
  )
}

export default FamilyPage
