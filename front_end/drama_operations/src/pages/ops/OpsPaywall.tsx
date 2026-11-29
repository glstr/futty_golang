import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { glstrAPI, type CampaignConfig, type SkuItem } from '../../config/api'

export default function OpsPaywall() {
  const [skus, setSkus] = useState<(SkuItem & { enabled?: boolean })[]>([])
  const [campaigns, setCampaigns] = useState<CampaignConfig[]>([])
  const [msg, setMsg] = useState('')

  useEffect(() => {
    ;(async () => {
      const [s, c] = await Promise.all([glstrAPI.opsGetSKU(), glstrAPI.opsGetCampaigns()])
      if (s.error_code === 0) setSkus((s.items || []).map((x) => ({ ...x, enabled: true })))
      if (c.error_code === 0) setCampaigns(c.items || [])
    })()
  }, [])

  const save = async () => {
    const a = await glstrAPI.opsSaveSKU(skus)
    const b = await glstrAPI.opsSaveCampaigns(campaigns)
    setMsg(a.error_code === 0 && b.error_code === 0 ? '已保存' : '保存失败')
  }

  return (
    <div className="app-shell narrow">
      <p>
        <Link to="/ops">← 运营首页</Link>
      </p>
      <h1>SKU / 活动</h1>
      <h3>商品</h3>
      {skus.map((sk, i) => (
        <label key={sk.id} style={{ display: 'block', marginBottom: 8 }}>
          <input
            type="checkbox"
            checked={sk.enabled !== false}
            onChange={(e) => {
              const next = [...skus]
              next[i] = { ...sk, enabled: e.target.checked }
              setSkus(next)
            }}
          />{' '}
          {sk.title} · ¥{(sk.price_cents / 100).toFixed(2)}
        </label>
      ))}
      <h3>活动</h3>
      {campaigns.map((c, i) => (
        <label key={c.id} style={{ display: 'block', marginBottom: 8 }}>
          <input
            type="checkbox"
            checked={c.enabled}
            onChange={(e) => {
              const next = [...campaigns]
              next[i] = { ...c, enabled: e.target.checked }
              setCampaigns(next)
            }}
          />{' '}
          {c.title} ({c.kind})
        </label>
      ))}
      <button type="button" onClick={save}>
        保存
      </button>
      {msg && <p>{msg}</p>}
    </div>
  )
}
