import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { exploreAPI } from '../../config/api'
import '../Gift/gift.css'

export default function AIWeeklyPage() {
  const babyId = Number(useParams().babyId)
  const [week, setWeek] = useState('')
  const [body, setBody] = useState('')
  const [source, setSource] = useState('')
  const [msg, setMsg] = useState('')

  async function load() {
    const res = await exploreAPI.weekly(babyId)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '加载失败')
      return
    }
    setWeek(res.week_start || '')
    setBody(res.body || '')
    setSource(res.source || '')
  }

  useEffect(() => {
    void load()
  }, [babyId])

  async function generate() {
    const res = await exploreAPI.generateWeekly(babyId)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '生成失败')
      return
    }
    setWeek(res.week_start || '')
    setBody(res.body || '')
    setSource(res.source || '')
    setMsg('')
  }

  async function save() {
    const res = await exploreAPI.saveWeekly(babyId, week, body)
    setMsg(res.error_code === 0 ? '已保存' : res.error_msg || '保存失败')
  }

  function download() {
    const blob = new Blob([`# 周记 ${week}\n\n${body}\n`], { type: 'text/markdown;charset=utf-8' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = `周记-${week}.md`
    a.click()
    URL.revokeObjectURL(a.href)
  }

  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>这周的成长</h1>
      <p className="gift-muted">{week} {source === 'local' ? '根据本周记录整理' : source === 'edited' ? '已手改' : '还没有周记'}</p>
      <div className="gift-row">
        <button className="gift-btn" type="button" onClick={() => void generate()}>生成本周总结</button>
        <button className="gift-btn ghost" type="button" onClick={() => void save()}>保存修改</button>
        <button className="gift-btn pink" type="button" onClick={download}>导出 Markdown</button>
      </div>
      <textarea className="gift-area" style={{ marginTop: 12, minHeight: 220 }} value={body} onChange={(e) => setBody(e.target.value)} />
      {msg && <p className="gift-msg">{msg}</p>}
    </div>
  )
}
