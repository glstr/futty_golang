import { useEffect, useState } from 'react'
import { payAPI, type PayProviderItem, type PaywallItem } from '../../config/payApi'
import './Pay.css'

function money(cents: number, interval: number) {
  const n = (cents / 100).toFixed(2)
  if (interval === 3) return `$${n} / 日`
  if (interval === 1) return `$${n} / 月`
  if (interval === 2) return `$${n} / 年`
  return `$${n}`
}

function priceText(item: PaywallItem) {
  const regular = money(item.amount_cents, item.interval)
  if (item.kind === 2 && item.intro_periods && item.intro_periods > 0) {
    return `前 ${item.intro_periods} 期 ${money(item.intro_amount_cents || 0, item.interval)}，之后 ${regular}`
  }
  return regular
}

function Paywall() {
  const [list, setList] = useState<PaywallItem[]>([])
  const [providers, setProviders] = useState<PayProviderItem[]>([])
  const [provider, setProvider] = useState('stripe')
  const [msg, setMsg] = useState('')
  const [busyId, setBusyId] = useState(0)

  useEffect(() => {
    void payAPI.wall().then((r) => {
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '付费墙加载失败')
        return
      }
      setList(r.list || [])
    }).catch(() => setMsg('付费墙加载失败'))
    void payAPI.providers().then((r) => {
      if (r.error_code !== 0 || !r.list?.length) return
      const enabled = r.list.filter((p) => p.enabled)
      setProviders(enabled)
      if (enabled.length && !enabled.some((p) => p.id === provider)) {
        setProvider(enabled[0].id)
      }
    }).catch(() => {})
  }, [])

  async function buy(item: PaywallItem) {
    setBusyId(item.id)
    setMsg('')
    try {
      const r = await payAPI.checkout(item.id, provider)
      if (r.error_code !== 0 || !r.url) {
        setMsg(r.error_msg || '这个商品现在不能买')
        return
      }
      window.location.assign(r.url)
    } catch {
      setMsg('支付页暂时打不开')
    } finally {
      setBusyId(0)
    }
  }

  if (!list.length && !msg) {
    return <p className="pay-empty">还没有可购买的商品</p>
  }
  return (
    <div>
      {msg && <p className="pay-err">{msg}</p>}
      {providers.length > 0 && (
        <div className="pay-providers" role="group" aria-label="支付渠道">
          {providers.map((p) => (
            <button
              key={p.id}
              type="button"
              className={provider === p.id ? 'on' : ''}
              onClick={() => setProvider(p.id)}
            >
              {p.title}
              {p.mock ? ' · 模拟' : ''}
            </button>
          ))}
        </div>
      )}
      {list.map((item) => (
        <article key={item.id} className="pay-card">
          <h2>
            {item.name}
            <span className={item.kind === 2 ? 'pay-badge sub' : 'pay-badge'}>{item.kind === 2 ? '订阅' : '单次'}</span>
          </h2>
          {item.description && <p className="pay-meta">{item.description}</p>}
          <p className="pay-price">{priceText(item)}</p>
          <button className="pay-btn" type="button" disabled={busyId === item.id} onClick={() => void buy(item)}>
            {busyId === item.id ? '正在打开…' : '去支付'}
          </button>
        </article>
      ))}
    </div>
  )
}

export default Paywall
