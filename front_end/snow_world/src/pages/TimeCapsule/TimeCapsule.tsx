import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { apiConfig, giftAPI, mediaURL, type CapsuleItem } from '../../config/api'
import { uploadOneFile } from '../../utils/baby-growth/mediaUploader'
import '../Gift/gift.css'

function plusYears(n: number) {
  const d = new Date()
  d.setFullYear(d.getFullYear() + n)
  const p = (x: number) => String(x).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

export default function TimeCapsulePage() {
  const babyId = Number(useParams().babyId)
  const [items, setItems] = useState<CapsuleItem[]>([])
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [unlock, setUnlock] = useState(plusYears(18))
  const [mediaKey, setMediaKey] = useState('')
  const [editId, setEditId] = useState(0)
  const [msg, setMsg] = useState('')

  async function load() {
    const res = await giftAPI.listCapsules(babyId)
    if (res.error_code === 0) setItems(res.items || [])
  }

  useEffect(() => {
    void load()
  }, [babyId])

  async function onFile(file: File) {
    const key = `capsule/${Date.now()}-${file.name.replace(/[^\w.]+/g, '_')}`
    const res = await uploadOneFile(`${apiConfig.host}${apiConfig.seaweedfsUploadEndpoint}`, `baby-growth/${key}`, file, file.name)
    if (res.error_code !== 0 || !res.key) {
      setMsg(res.error_msg || '上传失败')
      return
    }
    setMediaKey(res.key)
    setMsg('附件已上传，保存后封存')
  }

  async function save() {
    const res = await giftAPI.saveCapsule({
      id: editId || undefined,
      baby_id: babyId,
      title,
      body,
      media_key: mediaKey,
      unlock_at: unlock,
    })
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '保存失败')
      return
    }
    setTitle('')
    setBody('')
    setMediaKey('')
    setEditId(0)
    setMsg('已封存')
    await load()
  }

  async function edit(id: number) {
    const res = await giftAPI.editCapsule(id)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '只能由写信人修改')
      return
    }
    setEditId(id)
    setTitle(res.title || '')
    setBody(res.body || '')
    setUnlock(res.unlock_at || unlock)
    setMediaKey(res.media_key || '')
  }

  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>时光胶囊</h1>
      <p className="gift-muted">解锁日前列表不展示正文。写信人可以改内容和日期，打开修改时才会看到原文。</p>
      <div className="gift-card">
        <input className="gift-input" placeholder="标题" value={title} onChange={(e) => setTitle(e.target.value)} />
        <textarea className="gift-area" style={{ marginTop: 8 }} placeholder="想对宝宝说的话" value={body} onChange={(e) => setBody(e.target.value)} />
        <div className="gift-row" style={{ marginTop: 8 }}>
          <label>解锁日 <input className="gift-input" type="date" value={unlock} onChange={(e) => setUnlock(e.target.value)} /></label>
          <button className="gift-btn ghost" type="button" onClick={() => setUnlock(plusYears(1))}>1 岁生日</button>
          <button className="gift-btn ghost" type="button" onClick={() => setUnlock(plusYears(18))}>18 岁</button>
        </div>
        <div className="gift-row" style={{ marginTop: 8 }}>
          <input type="file" accept="audio/*,video/*,image/*" onChange={(e) => e.target.files?.[0] && void onFile(e.target.files[0])} />
          {mediaKey && <span className="gift-muted">已附文件</span>}
          <button className="gift-btn" type="button" onClick={() => void save()}>{editId ? '保存修改' : '封存'}</button>
        </div>
        {msg && <p className="gift-msg">{msg}</p>}
      </div>
      {items.map((it) => (
        <article key={it.id} className="gift-card">
          <strong>{it.title}</strong>
          <div className="gift-muted">{it.locked ? `🔒 ${it.unlock_at} 解锁` : `已于 ${it.unlock_at} 打开`}</div>
          {it.locked ? <div className="cap-lock">信件封存中</div> : <p>{it.body}</p>}
          {!it.locked && it.media_key && <a href={mediaURL(it.media_key)}>打开附件</a>}
          {it.mine && (
            <button className="gift-btn ghost" type="button" onClick={() => void edit(it.id)}>修改内容和日期</button>
          )}
        </article>
      ))}
    </div>
  )
}
