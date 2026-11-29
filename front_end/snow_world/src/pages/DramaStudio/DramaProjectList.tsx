import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { dramaAPI, type DramaProjectSummary } from '../../config/api'
import './DramaStudio.css'

export default function DramaProjectList() {
  const nav = useNavigate()
  const [list, setList] = useState<DramaProjectSummary[]>([])
  const [err, setErr] = useState('')
  const [title, setTitle] = useState('')
  const [genre, setGenre] = useState('都市逆袭')
  const [episodeCount, setEpisodeCount] = useState(3)
  const [busy, setBusy] = useState(false)

  const load = async () => {
    const r = await dramaAPI.list()
    if (r.error_code !== 0) {
      setErr(r.error_msg || '加载失败')
      return
    }
    setErr('')
    setList(r.list || [])
  }

  useEffect(() => {
    void load()
  }, [])

  const create = async () => {
    if (!title.trim()) {
      setErr('请填写项目标题')
      return
    }
    setBusy(true)
    try {
      const r = await dramaAPI.create({
        title: title.trim(),
        genre: genre.trim() || '都市逆袭',
        episode_count: episodeCount,
        seconds_per_ep: 75,
      })
      if (r.error_code !== 0) {
        setErr(r.error_msg || '创建失败')
        return
      }
      setTitle('')
      if (r.id) {
        nav(`/drama/${r.id}`)
        return
      }
      await load()
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="ds-root">
      <div className="ds-wrap">
        <Link className="ds-back" to="/">
          ← 作品墙
        </Link>
        <div className="ds-header">
          <div>
            <h1>短剧制作台</h1>
            <p className="ds-sub">全流程看板 · 三方工具编排 · 镜头队列管控</p>
          </div>
        </div>

        <section className="ds-panel">
          <h2>新建项目</h2>
          <div className="ds-form-row">
            <input
              placeholder="项目标题"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
            />
            <input placeholder="题材" value={genre} onChange={(e) => setGenre(e.target.value)} />
            <input
              type="number"
              min={1}
              max={40}
              value={episodeCount}
              onChange={(e) => setEpisodeCount(Number(e.target.value) || 3)}
              title="集数"
            />
            <button className="ds-btn" type="button" disabled={busy} onClick={() => void create()}>
              创建并进入看板
            </button>
          </div>
          {err && <p className="ds-err">{err}</p>}
        </section>

        <section className="ds-panel">
          <h2>我的项目</h2>
          {list.length === 0 ? (
            <p className="ds-empty">还没有项目，先建一部短剧试试 Mock 全流程</p>
          ) : (
            <div className="ds-card-list">
              {list.map((p) => (
                <Link key={p.id} className="ds-card" to={`/drama/${p.id}`}>
                  <div>
                    <h3>{p.title}</h3>
                    <div className="ds-meta">
                      {p.genre} · {p.episode_count} 集 · 预估成本 {p.cost_estimate.toFixed(2)}
                      {p.queue_paused ? ' · 队列已暂停' : ''}
                    </div>
                  </div>
                  <span className="ds-badge">{p.stage_label || p.stage}</span>
                </Link>
              ))}
            </div>
          )}
        </section>
      </div>
    </div>
  )
}
