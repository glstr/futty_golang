import { useState, useMemo, useEffect } from 'react'
import { apiConfig } from '../config/api'
import './Material.css'

interface PictureItem {
  id: number
  filename: string
  ext: string
  mime_type: string
  size_bytes: number
  width: number
  height: number
  md5: string
  file_path: string
  file_path_abs: string
  access_url: string
  address_info: string
  latitude: number
  longitude: number
  status: number
  mtime_ms: number
  created_at: number
  updated_at: number
  remark: string
}

interface MaterialItem {
  id: number
  imageUrl: string
  title: string
  description: string
  author: string
  date: string
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / 1024 / 1024).toFixed(2) + ' MB'
}

function formatDate(ms: number): string {
  if (!ms) return '-'
  const d = new Date(ms)
  const pad = (n: number) => (n < 10 ? '0' + n : String(n))
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function joinBase(base: string, relativeOrAbs: string): string {
  if (/^https?:\/\//i.test(relativeOrAbs)) {
    return relativeOrAbs
  }
  if (!relativeOrAbs) {
    return base
  }
  const cleanBase = base.replace(/\/+$/, '')
  const rel = /^\//.test(relativeOrAbs) ? relativeOrAbs : '/' + relativeOrAbs
  return cleanBase + rel
}

function pictureToMaterial(p: PictureItem): MaterialItem {
  let img: string
  if (p.access_url && /^https?:\/\//i.test(p.access_url)) {
    img = p.access_url
  } else if (p.access_url && /^\//.test(p.access_url)) {
    img = joinBase(apiConfig.baseURL, p.access_url)
  } else if (p.file_path_abs && /^data\/picture\//.test(p.file_path)) {
    img = joinBase(apiConfig.baseURL, `/static/picture/${encodeURIComponent(p.filename || '')}`)
  } else if (p.file_path_abs) {
    img = joinBase(apiConfig.baseURL, `/static/user_picture/${encodeURIComponent(p.filename || '')}`)
  } else {
    img = joinBase(apiConfig.baseURL, `/static/picture/${encodeURIComponent(p.filename || '')}`)
  }
  const parts: string[] = []
  if (p.mime_type) parts.push(p.mime_type)
  if (p.width && p.height) parts.push(`${p.width} × ${p.height}`)
  parts.push(formatSize(p.size_bytes))
  if (p.ext) parts.push(p.ext.toUpperCase())
  return {
    id: p.id,
    imageUrl: img,
    title: p.filename || `picture_${p.id}`,
    description: parts.join(' · '),
    author: p.md5 ? 'MD5: ' + p.md5.slice(0, 8) + '…' : 'local',
    date: formatDate(p.mtime_ms || p.updated_at || p.created_at),
  }
}

function Material() {
  const [keyword, setKeyword] = useState('')
  const [extFilter, setExtFilter] = useState('')
  const [materialData, setMaterialData] = useState<MaterialItem[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [page, setPage] = useState(1)
  const [pageSize] = useState(20)
  const [total, setTotal] = useState(0)
  const [allExts, setAllExts] = useState<string[]>([])

  useEffect(() => {
    const fetchMaterials = async () => {
      try {
        setIsLoading(true)
        const qs = new URLSearchParams({
          page: String(page),
          page_size: String(pageSize),
        })
        if (keyword.trim()) qs.set('keyword', keyword.trim())
        if (extFilter) qs.set('ext', extFilter)
        const response = await fetch(`${apiConfig.baseURL}/snow/get_picture_list?${qs.toString()}`)
        const data = await response.json()

        if (data.error_code === 0 && Array.isArray(data.list)) {
          setMaterialData(data.list.map((p: PictureItem) => pictureToMaterial(p)))
          setTotal(typeof data.total === 'number' ? data.total : data.list.length)
          const exts = new Set<string>()
          data.list.forEach((p: PictureItem) => {
            if (p.ext) exts.add(p.ext.toLowerCase())
          })
          setAllExts((prev) => {
            const merged = new Set(prev)
            exts.forEach((e) => merged.add(e))
            return Array.from(merged).sort()
          })
        } else {
          setError(data.error_msg || '获取数据失败')
        }
      } catch (err) {
        setError('网络请求失败，请稍后重试')
        console.error('Fetch picture list error:', err)
      } finally {
        setIsLoading(false)
      }
    }

    fetchMaterials()
  }, [keyword, extFilter, page, pageSize])

  const filteredList = useMemo(() => {
    const k = keyword.trim().toLowerCase()
    if (!k) {
      return materialData
    }
    return materialData.filter((item) => {
      const text =
        item.title +
        item.description +
        item.author +
        item.date
      return text.toLowerCase().includes(k)
    })
  }, [keyword, materialData])

  const totalPages = Math.max(1, Math.ceil(total / pageSize))

  if (isLoading) {
    return (
      <div className="material-container">
        <div className="material-loading">加载中...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="material-container">
        <div className="material-error">
          <p>{error}</p>
          <button onClick={() => window.location.reload()} className="retry-button">
            重试
          </button>
        </div>
      </div>
    )
  }

  return (
    <div className="material-container">
      <div className="material-header">
        <h1>素材展示</h1>
        <p className="material-subtitle">
          本地图片素材库 · 共 {total} 张 · 当前第 {page} / {totalPages} 页
        </p>
      </div>

      <div className="material-search">
        <input
          type="text"
          className="material-search-input"
          placeholder="搜索文件名、尺寸、MD5 等"
          value={keyword}
          onChange={(e) => {
            setKeyword(e.target.value)
            setPage(1)
          }}
        />
        {allExts.length > 0 && (
          <select
            className="material-search-input"
            style={{ maxWidth: 180, marginLeft: 12 }}
            value={extFilter}
            onChange={(e) => {
              setExtFilter(e.target.value)
              setPage(1)
            }}
          >
            <option value="">全部格式</option>
            {allExts.map((ext) => (
              <option key={ext} value={ext}>
                {ext.toUpperCase()}
              </option>
            ))}
          </select>
        )}
      </div>

      <div className="material-grid">
        {filteredList.map((item) => (
          <div key={item.id} className="material-card">
            <div className="material-image-wrapper">
              <img src={item.imageUrl} alt={item.title} className="material-image" loading="lazy" />
            </div>
            <div className="material-card-body">
              <h2 className="material-title">{item.title}</h2>
              <p className="material-description">{item.description}</p>
              <div className="material-meta">
                <span className="material-author">{item.author}</span>
                <span className="material-date">{item.date}</span>
              </div>
            </div>
          </div>
        ))}
        {filteredList.length === 0 && (
          <div className="material-empty">未找到匹配的素材，请尝试其他关键词</div>
        )}
      </div>

      {totalPages > 1 && (
        <div className="material-pager">
          <button
            className="pager-btn"
            disabled={page <= 1}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
          >
            上一页
          </button>
          <span className="pager-info">
            第 {page} / {totalPages} 页
          </span>
          <button
            className="pager-btn"
            disabled={page >= totalPages}
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
          >
            下一页
          </button>
        </div>
      )}
    </div>
  )
}

export default Material
