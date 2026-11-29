import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { novelAPI, type NovelSummary } from '../../config/api'
import './InteractiveNovel.css'

export default function NovelList() {
  const nav = useNavigate()
  const [list, setList] = useState<NovelSummary[]>([])
  const [title, setTitle] = useState('')
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)

  async function load() {
    const r = await novelAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setList(r.list || [])
  }

  useEffect(() => {
    void load()
  }, [])

  async function create() {
    const r = await novelAPI.create(title.trim())
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '创建失败')
      return
    }
    if (r.id) nav(`/novels/${r.id}`)
  }

  async function loadDemo(reset = false) {
    setBusy(true)
    setMsg('')
    try {
      const r = await novelAPI.ensureDemo(reset)
      if (r.error_code !== 0 || !r.id) {
        setMsg(r.error_msg || '加载默认小说失败')
        return
      }
      await load()
      if (!reset) nav(`/novels/${r.id}/play`)
    } finally {
      setBusy(false)
    }
  }

  async function remove(item: NovelSummary) {
    if (item.is_demo) {
      setMsg('默认小说不能删除。可点「重置默认小说」恢复种子稿。')
      return
    }
    if (!window.confirm(`删除《${item.title}》？删除后不能恢复。`)) return
    const r = await novelAPI.remove(item.id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败')
      return
    }
    await load()
  }

  const hasDemo = list.some((x) => x.is_demo || x.id === 'demo-qinglan')

  return (
    <div className="nv-root">
      <div className="nv-wrap">
        <Link to="/" className="nv-back">
          ← 返回作品墙
        </Link>
        <h1>互动小说</h1>
        <p className="nv-sub">
          同一部作品随时能编写也能玩：剧情文本、图像音乐、画面效果、作品流程，按选项走到不同结局。
        </p>
        {msg && <p className="nv-err">{msg}</p>}

        <div className="nv-demo-banner">
          <div>
            <strong>默认试玩 · 青岚问剑录</strong>
            <p>外门弟子沈青岚的问剑故事。列表会自动挂上这部默认小说；也可点下方立刻进入游玩。</p>
          </div>
          <div className="nv-demo-actions">
            <button type="button" className="nv-btn" disabled={busy} onClick={() => void loadDemo(false)}>
              {hasDemo ? '玩默认小说' : '加载并玩默认小说'}
            </button>
            {hasDemo && (
              <button
                type="button"
                className="nv-btn ghost"
                disabled={busy}
                onClick={() => {
                  if (!window.confirm('用种子稿覆盖《青岚问剑录》，游玩进度会清空。继续？')) return
                  void loadDemo(true)
                }}
              >
                重置默认小说
              </button>
            )}
          </div>
        </div>

        <div className="nv-create">
          <input value={title} placeholder="新作品标题" onChange={(e) => setTitle(e.target.value)} />
          <button type="button" className="nv-btn" onClick={() => void create()}>
            新建
          </button>
        </div>
        {list.length === 0 ? (
          <p className="nv-empty">
            还没有互动小说。可先
            <button type="button" className="nv-text" disabled={busy} onClick={() => void loadDemo(false)}>
              加载默认小说
            </button>
            ，或写一个标题开始第一部。
          </p>
        ) : (
          <ul className="nv-list">
            {list.map((item) => (
              <li key={item.id}>
                <div className="nv-card">
                  <strong>
                    {item.is_demo || item.id === 'demo-qinglan' ? <span className="nv-demo-tag">默认</span> : null}
                    {item.title}
                  </strong>
                  <span>
                    {item.summary || '还没有简介'} · {item.node_count} 个节点 · {item.endings} 个结局
                  </span>
                </div>
                <button type="button" className="nv-btn ghost" onClick={() => nav(`/novels/${item.id}`)}>
                  编写
                </button>
                <button type="button" className="nv-btn ghost" onClick={() => nav(`/novels/${item.id}/play`)}>
                  玩
                </button>
                {!(item.is_demo || item.id === 'demo-qinglan') && (
                  <button type="button" className="nv-text" onClick={() => void remove(item)}>
                    删除
                  </button>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}
