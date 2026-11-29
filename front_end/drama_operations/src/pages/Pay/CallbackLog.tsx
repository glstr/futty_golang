import { useEffect, useState } from 'react'
import { payAPI, type StripeCallbackItem } from '../../config/payApi'

const statusText: Record<StripeCallbackItem['status'], string> = {
  applied: '已处理',
  duplicate: '重复已忽略',
  failed: '处理失败',
  rejected: '签名无效',
}

function pretty(raw: string) {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw || '（空）'
  }
}

function when(ms: number) {
  if (!ms) return ''
  return new Date(ms).toLocaleString('zh-CN', { hour12: false })
}

function CallbackLog() {
  const [list, setList] = useState<StripeCallbackItem[]>([])
  const [open, setOpen] = useState<number | null>(null)
  const [msg, setMsg] = useState('')
  const [loading, setLoading] = useState(true)

  async function reload() {
    setLoading(true)
    try {
      const r = await payAPI.callbacks()
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '回调记录加载失败')
        return
      }
      setMsg('')
      setList(r.list || [])
    } catch {
      setMsg('回调记录加载失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void reload()
  }, [])

  if (loading && !list.length) return <p className="pay-empty">加载中…</p>

  return (
    <div>
      <div className="pay-actions" style={{ marginBottom: 12 }}>
        <button className="pay-btn" type="button" onClick={() => void reload()}>刷新</button>
      </div>
      {msg && <p className="pay-err">{msg}</p>}
      <p className="pay-note">这里是 Stripe 发到本站的每一次回调。处理失败的记录会保留，方便对照重试。</p>
      {!list.length && <p className="pay-empty">还没有收到回调。</p>}
      {list.map((item) => (
        <article key={item.id} className="pay-card">
          <h2>
            {item.event_type || '未知事件'}
            <span className={item.status === 'applied' ? 'pay-badge' : 'pay-badge sub'}>{statusText[item.status] || item.status}</span>
          </h2>
          <p className="pay-meta">{when(item.created_at)}</p>
          {item.event_id && <p className="pay-meta">{item.event_id}</p>}
          {item.error_msg && <p className="pay-err">{item.error_msg}</p>}
          <button className="pay-ghost" type="button" onClick={() => setOpen(open === item.id ? null : item.id)}>
            {open === item.id ? '收起原文' : '查看原文'}
          </button>
          {open === item.id && <pre className="pay-payload">{pretty(item.payload)}</pre>}
        </article>
      ))}
    </div>
  )
}

export default CallbackLog
