import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import TabBar from '../components/TabBar'
import { catalogAPI, glstrAPI, type CatalogItem, type HistoryItem, type HomeModule, type TabConfig } from '../config/api'
import { t } from '../i18n'

const TROPES = ['霸总', '复仇', '狼人', '重生', '契约']
const SEARCH_KEY = 'glstr:search'

function playPath(item: CatalogItem) {
  if (item.type === 'video') return `/play/video/${item.id}`
  if (item.type === 'comic') return `/play/comic/${item.id}`
  return `/play/novel/${item.id}`
}

function genreLabel(item: CatalogItem) {
  switch (item.genre) {
    case 'short_drama':
      return `短剧 · ${item.episode_count || 0} 集`
    case 'short':
      return '短篇'
    case 'long':
      return `长篇 · ${item.chapter_count || 0} 章`
    case 'series':
      return `多集漫画 · ${item.episode_count || 0} 集`
    default:
      return item.type
  }
}

function tropeTags(item?: CatalogItem) {
  return (item?.tags || []).filter((tag) => tag !== '短剧')
}

function forYou(videos: CatalogItem[], cont: HistoryItem | null) {
  if (!cont) return videos.slice(0, 6)
  const src = videos.find((v) => v.id === cont.content_id)
  const tags = new Set(tropeTags(src))
  return [...videos]
    .filter((v) => v.id !== cont.content_id)
    .sort((a, b) => {
      const sa = tropeTags(a).filter((tag) => tags.has(tag)).length
      const sb = tropeTags(b).filter((tag) => tags.has(tag)).length
      if (sb !== sa) return sb - sa
      return (b.heat || 0) - (a.heat || 0)
    })
    .slice(0, 6)
}

function Card({ item }: { item: CatalogItem }) {
  return (
    <Link className="card" to={playPath(item)}>
      <img src={item.cover_url} alt={item.title} loading="lazy" />
      <div className="meta">
        <h3>{item.title}</h3>
        <span className="badge">{genreLabel(item)}</span>
      </div>
    </Link>
  )
}

