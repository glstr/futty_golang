import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import apiConfig from '../../config/api.config'
import { backupAPI } from '../../config/api'
import { loadSession } from '../../utils/accountSession'
import '../Gift/gift.css'

export default function BackupPage() {
  const babyId = Number(useParams().babyId)
  const [msg, setMsg] = useState('')
  const [progress, setProgress] = useState(0)
  const [sha, setSha] = useState('')
  const [taskId, setTaskId] = useState(0)
  const [report, setReport] = useState('')

  useEffect(() => {
    if (!taskId) return
    const timer = window.setInterval(async () => {
      const res = await backupAPI.status(taskId)
      if (res.error_code !== 0) {
        setMsg(res.error_msg || '查询失败')
        window.clearInterval(timer)
        return
      }
      setProgress(res.progress_pct || 0)
      if (res.status === 'done') {
        setSha(res.sha256 || '')
        window.clearInterval(timer)
      }
      if (res.status === 'failed') {
        setMsg(res.fail_reason || '导出失败')
        window.clearInterval(timer)
      }
    }, 800)
    return () => window.clearInterval(timer)
  }, [taskId])

  async function start() {
    setMsg('')
    setSha('')
    const res = await backupAPI.start(babyId)
    if (res.error_code !== 0 || !res.task_id) {
      setMsg(res.error_msg || '无法导出')
      return
    }
    setTaskId(res.task_id)
  }

  async function download() {
    const token = loadSession()?.token
    const resp = await fetch(`${apiConfig.host}${apiConfig.backupDownloadEndpoint}?task_id=${taskId}`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!resp.ok) {
      setMsg('下载失败')
      return
    }
    const blob = await resp.blob()
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = `baby_${babyId}_backup.zip`
    a.click()
    URL.revokeObjectURL(a.href)
  }

  async function onFile(file: File) {
    const token = loadSession()?.token
    const fd = new FormData()
    fd.append('baby_id', String(babyId))
    fd.append('file', file)
    const resp = await fetch(`${apiConfig.host}${apiConfig.backupImportEndpoint}`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: fd,
    })
    const body = (await resp.json()) as { error_code: number; error_msg?: string; added?: number; skipped?: number; conflicts?: number }
    if (body.error_code !== 0) {
      setReport(body.error_msg || '导入失败')
      return
    }
    setReport(`新增 ${body.added || 0}，跳过 ${body.skipped || 0}，冲突 ${body.conflicts || 0}`)
  }

  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>本地备份</h1>
      <p className="gift-muted">导出的 zip 里有 manifest。改掉里面任意 1 个字节，再导入会被拒绝。</p>
      <div className="gift-card">
        <button className="gift-btn" type="button" onClick={() => void start()}>立即导出完整 zip</button>
        {taskId > 0 && <p>进度 {progress}%</p>}
        {sha && (
          <>
            <p className="gift-muted">sha256 {sha}</p>
            <button className="gift-btn pink" type="button" onClick={() => void download()}>下载</button>
          </>
        )}
      </div>
      <div className="gift-card">
        <p>导入 zip</p>
        <input type="file" accept=".zip,application/zip" onChange={(e) => e.target.files?.[0] && void onFile(e.target.files[0])} />
        {report && <p>{report}</p>}
      </div>
      {msg && <p className="gift-msg">{msg}</p>}
    </div>
  )
}
