import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { getToken, glstrAPI, type CampaignItem, type SkuItem } from '../config/api'
import { t } from '../i18n'

export default function Paywall() {
  const [items, setItems] = useState<SkuItem[]>([])
  const [campaigns, setCampaigns] = useState<CampaignItem[]>([])
  const [err, setErr] = useState('')
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState('')

  const load = async () => {
    const [r, camps] = await Promise.all([glstrAPI.paywallList(), glstrAPI.campaignList()])
    if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
    if (camps.error_code !== 0) throw new Error(camps.error_msg || '活动加载失败')
    setItems(r.items || [])
    setCampaigns(camps.items || [])
  }

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      try {
        await glstrAPI.ensureDevice()
        await load()
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [])

  const buy = async (sku: SkuItem) => {
    if (!getToken()) {
      setErr('请先登录后再购买')
      return
    }
    setBusy(sku.id)
    setMsg('')
    setErr('')
    try {
      const c = await glstrAPI.payCheckout(sku.id)
      if (c.error_code !== 0) throw new Error(c.error_msg || '下单失败')
      if (c.mock) {
        const conf = await glstrAPI.payConfirmMock(c.order_id)
        if (conf.error_code !== 0) throw new Error(conf.error_msg || '确认失败')
        setMsg(`已模拟支付成功：${sku.title}`)
        await load()
      } else {
        window.location.href = c.checkout_url
      }
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy('')
    }
  }

  return (
    <div className="app-shell narrow">
      <Link className="back" to="/">
        ← 返回主页
      </Link>
      <h1 className="brand" style={{ fontSize: '1.8rem' }}>
        付费墙
      </h1>
      <p style={{ color: 'var(--muted)' }}>
        金币三档。首充只在第一笔金币包生效，实付更低并加赠一次。大档在活动期内、用过首充后再买另加 80。周卡 7 天、月卡 30 天、年卡 365 天。第一张周卡额外加 3 天。同一笔订单只命中一个活动。
      </p>
      {campaigns.filter((c) => c.active).length > 0 && (
        <ul className="campaign-list">
          {campaigns
            .filter((c) => c.active)
            .map((c) => (
              <li key={c.id}>
                <strong>{c.title}</strong>
                <p>{c.desc}</p>
              </li>
            ))}
        </ul>
      )}
      <p style={{ color: 'var(--muted)' }}>{t('legalRenew')}</p>
      <p style={{ color: 'var(--muted)' }}>{t('legalRefund')}</p>
      {err && <p className="state error">{err}</p>}
      {msg && <p className="state ok">{msg}</p>}
      <ul className="sku-list">
        {items.map((sku) => (
          <li key={sku.id}>
            <div>
              <strong>{sku.title}</strong>
              <p>{sku.desc}</p>
              {sku.offer_label && <span className="offer-label">{sku.offer_label}</span>}
              <span>
                {sku.pay_cents != null && sku.list_price_cents != null && sku.pay_cents < sku.list_price_cents && (
                  <span className="price-old">¥{(sku.list_price_cents / 100).toFixed(2)}</span>
                )}
                <span className="badge">¥{((sku.pay_cents ?? sku.price_cents) / 100).toFixed(2)}</span>
              </span>
            </div>
            <button type="button" disabled={busy === sku.id} onClick={() => void buy(sku)}>
              {busy === sku.id ? '处理中…' : '购买'}
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}
