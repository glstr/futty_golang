import { Link, Navigate, useParams } from 'react-router-dom'
import {
  getWallCategory,
  resolveItemLink,
  type WallItem,
} from '../config/wallCategories'
import './Profile.css'

const ENABLE_BABY = import.meta.env.VITE_ENABLE_BABY !== 'false'

function ItemCard({ item }: { item: WallItem }) {
  const link = resolveItemLink(item)
  const btn =
    link.kind === 'route' ? (
      <Link to={link.to} className="baby-entry-btn">
        进入 →
      </Link>
    ) : (
      <a className="baby-entry-btn" href={link.href} target="_blank" rel="noreferrer">
        打开 →
      </a>
    )

  return (
    <section className="profile-section baby-entry-card">
      <div className="baby-entry-left">
        <div className="baby-entry-emoji">
          <span className="baby-emoji-main">{item.emoji}</span>
        </div>
        <div className="baby-entry-text">
          <h2 className="baby-entry-title">{item.title}</h2>
          <p className="baby-entry-desc">{item.desc}</p>
          <div className="baby-entry-tags">
            {item.tags.map((t, i) => (
              <span
                key={t}
                className={`baby-entry-tag${i === 0 ? ' zodiac' : i === 1 ? ' star' : ''}`}
              >
                {t}
              </span>
            ))}
          </div>
        </div>
      </div>
      {btn}
    </section>
  )
}

function CategoryHub() {
  const { slug = '' } = useParams<{ slug: string }>()
  const cat = getWallCategory(slug)

  if (!cat || (cat.requireBaby && !ENABLE_BABY)) {
    return <Navigate to="/" replace />
  }

  const items = cat.items.filter((it) => ENABLE_BABY || !it.requireBaby)

  return (
    <div className="profile-container">
      <div className="profile-header">
        <p className="wall-hub-back">
          <Link to="/">← 作品墙</Link>
        </p>
        <div className="profile-avatar">
          <div className="avatar-circle">
            <span className="avatar-text">{cat.emoji}</span>
          </div>
        </div>
        <h1 className="profile-name">{cat.title}</h1>
        <p className="profile-bio">{cat.desc}</p>
      </div>

      <div className="profile-content">
        {items.map((item) => (
          <ItemCard key={item.id} item={item} />
        ))}
      </div>
    </div>
  )
}

export default CategoryHub
