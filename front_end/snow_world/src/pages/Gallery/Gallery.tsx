import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { giftAPI, mediaURL, type AlbumMedia } from '../../config/api'
import '../Gift/gift.css'

export default function GalleryPage() {
  const babyId = Number(useParams().babyId)
  const [groups, setGroups] = useState<{ count: number; keep: AlbumMedia }[]>([])
  const [weekly, setWeekly] = useState<AlbumMedia[]>([])
  const [msg, setMsg] = useState('')

  useEffect(() => {
    void giftAPI.album(babyId).then((res) => {
      if (res.error_code !== 0) {
        setMsg(res.error_msg || '加载失败')
        return
      }
      setGroups(res.groups || [])
      setWeekly(res.weekly || [])
    })
  }, [babyId])

  async function collage() {
    const picks = weekly.slice(0, 9)
    if (!picks.length) {
      setMsg('这 7 天还没有照片')
      return
    }
    const canvas = document.createElement('canvas')
    const cell = 360
    const cols = 3
    const rows = Math.ceil(picks.length / cols)
    canvas.width = cols * cell
    canvas.height = rows * cell
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    ctx.fillStyle = '#fffbf7'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    await Promise.all(
      picks.map(
        (p, i) =>
          new Promise<void>((resolve) => {
            const img = new Image()
            img.crossOrigin = 'anonymous'
            img.onload = () => {
              const x = (i % cols) * cell
              const y = Math.floor(i / cols) * cell
              ctx.drawImage(img, x, y, cell, cell)
              resolve()
            }
            img.onerror = () => resolve()
            img.src = mediaURL(p.storage_key)
          }),
      ),
    )
    const a = document.createElement('a')
    a.href = canvas.toDataURL('image/jpeg', 0.92)
    a.download = '本周精选.jpg'
    a.click()
  }

  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>相似照片</h1>
      <p className="gift-muted">相近的照片收成一组，每组留下最大的一张。</p>
      {msg && <p className="gift-msg">{msg}</p>}
      <div className="album-grid">
        {groups.map((g) => (
          <figure key={g.keep.id} className="gift-card" style={{ marginTop: 0 }}>
            <img src={mediaURL(g.keep.storage_key)} alt="" />
            <figcaption className="gift-muted">{g.count > 1 ? `${g.count} 张相似，留下这一张` : '单独一张'}</figcaption>
          </figure>
        ))}
      </div>
      {!groups.length && <p className="gift-muted">还没有照片。先在时间轴发几张图。</p>}
      <h2>本周精选</h2>
      <div className="week-grid">
        {weekly.map((p) => (
          <img key={p.id} src={mediaURL(p.storage_key)} alt="" />
        ))}
      </div>
      <button className="gift-btn" type="button" style={{ marginTop: 12 }} onClick={() => void collage()}>
        下载拼图
      </button>
    </div>
  )
}
