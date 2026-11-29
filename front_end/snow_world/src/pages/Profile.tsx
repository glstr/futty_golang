import { Link } from 'react-router-dom'
import { visibleCategories } from '../config/wallCategories'
import './Profile.css'

const ENABLE_BABY = import.meta.env.VITE_ENABLE_BABY !== 'false'

function Profile() {
  const categories = visibleCategories(ENABLE_BABY)

  return (
    <div className="profile-container">
      <div className="profile-header">
        <div className="profile-avatar">
          <div className="avatar-circle">
            <span className="avatar-text">我</span>
          </div>
        </div>
        <h1 className="profile-name">作品墙</h1>
        <p className="profile-bio">按分类进入作品；同类收拢在同一入口</p>
      </div>

      <div className="profile-content">
        {categories.map((cat) => (
          <section key={cat.slug} className="profile-section baby-entry-card">
            <div className="baby-entry-left">
              <div className="baby-entry-emoji">
                <span className="baby-emoji-main">{cat.emoji}</span>
              </div>
              <div className="baby-entry-text">
                <h2 className="baby-entry-title">{cat.title}</h2>
                <p className="baby-entry-desc">
                  {cat.desc}
                  {cat.items.length > 0 ? ` · ${cat.items.length} 个作品` : ''}
                </p>
                <div className="baby-entry-tags">
                  {cat.tags.map((t, i) => (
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
            <Link to={`/wall/${cat.slug}`} className="baby-entry-btn">
              进入分类 →
            </Link>
          </section>
        ))}
      </div>
    </div>
  )
}

export default Profile
