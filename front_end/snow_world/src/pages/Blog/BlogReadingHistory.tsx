import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { blogAPI, type BlogReadingItem } from '../../config/api'
import { blogDeviceKey } from './blogDevice'
import './Blog.css'

function BlogReadingHistory() {
  const [list, setList] = useState<BlogReadingItem[]>([])
  const [msg, setMsg] = useState('')

  useEffect(() => {
    void (async () => {
      const r = await blogAPI.readingList(blogDeviceKey())
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '加载失败')
        return
      }
      setList(r.list || [])
    })()
  }, [])

  return (
    <div className="blog-root">
      <div className="blog-wrap">
        <Link className="blog-back" to="/blog">
          ← 返回博客
        </Link>
        <div className="blog-header">
          <div>
            <h1>阅读记录</h1>
            <p className="blog-sub">最近读过的文章，可继续读</p>
          </div>
        </div>
        {msg && <p className="blog-err">{msg}</p>}
        {list.length === 0 ? (
          <div className="blog-empty">还没有阅读记录。打开一篇已发布文章开始阅读。</div>
        ) : (
          <div className="blog-list">
            {list.map((item) => (
              <Link key={`${item.post_id}-${item.last_read_at}`} className="blog-card" to={`/blog/${item.post_id}`}>
                {item.cover_url ? (
                  <img className="blog-card-cover" src={item.cover_url} alt="" />
                ) : (
                  <div className="blog-card-cover placeholder">📖</div>
                )}
                <div>
                  <h2>{item.title || '无标题'}</h2>
                  <div className="blog-meta">
                    进度 {item.progress_pct}% · {new Date(item.last_read_at).toLocaleString()} · 继续读 →
                  </div>
                </div>
              </Link>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

export default BlogReadingHistory
