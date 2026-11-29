import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { dataCollectAPI, type DataCollectPage, type DataCollectRecord } from '../../config/api'
import './DataCollect.css'

const CATS = [
  { id: 'drama', label: '短剧' },
  { id: 'stock', label: '股票交易' },
  { id: 'product', label: '商品' },
]

const TYPE_LABEL: Record<string, string> = {
  smartphones: '手机',
  laptops: '笔记本',
  tablets: '平板',
  'mobile-accessories': '手机配件',
  'mens-watches': '男表',
  'womens-watches': '女表',
  furniture: '家具',
  groceries: '日用品',
  fragrances: '香水',
  beauty: '美妆',
}

function num(v: unknown): string {
  if (v === null || v === undefined || v === '') return '来源未提供'
  const n = Number(v)
  if (Number.isNaN(n)) return '来源未提供'
  return String(v)
}

function today(): string {
  const d = new Date()
  const m = `${d.getMonth() + 1}`.padStart(2, '0')
  const day = `${d.getDate()}`.padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

function DataCollect() {
  const [category, setCategory] = useState('drama')
  const [page, setPage] = useState<DataCollectPage | null>(null)
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)
  const [productType, setProductType] = useState('')
  const [mode, setMode] = useState('off')
  const [editId, setEditId] = useState<number | null>(null)
  const [form, setForm] = useState<Record<string, string>>({
    kind: 'app',
    side: 'buy',
    currency: 'USD',
    occurred_at: today(),
  })

  async function reload(cat = category, type = productType) {
    const r = await dataCollectAPI.page(cat, cat === 'product' ? type : '')
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setPage(r)
    setMode(r.schedule?.mode || 'off')
    if (cat === 'product' && r.product_type) setProductType(r.product_type)
    setMsg('')
  }

  useEffect(() => {
    void reload(category, productType)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [category])

  function setField(key: string, value: string) {
    setForm((prev) => ({ ...prev, [key]: value }))
  }

  function payloadFromForm(): Record<string, unknown> {
    if (category === 'drama') {
      if (form.kind === 'market') {
        return {
          kind: 'market',
          period: form.period || '',
          coverage_yi: form.coverage_yi === '' ? null : Number(form.coverage_yi),
          mau_yi: form.mau_yi === '' ? null : Number(form.mau_yi),
          revenue_yi: form.revenue_yi === '' ? null : Number(form.revenue_yi),
          note: form.note || '',
        }
      }
      return {
        kind: 'app',
        app_name: form.app_name || '',
        period: form.period || '',
        revenue: form.revenue === '' ? null : Number(form.revenue),
        roi: form.roi === '' ? null : Number(form.roi),
        ltv: form.ltv === '' ? null : Number(form.ltv),
        arpu: form.arpu === '' ? null : Number(form.arpu),
        note: form.note || '',
      }
    }
    if (category === 'stock') {
      return {
        name: form.name || '',
        side: form.side || 'buy',
        price: Number(form.price || 0),
        qty: Number(form.qty || 0),
      }
    }
    return {
      type: productType,
      title: form.title || '',
      platform: form.platform || '',
      price: Number(form.price || 0),
      currency: form.currency || 'USD',
    }
  }

  async function saveManual() {
    const body = { occurred_at: form.occurred_at || today(), payload: payloadFromForm() }
    const r = editId
      ? await dataCollectAPI.update(editId, body)
      : await dataCollectAPI.create({ category, ...body })
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存失败')
      return
    }
    setEditId(null)
    await reload()
  }

  async function collect() {
    if (category === 'product' && !productType) {
      setMsg('请先选择商品类型')
      return
    }
    setBusy(true)
    const r = await dataCollectAPI.run(category, category === 'product' ? productType : '')
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '收集失败')
      await reload()
      return
    }
    setMsg(r.message || `新增 ${r.added}，更新 ${r.updated}，丢弃 ${r.dropped}`)
    await reload()
  }

  async function saveSchedule(next: string) {
    setMode(next)
    const r = await dataCollectAPI.schedule(category, next, category === 'product' ? productType : '')
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存计划失败')
      await reload()
      return
    }
    await reload()
  }

  function startEdit(rec: DataCollectRecord) {
    const p = rec.payload || {}
    const next: Record<string, string> = { occurred_at: rec.occurred_at.slice(0, 10), kind: rec.kind || 'app' }
    Object.entries(p).forEach(([k, v]) => {
      next[k] = v === null || v === undefined ? '' : String(v)
    })
    setForm((prev) => ({ ...prev, ...next }))
    setEditId(rec.id)
  }

  const summary = page?.summary
  const apps = (page?.records || []).filter((r) => category !== 'drama' || r.kind !== 'market')
  const markets = (page?.records || []).filter((r) => r.kind === 'market')

  return (
    <div className="dc-root">
      <div className="dc-wrap">
        <Link className="dc-back" to="/">
          ← 返回作品墙
        </Link>
        <h1>数据收集</h1>
        <p className="dc-sub">短剧看经营与大盘，股票看最近日线，商品按类型看各平台价格。</p>
        <div className="dc-tabs">
          {CATS.map((c) => (
            <button
              key={c.id}
              className={c.id === category ? 'dc-tab on' : 'dc-tab'}
              onClick={() => {
                setCategory(c.id)
                setEditId(null)
              }}
            >
              {c.label}
            </button>
          ))}
        </div>

        <div className="dc-bar">
          {category === 'product' && (
            <label>
              商品类型
              <select
                value={productType}
                onChange={(e) => {
                  setProductType(e.target.value)
                  if (e.target.value) void reload(category, e.target.value)
                }}
              >
                <option value="">请选择类型</option>
                {(page?.types || Object.keys(TYPE_LABEL)).map((t) => (
                  <option key={t} value={t}>
                    {TYPE_LABEL[t] || t}
                  </option>
                ))}
              </select>
            </label>
          )}
          <label>
            定期收集
            <select value={mode} onChange={(e) => void saveSchedule(e.target.value)}>
              <option value="off">关闭</option>
              <option value="1h">每 1 小时</option>
              <option value="24h">每 24 小时</option>
            </select>
          </label>
          <button
            className="dc-btn"
            disabled={busy || (category === 'product' && !productType)}
            onClick={() => void collect()}
          >
            {busy ? '收集中' : '立即收集'}
          </button>
        </div>
        {msg && <p className="dc-msg">{msg}</p>}
        {page?.run && (
          <p className="dc-status">
            最近一次：{page.run.ok ? '成功' : '失败'}
            {page.run.message ? `，${page.run.message}` : ''}
            {`（新增 ${page.run.added} / 更新 ${page.run.updated} / 丢弃 ${page.run.dropped}）`}
          </p>
        )}

        {summary && category === 'drama' && (
          <div className="dc-sum">
            <span>App 条数 {summary.count - markets.length}</span>
            <span>流水合计 {summary.revenue_sum}</span>
            <span>平均 ROI {num(summary.avg_roi)}</span>
            <span>平均 LTV {num(summary.avg_ltv)}</span>
            <span>平均 ARPU {num(summary.avg_arpu)}</span>
            <span>最新大盘周期 {num(summary.market?.period)}</span>
            <span>覆盖用户（亿）{num(summary.market?.coverage_yi)}</span>
            <span>行业 App MAU（亿）{num(summary.market?.mau_yi)}</span>
            <span>行业流水（亿）{num(summary.market?.revenue_yi)}</span>
          </div>
        )}
        {summary && category === 'stock' && (
          <div className="dc-sum">
            <span>条数 {summary.count}</span>
            <span>买入合计 {summary.buy_sum}</span>
            <span>卖出合计 {summary.sell_sum}</span>
          </div>
        )}
        {summary && category === 'product' && (
          <div className="dc-sum">
            {!productType ? (
              <span>先选择商品类型</span>
            ) : (
              <>
                <span>条数 {summary.count}</span>
                <span>平台数 {summary.platforms}</span>
                {Object.entries(summary.prices || {}).map(([cur, stat]) => (
                  <span key={cur}>
                    {cur} 最低 {stat.min} / 最高 {stat.max} / 平均 {stat.avg.toFixed(2)}
                  </span>
                ))}
              </>
            )}
          </div>
        )}

        {category === 'drama' && (
          <p className="dc-sub">整理自公开行业报告，详见包内 sources。</p>
        )}
        {!!page?.sources?.length && (
          <ul className="dc-sources">
            {page.sources.map((s) => (
              <li key={s.url}>
                <a href={s.url} target="_blank" rel="noreferrer">
                  {s.title}
                </a>
              </li>
            ))}
          </ul>
        )}

        <section className="dc-form">
          <h2>{editId ? '修改手工记录' : '手工新增'}</h2>
          {category === 'drama' && (
            <>
              <label>
                类型
                <select value={form.kind || 'app'} onChange={(e) => setField('kind', e.target.value)}>
                  <option value="app">App 经营</option>
                  <option value="market">消费大盘</option>
                </select>
              </label>
              <label>
                周期
                <input value={form.period || ''} onChange={(e) => setField('period', e.target.value)} placeholder="2026-02" />
              </label>
              {form.kind !== 'market' ? (
                <>
                  <label>
                    App
                    <input value={form.app_name || ''} onChange={(e) => setField('app_name', e.target.value)} />
                  </label>
                  <label>
                    流水
                    <input value={form.revenue || ''} onChange={(e) => setField('revenue', e.target.value)} />
                  </label>
                  <label>
                    ROI
                    <input value={form.roi || ''} onChange={(e) => setField('roi', e.target.value)} placeholder="可空" />
                  </label>
                  <label>
                    LTV
                    <input value={form.ltv || ''} onChange={(e) => setField('ltv', e.target.value)} placeholder="可空" />
                  </label>
                  <label>
                    ARPU
                    <input value={form.arpu || ''} onChange={(e) => setField('arpu', e.target.value)} placeholder="可空" />
                  </label>
                </>
              ) : (
                <>
                  <label>
                    覆盖用户（亿）
                    <input value={form.coverage_yi || ''} onChange={(e) => setField('coverage_yi', e.target.value)} />
                  </label>
                  <label>
                    MAU（亿）
                    <input value={form.mau_yi || ''} onChange={(e) => setField('mau_yi', e.target.value)} />
                  </label>
                  <label>
                    行业流水（亿）
                    <input value={form.revenue_yi || ''} onChange={(e) => setField('revenue_yi', e.target.value)} />
                  </label>
                </>
              )}
            </>
          )}
          {category === 'stock' && (
            <>
              <label>
                名称
                <input value={form.name || ''} onChange={(e) => setField('name', e.target.value)} />
              </label>
              <label>
                方向
                <select value={form.side || 'buy'} onChange={(e) => setField('side', e.target.value)}>
                  <option value="buy">买入</option>
                  <option value="sell">卖出</option>
                </select>
              </label>
              <label>
                价格
                <input value={form.price || ''} onChange={(e) => setField('price', e.target.value)} />
              </label>
              <label>
                数量
                <input value={form.qty || ''} onChange={(e) => setField('qty', e.target.value)} />
              </label>
            </>
          )}
          {category === 'product' && (
            <>
              <label>
                名称
                <input value={form.title || ''} onChange={(e) => setField('title', e.target.value)} />
              </label>
              <label>
                平台
                <input value={form.platform || ''} onChange={(e) => setField('platform', e.target.value)} />
              </label>
              <label>
                价格
                <input value={form.price || ''} onChange={(e) => setField('price', e.target.value)} />
              </label>
              <label>
                币种
                <select value={form.currency || 'USD'} onChange={(e) => setField('currency', e.target.value)}>
                  <option value="USD">USD</option>
                  <option value="CNY">CNY</option>
                </select>
              </label>
            </>
          )}
          <label>
            日期
            <input type="date" value={form.occurred_at || today()} onChange={(e) => setField('occurred_at', e.target.value)} />
          </label>
          <button className="dc-btn" onClick={() => void saveManual()}>
            {editId ? '保存修改' : '新增'}
          </button>
          {editId && (
            <button
              className="dc-ghost"
              onClick={() => {
                setEditId(null)
              }}
            >
              取消
            </button>
          )}
        </section>

        {category === 'drama' && <h2>App 经营</h2>}
        <RecordTable rows={category === 'drama' ? apps : page?.records || []} onEdit={startEdit} onDelete={async (id) => {
          const r = await dataCollectAPI.remove(id)
          if (r.error_code !== 0) setMsg(r.error_msg || '删除失败')
          else await reload()
        }} />
        {category === 'drama' && (
          <>
            <h2>消费大盘</h2>
            <RecordTable rows={markets} onEdit={startEdit} onDelete={async (id) => {
              const r = await dataCollectAPI.remove(id)
              if (r.error_code !== 0) setMsg(r.error_msg || '删除失败')
              else await reload()
            }} />
          </>
        )}
      </div>
    </div>
  )
}

