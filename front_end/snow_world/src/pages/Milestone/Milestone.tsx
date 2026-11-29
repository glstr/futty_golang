import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { milestoneAPI, type MilestoneItem } from '../../config/api'
import './Milestone.css'

export default function MilestonePage() {
  const { babyId } = useParams()
  const id = Number(babyId)
  const [stages, setStages] = useState<{ stage: string; label: string; items: MilestoneItem[] }[]>([])
  const [tab, setTab] = useState('')
  const [msg, setMsg] = useState('')

  async function load() {
    const res = await milestoneAPI.list(id)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '加载失败')
      return
    }
    const list = res.stages || []
    setStages(list)
    setTab((cur) => cur || list[0]?.stage || '')
  }

  useEffect(() => {
    if (!id) return
    load().catch((e) => setMsg((e as Error).message))
  }, [id])

  async function mark(item: MilestoneItem) {
    setMsg('')
    const res = await milestoneAPI.mark(id, item.id)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '标记失败')
      return
    }
    await load()
  }

  const current = stages.find((s) => s.stage === tab)
  const done = stages.reduce((n, s) => n + s.items.filter((i) => i.achieved).length, 0)

  return (
    <div className="ms-root">
      <div className="ms-head">
        <Link to="/baby">返回手账</Link>
        <h1>里程碑勋章墙</h1>
        <p>已点亮 {done} / {stages.reduce((n, s) => n + s.items.length, 0)}</p>
      </div>
      <div className="ms-tabs">
        {stages.map((s) => (
          <button key={s.stage} type="button" className={s.stage === tab ? 'on' : ''} onClick={() => setTab(s.stage)}>
            {s.label}
          </button>
        ))}
      </div>
      {msg && <p className="ms-msg">{msg}</p>}
      <div className="ms-grid">
        {(current?.items || []).map((item) => (
          <button
            key={item.id}
            type="button"
            className={item.achieved ? 'ms-card on' : 'ms-card'}
            onClick={() => {
              if (item.achieved && item.linked_record_id) {
                window.location.assign(`/baby/timeline/${id}`)
                return
              }
              if (!item.achieved) mark(item).catch((e) => setMsg((e as Error).message))
            }}
          >
            <span>{item.icon || '🏆'}</span>
            <strong>{item.title}</strong>
            <em>{item.achieved ? '已达成' : '点一下标记'}</em>
          </button>
        ))}
      </div>
    </div>
  )
}
