import { useEffect, useState } from 'react'
import { payAPI, type ProductItem } from '../../config/payApi'

function money(cents: number, interval: number) {
  const n = (cents / 100).toFixed(2)
  if (interval === 3) return `$${n} / 日`
  if (interval === 1) return `$${n} / 月`
  if (interval === 2) return `$${n} / 年`
  return `$${n}`
}

function priceText(item: ProductItem) {
  const regular = money(item.amount_cents, item.interval)
  if (item.kind === 2 && item.intro_periods && item.intro_periods > 0) {
    return `前 ${item.intro_periods} 期 ${money(item.intro_amount_cents || 0, item.interval)}，之后 ${regular}`
  }
  return regular
}

function centsAllowZero(raw: string): number | null {
  const s = raw.trim()
  if (!/^\d+(\.\d{1,2})?$/.test(s)) return null
  const n = Math.round(Number(s) * 100)
  if (!Number.isFinite(n) || n < 0) return null
  return n
}

function centsOf(raw: string): number | null {
  const s = raw.trim()
  if (!/^\d+(\.\d{1,2})?$/.test(s)) return null
  const n = Math.round(Number(s) * 100)
  if (!Number.isFinite(n) || n <= 0) return null
  return n
}

type Draft = {
  id: number
  kind: 1 | 2
  name: string
  description: string
  price: string
  interval: 0 | 1 | 2 | 3
  introPrice: string
  introPeriods: string
}

const emptyDraft = (): Draft => ({ id: 0, kind: 1, name: '', description: '', price: '', interval: 0, introPrice: '', introPeriods: '' })

