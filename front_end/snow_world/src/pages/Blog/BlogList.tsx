import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { blogAPI, type BlogPost } from '../../config/api'
import { loadSession } from '../../utils/accountSession'
import './Blog.css'

function BlogList() {
  const [list, setList] = useState<BlogPost[]>([])
  const [msg, setMsg] = useState('')
  const loggedIn = !!loadSession()?.token

  async function reload() {
    const r = await blogAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setList(r.list || [])
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  async function onDelete(item: BlogPost) {
    if (!window.confirm(`确认删除「${item.title}」？`)) return
    const r = await blogAPI.remove(item.id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败（需登录作者）')
      return
    }
    await reload()
  }

  return (
    <div className="blog-root">
      <div className="blog-wrap">
        <Link className="blog-back" to="/">
          ← 返回作品墙
        </Link>
        <div className="blog-header">
          <div>
            <h1>个人博客</h1>
            <p className="blog-sub">写文章、发布与阅读 · Medium 阅读质感 · Ghost 发布开关</p>
          </div>
          <div className="blog-actions">
            <Link className="blog-ghost" to="/blog/history">
              阅读记录
            </Link>
            {loggedIn ? (
              <Link className="blog-btn" to="/blog/new">
                写文章
              </Link>
            ) : (
              <Link className="blog-ghost" to="/baby">
                登录后写作
              </Link>
            )}
          </div>
        </div>
        {msg && <p className="blog-err">{msg}</p>}
        {list.length === 0 ? (
          <div className="blog-empty">还没有文章。登录后点「写文章」开始第一篇草稿。</div>
        ) : (
          <div className="blog-list">
            {list.map((item) => (
              <div key={item.id} className="blog-card" style={{ display: 'grid' }}>
                <Link to={`/blog/${item.id}`} style={{ display: 'contents', color: 'inherit', textDecoration: 'none' }}>
                  {item.cover_url ? (
                    <img className="blog-card-cover" src={item.cover_url} alt="" />
                  ) : (
                    <div className="blog-card-cover placeholder">✎</div>
                  )}
                  <div>
                    <h2>
                      <span className={`blog-badge ${item.status === 'draft' ? 'draft' : ''}`}>
                        {item.status === 'draft' ? '草稿' : '已发布'}
                      </span>
                      {item.title || '无标题'}
                    </h2>
                    {item.subtitle ? <p>{item.subtitle}</p> : null}
                    <div className="blog-meta">
                      约 {item.read_minutes || 1} 分钟 · {item.word_count || 0} 字
                      {item.is_author ? ` · PV ${item.pv || 0}` : ''}
                    </div>
                  </div>
                </Link>
                {item.is_author ? (
                  <div className="blog-actions" style={{ gridColumn: '1 / -1', justifyContent: 'flex-end' }}>
                    <Link className="blog-ghost" to={`/blog/${item.id}/edit`}>
                      编辑
                    </Link>
                    <button type="button" className="blog-btn danger" onClick={() => void onDelete(item)}>
                      删除
                    </button>
                  </div>
                ) : null}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

export default BlogList
