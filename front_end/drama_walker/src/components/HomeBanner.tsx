import { Link } from 'react-router-dom'
import type { CatalogItem } from '../config/api'

export type HomeBannerBlock = {
  title: string
  items: CatalogItem[]
}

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

export function HomeCard({ item }: { item: CatalogItem }) {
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

export default function HomeBanner({ banners }: { banners: HomeBannerBlock[] }) {
  return (
    <>
      {banners.map((banner, idx) => (
        <section className="section" key={`${banner.title}-${idx}`} aria-label={banner.title}>
          <h2>{banner.title}</h2>
          {banner.items.length === 0 ? (
            <p className="state">暂无内容</p>
          ) : (
            <div className="trend-grid">
              {banner.items.slice(0, 9).map((it) => (
                <HomeCard key={it.id} item={it} />
              ))}
            </div>
          )}
        </section>
      ))}
    </>
  )
}
