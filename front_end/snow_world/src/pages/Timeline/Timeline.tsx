import { useParams, Link } from 'react-router-dom'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { babyAPI, recordAPI, accountAPI, apiConfig } from '../../config/api'
import type { MediaItem, RecordEntry, RecordListResp } from '../../config/api'
import { calcAgeText } from '../../utils/baby-growth/calc'
import RecordComposer from './components/RecordComposer'
import FilterBar, { defaultFilter } from './components/FilterBar'
import type { FilterState } from './components/FilterBar'
import CommentSection from './components/CommentSection'
import PhotoViewer from './components/PhotoViewer'
import './Timeline.css'
import '../Gift/gift.css'

import { currentUserId } from '../../utils/accountSession'
import { listOfflineDrafts, removeOfflineDraft, type OfflineDraft } from '../../utils/offlineDraft'

function publisherText(r: RecordEntry): string {
  const p = r.publisher
  if (p?.identity_label && p.username) return `${p.identity_label} · ${p.username}`
  if (p?.username) return p.username
  return ''
}

function canManageRecord(r: RecordEntry): boolean {
  const me = currentUserId()
  if (!me) return false
  return (r.publisher?.user_id || r.publisher_user_id) === me
}

function toComposerMedia(
  list: NonNullable<RecordListResp['media']>[number] | undefined,
): MediaItem[] {
  if (!list) return []
  const out: MediaItem[] = []
  for (const m of list) {
    const mt = m.media_type
    if (mt !== 1 && mt !== 2 && mt !== 3) continue
    if (!m.storage_key || !m.sha256) continue
    out.push({
      media_type: mt,
      storage_key: m.storage_key,
      sha256: m.sha256,
      size_bytes: m.size_bytes,
      width_px: m.width_px,
      height_px: m.height_px,
      duration_seconds: m.duration_seconds,
      mime: m.mime,
      exif_json: m.exif_json,
      sort_index: m.sort_index,
    })
  }
  return out
}

const TYPE_LABEL: Record<number, string> = { 1: '图文', 2: '视频', 3: '纯文', 8: '音频' }

/* ---- helpers ---- */

