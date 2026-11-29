import { useState } from 'react'
import { Link } from 'react-router-dom'
import { glstrAPI, type UserView } from '../../config/api'

export default function OpsUsers() {
  const [isVip, setIsVip] = useState(true)
  const [coinMin, setCoinMin] = useState(100)
  const [items, setItems] = useState<UserView[]>([])
  const [err, setErr] = useState('')

  const search = async () => {
    setErr('')
    const qs = new URLSearchParams()
    qs.set('is_vip', isVip ? 'true' : 'false')
    qs.set('coin_min', String(coinMin))
    const r = await glstrAPI.opsUsers(qs.toString())
    if (r.error_code !== 0) {
      setErr(r.error_msg || '失败')
      return
    }
    setItems(r.items || [])
  }

  return (
    <div className="app-shell narrow">
      <p>
        <Link to="/ops">← 运营首页</Link>
      </p>
      <h1>用户条件筛选</h1>
      <label>
        <input type="checkbox" checked={isVip} onChange={(e) => setIsVip(e.target.checked)} /> 仅 VIP
      </label>
      <div>
        金币 ≥{' '}
        <input type="number" value={coinMin} onChange={(e) => setCoinMin(Number(e.target.value))} />
      </div>
      <button type="button" onClick={search}>
        筛选
      </button>
      {err && <p className="state error">{err}</p>}
      <ul>
        {items.map((u) => (
          <li key={u.user_id}>
            #{u.user_id} {u.nickname} · {u.account_type} · 币{u.coins} · {u.vip ? 'VIP' : '非VIP'}
          </li>
        ))}
      </ul>
    </div>
  )
}
