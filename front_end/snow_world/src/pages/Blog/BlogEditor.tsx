import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { useEditor, EditorContent, type Editor } from '@tiptap/react'
import {
  blogAPI,
  type BlogPost,
  type BlogRevision,
  type BlogStats,
} from '../../config/api'
import { loadSession } from '../../utils/accountSession'
import { EMPTY_DOC, markdownToDocJSON, docToHTML } from './blogContent'
import { createBlogExtensions } from './blogExtensions'
import BlogSlashMenu from './BlogSlashMenu'
import './Blog.css'

function BlogEditor() {
  const { id: idParam } = useParams()
  const navigate = useNavigate()
  const editingId = idParam && idParam !== 'new' ? Number(idParam) : 0

  const [postId, setPostId] = useState(editingId || 0)
  const [title, setTitle] = useState('')
  const [subtitle, setSubtitle] = useState('')
  const [coverURL, setCoverURL] = useState('')
  const [status, setStatus] = useState('draft')
  const [saveHint, setSaveHint] = useState('尚未保存')
  const [msg, setMsg] = useState('')
  const [preview, setPreview] = useState(false)
  const [showRevisions, setShowRevisions] = useState(false)
  const [showStats, setShowStats] = useState(false)
  const [revisions, setRevisions] = useState<BlogRevision[]>([])
  const [stats, setStats] = useState<BlogStats | null>(null)
  const [contentJSON, setContentJSON] = useState(EMPTY_DOC)

  const timer = useRef<number | null>(null)
  const fieldsRef = useRef({ title: '', subtitle: '', coverURL: '', contentJSON: EMPTY_DOC, postId: 0 })
  fieldsRef.current = { title, subtitle, coverURL, contentJSON, postId }

  const loggedIn = !!loadSession()?.token

  async function doSave(jsonOverride?: string) {
    if (!loadSession()?.token) {
      setMsg('请先登录后再写作')
      setSaveHint('未登录')
      return null
    }
    const f = fieldsRef.current
    const body = {
      id: f.postId || undefined,
      title: f.title,
      subtitle: f.subtitle,
      cover_url: f.coverURL,
      content_json: jsonOverride ?? f.contentJSON,
    }
    const r = await blogAPI.save(body)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存失败')
      setSaveHint('保存失败')
      return null
    }
    const p = r.post
    if (p) {
      setPostId(p.id)
      fieldsRef.current.postId = p.id
      setStatus(p.status)
      setSaveHint(`已自动保存 · ${new Date().toLocaleTimeString()}`)
      setMsg('')
      if (window.location.pathname.endsWith('/new') || window.location.pathname.endsWith('/blog/new')) {
        navigate(`/blog/${p.id}/edit`, { replace: true })
      }
      return p
    }
    return null
  }

  function scheduleSave(json?: string) {
    if (!loadSession()?.token) return
    if (timer.current) window.clearTimeout(timer.current)
    setSaveHint('保存中…')
    timer.current = window.setTimeout(() => {
      void doSave(json)
    }, 1500)
  }

  const editor = useEditor({
    extensions: createBlogExtensions(),
    content: JSON.parse(EMPTY_DOC),
    immediatelyRender: false,
    onUpdate: ({ editor: ed }: { editor: Editor }) => {
      const json = JSON.stringify(ed.getJSON())
      setContentJSON(json)
      scheduleSave(json)
    },
  })

  function setLink() {
    if (!editor) return
    const prev = editor.getAttributes('link').href as string | undefined
    const url = window.prompt('链接地址', prev || 'https://')
    if (url === null) return
    if (url === '') {
      editor.chain().focus().extendMarkRange('link').unsetLink().run()
      return
    }
    editor.chain().focus().extendMarkRange('link').setLink({ href: url }).run()
  }

  function insertImage() {
    if (!editor) return
    const url = window.prompt('图片 URL')
    if (!url?.trim()) return
    editor.chain().focus().setImage({ src: url.trim() }).run()
  }

  useEffect(() => {
    if (!editingId || !editor) return
    void (async () => {
      const r = await blogAPI.detail(editingId)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '加载失败')
        return
      }
      setPostId(r.id)
      setTitle(r.title || '')
      setSubtitle(r.subtitle || '')
      setCoverURL(r.cover_url || '')
      setStatus(r.status || 'draft')
      const cj = r.content_json || EMPTY_DOC
      setContentJSON(cj)
      try {
        editor.commands.setContent(JSON.parse(cj))
      } catch {
        editor.commands.setContent(JSON.parse(EMPTY_DOC))
      }
      setSaveHint('已加载')
    })()
  }, [editingId, editor])

  useEffect(() => {
    if (!loggedIn) setMsg('未登录：可预览界面，保存与发布需登录作者账号')
  }, [loggedIn])

  async function onPublish() {
    const saved = await doSave()
    const id = saved?.id || fieldsRef.current.postId
    if (!id) return
    const r = await blogAPI.publish(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '发布失败')
      return
    }
    if (r.post) {
      setStatus(r.post.status)
      setSaveHint('已发布')
    }
  }

  async function onUnpublish() {
    const id = fieldsRef.current.postId
    if (!id) return
    const r = await blogAPI.unpublish(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '下架失败')
      return
    }
    if (r.post) {
      setStatus(r.post.status)
      setSaveHint('已下架为草稿')
    }
  }

  async function openRevisions() {
    const id = fieldsRef.current.postId
    if (!id) {
      setMsg('请先保存文章')
      return
    }
    const r = await blogAPI.revisions(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '无法加载修订历史')
      return
    }
    setRevisions(r.list || [])
    setShowRevisions(true)
    setShowStats(false)
  }

  async function restoreRev(revId: number) {
    const id = fieldsRef.current.postId
    if (!id || !editor) return
    if (!window.confirm('恢复到该修订？当前未保存修改会被覆盖。')) return
    const r = await blogAPI.restore(id, revId)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '恢复失败')
      return
    }
    const p = r.post as BlogPost
    setTitle(p.title || '')
    setSubtitle(p.subtitle || '')
    setCoverURL(p.cover_url || '')
    setStatus(p.status)
    const cj = p.content_json || EMPTY_DOC
    setContentJSON(cj)
    try {
      editor.commands.setContent(JSON.parse(cj))
    } catch {
      /* ignore */
    }
    setSaveHint('已从修订恢复')
    setShowRevisions(false)
  }

  async function openStats() {
    const id = fieldsRef.current.postId
    if (!id) {
      setMsg('请先保存文章')
      return
    }
    const r = await blogAPI.stats(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '无法加载浏览数据')
      return
    }
    setStats(r)
    setShowStats(true)
    setShowRevisions(false)
  }

  function onPasteMarkdown() {
    const md = window.prompt('粘贴 Markdown（将替换当前正文）')
    if (md == null || !editor) return
    const json = markdownToDocJSON(md)
    setContentJSON(json)
    editor.commands.setContent(JSON.parse(json))
    scheduleSave(json)
  }

  const previewHTML = useMemo(() => docToHTML(contentJSON), [contentJSON])

  return (
    <div className="blog-root">
      <div className="blog-wrap">
        <Link className="blog-back" to="/blog">
          ← 返回列表
        </Link>
        <div className="blog-editor-bar">
          <div className="blog-status">
            {status === 'published' ? '已发布' : '草稿'} · {saveHint}
          </div>
          <div className="blog-actions">
            <button type="button" className="blog-ghost" onClick={() => setPreview(true)}>
              预览
            </button>
            <button type="button" className="blog-ghost" onClick={() => void openRevisions()}>
              修订历史
            </button>
            <button type="button" className="blog-ghost" onClick={() => void openStats()}>
              浏览数据
            </button>
            <button type="button" className="blog-ghost" onClick={() => void doSave()}>
              立即保存
            </button>
            {status === 'published' ? (
              <button type="button" className="blog-ghost" onClick={() => void onUnpublish()}>
                下架
              </button>
            ) : (
              <button type="button" className="blog-btn" onClick={() => void onPublish()}>
                发布
              </button>
            )}
            {postId ? (
              <Link className="blog-ghost" to={`/blog/${postId}`}>
                阅读页
              </Link>
            ) : null}
          </div>
        </div>
        {msg && <p className="blog-err">{msg}</p>}

        <input
          className="blog-field blog-title-input"
          placeholder="标题"
          value={title}
          onChange={(e) => {
            setTitle(e.target.value)
            scheduleSave()
          }}
        />
        <input
          className="blog-field blog-subtitle-input"
          placeholder="副标题（可选）"
          value={subtitle}
          onChange={(e) => {
            setSubtitle(e.target.value)
            scheduleSave()
          }}
        />
        <input
          className="blog-field blog-cover-input"
          placeholder="封面图 URL（可选）"
          value={coverURL}
          onChange={(e) => {
            setCoverURL(e.target.value)
            scheduleSave()
          }}
        />

        <div className="blog-toolbar" aria-label="飞书对齐格式工具栏">
          <button
            type="button"
            className={editor?.isActive('heading', { level: 1 }) ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleHeading({ level: 1 }).run()}
          >
            H1
          </button>
          <button
            type="button"
            className={editor?.isActive('heading', { level: 2 }) ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}
          >
            H2
          </button>
          <button
            type="button"
            className={editor?.isActive('heading', { level: 3 }) ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleHeading({ level: 3 }).run()}
          >
            H3
          </button>
          <span className="blog-toolbar-sep" />
          <button
            type="button"
            className={editor?.isActive('bold') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleBold().run()}
          >
            粗体
          </button>
          <button
            type="button"
            className={editor?.isActive('italic') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleItalic().run()}
          >
            斜体
          </button>
          <button
            type="button"
            className={editor?.isActive('underline') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleUnderline().run()}
          >
            下划线
          </button>
          <button
            type="button"
            className={editor?.isActive('strike') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleStrike().run()}
          >
            删除线
          </button>
          <button
            type="button"
            className={editor?.isActive('highlight') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleHighlight().run()}
          >
            高亮
          </button>
          <button
            type="button"
            className={editor?.isActive('code') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleCode().run()}
          >
            行内代码
          </button>
          <button type="button" className={editor?.isActive('link') ? 'is-active' : ''} onClick={setLink}>
            链接
          </button>
          <span className="blog-toolbar-sep" />
          <button
            type="button"
            className={editor?.isActive('bulletList') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleBulletList().run()}
          >
            无序
          </button>
          <button
            type="button"
            className={editor?.isActive('orderedList') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleOrderedList().run()}
          >
            有序
          </button>
          <button
            type="button"
            className={editor?.isActive('taskList') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleTaskList().run()}
          >
            任务
          </button>
          <button
            type="button"
            className={editor?.isActive('blockquote') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleBlockquote().run()}
          >
            引用
          </button>
          <button
            type="button"
            className={editor?.isActive('codeBlock') ? 'is-active' : ''}
            onClick={() => editor?.chain().focus().toggleCodeBlock().run()}
          >
            代码块
          </button>
          <button type="button" onClick={() => editor?.chain().focus().setHorizontalRule().run()}>
            分割线
          </button>
          <button
            type="button"
            onClick={() => editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()}
          >
            表格
          </button>
          <button type="button" onClick={insertImage}>
            图片
          </button>
          <span className="blog-toolbar-sep" />
          <button type="button" onClick={onPasteMarkdown}>
            粘贴 MD
          </button>
          <span className="blog-toolbar-tip">输入 / 快速插入</span>
        </div>

        <div className="blog-tiptap">
          <EditorContent editor={editor} />
          <BlogSlashMenu editor={editor} />
        </div>
      </div>

      {showRevisions ? (
        <div className="blog-drawer">
          <div className="blog-actions" style={{ justifyContent: 'space-between', marginBottom: 8 }}>
            <h3>修订历史</h3>
            <button type="button" className="blog-ghost" onClick={() => setShowRevisions(false)}>
              关闭
            </button>
          </div>
          {revisions.length === 0 ? (
            <p className="blog-meta">暂无修订</p>
          ) : (
            revisions.map((rev) => (
              <div key={rev.id} className="blog-drawer-item">
                <div>
                  #{rev.revision_no} {rev.title || '无标题'}
                  <div className="blog-meta">{new Date(rev.created_at).toLocaleString()}</div>
                </div>
                <button type="button" className="blog-ghost" onClick={() => void restoreRev(rev.id)}>
                  恢复
                </button>
              </div>
            ))
          )}
        </div>
      ) : null}

      {showStats && stats ? (
        <div className="blog-drawer">
          <div className="blog-actions" style={{ justifyContent: 'space-between', marginBottom: 8 }}>
            <h3>浏览数据</h3>
            <button type="button" className="blog-ghost" onClick={() => setShowStats(false)}>
              关闭
            </button>
          </div>
          <p>累计 PV：{stats.pv}</p>
          <p>今日 UV：{stats.uv_today}</p>
          <p>近 7 日 UV：{stats.uv_7d}</p>
          <p>近 30 日 UV：{stats.uv_30d}</p>
        </div>
      ) : null}

      {preview ? (
        <div className="blog-preview-overlay">
          <div className="blog-preview-panel">
            <div className="blog-actions" style={{ justifyContent: 'flex-end', marginBottom: 16 }}>
              <button type="button" className="blog-btn" onClick={() => setPreview(false)}>
                关闭预览
              </button>
            </div>
            {coverURL ? <img className="blog-cover-hero" src={coverURL} alt="" /> : null}
            <article className="blog-article">
              <h1>{title || '无标题'}</h1>
              {subtitle ? <p className="blog-lede">{subtitle}</p> : null}
              <div className="blog-prose" dangerouslySetInnerHTML={{ __html: previewHTML.html }} />
            </article>
          </div>
        </div>
      ) : null}
    </div>
  )
}

export default BlogEditor
