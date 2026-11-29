import { useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { blogAPI, type BlogPost } from '../../config/api'
import { docToHTML } from './blogContent'
import { blogDeviceKey } from './blogDevice'
import './Blog.css'

function BlogRead() {
  const { id: idParam } = useParams()
  const id = Number(idParam)
  const [post, setPost] = useState<BlogPost | null>(null)
  const [msg, setMsg] = useState('')

  useEffect(() => {
    if (!id) return
    void (async () => {
      const r = await blogAPI.detail(id)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '无法打开文章')
        return
      }
      setPost(r)
      setMsg('')
      if (r.status === 'published') {
        void blogAPI.view(id, blogDeviceKey())
      }
    })()
  }, [id])

  useEffect(() => {
    if (!post || post.status !== 'published') return
    const onScroll = () => {
      const el = document.documentElement
      const max = el.scrollHeight - el.clientHeight
      const pct = max > 0 ? Math.min(100, Math.round((el.scrollTop / max) * 100)) : 0
      void blogAPI.readingUpsert(post.id, pct, blogDeviceKey())
    }
    let t: number | null = null
    const handler = () => {
      if (t) window.clearTimeout(t)
      t = window.setTimeout(onScroll, 800)
    }
    window.addEventListener('scroll', handler, { passive: true })
    onScroll()
    return () => {
      window.removeEventListener('scroll', handler)
      if (t) window.clearTimeout(t)
    }
  }, [post])

  const rendered = useMemo(
    () => docToHTML(post?.content_json || '{"type":"doc","content":[]}'),
    [post?.content_json],
  )
  const showToc = rendered.toc.filter((t) => t.level === 2).length >= 2

  if (msg) {
    return (
      <div className="blog-root">
        <div className="blog-wrap">
          <Link className="blog-back" to="/blog">
            ← 返回列表
          </Link>
          <p className="blog-err">{msg}</p>
        </div>
      </div>
    )
  }

  if (!post) {
    return (
      <div className="blog-root">
        <div className="blog-wrap">
          <p className="blog-meta">加载中…</p>
        </div>
      </div>
    )
  }

  return (
    <div className="blog-root">
      <div className="blog-wrap">
        <div className="blog-actions" style={{ justifyContent: 'space-between', marginBottom: 12 }}>
          <Link className="blog-back" to="/blog">
            ← 返回列表
          </Link>
          <div className="blog-actions">
            <Link className="blog-ghost" to="/blog/history">
              阅读记录
            </Link>
            {post.is_author ? (
              <Link className="blog-btn" to={`/blog/${post.id}/edit`}>
                编辑
              </Link>
            ) : null}
          </div>
        </div>

        <div className={`blog-read ${showToc ? 'has-toc' : ''}`}>
          {showToc ? (
            <nav className="blog-toc" aria-label="目录">
              {rendered.toc.map((t) => (
                <a key={t.id} href={`#${t.id}`} className={t.level === 3 ? 'l3' : ''}>
                  {t.text}
                </a>
              ))}
            </nav>
          ) : null}
          <article className="blog-article">
            {post.cover_url ? <img className="blog-cover-hero" src={post.cover_url} alt="" /> : null}
            <h1>{post.title || '无标题'}</h1>
            {post.subtitle ? <p className="blog-lede">{post.subtitle}</p> : null}
            <div className="blog-article-meta">
              {post.status === 'draft' ? '草稿 · ' : ''}
              约 {post.read_minutes || 1} 分钟阅读
              {post.is_author ? ` · PV ${post.pv || 0}` : ''}
            </div>
            <div className="blog-prose" dangerouslySetInnerHTML={{ __html: rendered.html }} />
          </article>
        </div>
      </div>
    </div>
  )
}

export default BlogRead