export default function Home() {
  const nav = useNavigate()
  const [items, setItems] = useState<CatalogItem[]>([])
  const [cont, setCont] = useState<HistoryItem | null>(null)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(true)
  const [draft, setDraft] = useState('')
  const [modules, setModules] = useState<HomeModule[]>([])
  const [tabs, setTabs] = useState<TabConfig[]>([])
  const [history, setHistory] = useState<string[]>(() => {
    try {
      const raw = JSON.parse(localStorage.getItem(SEARCH_KEY) || '[]') as string[]
      return Array.isArray(raw) ? raw.slice(0, 8) : []
    } catch {
      return []
    }
  })

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      setLoading(true)
      setErr('')
      try {
        await glstrAPI.ensureGuest()
        const [r, layout, tabRes] = await Promise.all([
          catalogAPI.list(),
          glstrAPI.configHome(),
          glstrAPI.configTabs(),
        ])
        if (cancelled) return
        if (r.error_code !== 0) throw new Error(r.error_msg || '列表失败')
        const sorted = [...(r.items || [])].sort((a, b) => (b.heat || 0) - (a.heat || 0))
        setItems(sorted)
        if (layout.error_code === 0) setModules(layout.modules || [])
        if (tabRes.error_code === 0) setTabs((tabRes.tabs || []).filter((x) => x.enabled))
        const h = await glstrAPI.historyList()
        if (cancelled) return
        if (h.error_code === 0) {
          const videos = (h.items || [])
            .filter((it) => it.content_type === 'video')
            .sort((a, b) => (b.updated_at || 0) - (a.updated_at || 0))
          setCont(videos[0] || null)
        }
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      } finally {
        if (!cancelled) setLoading(false)
      }
    })()
    return () => {
      cancelled = true
    }
  }, [])

  const trend = useMemo(() => items.slice(0, 9), [items])
  const feed = useMemo(() => items.slice(9), [items])
  const videos = useMemo(
    () => items.filter((it) => it.type === 'video').sort((a, b) => (b.heat || 0) - (a.heat || 0)),
    [items],
  )
  const liked = useMemo(() => forYou(videos, cont), [videos, cont])
  const newer = useMemo(
    () => [...videos].sort((a, b) => (b.released_at || '').localeCompare(a.released_at || '')).slice(0, 6),
    [videos],
  )
  const banner = videos[0]
  const showBanner = modules.find((m) => m.key === 'banner')?.enabled !== false
  const showTrend = modules.find((m) => m.key === 'trend')?.enabled !== false
  const showFeed = modules.find((m) => m.key === 'feed')?.enabled !== false

  const remember = (word: string) => {
    const next = [word, ...history.filter((it) => it !== word)].slice(0, 8)
    setHistory(next)
    localStorage.setItem(SEARCH_KEY, JSON.stringify(next))
  }

  const runSearch = (word: string) => {
    const text = word.trim()
    setDraft(text)
    if (text) {
      remember(text)
      nav(`/search?q=${encodeURIComponent(text)}`)
    }
  }

  return (
    <div className="app-shell has-tab">
      <header className="topbar">
        <div>
          <h1 className="brand">
            Glstr <span>World</span>
          </h1>
          <p>短剧 · 网文 · 漫画</p>
        </div>
      </header>

      {loading && <p className="state">加载中…</p>}
      {err && <p className="state error">{err}</p>}

      {!loading && !err && (
        <>
          <nav className="ep-row" aria-label="tabs">
            {tabs
              .filter((x) => x.key !== 'home')
              .map((x) => (
                <Link key={x.key} to={`/tab/${x.key}`}>
                  {x.display_name}
                </Link>
              ))}
            <Link to="/ops">运营</Link>
          </nav>
          <form
            className="search-row"
            onSubmit={(e) => {
              e.preventDefault()
              runSearch(draft)
            }}
          >
            <input
              value={draft}
              placeholder={t('searchPh')}
              onChange={(e) => setDraft(e.target.value)}
              aria-label={t('searchPh')}
            />
            <button type="submit">{t('search')}</button>
          </form>
          <div className="ep-row">
            {TROPES.map((tag) => (
              <button key={tag} type="button" onClick={() => runSearch(tag)}>
                {tag}
              </button>
            ))}
            {history.map((word) => (
              <button key={word} type="button" onClick={() => runSearch(word)}>
                {word}
              </button>
            ))}
          </div>
          {showBanner && banner && (
            <section className="section" id="banner">
              <h2>{t('banner')}</h2>
              <Card item={banner} />
            </section>
          )}
          {cont && (
            <section className="section" id="continue">
              <h2>{t('continue')}</h2>
              <Link className="continue-card" to={`/play/video/${cont.content_id}?unit=${encodeURIComponent(cont.unit_id)}`}>
                <strong>{cont.title}</strong>
                <span>第 {cont.progress || 1} 集</span>
              </Link>
            </section>
          )}
          <section className="section" id="for-you">
            <h2>{t('forYou')}</h2>
            <div className="shelf">
              {liked.map((it) => (
                <Card key={it.id} item={it} />
              ))}
            </div>
          </section>
          {TROPES.map((tag) => {
            const row = videos.filter((it) => (it.tags || []).includes(tag))
            if (row.length === 0) return null
            return (
              <section className="section" id={`trope-${tag}`} key={tag}>
                <h2>{tag}</h2>
                <div className="shelf">
                  {row.map((it) => (
                    <Card key={it.id} item={it} />
                  ))}
                </div>
              </section>
            )
          })}
          <section className="section" id="newer">
            <h2>{t('newer')}</h2>
            <div className="shelf">
              {newer.map((it) => (
                <Card key={it.id} item={it} />
              ))}
            </div>
          </section>
          {showTrend && (
            <section className="section" id="trend">
              <h2>{t('trending')}</h2>
              <div className="trend-grid">
                {trend.map((it) => (
                  <Card key={it.id} item={it} />
                ))}
              </div>
            </section>
          )}
          {showFeed && (
            <section className="section" id="feed">
              <h2>{t('feed')}</h2>
              {feed.length === 0 ? (
                <p className="state">暂无更多</p>
              ) : (
                <div className="feed-grid">
                  {feed.map((it) => (
                    <Card key={it.id} item={it} />
                  ))}
                </div>
              )}
            </section>
          )}
        </>
      )}
      <TabBar />
    </div>
  )
}