function ProductAdmin() {
  const [list, setList] = useState<ProductItem[]>([])
  const [draft, setDraft] = useState<Draft | null>(null)
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)

  async function reload() {
    const r = await payAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '商品列表加载失败')
      return
    }
    setList(r.list || [])
  }

  useEffect(() => {
    void reload()
  }, [])

  async function save() {
    if (!draft) return
    const cents = centsOf(draft.price)
    if (!draft.name.trim()) {
      setMsg('请填写商品名称')
      return
    }
    if (cents == null) {
      setMsg('价格必须大于 0，最多两位小数')
      return
    }
    if (draft.kind === 2 && draft.interval !== 1 && draft.interval !== 2 && draft.interval !== 3) {
      setMsg('订阅需要选择每日、每月或每年')
      return
    }
    let introCents = 0
    let introPeriods = 0
    if (draft.kind === 2 && (draft.introPrice.trim() || draft.introPeriods.trim())) {
      if (!draft.introPrice.trim() || !draft.introPeriods.trim()) {
        setMsg('优惠价和期数要一起填')
        return
      }
      const intro = centsAllowZero(draft.introPrice)
      const n = Number(draft.introPeriods)
      if (intro == null || !Number.isInteger(n) || n < 1) {
        setMsg('优惠价可以为 0，期数要是正整数')
        return
      }
      const limit = draft.interval === 3 ? 1095 : draft.interval === 2 ? 3 : 36
      if (intro >= cents) {
        setMsg('优惠价必须低于正价')
        return
      }
      if (n > limit) {
        setMsg('优惠期数超出范围，按日最多 1095 期，按月最多 36 期，按年最多 3 期')
        return
      }
      introCents = intro
      introPeriods = n
    }
    setBusy(true)
    setMsg('')
    const interval = draft.kind === 2 ? draft.interval : 0
    const r = draft.id
      ? await payAPI.update({
          id: draft.id,
          name: draft.name.trim(),
          description: draft.description.trim(),
          amount_cents: cents,
          interval,
          intro_amount_cents: introCents,
          intro_periods: introPeriods,
        })
      : await payAPI.create({
          kind: draft.kind,
          name: draft.name.trim(),
          description: draft.description.trim(),
          amount_cents: cents,
          interval,
          intro_amount_cents: introCents,
          intro_periods: introPeriods,
        })
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存失败')
      return
    }
    setDraft(null)
    await reload()
  }

  async function remove(item: ProductItem) {
    if (!window.confirm(`删除「${item.name}」后，列表和付费墙都不再显示。确定删除？`)) return
    setMsg('')
    const r = await payAPI.remove(item.id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败')
      return
    }
    await reload()
  }

  async function toggleWall(item: ProductItem) {
    const r = await payAPI.paywall(item.id, !item.on_paywall, item.sort_index || 0)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '付费墙更新失败')
      return
    }
    await reload()
  }

  async function sort(item: ProductItem, raw: string) {
    const n = Number(raw)
    if (!Number.isFinite(n)) return
    const r = await payAPI.paywall(item.id, !!item.on_paywall, n)
    if (r.error_code !== 0) setMsg(r.error_msg || '排序失败')
  }

  return (
    <div>
      <div className="pay-actions" style={{ marginBottom: 12 }}>
        <button className="pay-btn" type="button" onClick={() => { setMsg(''); setDraft(emptyDraft()) }}>新建商品</button>
      </div>
      {msg && <p className="pay-err">{msg}</p>}
      {!list.length && !draft && !msg && <p className="pay-empty">还没有商品，点「新建商品」开始。</p>}
      {draft && (
        <form className="pay-form" onSubmit={(e) => { e.preventDefault(); void save() }}>
          <h2>{draft.id ? '修改商品' : '新建商品'}</h2>
          <p className="pay-note">订阅改价只影响之后的新结账。新建订阅时会在 Stripe 沙盒创建对应商品。</p>
          <div className="pay-kind">
            <button type="button" className={draft.kind === 1 ? 'on' : ''} disabled={draft.id > 0} onClick={() => setDraft({ ...draft, kind: 1, interval: 0 })}>单次</button>
            <button type="button" className={draft.kind === 2 ? 'on' : ''} disabled={draft.id > 0} onClick={() => setDraft({ ...draft, kind: 2, interval: draft.interval || 1 })}>订阅</button>
          </div>
          <label>名称<input value={draft.name} maxLength={80} onChange={(e) => setDraft({ ...draft, name: e.target.value })} /></label>
          <label>说明<textarea value={draft.description} maxLength={500} rows={3} onChange={(e) => setDraft({ ...draft, description: e.target.value })} /></label>
          <label>价格（美元）<input value={draft.price} inputMode="decimal" placeholder="9.99" onChange={(e) => setDraft({ ...draft, price: e.target.value })} /></label>
          {draft.kind === 2 && (
            <>
              <label>周期
                <select value={draft.interval} onChange={(e) => setDraft({ ...draft, interval: Number(e.target.value) as 1 | 2 | 3 })}>
                  <option value={3}>每日</option>
                  <option value={1}>每月</option>
                  <option value={2}>每年</option>
                </select>
              </label>
              <label>首期优惠价（美元，可空）
                <input value={draft.introPrice} inputMode="decimal" placeholder="留空表示没有优惠，0 表示这几期免费" onChange={(e) => setDraft({ ...draft, introPrice: e.target.value })} />
              </label>
              <label>优惠期数
                <input value={draft.introPeriods} inputMode="numeric" placeholder="例如 3" onChange={(e) => setDraft({ ...draft, introPeriods: e.target.value })} />
              </label>
              <p className="pay-note">前 N 期按优惠价扣款，之后按正价。按日最多 1095 期，按月最多 36 期，按年最多 3 期。正价在付款成功后写入后续周期。</p>
            </>
          )}
          <div className="pay-actions">
            <button className="pay-btn" type="submit" disabled={busy}>{busy ? '保存中…' : '保存'}</button>
            <button className="pay-ghost" type="button" onClick={() => setDraft(null)}>取消</button>
          </div>
        </form>
      )}
      {!list.length && <p className="pay-empty">还没有商品。可以新建单次商品，或新建订阅商品。</p>}
      {list.map((item) => (
        <article key={item.id} className="pay-card">
          <h2>
            {item.name}
            <span className={item.kind === 2 ? 'pay-badge sub' : 'pay-badge'}>{item.kind === 2 ? '订阅' : '单次'}</span>
          </h2>
          {item.description && <p className="pay-meta">{item.description}</p>}
          <p className="pay-price">{priceText(item)}</p>
          {item.kind === 2 && item.stripe_product_id && <p className="pay-meta">Stripe {item.stripe_product_id}</p>}
          <div className="pay-actions">
            <button className="pay-ghost" type="button" onClick={() => setDraft({
              id: item.id,
              kind: item.kind,
              name: item.name,
              description: item.description || '',
              price: (item.amount_cents / 100).toFixed(2),
              interval: item.interval,
              introPrice: item.intro_periods ? ((item.intro_amount_cents || 0) / 100).toFixed(2) : '',
              introPeriods: item.intro_periods ? String(item.intro_periods) : '',
            })}>修改</button>
            <button className="pay-btn danger" type="button" onClick={() => void remove(item)}>删除</button>
            <button className="pay-ghost" type="button" onClick={() => void toggleWall(item)}>{item.on_paywall ? '移出付费墙' : '加入付费墙'}</button>
            <label>排序
              <input type="number" defaultValue={item.sort_index || 0} onBlur={(e) => void sort(item, e.target.value)} />
            </label>
          </div>
        </article>
      ))}
    </div>
  )
}

export default ProductAdmin
