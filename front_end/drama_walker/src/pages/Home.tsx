import { useCallback, useEffect, useRef, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import HomeBanner, { HomeCard, type HomeBannerBlock } from '../components/HomeBanner'
import TabBar from '../components/TabBar'
import { catalogAPI, glstrAPI, type CatalogItem } from '../config/api'
import { t } from '../i18n'

const POPULAR_COUNT = 9
const FIRST_LIMIT = 11
const FEED_BATCH = 2

function reuseBannerItems(items: CatalogItem[], start: number, count: number): CatalogItem[] {
  if (!items.length) return []
  const picked: CatalogItem[] = []
  const seen = new Set<string>()
  for (let i = 0; i < items.length && picked.length < count; i++) {
    const item = items[(start + i) % items.length]
    if (seen.has(item.id)) continue
    seen.add(item.id)
    picked.push(item)
  }
  return picked
}

export default function Home() {
  const nav = useNavigate()
  const [params] = useSearchParams()
  const twoBanners = params.get('banners') === '2'
  const [draft, setDraft] = useState('')
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState('')
  const [popular, setPopular] = useState<CatalogItem[]>([])
  const [secondBanner, setSecondBanner] = useState<CatalogItem[]>([])
  const [feed, setFeed] = useState<CatalogItem[]>([])
  const [hasMore, setHasMore] = useState(false)
  const [feedErr, setFeedErr] = useState('')
  const [feedLoading, setFeedLoading] = useState(false)
  const [retryTick, setRetryTick] = useState(0)
  const sentinelRef = useRef<HTMLDivElement | null>(null)
  const feedRef = useRef<CatalogItem[]>([])
  const hasMoreRef = useRef(false)
  const feedLoadingRef = useRef(false)
  const feedErrRef = useRef('')

  feedRef.current = feed
  hasMoreRef.current = hasMore
  feedLoadingRef.current = feedLoading
  feedErrRef.current = feedErr

  const loadFirst = useCallback(async (cancelled: () => boolean) => {
    setLoading(true)
    setErr('')
    setFeedErr('')
    try {
      await glstrAPI.ensureGuest()
      const r = await catalogAPI.list('', '', { sort: 'heat', offset: 0, limit: FIRST_LIMIT })
      if (cancelled()) return
      if (r.error_code !== 0) throw new Error(r.error_msg || '列表失败')
      const items = r.items || []
      setPopular(items.slice(0, POPULAR_COUNT))
      setSecondBanner(twoBanners ? reuseBannerItems(items, 1, POPULAR_COUNT) : [])
      setFeed(items.slice(POPULAR_COUNT, POPULAR_COUNT + FEED_BATCH))
      const more = r.has_more ?? items.length >= FIRST_LIMIT
      setHasMore(more)
    } catch (e) {
      if (!cancelled()) setErr(e instanceof Error ? e.message : String(e))
    } finally {
      if (!cancelled()) setLoading(false)
    }
  }, [twoBanners])

  useEffect(() => {
    let cancelled = false
    void loadFirst(() => cancelled)
    return () => {
      cancelled = true
    }
  }, [loadFirst, retryTick])

  const loadMore = useCallback(async () => {
    if (feedLoadingRef.current || !hasMoreRef.current || feedErrRef.current) return
    setFeedLoading(true)
    setFeedErr('')
    const offset = POPULAR_COUNT + feedRef.current.length
    try {
      const r = await catalogAPI.list('', '', { sort: 'heat', offset, limit: FEED_BATCH })
      if (r.error_code !== 0) throw new Error(r.error_msg || '列表失败')
      const next = r.items || []
      setFeed((prev) => [...prev, ...next])
      setHasMore(r.has_more ?? false)
    } catch (e) {
      setFeedErr(e instanceof Error ? e.message : String(e))
    } finally {
      setFeedLoading(false)
    }
  }, [])

  useEffect(() => {
    const el = sentinelRef.current
    if (!el || loading || err) return
    const io = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting && !feedErrRef.current) void loadMore()
      },
      { rootMargin: '80px' },
    )
    io.observe(el)
    return () => io.disconnect()
  }, [loadMore, loading, err, hasMore, feed.length, feedErr])

  const runSearch = (word: string) => {
    const text = word.trim()
    setDraft(text)
    if (text) nav(`/search?q=${encodeURIComponent(text)}`)
  }

  const banners: HomeBannerBlock[] = twoBanners
    ? [
        { title: 'popular', items: popular },
        { title: 'featured', items: secondBanner },
      ]
    : [{ title: 'popular', items: popular }]

  return (
    <div className="app-shell has-tab">
      <header className="home-hero">
        <h1 className="brand">Drama walker</h1>
        <p className="home-tagline">the workd of story makes you happy</p>
      </header>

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

      {loading && <p className="state">加载中…</p>}
      {err && (
        <div className="home-fail">
          <p className="state error">{err}</p>
          <button type="button" onClick={() => setRetryTick((n) => n + 1)}>
            重试
          </button>
        </div>
      )}

      {!loading && !err && (
        <>
          <HomeBanner banners={banners} />
          <section className="section" id="feed">
            <h2>you may also like</h2>
            {feed.length > 0 && (
              <div className="feed-grid">
                {feed.map((it) => (
                  <HomeCard key={it.id} item={it} />
                ))}
              </div>
            )}
            {feedErr && (
              <div className="home-fail">
                <p className="state error">{feedErr}</p>
                <button
                  type="button"
                  onClick={() => {
                    feedErrRef.current = ''
                    setFeedErr('')
                    void loadMore()
                  }}
                >
                  重试
                </button>
              </div>
            )}
            {!hasMore && !feedErr && <p className="state">没有更多了</p>}
            {hasMore && <div ref={sentinelRef} className="feed-sentinel" aria-hidden="true" />}
          </section>
        </>
      )}
      <TabBar />
    </div>
  )
}
