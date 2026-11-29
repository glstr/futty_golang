import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { contractAPI, type ContractItem, type ContractWorkspace } from '../../config/api'
import './Contract.css'

function todayPlus(days: number) {
  const d = new Date()
  d.setDate(d.getDate() + days)
  return d.toISOString().slice(0, 10)
}

function Contract() {
  const [tab, setTab] = useState<'all' | 'remind'>('all')
  const [ws, setWs] = useState<ContractWorkspace | null>(null)
  const [items, setItems] = useState<ContractItem[]>([])
  const [reminders, setReminders] = useState<ContractItem[]>([])
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)
  const [form, setForm] = useState({
    title: '',
    counterparty: '',
    due_date: todayPlus(14),
    tags: '',
    note: '',
  })
  const [importText, setImportText] = useState('')

  async function reload() {
    const r = await contractAPI.list(30)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setWs(r.workspace)
    setItems(r.items || [])
    setReminders(r.reminders || [])
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  async function onCreate() {
    setBusy(true)
    try {
      const r = await contractAPI.create(form)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '创建失败')
        return
      }
      setForm({ title: '', counterparty: '', due_date: todayPlus(14), tags: '', note: '' })
      await reload()
    } finally {
      setBusy(false)
    }
  }

  async function onDelete(id: number) {
    setBusy(true)
    try {
      const r = await contractAPI.remove(id)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '删除失败')
        return
      }
      await reload()
    } finally {
      setBusy(false)
    }
  }

  async function onExport() {
    const r = await contractAPI.exportCSV()
    if (r.error_code !== 0 || !r.csv) {
      setMsg(r.error_msg || '导出失败')
      return
    }
    const blob = new Blob([r.csv], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'contracts.csv'
    a.click()
    URL.revokeObjectURL(url)
  }

  async function onImport() {
    setBusy(true)
    try {
      const r = await contractAPI.importCSV(importText)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '导入失败')
        return
      }
      setMsg(`导入新增 ${r.added ?? 0}，跳过 ${r.skipped ?? 0}`)
      setImportText('')
      await reload()
    } finally {
      setBusy(false)
    }
  }

  async function togglePro() {
    setBusy(true)
    try {
      const next = !ws?.is_pro
      const r = await contractAPI.setPro(!!next)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '切换失败')
        return
      }
      await reload()
    } finally {
      setBusy(false)
    }
  }

  const list = tab === 'remind' ? reminders : items

  return (
    <div className="ct-root">
      <div className="ct-wrap">
        <Link className="ct-back" to="/">
          ← 返回作品墙
        </Link>
        <header className="ct-header">
          <div>
            <h1>合同到期提醒</h1>
            <p className="ct-sub">轻量 Micro-SaaS：合同 CRUD、到期提醒、CSV、免费 20 条门禁</p>
          </div>
          <div className="ct-meta">
            <span>
              {ws?.name || '工作区'} · {ws?.count ?? 0}/{ws?.is_pro ? '∞' : ws?.free_limit ?? 20}
            </span>
            <button type="button" className="ct-btn ghost" disabled={busy} onClick={() => void togglePro()}>
              {ws?.is_pro ? '关闭 Pro（演示）' : '升级 Pro（演示）'}
            </button>
          </div>
        </header>

        {ws?.locked && !ws.is_pro && (
          <div className="ct-paywall">已达免费上限，禁止新增/导入。请升级 Pro 或删除旧合同。</div>
        )}

        <section className="ct-card">
          <h2>新建合同</h2>
          <div className="ct-form">
            <input
              placeholder="标题 *"
              value={form.title}
              onChange={(e) => setForm({ ...form, title: e.target.value })}
            />
            <input
              placeholder="对方"
              value={form.counterparty}
              onChange={(e) => setForm({ ...form, counterparty: e.target.value })}
            />
            <input
              type="date"
              value={form.due_date}
              onChange={(e) => setForm({ ...form, due_date: e.target.value })}
            />
            <input
              placeholder="标签"
              value={form.tags}
              onChange={(e) => setForm({ ...form, tags: e.target.value })}
            />
            <input
              placeholder="备注"
              value={form.note}
              onChange={(e) => setForm({ ...form, note: e.target.value })}
            />
            <button type="button" className="ct-btn" disabled={busy} onClick={() => void onCreate()}>
              创建
            </button>
          </div>
        </section>

        <div className="ct-tabs">
          <button type="button" className={tab === 'all' ? 'on' : ''} onClick={() => setTab('all')}>
            全部 ({items.length})
          </button>
          <button type="button" className={tab === 'remind' ? 'on' : ''} onClick={() => setTab('remind')}>
            即将到期 30 天 ({reminders.length})
          </button>
          <button type="button" className="ct-btn ghost" disabled={busy} onClick={() => void onExport()}>
            导出 CSV
          </button>
        </div>

        {msg && <p className="ct-msg">{msg}</p>}

        <ul className="ct-list">
          {list.map((it) => (
            <li key={it.id}>
              <div>
                <strong>{it.title}</strong>
                <span className="ct-muted">
                  {it.counterparty || '—'} · 到期 {it.due_date} · 剩余 {it.days_left} 天 · {it.status}
                </span>
              </div>
              <button type="button" className="ct-btn ghost" disabled={busy} onClick={() => void onDelete(it.id)}>
                删除
              </button>
            </li>
          ))}
          {list.length === 0 && <li className="ct-empty">暂无合同</li>}
        </ul>

        <section className="ct-card">
          <h2>CSV 导入</h2>
          <textarea
            rows={5}
            placeholder={'title,counterparty,due_date,status,tags,note\n示例合同,甲方,2026-12-01,active,续约,'}
            value={importText}
            onChange={(e) => setImportText(e.target.value)}
          />
          <button type="button" className="ct-btn" disabled={busy || !importText.trim()} onClick={() => void onImport()}>
            导入
          </button>
        </section>
      </div>
    </div>
  )
}

export default Contract
