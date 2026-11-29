import { useState, useCallback, useMemo } from 'react'
import './TagPicker.css'

const PRESET_TAGS = [
  '第一次', '满月', '生日', '会翻身', '会爬', '会走',
  '第一次叫妈妈', '第一次叫爸爸', '体检',
]

const INVALID_CHARS = /[#/<> ]/

const MAX_TAGS = 10

export type TagPickerProps = {
  tags: string[]
  onChange: (tags: string[]) => void
  existingTags?: string[]
}

function TagPicker({ tags, onChange, existingTags }: TagPickerProps) {
  const [input, setInput] = useState('')

  const addTag = useCallback(
    (raw: string) => {
      const name = raw.trim()
      if (!name) return
      if (INVALID_CHARS.test(name)) return
      if (tags.length >= MAX_TAGS) return
      const dedup = tags.find((t) => t === name)
      if (dedup) return
      onChange([...tags, name])
    },
    [tags, onChange],
  )

  const removeTag = useCallback(
    (idx: number) => {
      onChange(tags.filter((_, i) => i !== idx))
    },
    [tags, onChange],
  )

  const handleKeyDown: React.KeyboardEventHandler<HTMLInputElement> = useCallback(
    (e) => {
      if (e.key === 'Enter' || e.key === ',') {
        e.preventDefault()
        addTag(input)
        setInput('')
        return
      }
      if (e.key === 'Backspace' && !input && tags.length > 0) {
        removeTag(tags.length - 1)
      }
    },
    [input, addTag, removeTag, tags.length],
  )

  const suggestedTags = useMemo(() => {
    const merged = [...PRESET_TAGS]
    if (existingTags) {
      for (const t of existingTags) {
        if (!merged.includes(t)) merged.push(t)
      }
    }
    return merged.filter((t) => !tags.includes(t))
  }, [existingTags, tags])

  return (
    <div className="tp-root">
      <div className="tp-input-wrap">
        {tags.map((t, i) => (
          <span key={`${t}-${i}`} className="tp-pill">
            {t}
            <button className="tp-pill-del" onClick={() => removeTag(i)}>×</button>
          </span>
        ))}
        <input
          className="tp-input"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={tags.length === 0 ? '输入标签，回车添加...' : ''}
          disabled={tags.length >= MAX_TAGS}
        />
      </div>
      {suggestedTags.length > 0 && (
        <div className="tp-suggestions">
          {suggestedTags.map((t) => (
            <button key={t} className="tp-sug-btn" onClick={() => addTag(t)}>
              #{t}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

export default TagPicker