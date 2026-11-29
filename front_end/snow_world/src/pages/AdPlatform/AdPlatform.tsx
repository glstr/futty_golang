import { useCallback, useEffect, useMemo, useState } from 'react'
import apiConfig from '../../config/api.config'
import './AdPlatform.css'

type FieldSpec = { key: string; label: string; required: boolean; secret: boolean }
type NetworkSpec = { code: string; name: string; fields: FieldSpec[] }
type Account = {
  id: number
  network: string
  network_name: string
  display_name: string
  external_id: string
  ready: boolean
  last_sync_at: number
  last_sync_error: string
  sample: boolean
}
type Metric = {
  impressions: number
  clicks: number
  requests: number
  revenue_cents: number
  ctr: number
  ecpm_cents: number
  fill_rate: number
}
type Summary = {
  error_code: number
  error_msg: string
  start: string
  end: string
  currencies: string[]
  totals: Metric
  by_network: ({ network: string; name: string } & Metric)[]
  daily: ({ date: string; network: string } & Metric)[]
  rows: {
    date: string
    network: string
    account_name: string
    placement: string
    country: string
    currency: string
    source: string
    impressions: number
    clicks: number
    requests: number
    revenue_cents: number
    ctr: number
    ecpm_cents: number
  }[]
}

function ymd(d: Date) {
  const z = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${z(d.getMonth() + 1)}-${z(d.getDate())}`
}

function money(cents: number) {
  return (cents / 100).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function pct(n: number) {
  return `${(n * 100).toFixed(2)}%`
}

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${apiConfig.baseURL}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
  })
  return res.json()
}

export default function AdPlatform() {
  const today = useMemo(() => new Date(), [])
  const [start, setStart] = useState(() => ymd(new Date(today.getTime() - 6 * 86400000)))
  const [end, setEnd] = useState(() => ymd(today))
  const [networks, setNetworks] = useState<NetworkSpec[]>([])
  const [accounts, setAccounts] = useState<Account[]>([])
  const [network, setNetwork] = useState('meta')
  const [name, setName] = useState('')
  const [externalID, setExternalID] = useState('')
  const [creds, setCreds] = useState<Record<string, string>>({})
  const [filterNet, setFilterNet] = useState('')
  const [summary, setSummary] = useState<Summary | null>(null)
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)

  const spec = networks.find((n) => n.code === network)

  const loadAccounts = useCallback(async () => {
    const r = await api<{ error_code: number; error_msg: string; networks: NetworkSpec[]; list: Account[] }>(
      '/snow/ad/account/list',
    )
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '账号加载失败')
      return
    }
    setNetworks(r.networks || [])
    setAccounts(r.list || [])
  }, [])

  const loadSummary = useCallback(async () => {
    const qs = new URLSearchParams({ start, end })
    if (filterNet) qs.set('network', filterNet)
    const r = await api<Summary>(`/snow/ad/revenue/summary?${qs.toString()}`)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '收益加载失败')
      return
    }
    setSummary(r)
  }, [start, end, filterNet])

  useEffect(() => {
    void loadAccounts()
  }, [loadAccounts])

  useEffect(() => {
    void loadSummary()
  }, [loadSummary])

  async function saveAccount() {
    setBusy(true)
    setMsg('')
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ad/account/save', {
      method: 'POST',
      body: JSON.stringify({
        network,
        display_name: name,
        external_id: externalID,
        credentials: creds,
      }),
    })
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存失败')
      return
    }
    setName('')
    setExternalID('')
    setCreds({})
    setMsg('账号已保存。密钥只存在服务端，列表里不会再显示。')
    await loadAccounts()
  }

  async function removeAccount(id: number) {
    if (!window.confirm('删除后这个账号不再出现在收益里。')) return
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ad/account/delete', {
      method: 'POST',
      body: JSON.stringify({ id }),
    })
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败')
      return
    }
    await loadAccounts()
    await loadSummary()
  }

  async function syncAccount(id: number) {
    setBusy(true)
    setMsg('')
    const r = await api<{ error_code: number; error_msg: string; message?: string }>('/snow/ad/revenue/sync', {
      method: 'POST',
      body: JSON.stringify({ account_id: id, start, end }),
    })
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '拉取失败')
      await loadAccounts()
      return
    }
    setMsg(r.message || '拉取完成')
    await loadAccounts()
    await loadSummary()
  }

  async function loadSample() {
    setBusy(true)
    setMsg('')
    const r = await api<{ error_code: number; error_msg: string; message?: string }>('/snow/ad/revenue/sample', {
      method: 'POST',
      body: JSON.stringify({ start, end }),
    })
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '示例写入失败')
      return
    }
    setMsg(r.message || '示例已写入')
    await loadAccounts()
    await loadSummary()
  }

  const totals = summary?.totals
  const currencyNote =
    summary && summary.currencies && summary.currencies.length > 1
      ? `当前区间含多种币种（${summary.currencies.join('、')}），金额按分直接相加，没有做汇率换算。`
      : '收益金额以分为单位存储，页面按元展示。点击率 = 点击 / 展示，eCPM = 收益 / 展示 × 1000，填充率 = 展示 / 请求。'

  return (
    <div className="ad-page">
      <header className="ad-head">
        <h1>广告对接</h1>
        <p>对接 Meta、TikTok，后续媒体按同一套账号和收益表接入。在这里看收益、展示、点击、请求、点击率、eCPM 和填充率。</p>
      </header>

      <section className="ad-card">
        <h2>接入账号</h2>
        <div className="ad-form">
          <label>
            媒体
            <select
              value={network}
              onChange={(e) => {
                setNetwork(e.target.value)
                setCreds({})
              }}
            >
              {networks.map((n) => (
                <option key={n.code} value={n.code}>
                  {n.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            账号名称
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="例如 主包 Meta" />
          </label>
          <label>
            外部账号 ID
            <input value={externalID} onChange={(e) => setExternalID(e.target.value)} placeholder="可空，默认用应用 ID 或 User ID" />
          </label>
          {spec?.fields.map((f) => (
            <label key={f.key}>
              {f.label}
              {f.required ? ' *' : ''}
              <input
                type={f.secret ? 'password' : 'text'}
                value={creds[f.key] || ''}
                autoComplete="off"
                onChange={(e) => setCreds({ ...creds, [f.key]: e.target.value })}
              />
            </label>
          ))}
          <button type="button" disabled={busy} onClick={() => void saveAccount()}>
            保存账号
          </button>
        </div>
        <ul className="ad-accounts">
          {accounts.length === 0 && <li className="ad-empty">还没有账号。</li>}
          {accounts.map((a) => (
            <li key={a.id}>
              <div>
                <strong>{a.display_name}</strong>
                <span>{a.network_name}</span>
                {a.sample && <em>示例</em>}
                {!a.ready && !a.sample && <em>凭证未齐</em>}
                {a.last_sync_error && <small>{a.last_sync_error}</small>}
              </div>
              <div className="ad-row-actions">
                <button type="button" disabled={busy || a.sample} onClick={() => void syncAccount(a.id)}>
                  拉取
                </button>
                <button type="button" className="ad-danger" onClick={() => void removeAccount(a.id)}>
                  删除
                </button>
              </div>
            </li>
          ))}
        </ul>
      </section>

      <section className="ad-card">
        <h2>收益</h2>
        <div className="ad-filters">
          <label>
            开始
            <input type="date" value={start} onChange={(e) => setStart(e.target.value)} />
          </label>
          <label>
            结束
            <input type="date" value={end} onChange={(e) => setEnd(e.target.value)} />
          </label>
          <label>
            媒体
            <select value={filterNet} onChange={(e) => setFilterNet(e.target.value)}>
              <option value="">全部</option>
              {networks.map((n) => (
                <option key={n.code} value={n.code}>
                  {n.name}
                </option>
              ))}
            </select>
          </label>
          <button type="button" onClick={() => void loadSummary()}>
            刷新
          </button>
          <button type="button" disabled={busy} onClick={() => void loadSample()}>
            载入示例
          </button>
        </div>
        {msg && <p className="ad-msg">{msg}</p>}
        <p className="ad-note">{currencyNote}</p>
        <div className="ad-metrics">
          <article>
            <span>收益</span>
            <strong>{money(totals?.revenue_cents || 0)}</strong>
          </article>
          <article>
            <span>展示</span>
            <strong>{(totals?.impressions || 0).toLocaleString()}</strong>
          </article>
          <article>
            <span>点击</span>
            <strong>{(totals?.clicks || 0).toLocaleString()}</strong>
          </article>
          <article>
            <span>请求</span>
            <strong>{(totals?.requests || 0).toLocaleString()}</strong>
          </article>
          <article>
            <span>点击率</span>
            <strong>{pct(totals?.ctr || 0)}</strong>
          </article>
          <article>
            <span>eCPM</span>
            <strong>{money(totals?.ecpm_cents || 0)}</strong>
          </article>
          <article>
            <span>填充率</span>
            <strong>{pct(totals?.fill_rate || 0)}</strong>
          </article>
        </div>
        <h3>按媒体</h3>
        <div className="ad-table-wrap">
          <table>
            <thead>
              <tr>
                <th>媒体</th>
                <th>收益</th>
                <th>展示</th>
                <th>点击</th>
                <th>点击率</th>
                <th>eCPM</th>
                <th>填充率</th>
              </tr>
            </thead>
            <tbody>
              {(summary?.by_network || []).length === 0 && (
                <tr>
                  <td colSpan={7}>这个区间还没有收益。保存真实凭证后点拉取，或载入示例。</td>
                </tr>
              )}
              {(summary?.by_network || []).map((n) => (
                <tr key={n.network}>
                  <td>{n.name}</td>
                  <td>{money(n.revenue_cents)}</td>
                  <td>{n.impressions.toLocaleString()}</td>
                  <td>{n.clicks.toLocaleString()}</td>
                  <td>{pct(n.ctr)}</td>
                  <td>{money(n.ecpm_cents)}</td>
                  <td>{pct(n.fill_rate)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <h3>按天</h3>
        <div className="ad-table-wrap">
          <table>
            <thead>
              <tr>
                <th>日期</th>
                <th>媒体</th>
                <th>收益</th>
                <th>展示</th>
                <th>点击</th>
                <th>点击率</th>
                <th>eCPM</th>
              </tr>
            </thead>
            <tbody>
              {(summary?.daily || []).map((d) => (
                <tr key={`${d.date}-${d.network}`}>
                  <td>{d.date}</td>
                  <td>{d.network}</td>
                  <td>{money(d.revenue_cents)}</td>
                  <td>{d.impressions.toLocaleString()}</td>
                  <td>{d.clicks.toLocaleString()}</td>
                  <td>{pct(d.ctr)}</td>
                  <td>{money(d.ecpm_cents)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <h3>明细</h3>
        <div className="ad-table-wrap">
          <table>
            <thead>
              <tr>
                <th>日期</th>
                <th>账号</th>
                <th>国家</th>
                <th>广告位</th>
                <th>币种</th>
                <th>来源</th>
                <th>收益</th>
                <th>展示</th>
                <th>点击</th>
              </tr>
            </thead>
            <tbody>
              {(summary?.rows || []).map((r, i) => (
                <tr key={`${r.date}-${r.account_name}-${r.country}-${r.placement}-${i}`}>
                  <td>{r.date}</td>
                  <td>{r.account_name}</td>
                  <td>{r.country || '—'}</td>
                  <td>{r.placement || '—'}</td>
                  <td>{r.currency}</td>
                  <td>{r.source === 'sample' ? '示例' : '媒体'}</td>
                  <td>{money(r.revenue_cents)}</td>
                  <td>{r.impressions.toLocaleString()}</td>
                  <td>{r.clicks.toLocaleString()}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  )
}
