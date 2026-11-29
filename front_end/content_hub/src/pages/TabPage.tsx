import { useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import TabBar from '../components/TabBar'
import { catalogAPI, glstrAPI, type CatalogItem } from '../config/api'

function playPath(item: CatalogItem) {
  if (item.type === 'video') return `/play/video/${item.id}`
  if (item.type === 'comic') return `/play/comic/${item.id}`
  return `/play/novel/${item.id}`
}

export default function TabPage() {
  const { tabKey = 'rank' } = useParams()
  const [items, setItems] = useState<CatalogItem[]>([])
  const [title, setTitle] = useState(tabKey)

  useEffect(() => {
    ;(async () => {
      await glstrAPI.ensureGuest()
      const tabs = await glstrAPI.configTabs()
      const t = (tabs.tabs || []).find((x) => x.key === tabKey)
      if (t) setTitle(t.display_name)
      const r = await catalogAPI.list('video')
      let list = r.items || []
      if (tabKey === 'rank') {
        list = [...list].sort((a, b) => (b.heat || 0) - (a.heat || 0))
      } else if (tabKey === 'new') {
        list = [...list].sort((a, b) => (b.released_at || '').localeCompare(a.released_at || ''))
      } else if (tabKey === 'category') {
        list = list.filter((x) => (x.tags || []).length > 0)
      }
      setItems(list)
    })()
  }, [tabKey])

  const subtitle = useMemo(() => {
    if (tabKey === 'rank') return '按热度'
    if (tabKey === 'new') return '按上新'
    return '按分类标签'
  }, [tabKey])

  return (
    <div className="app-shell has-tab">
      <h1 className="brand" style={{ fontSize: '1.6rem' }}>
        {title}
      </h1>
      <p className="muted">{subtitle}</p>
      <div className="feed-grid">
        {items.map((it) => (
          <Link className="card" key={it.id} to={playPath(it)}>
            <img src={it.cover_url} alt={it.title} />
            <div className="meta">
              <h3>{it.title}</h3>
            </div>
          </Link>
        ))}
      </div>
      <TabBar />
    </div>
  )
}
