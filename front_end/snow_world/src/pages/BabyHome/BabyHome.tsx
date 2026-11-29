import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { babyAPI, accountAPI } from '../../config/api'
import { calcAgeDetail, calcAgeText } from '../../utils/baby-growth/calc'
import RecordComposer from '../Timeline/components/RecordComposer'
import Timeline from '../Timeline/Timeline'
import JournalCreate from './JournalCreate'
import CountdownCard from './components/CountdownCard'
import './BabyHome.css'

import { currentUserId } from '../../utils/accountSession'

type FormState = {
  id?: number
  name: string
  nickname: string
  gender: 1 | 2 | 3
  birthDate: string
  birthTime: string
  avatarMediaId: string
  birthWeightG: string
  birthHeightCm: string
  birthPlace: string
}

const emptyForm: FormState = {
  name: '',
  nickname: '',
  gender: 3,
  birthDate: '',
  birthTime: '',
  avatarMediaId: '',
  birthWeightG: '',
  birthHeightCm: '',
  birthPlace: '',
}

function BabyHome() {
  const [list, setList] = useState<BabyProfile[]>([])
  const [selectedId, setSelectedId] = useState<number>(0)
  const [loading, setLoading] = useState(false)
  const [toast, setToast] = useState<{ type: 'ok' | 'err'; msg: string } | null>(null)
  const [modalOpen, setModalOpen] = useState(false)
  const [modalMode, setModalMode] = useState<'create' | 'edit'>('create')
  const [form, setForm] = useState<FormState>(emptyForm)
  const [composerOpen, setComposerOpen] = useState(false)
  const [menuOpen, setMenuOpen] = useState(false)
  const [timelineTick, setTimelineTick] = useState(0)
  const [phase, setPhase] = useState<'boot' | 'need' | 'ready'>('boot')
  const [journal, setJournal] = useState<{ name: string; opening: string; max: number } | null>(null)
  const [role, setRole] = useState(1)
  const funcRef = useRef<HTMLDivElement>(null)

  const selected = useMemo(() => list.find((b) => b.id === selectedId) ?? list[0] ?? null, [list, selectedId])
  const ageInfo = useMemo(() => (selected ? calcAgeDetail(selected.birthDate) : null), [selected])
  const ageText = ageInfo?.text ?? ''

  const loadList = useCallback(async () => {
    setLoading(true)
    try {
      const r = await babyAPI.list(currentUserId())
      if (r.error_code !== 0) {
        setToast({ type: 'err', msg: `${r.error_code}: ${r.error_msg}` })
        return
      }
      setList(r.list ?? [])
      if (r.list?.length && !selectedId) {
        setSelectedId(r.list[0].id)
      }
    } catch (e) {
      setToast({ type: 'err', msg: `加载失败：${(e as Error).message}` })
    } finally {
      setLoading(false)
    }
  }, [selectedId])

  const loadJournal = useCallback(async () => {
    const r = await accountAPI.me()
    if (r.error_code !== 0) {
      setToast({ type: 'err', msg: r.error_msg || '加载账号失败' })
      return
    }
    if (!r.journal_id) {
      setJournal(null)
      setPhase('need')
      return
    }
    setJournal({
      name: r.name || '宝宝手账',
      opening: r.opening_text || '',
      max: r.max_baby_count || 1,
    })
    setRole(r.role || 1)
    setPhase('ready')
  }, [])

  useEffect(() => {
    void loadJournal().catch((e) => setToast({ type: 'err', msg: (e as Error).message }))
  }, [loadJournal])

  useEffect(() => {
    if (phase !== 'ready') return
    void loadList()
  }, [phase, loadList])

  useEffect(() => {
    if (!toast) return
    const t = setTimeout(() => setToast(null), 2500)
    return () => clearTimeout(t)
  }, [toast])

  useEffect(() => {
    if (!menuOpen) return
    function onDoc(ev: MouseEvent) {
      if (funcRef.current && !funcRef.current.contains(ev.target as Node)) {
        setMenuOpen(false)
      }
    }
    function onKey(ev: KeyboardEvent) {
      if (ev.key === 'Escape') setMenuOpen(false)
    }
    document.addEventListener('mousedown', onDoc)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDoc)
      document.removeEventListener('keydown', onKey)
    }
  }, [menuOpen])

  function openCreate() {
    setForm(emptyForm)
    setModalMode('create')
    setModalOpen(true)
  }

  function openEdit(b: BabyProfile) {
    const nextId = Number(b.id) || 0
    setForm({
      id: nextId,
      name: b.name ?? '',
      nickname: b.nickname ?? '',
      gender: (Number(b.gender) as 1 | 2 | 3) || 3,
      birthDate: b.birthDate ?? '',
      birthTime: b.birthTime ?? '',
      avatarMediaId: b.avatarMediaId ? String(b.avatarMediaId) : '',
      birthWeightG: b.birthWeightG ? String(b.birthWeightG) : '',
      birthHeightCm: b.birthHeightCm ? String(b.birthHeightCm) : '',
      birthPlace: b.birthPlace ?? '',
    })
    setModalMode('edit')
    setModalOpen(true)
  }

  async function onSubmit(ev: React.FormEvent) {
    ev.preventDefault()
    if (!form.name.trim() || !form.birthDate.trim()) {
      setToast({ type: 'err', msg: '大名和出生日期必填哦～' })
      return
    }
    try {
      if (modalMode === 'create') {
        const r = await babyAPI.create({
          ownerUserId: currentUserId(),
          name: form.name.trim(),
          nickname: form.nickname.trim() || undefined,
          gender: form.gender,
          birthDate: form.birthDate,
          birthTime: form.birthTime.trim() || undefined,
          avatarMediaId: form.avatarMediaId ? Number(form.avatarMediaId) : undefined,
          birthWeightG: form.birthWeightG ? Number(form.birthWeightG) : undefined,
          birthHeightCm: form.birthHeightCm ? Number(form.birthHeightCm) : undefined,
          birthPlace: form.birthPlace.trim() || undefined,
        })
        if (r.error_code !== 0) {
          setToast({ type: 'err', msg: `${r.error_code}: ${r.error_msg}` })
          return
        }
        setToast({ type: 'ok', msg: '宝宝档案创建成功！' })
      } else {
        const id = Number(form.id) || 0
        if (!id) {
          setToast({ type: 'err', msg: '缺少宝宝ID，无法更新，请重新打开编辑' })
          return
        }
        const r = await babyAPI.update({
          id,
          ownerUserId: currentUserId(),
          name: form.name.trim(),
          nickname: form.nickname.trim(),
          gender: form.gender,
          birthDate: form.birthDate,
          birthTime: form.birthTime.trim(),
          avatarMediaId: form.avatarMediaId ? Number(form.avatarMediaId) : undefined,
          birthWeightG: form.birthWeightG ? Number(form.birthWeightG) : undefined,
          birthHeightCm: form.birthHeightCm ? Number(form.birthHeightCm) : undefined,
          birthPlace: form.birthPlace.trim(),
        })
        if (r.error_code !== 0) {
          setToast({ type: 'err', msg: `${r.error_code}: ${r.error_msg}` })
          return
        }
        setToast({ type: 'ok', msg: '宝宝档案更新成功！' })
      }
      setModalOpen(false)
      await loadList()
    } catch (e) {
      setToast({ type: 'err', msg: `提交失败：${(e as Error).message}` })
    }
  }

  async function onDelete(b: BabyProfile) {
    const name = b.nickname || b.name
    const ok = window.confirm(`确认要删除「${name}」的成长档案吗？删除后将从列表中移除，此操作不可恢复。`)
    if (!ok) return
    const id = Number(b.id) || 0
    if (!id) {
      setToast({ type: 'err', msg: '缺少宝宝ID，无法删除' })
      return
    }
    try {
      const r = await babyAPI.delete({ id, ownerUserId: currentUserId() })
      if (r.error_code !== 0) {
        setToast({ type: 'err', msg: `${r.error_code}: ${r.error_msg}` })
        return
      }
      setToast({ type: 'ok', msg: `「${name}」档案已删除 👋` })
      const nextList = list.filter((x) => x.id !== id)
      setList(nextList)
      if (selectedId === id) {
        setSelectedId(nextList[0]?.id ?? 0)
      }
    } catch (e) {
      setToast({ type: 'err', msg: `删除失败：${(e as Error).message}` })
    }
  }

  const atCap = journal != null && list.length >= journal.max
  const isOwner = role === 1
  const menuGroups = selected
    ? [
        {
          title: '日常',
          items: [
            { label: '发布记录', onClick: () => { setMenuOpen(false); setComposerOpen(true) } },
            { label: '地图', to: `/baby/map/${selected.id}` },
            { label: '照护速记', to: `/baby/care/${selected.id}` },
            { label: '相册', to: `/baby/gallery/${selected.id}` },
          ],
        },
        {
          title: '成长',
          items: [
            { label: '里程碑', to: `/baby/milestone/${selected.id}` },
            { label: '成长曲线', to: `/baby/growth/${selected.id}` },
            { label: '周记', to: `/baby/weekly/${selected.id}` },
          ],
        },
        {
          title: '纪念',
          items: [
            { label: '时光胶囊', to: `/baby/capsule/${selected.id}` },
            { label: '纪念册', to: `/baby/print/${selected.id}` },
            { label: '家族树', to: `/baby/tree/${selected.id}` },
            { label: '实体物', to: `/baby/physical/${selected.id}` },
          ],
        },
        {
          title: '手账',
          items: [
            { label: '家人', to: '/baby/family' },
            { label: '备份', to: `/baby/${selected.id}/backup` },
            { label: '加密说明', to: `/baby/privacy/${selected.id}` },
          ],
        },
      ]
    : [
        {
          title: '手账',
          items: [{ label: '家人', to: '/baby/family' }],
        },
      ]

  if (phase === 'boot') {
    return <div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>
  }
  if (phase === 'need') {
    return <JournalCreate onCreated={() => { void loadJournal() }} />
  }

  return (
    <div className="baby-home-root">
      <div className="baby-home-age-bar">
        {selected ? (
          <span className="baby-home-age-text">
            {ageInfo?.status === 'unborn' ? (
              <>
                🌸 {selected.nickname || selected.name} <strong>{ageInfo.text}</strong> 💕
              </>
            ) : (
              <>
                👶 {selected.nickname || selected.name} 今天已经 <strong>{ageText}</strong> 啦 ✨
              </>
            )}
          </span>
        ) : (
          <span className="baby-home-age-placeholder">🌱 还没有宝宝档案，点击下方创建第一个吧！</span>
        )}
      </div>

      <div className="baby-home-main">
        <div className="baby-home-heading">
          <div>
            <h1 className="baby-home-title">{journal?.name || '宝宝成长手账'}</h1>
            <p className="baby-home-subtitle">{journal?.opening || '记录每一个珍贵的小瞬间'}</p>
          </div>
          <div className="baby-home-toolbar-actions">
            {list.length > 1 && (
              <label className="baby-home-select-label">
                选择宝宝：
                <select
                  className="baby-home-select"
                  value={selected?.id ?? ''}
                  onChange={(e) => setSelectedId(Number(e.target.value))}
                >
                  {list.map((b) => (
                    <option key={b.id} value={b.id}>
                      {b.nickname || b.name}（{b.birthDate}）
                    </option>
                  ))}
                </select>
              </label>
            )}
            {isOwner && (
              <button className="baby-home-create-btn" onClick={openCreate} disabled={atCap}>
                {atCap ? `最多 ${journal?.max} 个宝宝` : '＋ 创建宝宝'}
              </button>
            )}
            <div className="baby-home-func" ref={funcRef}>
              <button
                type="button"
                className={`baby-home-func-btn${menuOpen ? ' open' : ''}`}
                aria-expanded={menuOpen}
                aria-haspopup="menu"
                onClick={() => setMenuOpen((v) => !v)}
              >
                功能
                <span className="baby-home-func-caret" aria-hidden>{menuOpen ? '▴' : '▾'}</span>
              </button>
              {menuOpen && (
                <nav className="baby-home-func-panel" aria-label="手账功能">
                  {menuGroups.map((group) => (
                    <section key={group.title} className="baby-home-group">
                      <h2 className="baby-home-group-title">{group.title}</h2>
                      <div className="baby-home-group-grid">
                        {group.items.map((item) =>
                          'to' in item && item.to ? (
                            <Link key={item.label} className="baby-home-nav-btn" to={item.to}>
                              {item.label}
                            </Link>
                          ) : (
                            <button
                              key={item.label}
                              type="button"
                              className="baby-home-nav-btn pink"
                              onClick={'onClick' in item ? item.onClick : undefined}
                            >
                              {item.label}
                            </button>
                          ),
                        )}
                      </div>
                    </section>
                  ))}
                </nav>
              )}
            </div>
          </div>
        </div>

        {loading ? (
          <p className="baby-home-loading">🌀 加载中...</p>
        ) : list.length === 0 ? (
          <div className="baby-home-empty">
            <div className="baby-home-empty-emoji">🍼</div>
            <p>还没有宝宝档案</p>
            {isOwner && (
              <button className="baby-home-create-btn big" onClick={openCreate} disabled={atCap}>
                ＋ 创建第一个宝宝
              </button>
            )}
          </div>
        ) : selected ? (
          <>
            <div className="baby-home-card active">
              <div className="baby-home-card-header">
                <h3 className="baby-home-card-name">
                  {selected.nickname || selected.name}
                  <span className="baby-home-card-gender">
                    {selected.gender === 1 ? '♂' : selected.gender === 2 ? '♀' : '✨'}
                  </span>
                </h3>
                <div className="baby-home-card-actions">
                  <button type="button" className="baby-home-edit-btn" onClick={() => openEdit(selected)}>
                    编辑
                  </button>
                  <button type="button" className="baby-home-delete-btn" onClick={() => void onDelete(selected)}>
                    删除
                  </button>
                </div>
              </div>
              <p className="baby-home-card-birth">🗓 {selected.birthDate} {selected.birthTime || ''}</p>
              <div className="baby-home-card-tags">
                {selected.zodiacSign && <span className="baby-home-tag zodiac">{selected.zodiacSign}</span>}
                {selected.constellation && <span className="baby-home-tag star">{selected.constellation}</span>}
                {!!selected.birthWeightG && (
                  <span className="baby-home-tag">⚖️ {(selected.birthWeightG / 1000).toFixed(2)}kg</span>
                )}
                {!!selected.birthHeightCm && <span className="baby-home-tag">📏 {selected.birthHeightCm}cm</span>}
                {selected.birthPlace && <span className="baby-home-tag">🏠 {selected.birthPlace}</span>}
              </div>
              <p className="baby-home-card-age">
                {ageInfo?.status === 'unborn' ? (
                  <>
                    💐 距离预产期 <strong>{ageInfo.text}</strong>
                  </>
                ) : (
                  <>
                    已陪伴我们 <strong>{calcAgeText(selected.birthDate)}</strong> 💕
                  </>
                )}
              </p>
            </div>
            <CountdownCard babyId={selected.id} />
            <section className="baby-home-timeline" aria-label="成长时间轴">
              <h2 className="baby-home-timeline-title">成长时间轴</h2>
              <Timeline
                babyId={selected.id}
                embedded
                reloadToken={timelineTick}
              />
            </section>
          </>
        ) : null}
      </div>

      {modalOpen && (
        <div className="baby-home-modal-mask" onClick={() => setModalOpen(false)}>
          <div className="baby-home-modal" onClick={(e) => e.stopPropagation()}>
            <div className="baby-home-modal-header">
              <h2>{modalMode === 'create' ? '＋ 创建宝宝档案' : '✏️ 编辑宝宝档案'}</h2>
              <button className="baby-home-modal-close" onClick={() => setModalOpen(false)}>
                ×
              </button>
            </div>
            <form className="baby-home-modal-form" onSubmit={onSubmit}>
              <div className="baby-home-field">
                <label>大名 *</label>
                <input
                  type="text"
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  placeholder="例如：张满满"
                />
              </div>
              <div className="baby-home-field">
                <label>小名</label>
                <input
                  type="text"
                  value={form.nickname}
                  onChange={(e) => setForm({ ...form, nickname: e.target.value })}
                  placeholder="例如：满满"
                />
              </div>
              <div className="baby-home-field">
                <label>性别</label>
                <select
                  value={form.gender}
                  onChange={(e) => setForm({ ...form, gender: Number(e.target.value) as 1 | 2 | 3 })}
                >
                  <option value={3}>保密</option>
                  <option value={1}>男孩</option>
                  <option value={2}>女孩</option>
                </select>
              </div>
              <div className="baby-home-field">
                <label>出生日期（预产期）*</label>
                <input
                  type="date"
                  value={form.birthDate}
                  onChange={(e) => setForm({ ...form, birthDate: e.target.value })}
                />
              </div>
              <div className="baby-home-field">
                <label>出生时间</label>
                <input
                  type="time"
                  value={form.birthTime}
                  onChange={(e) => setForm({ ...form, birthTime: e.target.value })}
                />
              </div>
              <div className="baby-home-field">
                <label>出生体重（克）</label>
                <input
                  type="number"
                  min="0"
                  value={form.birthWeightG}
                  onChange={(e) => setForm({ ...form, birthWeightG: e.target.value })}
                  placeholder="例如：3250"
                />
              </div>
              <div className="baby-home-field">
                <label>出生身长（厘米）</label>
                <input
                  type="number"
                  min="0"
                  step="0.1"
                  value={form.birthHeightCm}
                  onChange={(e) => setForm({ ...form, birthHeightCm: e.target.value })}
                  placeholder="例如：50.0"
                />
              </div>
              <div className="baby-home-field">
                <label>出生地点</label>
                <input
                  type="text"
                  value={form.birthPlace}
                  onChange={(e) => setForm({ ...form, birthPlace: e.target.value })}
                  placeholder="例如：北京市海淀区"
                />
              </div>
              <div className="baby-home-modal-actions">
                <button type="button" className="baby-home-cancel-btn" onClick={() => setModalOpen(false)}>
                  取消
                </button>
                <button type="submit" className="baby-home-submit-btn">
                  {modalMode === 'create' ? '创建' : '保存'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {composerOpen && selected && (
        <RecordComposer
          babyId={selected.id}
          publisherUserId={currentUserId()}
          onClose={() => setComposerOpen(false)}
          onCreated={() => {
            setComposerOpen(false)
            setTimelineTick((n) => n + 1)
            void loadList()
          }}
        />
      )}

      {toast && <div className={`baby-home-toast ${toast.type}`}>{toast.msg}</div>}
    </div>
  )
}

export default BabyHome
