import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { growthAPI, type CurveLine, type GrowthPoint } from '../../config/api'
import GrowthChart from './components/GrowthChart'
import GrowthForm, { type FormValue } from './components/GrowthForm'
import './Growth.css'

const METRICS = [
  { id: 'height', label: '身高' },
  { id: 'weight', label: '体重' },
  { id: 'head', label: '头围' },
]

export default function GrowthPage() {
  const { babyId } = useParams()
  const id = Number(babyId)
  const [metric, setMetric] = useState('height')
  const [range, setRange] = useState('24m')
  const [lines, setLines] = useState<{ key: string; data: CurveLine[] }[]>([])
  const [points, setPoints] = useState<GrowthPoint[]>([])
  const [alert, setAlert] = useState('')
  const [note, setNote] = useState('')
  const [msg, setMsg] = useState('')

  async function load(nextMetric = metric, nextRange = range) {
    const res = await growthAPI.curve(id, nextMetric, nextRange)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '加载失败')
      setLines([])
      setPoints([])
      return
    }
    setMsg('')
    setLines([
      { key: 'p3', data: res.p3 || [] },
      { key: 'p15', data: res.p15 || [] },
      { key: 'p50', data: res.p50 || [] },
      { key: 'p85', data: res.p85 || [] },
      { key: 'p97', data: res.p97 || [] },
    ])
    setPoints(res.points || [])
    setAlert(res.alert?.text || '')
    setNote(res.disclaimer || '')
  }

  useEffect(() => {
    if (!id) return
    load().catch((e) => setMsg((e as Error).message))
  }, [id, metric, range])

  async function onSubmit(v: FormValue) {
    setMsg('')
    const res = await growthAPI.add({ baby_id: id, ...v })
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '保存失败')
      return
    }
    await load()
  }

  const last = points[points.length - 1]

  return (
    <div className="gr-root">
      <div className="gr-head">
        <Link to="/baby">返回手账</Link>
        <h1>成长曲线</h1>
        <p>浅色线是 WHO 的 P3 / P15 / P50 / P85 / P97，圆点是这次记下的数。</p>
      </div>
      <div className="gr-tabs">
        {METRICS.map((m) => (
          <button key={m.id} type="button" className={metric === m.id ? 'on' : ''} onClick={() => setMetric(m.id)}>
            {m.label}
          </button>
        ))}
        {['24m', '36m', '120m'].map((r) => (
          <button key={r} type="button" className={range === r ? 'on' : ''} onClick={() => setRange(r)}>
            {r === '24m' ? '0～2岁' : r === '36m' ? '0～3岁' : '0～10岁'}
          </button>
        ))}
      </div>
      {msg && <p className="gr-msg">{msg}</p>}
      {alert && <p className="gr-alert">{alert}</p>}
      <GrowthChart lines={lines} points={points} />
      {last?.bmi ? <p className="gr-bmi">最近一次 BMI {last.bmi}（只展示，不拿来判断异常）</p> : null}
      {note && <p className="gr-note">{note}</p>}
      <GrowthForm onSubmit={onSubmit} />
    </div>
  )
}
