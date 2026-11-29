import { useEffect, useState } from 'react'
import { Link, Route, Routes, useNavigate, useParams } from 'react-router-dom'
import { coursesAPI, type CourseCard, type CourseDetail } from '../../config/api'
import './Courses.css'

function yuan(cents: number) {
  return `¥${(cents / 100).toFixed(0)}`
}

function CoursesList() {
  const [items, setItems] = useState<CourseCard[]>([])
  const [isPro, setIsPro] = useState(false)
  const [msg, setMsg] = useState('')
  const nav = useNavigate()

  async function reload() {
    const r = await coursesAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setItems(r.items || [])
    setIsPro(r.is_pro)
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  return (
    <div className="cs-root">
      <div className="cs-wrap">
        <Link to="/" className="cs-back">
          ← 作品墙
        </Link>
        <header className="cs-header">
          <div>
            <h1>课程书柜</h1>
            <p>目录、课时 Markdown、进度勾选、早鸟价</p>
          </div>
          <label>
            <input
              type="checkbox"
              checked={isPro}
              onChange={async (e) => {
                await coursesAPI.setPro(e.target.checked)
                await reload()
              }}
            />{' '}
            Pro（mock）
          </label>
        </header>
        {msg && <div className="cs-msg">{msg}</div>}
        <ul className="cs-list">
          {items.map((c) => (
            <li key={c.id}>
              <div>
                <h2>{c.title}</h2>
                <p>{c.summary}</p>
                <div className="cs-meta">
                  <span>
                    {c.is_early_bird ? (
                      <>
                        早鸟 {yuan(c.display_price)} <s>{yuan(c.price)}</s>
                      </>
                    ) : (
                      yuan(c.display_price)
                    )}
                  </span>
                  <span>
                    进度 {c.done_count}/{c.lesson_count}
                  </span>
                </div>
              </div>
              <button type="button" onClick={() => nav(`/courses/${c.id}`)}>
                打开
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

function CourseDetailPage() {
  const { id = '' } = useParams()
  const [d, setD] = useState<CourseDetail | null>(null)
  const [msg, setMsg] = useState('')

  async function reload() {
    const r = await coursesAPI.detail(id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setD(r)
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [id])

  async function toggle(lessonID: string, done: boolean) {
    await coursesAPI.markLesson(id, lessonID, !done)
    await reload()
  }

  if (!d) {
    return (
      <div className="cs-root">
        <div className="cs-wrap">
          <Link to="/courses" className="cs-back">
            ← 书柜
          </Link>
          {msg || '加载中…'}
        </div>
      </div>
    )
  }

  return (
    <div className="cs-root">
      <div className="cs-wrap">
        <Link to="/courses" className="cs-back">
          ← 书柜
        </Link>
        <header className="cs-header">
          <div>
            <h1>{d.title}</h1>
            <p>{d.summary}</p>
            <div className="cs-meta">
              {d.is_early_bird ? (
                <>
                  早鸟 {yuan(d.display_price)} 至 {d.early_bird_end}（原价 {yuan(d.price)}）
                </>
              ) : (
                yuan(d.display_price)
              )}
            </div>
          </div>
        </header>
        {msg && <div className="cs-msg">{msg}</div>}
        <ul className="cs-lessons">
          {(d.lessons || []).map((l) => (
            <li key={l.id}>
              <label>
                <input type="checkbox" checked={l.done} onChange={() => void toggle(l.id, l.done)} />
                <strong>
                  {l.order}. {l.title}
                </strong>
              </label>
              <pre className="cs-md">{l.content}</pre>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

function Courses() {
  return (
    <Routes>
      <Route index element={<CoursesList />} />
      <Route path=":id" element={<CourseDetailPage />} />
    </Routes>
  )
}

export default Courses
