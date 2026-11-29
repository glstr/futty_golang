import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { aiResumeAPI, type AIResumeHistoryItem } from '../../config/api'
import './AIResume.css'

function AIResume() {
  const [credits, setCredits] = useState(0)
  const [isPro, setIsPro] = useState(false)
  const [history, setHistory] = useState<AIResumeHistoryItem[]>([])
  const [msg, setMsg] = useState('')
  const [result, setResult] = useState('')
  const [form, setForm] = useState({ name: '', target_role: '', experience: '', skills: '' })

  async function reload() {
    const r = await aiResumeAPI.workspace()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setCredits(r.credits)
    setIsPro(r.is_pro)
    setHistory(r.history || [])
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  async function onRewrite() {
    const r = await aiResumeAPI.rewrite(form)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '优化失败')
      return
    }
    setResult(r.item?.result || '')
    setCredits(r.credits)
    await reload()
  }

  return (
    <div className="ar-root">
      <div className="ar-wrap">
        <Link to="/" className="ar-back">
          ← 作品墙
        </Link>
        <header className="ar-header">
          <div>
            <h1>AI 简历优化</h1>
            <p>填写经历 → 结构化重写；免费 5 积分；离线 mock 模板</p>
          </div>
          <div className="ar-meta">
            <span>积分 {isPro ? '∞' : credits}</span>
            <label>
              <input
                type="checkbox"
                checked={isPro}
                onChange={async (e) => {
                  await aiResumeAPI.setPro(e.target.checked)
                  await reload()
                }}
              />{' '}
              Pro
            </label>
            <button type="button" onClick={async () => { await aiResumeAPI.buyCredits(5); await reload() }}>
              购买 +5
            </button>
          </div>
        </header>
        {msg && <div className="ar-msg">{msg}</div>}
        <section className="ar-form">
          <input placeholder="姓名" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          <input
            placeholder="目标岗位"
            value={form.target_role}
            onChange={(e) => setForm({ ...form, target_role: e.target.value })}
          />
          <textarea
            placeholder="经历（多行）"
            rows={5}
            value={form.experience}
            onChange={(e) => setForm({ ...form, experience: e.target.value })}
          />
          <input
            placeholder="技能（逗号分隔）"
            value={form.skills}
            onChange={(e) => setForm({ ...form, skills: e.target.value })}
          />
          <button type="button" onClick={() => void onRewrite()}>
            生成优化稿
          </button>
        </section>
        {result && (
          <section className="ar-result">
            <h2>本次结果</h2>
            <pre>{result}</pre>
          </section>
        )}
        <section className="ar-history">
          <h2>历史</h2>
          <ul>
            {history.map((h) => (
              <li key={h.id}>
                <strong>
                  {h.name} → {h.target_role}
                </strong>
                <span>{h.created_at}</span>
                <pre>{h.result}</pre>
              </li>
            ))}
          </ul>
        </section>
      </div>
    </div>
  )
}

export default AIResume
