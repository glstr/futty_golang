import { useState } from 'react'
import { journalAPI } from '../../config/api'
import '../Account/Account.css'

const COUNTS = [1, 2, 3, 4, 5]

function JournalCreate({ onCreated }: { onCreated: () => void }) {
  const [name, setName] = useState('')
  const [maxBaby, setMaxBaby] = useState(1)
  const [opening, setOpening] = useState('')
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    const n = name.trim()
    const o = opening.trim()
    if (!n || n.length > 20) {
      setMsg('手账名需要 1～20 字')
      return
    }
    if (!o || o.length > 80) {
      setMsg('开篇描述需要 1～80 字')
      return
    }
    setBusy(true)
    setMsg('')
    try {
      const r = await journalAPI.create(n, maxBaby, o)
      if (r.error_code !== 0 || !r.journal_id) {
        setMsg(r.error_msg || '创建失败')
        return
      }
      onCreated()
    } catch (err) {
      setMsg((err as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="acct-root">
      <form className="acct-card" onSubmit={onSubmit}>
        <h1>创建手账</h1>
        <p className="acct-sub">先给这本手账起名，再往里加宝宝</p>
        <label>
          手账名
          <input value={name} onChange={(e) => setName(e.target.value)} required maxLength={20} />
        </label>
        <div className="acct-ident">
          <span>最多几个宝宝</span>
          <div>
            {COUNTS.map((n) => (
              <button type="button" key={n} className={maxBaby === n ? 'on' : ''} onClick={() => setMaxBaby(n)}>
                {n}
              </button>
            ))}
          </div>
        </div>
        <label>
          开篇描述
          <textarea value={opening} onChange={(e) => setOpening(e.target.value)} required maxLength={80} rows={3} />
        </label>
        {msg && <p className="acct-msg">{msg}</p>}
        <button className="acct-submit" type="submit" disabled={busy}>{busy ? '请稍等…' : '创建手账'}</button>
      </form>
    </div>
  )
}

export default JournalCreate
