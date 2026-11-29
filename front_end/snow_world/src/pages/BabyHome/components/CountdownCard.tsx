import { Fragment, useEffect, useMemo, useState } from 'react'
import { giftAPI, type CountdownItem } from '../../../config/api'
import '../../Gift/gift.css'

function countdownText(it: CountdownItem) {
  if (it.days_left === 0) return '就是今天'
  if (it.passed) return `已过 ${-it.days_left} 天`
  return `还有 ${it.days_left} 天`
}

export default function CountdownCard({ babyId }: { babyId: number }) {
  const [items, setItems] = useState<CountdownItem[]>([])
  const [edit, setEdit] = useState('')
  const [draft, setDraft] = useState('')
  const [toast, setToast] = useState('')

  async function load() {
    const res = await giftAPI.countdown(babyId)
    if (res.error_code !== 0) return
    const list = res.items || []
    setItems(list)
    const hit = list.find((it) => it.remind)
    if (hit) {
      const key = `gift-toast-${babyId}-${hit.code}-${hit.date}`
      if (!sessionStorage.getItem(key)) {
        sessionStorage.setItem(key, '1')
        setToast(`${hit.label}${countdownText(hit)}：${hit.message}`)
      }
    }
  }

  useEffect(() => {
    void load()
  }, [babyId])

  const sorted = useMemo(
    () =>
      items
        .map((it, i) => ({ it, i }))
        .sort((a, b) => {
          const byDate = a.it.date.localeCompare(b.it.date)
          return byDate !== 0 ? byDate : a.i - b.i
        })
        .map((row) => row.it),
    [items],
  )

  async function save(code: string) {
    const res = await giftAPI.saveGreeting(babyId, code, draft)
    if (res.error_code !== 0) return
    setEdit('')
    await load()
  }

  if (!sorted.length) return null

  return (
    <section className="cd-axis" aria-label="纪念日">
      <h2 className="cd-title">纪念日</h2>
      <div className="cd-scroll">
        <div className="cd-track" style={{ gridTemplateColumns: `repeat(${sorted.length}, var(--cd-col))` }}>
          <div className="cd-line" />
          {sorted.map((it, i) => {
            const above = i % 2 === 0
            const state = it.days_left === 0 ? 'today' : it.remind ? 'remind' : it.passed ? 'passed' : 'soon'
            return (
              <Fragment key={it.code}>
                <div className={`cd-slot ${above ? 'up' : 'down'}`} style={{ gridColumn: i + 1 }}>
                  {above && <Card it={it} point="down" edit={edit} draft={draft} setDraft={setDraft} setEdit={setEdit} save={save} />}
                  <span className="cd-stem" />
                  {!above && <Card it={it} point="up" edit={edit} draft={draft} setDraft={setDraft} setEdit={setEdit} save={save} />}
                </div>
                <div className="cd-rail" style={{ gridColumn: i + 1 }}>
                  <span className={`cd-dot ${state}`} title={it.label} />
                </div>
              </Fragment>
            )
          })}
        </div>
      </div>
      {toast && (
        <button className="cd-toast" type="button" onClick={() => setToast('')}>
          {toast}
        </button>
      )}
    </section>
  )
}

function Card({
  it,
  point,
  edit,
  draft,
  setDraft,
  setEdit,
  save,
}: {
  it: CountdownItem
  point: 'up' | 'down'
  edit: string
  draft: string
  setDraft: (v: string) => void
  setEdit: (v: string) => void
  save: (code: string) => Promise<void>
}) {
  return (
    <article className={`cd-card point-${point}${it.remind || it.days_left === 0 ? ' remind' : ''}${it.passed ? ' passed' : ''}`}>
      <div className="cd-label">{it.label}</div>
      <div className="cd-days">{countdownText(it)}</div>
      <div className="gift-muted">{it.date}</div>
      {edit === it.code ? (
        <div>
          <textarea className="gift-area" value={draft} onChange={(e) => setDraft(e.target.value)} />
          <div className="gift-row" style={{ marginTop: 8 }}>
            <button className="gift-btn" type="button" onClick={() => void save(it.code)}>
              保存寄语
            </button>
            <button className="gift-btn ghost" type="button" onClick={() => setEdit('')}>
              取消
            </button>
          </div>
        </div>
      ) : (
        <>
          <p className="cd-msg">{it.message}</p>
          <button
            className="gift-btn ghost"
            type="button"
            onClick={() => {
              setEdit(it.code)
              setDraft(it.message)
            }}
          >
            改寄语
          </button>
        </>
      )}
    </article>
  )
}
