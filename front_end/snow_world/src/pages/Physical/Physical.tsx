import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import apiConfig from '../../config/api.config'
import { exploreAPI } from '../../config/api'
import { uploadOneFile } from '../../utils/baby-growth/mediaUploader'
import '../Gift/gift.css'

const KINDS = [
  { id: 'footprint', label: '脚印' },
  { id: 'hair', label: '胎毛' },
  { id: 'birth_cert', label: '出生证' },
  { id: 'vaccine', label: '疫苗本' },
  { id: 'other', label: '其他' },
]

export default function PhysicalPage() {
  const babyId = Number(useParams().babyId)
  const [kind, setKind] = useState('footprint')
  const [title, setTitle] = useState('')
  const [note, setNote] = useState('')
  const [key, setKey] = useState('')
  const [items, setItems] = useState<{ id: number; kind: string; title: string; sha256: string; note: string }[]>([])
  const [msg, setMsg] = useState('')

  async function load() {
    const res = await exploreAPI.physical(babyId)
    if (res.error_code === 0) setItems(res.items || [])
  }

  useEffect(() => {
    void load()
  }, [babyId])

  async function onFile(file: File) {
    const name = `physical/${Date.now()}-${file.name.replace(/[^\w.]+/g, '_')}`
    const res = await uploadOneFile(`${apiConfig.host}${apiConfig.seaweedfsUploadEndpoint}`, `baby-growth/${name}`, file, file.name)
    if (res.error_code !== 0 || !res.key) {
      setMsg(res.error_msg || '上传失败')
      return
    }
    setKey(res.key)
    setMsg('照片已上传，保存时会重算哈希')
  }

  async function save() {
    const res = await exploreAPI.addPhysical({ baby_id: babyId, kind, title, note, storage_key: key })
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '保存失败')
      return
    }
    setTitle('')
    setNote('')
    setKey('')
    setMsg(res.sha256 ? `已存证 ${res.sha256.slice(0, 12)}…` : '已保存')
    await load()
  }

  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>实体物</h1>
      <p className="gift-muted">脚印、胎毛、出生证、疫苗本。照片哈希由服务器按文件重算。</p>
      <div className="gift-card">
        <div className="gift-row">
          {KINDS.map((k) => (
            <button key={k.id} className={`gift-btn${kind === k.id ? '' : ' ghost'}`} type="button" onClick={() => setKind(k.id)}>{k.label}</button>
          ))}
        </div>
        <input className="gift-input" style={{ marginTop: 8 }} placeholder="名称" value={title} onChange={(e) => setTitle(e.target.value)} />
        <textarea className="gift-area" placeholder="备注" value={note} onChange={(e) => setNote(e.target.value)} />
        <input type="file" accept="image/*" onChange={(e) => e.target.files?.[0] && void onFile(e.target.files[0])} />
        <button className="gift-btn" type="button" onClick={() => void save()}>保存存证</button>
      </div>
      {items.map((it) => (
        <article key={it.id} className="gift-card">
          <strong>{it.title}</strong> <span className="gift-muted">{it.kind}</span>
          {it.note && <p>{it.note}</p>}
          {it.sha256 && <p className="gift-muted">sha256 {it.sha256}</p>}
        </article>
      ))}
      {msg && <p className="gift-msg">{msg}</p>}
    </div>
  )
}