function fmtTime(ms: number | undefined): string {
  if (!ms || ms <= 0) return ''
  const d = new Date(ms)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function truncate(s: string | undefined, n: number): string {
  if (!s) return ''
  return s.length > n ? s.slice(0, n) + '…' : s
}

function buildMediaUrl(storageKey: string): string {
  const idx = storageKey.indexOf('/')
  if (idx === -1) return ''
  const container = storageKey.slice(0, idx)
  const key = storageKey.slice(idx + 1)
  return `${apiConfig.host}/snow/file/download?container=${encodeURIComponent(container)}&key=${encodeURIComponent(key)}`
}

/* ---- grouped record structure ---- */

type MonthGroup = { month: number; records: RecordEntry[] }
type YearGroup = { year: number; months: MonthGroup[] }

function groupRecords(records: RecordEntry[]): YearGroup[] {
  const sorted = [...records].sort((a, b) => {
    const ta = a.publish_at ?? a.created_at ?? 0
    const tb = b.publish_at ?? b.created_at ?? 0
    return tb - ta // newest first
  })

  const map = new Map<number, Map<number, RecordEntry[]>>()
  for (const r of sorted) {
    const ts = r.publish_at ?? r.created_at ?? 0
    if (ts <= 0) continue
    const d = new Date(ts)
    const y = d.getFullYear()
    const m = d.getMonth() + 1
    if (!map.has(y)) map.set(y, new Map())
    const mMap = map.get(y)!
    if (!mMap.has(m)) mMap.set(m, [])
    mMap.get(m)!.push(r)
  }

  const result: YearGroup[] = []
  const years = [...map.keys()].sort((a, b) => b - a)
  for (const y of years) {
    const months: MonthGroup[] = []
    const mMap = map.get(y)!
    const mKeys = [...mMap.keys()].sort((a, b) => b - a)
    for (const m of mKeys) {
      months.push({ month: m, records: mMap.get(m)! })
    }
    result.push({ year: y, months })
  }
  return result
}

/* ---- component ---- */

export type TimelineProps = {
  babyId?: number
  embedded?: boolean
  reloadToken?: number
}

function Timeline({ babyId: babyIdProp, embedded = false, reloadToken = 0 }: TimelineProps = {}) {
  const { babyId } = useParams<{ babyId: string }>()
  const bid = Number(babyIdProp ?? babyId) || 0

  const [babyName, setBabyName] = useState('')
  const [birthDate, setBirthDate] = useState('')
  const [ageText, setAgeText] = useState('')

  const [records, setRecords] = useState<RecordEntry[]>([])
  const [mediaMap, setMediaMap] = useState<RecordListResp['media']>(undefined)
  const [loading, setLoading] = useState(true)
  const [toast, setToast] = useState<{ type: 'ok' | 'err'; msg: string } | null>(null)
  const [composerOpen, setComposerOpen] = useState(false)
  const [editing, setEditing] = useState<{ record: RecordEntry; media: MediaItem[] } | null>(null)
  const [canWrite, setCanWrite] = useState(false)
  const [photo, setPhoto] = useState<{ urls: string[]; index: number } | null>(null)

  // search
  const [keyword, setKeyword] = useState('')
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  // filter
  const [filter, setFilter] = useState<FilterState>({ ...defaultFilter })

  useEffect(() => {
    if (!toast) return
    const t = setTimeout(() => setToast(null), 2500)
    return () => clearTimeout(t)
  }, [toast])

  // extract all existing tags from records
  const existingTags = useMemo(() => {
    const all: string[] = []
    for (const r of records) {
      if (r.tags) {
        for (const t of r.tags) {
          if (!all.includes(t)) all.push(t)
        }
      }
    }
    return all.sort()
  }, [records])

  const grouped = useMemo(() => groupRecords(records), [records])

  // compute timeStart/timeEnd from filter.timeRange
  const timeRangeMs = useMemo(() => {
    if (filter.timeRange === 'all') return { timeStart: undefined, timeEnd: undefined }
    const now = Date.now()
    if (filter.timeRange === '30d') {
      return { timeStart: now - 30 * 86400000, timeEnd: now }
    }
    return { timeStart: now - 365 * 86400000, timeEnd: now }
  }, [filter.timeRange])

  const load = useCallback(async () => {
    if (!bid) return
    setLoading(true)
    try {
      const opts: Parameters<typeof recordAPI.list>[4] = {}
      if (keyword.trim()) opts.keyword = keyword.trim()
      if (timeRangeMs.timeStart !== undefined) opts.timeStart = timeRangeMs.timeStart
      if (timeRangeMs.timeEnd !== undefined) opts.timeEnd = timeRangeMs.timeEnd
      if (filter.types.length > 0) opts.types = filter.types
      if (filter.tags.length > 0) {
        opts.tags = filter.tags
        opts.tagLogic = filter.tagLogic
      }

      const r = await recordAPI.list(bid, currentUserId(), 1, 30, Object.keys(opts).length > 0 ? opts : undefined)
      if (r.error_code !== 0) {
        setToast({ type: 'err', msg: `${r.error_code}: ${r.error_msg}` })
        return
      }
      setRecords(r.list ?? [])
      setMediaMap(r.media)
    } catch (e) {
      setToast({ type: 'err', msg: `加载失败：${(e as Error).message}` })
    } finally {
      setLoading(false)
    }
  }, [bid, keyword, timeRangeMs, filter.types, filter.tags, filter.tagLogic])

  useEffect(() => {
    void accountAPI.me().then((r) => {
      if (r.error_code !== 0) return
      setCanWrite(r.role !== 3)
    }).catch(() => {})
  }, [])

  // load baby info once
  useEffect(() => {
    if (!bid) return
    void babyAPI.list(currentUserId()).then((br) => {
      const baby = (br.list ?? []).find((b) => b.id === bid)
      if (baby) {
        setBabyName(baby.nickname || baby.name || `宝宝#${bid}`)
        setBirthDate(baby.birthDate || '')
      }
    }).catch(() => {})
  }, [bid])

  // update age text
  useEffect(() => {
    if (!birthDate) {
      setAgeText('')
      return
    }
    try {
      setAgeText(calcAgeText(birthDate))
    } catch {
      setAgeText('')
    }
    const iv = setInterval(() => {
      try {
        setAgeText(calcAgeText(birthDate))
      } catch { /* ignore */ }
    }, 60000)
    return () => clearInterval(iv)
  }, [birthDate])

  // load records whenever deps change
  useEffect(() => {
    void load()
  }, [load])

  useEffect(() => {
    if (!reloadToken) return
    void load()
  }, [reloadToken, load])

  // debounced search
  function onSearchInput(v: string) {
    setKeyword(v)
    if (debounceRef.current) clearTimeout(debounceRef.current)
    debounceRef.current = setTimeout(() => {
      void load()
    }, 300)
  }

  function onFilterChange(f: FilterState) {
    setFilter(f)
  }

  if (!bid) {
    return (
      <div className="tl-root">
        <div className="tl-empty-state">未指定宝宝 ID，请从宝宝手账页面进入。</div>
      </div>
    )
  }

  function openCreate() {
    setEditing(null)
    setComposerOpen(true)
  }

  function openEdit(r: RecordEntry) {
    setEditing({ record: r, media: toComposerMedia(mediaMap?.[r.id]) })
    setComposerOpen(true)
  }

  function closeComposer() {
    setComposerOpen(false)
    setEditing(null)
  }

  async function onDelete(id: number) {
    if (!window.confirm('删除这条记录？删除后时间轴上不再显示。')) return
    try {
      const r = await recordAPI.delete({ id, owner_user_id: currentUserId() })
      if (r.error_code !== 0 || !r.success) {
        setToast({ type: 'err', msg: r.error_msg || '删除失败' })
        return
      }
      setToast({ type: 'ok', msg: '记录已删除' })
      await load()
    } catch (e) {
      setToast({ type: 'err', msg: (e as Error).message })
    }
  }

  // ---- render cards ---- 
  const renderCard = (r: RecordEntry) => {
    const ts = r.publish_at ?? r.created_at ?? 0
    const isImage = r.type === 1
    const isVideo = r.type === 2
    const isAudio = r.type === 8
    const mediaList = mediaMap?.[r.id]
    const audioList = (mediaList ?? []).filter((m) => m.media_type === 3)

    return (
      <div key={r.id} className="tl-card">
        {/* media preview */}
        {isImage && mediaList && mediaList.length > 0 && (
          <div className="tl-card-media">
            <div className="tl-media-grid">
              {(mediaList.length > 3 ? mediaList.slice(0, 2) : mediaList).map((m, i) => (
                <button
                  key={m.id ?? i}
                  type="button"
                  className="tl-media-open"
                  onClick={() => setPhoto({ urls: mediaList.map((item) => buildMediaUrl(item.storage_key)), index: i })}
                >
                  <img
                    className="tl-media-thumb"
                    src={buildMediaUrl(m.storage_key)}
                    alt="查看大图"
                    loading="lazy"
                  />
                </button>
              ))}
              {mediaList.length > 3 && (
                <button
                  type="button"
                  className="tl-media-more"
                  onClick={() => setPhoto({ urls: mediaList.map((item) => buildMediaUrl(item.storage_key)), index: 2 })}
                >
                  +{mediaList.length - 2}
                </button>
              )}
            </div>
          </div>
        )}
        {isVideo && mediaList && mediaList.length > 0 && (
          <div className="tl-card-media">
            <video
              className="tl-media-video"
              src={buildMediaUrl(mediaList[0].storage_key)}
              controls
              preload="metadata"
            />
          </div>
        )}
        {(isAudio || audioList.length > 0) && audioList.length > 0 && (
          <div className="tl-card-media">
            {audioList.map((m, i) => (
              <audio
                key={m.id ?? i}
                className="tl-media-audio"
                src={buildMediaUrl(m.storage_key)}
                controls
                preload="metadata"
              />
            ))}
          </div>
        )}

        {/* content */}
        {r.content && (
          <div className="tl-card-body">{truncate(r.content, 80)}</div>
        )}

        {/* tags */}
        {r.tags && r.tags.length > 0 && (
          <div className="tl-card-tags">
            {r.tags.map((t, i) => (
              <span key={`${t}-${i}`} className="tl-tag-pill">#{t}</span>
            ))}
          </div>
        )}

        {/* meta row */}
        <div className="tl-card-meta">
          <div className="tl-card-meta-left">
            {r.mood && <span className="tl-mood">{r.mood}</span>}
            {r.weather && <span className="tl-weather">{r.weather}</span>}
            {r.location && <span className="tl-loc">📍 {r.location}</span>}
          </div>
          <span className="tl-card-time">{fmtTime(ts)}</span>
        </div>
        {(publisherText(r) || canManageRecord(r)) && (
          <div className="tl-card-foot">
            <span className="tl-publisher">{publisherText(r)}</span>
            {canManageRecord(r) && (
              <div className="tl-card-actions">
                <button type="button" className="tl-edit-btn" onClick={() => openEdit(r)}>
                  编辑
                </button>
                <button type="button" className="tl-delete-btn" onClick={() => void onDelete(r.id)}>
                  删除
                </button>
              </div>
            )}
          </div>
        )}
        <CommentSection recordId={r.id} />

        {/* type badge */}
        <span className="tl-card-type-badge">{TYPE_LABEL[r.type] || '记录'}</span>
      </div>
    )
  }

  return (
    <div className={`tl-root${embedded ? ' tl-embedded' : ''}`}>
      {!embedded && babyName && ageText && (
        <div className="tl-age-bar">
          👶 {babyName} 今天已经 {ageText} 啦 ✨
        </div>
      )}

      {!embedded && (
        <div className="tl-header">
          <div className="tl-header-left">
            <h1>📜 {babyName} 的成长时间轴</h1>
            <Link to="/baby" className="tl-back-btn">← 返回宝宝手账</Link>
          </div>
        </div>
      )}
      <OfflineBar babyId={bid} onSent={() => void load()} />

      {/* search bar */}
      <div className="tl-search-wrap">
        <span className="tl-search-icon">🔍</span>
        <input
          className="tl-search-input"
          value={keyword}
          onChange={(e) => onSearchInput(e.target.value)}
          placeholder="搜索记录..."
        />
      </div>

      {/* filter bar */}
      <FilterBar value={filter} onChange={onFilterChange} existingTags={existingTags} />

      {canWrite && (
        <div className="tl-write-bar">
          <button type="button" className="tl-add-inline" onClick={openCreate}>
            ＋ 添加记录
          </button>
        </div>
      )}

      {/* content */}
      {loading ? (
        <div className="tl-loading">🌀 加载中...</div>
      ) : records.length === 0 ? (
        <div className="tl-empty-state">
          <div className="tl-empty-illu">📝</div>
          <p>宝宝还没写这条呢～</p>
          {canWrite && (
            <button className="tl-empty-btn" onClick={openCreate}>
              去写一条
            </button>
          )}
        </div>
      ) : (
        <div className="tl-masonry">
          {grouped.map((yg) => (
            <div key={yg.year} className="tl-year-block">
              <div className="tl-year-sep">{yg.year} 年</div>
              {yg.months.map((mg) => (
                <div key={`${yg.year}-${mg.month}`} className="tl-month-block">
                  <div className="tl-month-badge">{mg.month} 月</div>
                  <div className="tl-cards">
                    {mg.records.map(renderCard)}
                  </div>
                </div>
              ))}
            </div>
          ))}
        </div>
      )}

      {canWrite && (
        <button className="tl-add-btn" onClick={openCreate} title="添加记录">＋</button>
      )}

      {/* composer modal */}
      {composerOpen && (
        <RecordComposer
          babyId={bid}
          publisherUserId={currentUserId()}
          onClose={closeComposer}
          onCreated={() => { closeComposer(); void load() }}
          existingTags={existingTags}
          editRecord={editing?.record}
          editMedia={editing?.media}
        />
      )}

      {photo && (
        <PhotoViewer
          urls={photo.urls}
          index={photo.index}
          onIndex={(index) => setPhoto({ urls: photo.urls, index })}
          onClose={() => setPhoto(null)}
        />
      )}

      {/* toast */}
      {toast && (
        <div className={`tl-toast ${toast.type}`}>{toast.msg}</div>
      )}
    </div>
  )
}

export default Timeline

function OfflineBar({ babyId, onSent }: { babyId: number; onSent: () => void }) {
  const [drafts, setDrafts] = useState<OfflineDraft[]>([])
  useEffect(() => {
    listOfflineDrafts(babyId).then(setDrafts).catch(() => setDrafts([]))
  }, [babyId])
  if (!drafts.length) return null
  return (
    <div className="gift-card" style={{ margin: '12px 16px' }}>
      {drafts.map((d) => (
        <button
          key={d.id}
          type="button"
          className="gift-btn"
          onClick={() => {
            void recordAPI.create({
              baby_id: babyId,
              publisher_user_id: currentUserId(),
              type: 3,
              content: d.content,
              publish_at: d.createdAt,
            }).then(async (r) => {
              if (r.error_code !== 0) return
              await removeOfflineDraft(d.id)
              setDrafts((list) => list.filter((x) => x.id !== d.id))
              onSent()
            })
          }}
        >
          发出离线草稿：{d.content.slice(0, 24)}
        </button>
      ))}
    </div>
  )
}