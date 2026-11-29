import { useState } from 'react'

export default function GrowthForm({ onSubmit }: { onSubmit: (v: FormValue) => Promise<void> }) {
  const [date, setDate] = useState(() => {
    const d = new Date()
    const m = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    return `${d.getFullYear()}-${m}-${day}`
  })
  const [height, setHeight] = useState('')
  const [weight, setWeight] = useState('')
  const [head, setHead] = useState('')
  const [source, setSource] = useState(1)
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)

  return (
    <form
      className="gr-form"
      onSubmit={async (e) => {
        e.preventDefault()
        setBusy(true)
        try {
          await onSubmit({
            record_date: date,
            height_cm: height ? Number(height) : undefined,
            weight_kg: weight ? Number(weight) : undefined,
            head_circumference_cm: head ? Number(head) : undefined,
            source,
            note,
          })
          setHeight('')
          setWeight('')
          setHead('')
          setNote('')
        } finally {
          setBusy(false)
        }
      }}
    >
      <label>日期<input type="date" value={date} onChange={(e) => setDate(e.target.value)} required /></label>
      <label>身高 cm<input inputMode="decimal" value={height} onChange={(e) => setHeight(e.target.value)} placeholder="75.2" /></label>
      <label>体重 kg<input inputMode="decimal" value={weight} onChange={(e) => setWeight(e.target.value)} placeholder="9.8" /></label>
      <label>头围 cm<input inputMode="decimal" value={head} onChange={(e) => setHead(e.target.value)} placeholder="46.1" /></label>
      <div className="gr-src">
        {[
          [1, '家自测'],
          [2, '社区儿保'],
          [3, '医院体检'],
        ].map(([n, label]) => (
          <button type="button" key={n} className={source === n ? 'on' : ''} onClick={() => setSource(Number(n))}>
            {label}
          </button>
        ))}
      </div>
      <label>备注<input value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} /></label>
      <button type="submit" disabled={busy}>记一笔</button>
    </form>
  )
}

export type FormValue = {
  record_date: string
  height_cm?: number
  weight_kg?: number
  head_circumference_cm?: number
  source: number
  note?: string
}
