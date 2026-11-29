import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { intelAPI, type IntelItem, type IntelRule } from '../../config/api'
import './IntelRadar.css'

function IntelRadar() {
  const [items, setItems] = useState<IntelItem[]>([])
  const [rules, setRules] = useState<IntelRule[]>([])
  const [isPro, setIsPro] = useState(false)
  const [todayNew, setTodayNew] = useState(0)
  const [limit, setLimit] = useState(3)
  const [locked, setLocked] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [msg, setMsg] = useState('')

  async function reload() {
    const r = await intelAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setItems(r.items || [])
    setRules(r.rules || [])
    setIsPro(r.is_pro)
    setTodayNew(r.today_new)
    setLimit(r.free_daily_limit)
    setLocked(r.locked)
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  return (
    <div className="ir-root">
      <div className="ir-wrap">
        <Link to="/" className="ir-back">
          ← 作品墙
        </Link>
        <header className="ir-header">
          <div>
            <h1>关键词情报看板</h1>
            <p>订阅规则 · 拉取/种子 · 免费每日 {limit} 条新情报</p>
          </div>
          <div className="ir-meta">
            <span>
              今日新增 {todayNew}/{isPro ? '∞' : limit}
            </span>
            <label>
              <input
                type="checkbox"
                checked={isPro}
                onChange={async (e) => {
                  await intelAPI.setPro(e.target.checked)
                  await reload()
                }}
              />{' '}
              Pro
            </label>
            <button
              type="button"
              disabled={locked && !isPro}
              onClick={async () => {
                const r = await intelAPI.run()
                if (r.error_code !== 0) setMsg(r.error_msg || '拉取失败')
                else setMsg(r.message || `新增 ${r.added}`)
                await reload()
              }}
            >
              立即拉取
            </button>
          </div>
        </header>
        {locked && !isPro && <div className="ir-gate">今日免费额度已用完，请开启 Pro</div>}
        {msg && <div className="ir-msg">{msg}</div>}
        <section className="ir-rules">
          <h2>订阅规则</h2>
          <div className="ir-row">
            <input placeholder="关键词" value={keyword} onChange={(e) => setKeyword(e.target.value)} />
            <button
              type="button"
              onClick={async () => {
                const r = await intelAPI.createRule(keyword)
                if (r.error_code !== 0) setMsg(r.error_msg || '创建失败')
                else setKeyword('')
                await reload()
              }}
            >
              添加
            </button>
          </div>
          <ul>
            {rules.map((r) => (
              <li key={r.id}>
                <label>
                  <input
                    type="checkbox"
                    checked={r.enabled}
                    onChange={async (e) => {
                      await intelAPI.updateRule(r.id, { keyword: r.keyword, enabled: e.target.checked })
                      await reload()
                    }}
                  />
                  {r.keyword}
                </label>
                <button
                  type="button"
                  className="ir-danger"
                  onClick={async () => {
                    await intelAPI.deleteRule(r.id)
                    await reload()
                  }}
                >
                  删除
                </button>
              </li>
            ))}
          </ul>
        </section>
        <section className="ir-items">
          <h2>情报列表</h2>
          <ul>
            {items.map((it) => (
              <li key={it.id}>
                <strong>{it.title}</strong>
                <p>{it.summary}</p>
                <div className="ir-item-meta">
                  <span>#{it.keyword}</span>
                  <a href={it.source_url} target="_blank" rel="noreferrer">
                    来源
                  </a>
                  <span>{it.fetched_at}</span>
                </div>
              </li>
            ))}
          </ul>
        </section>
      </div>
    </div>
  )
}

export default IntelRadar
