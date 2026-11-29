import { useState } from 'react'
import './FilterBar.css'

const TYPE_OPTIONS: { label: string; value: number }[] = [
  { label: '图文', value: 1 },
  { label: '视频', value: 2 },
  { label: '音频', value: 8 },
  { label: '纯文', value: 3 },
]

const TIME_OPTIONS: { label: string; value: 'all' | '30d' | '1y' }[] = [
  { label: '全部', value: 'all' },
  { label: '近30天', value: '30d' },
  { label: '近1年', value: '1y' },
]

export type FilterState = {
  timeRange: 'all' | '30d' | '1y'
  types: number[]
  tags: string[]
  tagLogic: 'AND' | 'OR'
}

export type FilterBarProps = {
  value: FilterState
  onChange: (v: FilterState) => void
  existingTags: string[]
}

const defaultFilter: FilterState = {
  timeRange: 'all',
  types: [],
  tags: [],
  tagLogic: 'OR',
}

function FilterBar({ value, onChange, existingTags }: FilterBarProps) {
  const [open, setOpen] = useState(false)

  function setTypes(types: number[]) {
    onChange({ ...value, types })
  }

  function toggleType(t: number) {
    const next = value.types.includes(t)
      ? value.types.filter((v) => v !== t)
      : [...value.types, t]
    setTypes(next)
  }

  function toggleTag(tag: string) {
    const next = value.tags.includes(tag)
      ? value.tags.filter((v) => v !== tag)
      : [...value.tags, tag]
    onChange({ ...value, tags: next })
  }

  function setTimeRange(timeRange: 'all' | '30d' | '1y') {
    onChange({ ...value, timeRange })
  }

  function toggleTagLogic() {
    onChange({ ...value, tagLogic: value.tagLogic === 'AND' ? 'OR' : 'AND' })
  }

  const hasFilter =
    value.timeRange !== 'all' ||
    value.types.length > 0 ||
    value.tags.length > 0

  return (
    <div className="fb-root">
      <button
        className={`fb-toggle ${hasFilter ? 'active' : ''}`}
        onClick={() => setOpen(!open)}
      >
        🔍 筛选{hasFilter ? ' ●' : ''}
      </button>

      {open && (
        <div className="fb-panel">
          {/* time range */}
          <div className="fb-section">
            <span className="fb-label">时间范围</span>
            <div className="fb-pills">
              {TIME_OPTIONS.map((o) => (
                <button
                  key={o.value}
                  className={`fb-pill ${value.timeRange === o.value ? 'on' : ''}`}
                  onClick={() => setTimeRange(o.value)}
                >
                  {o.label}
                </button>
              ))}
            </div>
          </div>

          {/* record type */}
          <div className="fb-section">
            <span className="fb-label">类型</span>
            <div className="fb-pills">
              {TYPE_OPTIONS.map((o) => (
                <button
                  key={o.value}
                  className={`fb-pill ${value.types.includes(o.value) ? 'on' : ''}`}
                  onClick={() => toggleType(o.value)}
                >
                  {o.label}
                </button>
              ))}
            </div>
          </div>

          {/* tags */}
          {existingTags.length > 0 && (
            <div className="fb-section">
              <div className="fb-tag-header">
                <span className="fb-label">标签</span>
                <button className="fb-logic-btn" onClick={toggleTagLogic}>
                  {value.tagLogic === 'AND' ? 'AND' : 'OR'}
                </button>
              </div>
              <div className="fb-pills">
                {existingTags.map((t) => (
                  <button
                    key={t}
                    className={`fb-pill ${value.tags.includes(t) ? 'on' : ''}`}
                    onClick={() => toggleTag(t)}
                  >
                    #{t}
                  </button>
                ))}
              </div>
            </div>
          )}

          {hasFilter && (
            <button
              className="fb-clear-btn"
              onClick={() => onChange({ ...defaultFilter })}
            >
              清除所有筛选
            </button>
          )}
        </div>
      )}
    </div>
  )
}

export default FilterBar
export { defaultFilter }