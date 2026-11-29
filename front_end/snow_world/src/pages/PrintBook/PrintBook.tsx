import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { giftAPI, mediaURL } from '../../config/api'
import '../Gift/gift.css'

type Page = { key: string; title: string; text: string; image?: string }

const TEMPLATES = [
  { id: 'milk', label: '奶粉白', bg: '#fffbf7' },
  { id: 'mint', label: '薄荷绿', bg: '#f3fbf6' },
  { id: 'peach', label: '桃粉', bg: '#fff5f3' },
]

export default function PrintBookPage() {
  const babyId = Number(useParams().babyId)
  const [step, setStep] = useState(1)
  const [start, setStart] = useState('')
  const [end, setEnd] = useState('')
  const [title, setTitle] = useState('成长纪念册')
  const [message, setMessage] = useState('慢慢长大，我们就在旁边。')
  const [tpl, setTpl] = useState(TEMPLATES[0])
  const [pages, setPages] = useState<Page[]>([])
  const [msg, setMsg] = useState('')

  async function loadPages() {
    const res = await giftAPI.printbook(babyId, start, end)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '加载失败')
      return
    }
    const name = res.baby_name || '宝宝'
    const built: Page[] = [
      { key: 'cover', title, text: `${name}\n${res.birth_date || ''}` },
      { key: 'note', title: '寄语', text: message },
    ]
    for (const r of res.records || []) {
      const img = (r.media || []).find((m) => m.media_type === 1)
      built.push({
        key: `r${r.id}`,
        title: r.title || '记录',
        text: r.content || '',
        image: img ? mediaURL(img.storage_key) : undefined,
      })
    }
    built.push({ key: 'back', title: '封底', text: `${name} 的日子还很长。` })
    setPages(built)
    setMsg('')
    setStep(4)
  }

  function move(i: number, dir: -1 | 1) {
    const j = i + dir
    if (j < 0 || j >= pages.length) return
    const next = pages.slice()
    const [row] = next.splice(i, 1)
    next.splice(j, 0, row)
    setPages(next)
  }

  return (
    <div className="gift-page">
      <div className="pb-ui">
        <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
        <h1>纪念册</h1>
        <div className="pb-steps">
          {['时间', '书名', '模板', '调页', '导出'].map((label, i) => (
            <span key={label} className={`pb-step${step === i + 1 ? ' on' : ''}`}>{i + 1}. {label}</span>
          ))}
        </div>
        {msg && <p className="gift-msg">{msg}</p>}
        {step === 1 && (
          <div className="gift-card">
            <label>开始 <input className="gift-input" type="date" value={start} onChange={(e) => setStart(e.target.value)} /></label>
            <label>结束 <input className="gift-input" type="date" value={end} onChange={(e) => setEnd(e.target.value)} /></label>
            <button className="gift-btn" type="button" disabled={!start || !end} onClick={() => setStep(2)}>下一步</button>
          </div>
        )}
        {step === 2 && (
          <div className="gift-card">
            <input className="gift-input" value={title} onChange={(e) => setTitle(e.target.value)} />
            <textarea className="gift-area" value={message} onChange={(e) => setMessage(e.target.value)} />
            <button className="gift-btn" type="button" onClick={() => setStep(3)}>下一步</button>
          </div>
        )}
        {step === 3 && (
          <div className="gift-card">
            <div className="gift-row">
              {TEMPLATES.map((t) => (
                <button key={t.id} className={`gift-btn${tpl.id === t.id ? '' : ' ghost'}`} type="button" onClick={() => setTpl(t)}>
                  {t.label}
                </button>
              ))}
            </div>
            <button className="gift-btn" type="button" style={{ marginTop: 12 }} onClick={() => void loadPages()}>生成预览</button>
          </div>
        )}
        {step >= 4 && (
          <div className="pb-ui gift-row">
            <button className="gift-btn ghost" type="button" onClick={() => setStep(1)}>重选时间</button>
            <button className="gift-btn pink" type="button" onClick={() => window.print()}>导出 A4（打印为 PDF）</button>
          </div>
        )}
      </div>
      {pages.map((p, i) => (
        <section key={p.key} className="pb-page" style={{ background: tpl.bg }}>
          <div className="pb-ui gift-row">
            <button className="gift-btn ghost" type="button" onClick={() => move(i, -1)}>上移</button>
            <button className="gift-btn ghost" type="button" onClick={() => move(i, 1)}>下移</button>
            <button className="gift-btn ghost" type="button" onClick={() => setPages(pages.filter((_, j) => j !== i))}>删页</button>
          </div>
          <h2>{p.title}</h2>
          {p.image && <img src={p.image} alt="" />}
          <p style={{ whiteSpace: 'pre-wrap' }}>{p.text}</p>
        </section>
      ))}
    </div>
  )
}