function RecordTable({
  rows,
  onEdit,
  onDelete,
}: {
  rows: DataCollectRecord[]
  onEdit: (rec: DataCollectRecord) => void
  onDelete: (id: number) => Promise<void>
}) {
  return (
    <div className="dc-table-wrap">
      <table className="dc-table">
        <tbody>
          {rows.map((rec) => (
            <tr key={rec.id}>
              <td>{rec.occurred_at.slice(0, 10)}</td>
              <td>{line(rec)}</td>
              <td>{rec.source === 'manual' ? '手工' : '下载'}</td>
              <td>
                {rec.source === 'manual' && (
                  <>
                    <button className="dc-ghost" onClick={() => onEdit(rec)}>
                      修改
                    </button>
                    <button className="dc-ghost" onClick={() => void onDelete(rec.id)}>
                      删除
                    </button>
                  </>
                )}
              </td>
            </tr>
          ))}
          {rows.length === 0 && (
            <tr>
              <td>还没有记录</td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}

function line(rec: DataCollectRecord): string {
  const p = rec.payload || {}
  if (rec.kind === 'market') {
    return `大盘 ${num(p.period)} 覆盖 ${num(p.coverage_yi)} MAU ${num(p.mau_yi)} 流水 ${num(p.revenue_yi)}`
  }
  if (rec.category === 'drama' || p.app_name) {
    return `${num(p.app_name)} ${num(p.period)} 流水 ${num(p.revenue)} ROI ${num(p.roi)} LTV ${num(p.ltv)} ARPU ${num(p.arpu)}`
  }
  if (rec.category === 'stock' || 'qty' in p) {
    const side = p.side === 'buy' ? '买入' : p.side === 'sell' ? '卖出' : '来源未提供'
    return `${num(p.name)} ${side} 价格 ${num(p.price)} 数量 ${num(p.qty)} 金额 ${num(p.amount)}`
  }
  return `${num(p.title)} ${num(p.platform)} ${num(p.price)} ${num(p.currency)}`
}

export default DataCollect
