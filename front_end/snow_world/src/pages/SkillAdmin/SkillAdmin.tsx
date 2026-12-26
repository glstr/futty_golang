import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import {
  skillAPI,
  type SkillEvalCase,
  type SkillEvalView,
  type SkillHint,
  type SkillItem,
  type SkillValidateResult,
} from '../../config/api'
import './SkillAdmin.css'

type Draft = {
  name: string
  title: string
  description: string
  forceWeak: boolean
}

const emptyDraft = (): Draft => ({
  name: '',
  title: '',
  description: '',
  forceWeak: false,
})

function pct(n?: number) {
  if (n == null || Number.isNaN(n)) return '-'
  return `${Math.round(n * 100)}%`
}

function SkillAdmin() {
  const [list, setList] = useState<SkillItem[]>([])
  const [q, setQ] = useState('')
  const [draft, setDraft] = useState<Draft | null>(null)
  const [detailName, setDetailName] = useState<string | null>(null)
  const [content, setContent] = useState('')
  const [validateResult, setValidateResult] = useState<SkillValidateResult | null>(null)
  const [evalView, setEvalView] = useState<SkillEvalView | null>(null)
  const [evalTab, setEvalTab] = useState<'score' | 'eval'>('score')
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)

  async function reload(query = q) {
    const r = await skillAPI.list(query)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || 'Skill 列表加载失败')
      return
    }
    setList(r.skills || [])
  }

  useEffect(() => {
    void reload()
  }, [])

  async function loadEval(name: string) {
    const r = await skillAPI.getEval(name)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '评测集加载失败')
      return
    }
    setEvalView(r)
  }

  async function openDetail(name: string, tab: 'score' | 'eval' = 'score') {
    setMsg('')
    setValidateResult(null)
    setEvalView(null)
    setDetailName(name)
    setEvalTab(tab)
    const r = await skillAPI.detail(name)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '详情加载失败')
      return
    }
    setContent(r.content || '')
    if (r.grade || (r.hints && r.hints.length) || (r.checks && r.checks.length)) {
      setValidateResult({
        name: r.name || name,
        grade: r.grade || '',
        l0_pass: r.l0_pass || 0,
        l0_total: r.l0_total || 0,
        l1_pass: r.l1_pass || 0,
        l1_total: r.l1_total || 0,
        checks: r.checks || [],
        hints: r.hints || [],
        scored_at: r.scored_at || 0,
      })
    }
    if (tab === 'eval') {
      await loadEval(name)
    }
  }

  async function save() {
    if (!draft) return
    const name = draft.name.trim()
    if (!/^[a-z0-9]([a-z0-9-]*[a-z0-9])?$/.test(name) || name.includes('--')) {
      setMsg('name 须为 kebab-case（小写字母/数字/连字符）')
      return
    }
    if (!draft.description.trim()) {
      setMsg('请填写 description')
      return
    }
    if (!draft.forceWeak && !/(Invoke when|Use when|Triggers on|何时|场景)/i.test(draft.description)) {
      setMsg('description 须包含 When 触发词（如 Invoke when），或勾选强制创建')
      return
    }
    setBusy(true)
    setMsg('')
    const r = await skillAPI.create({
      name,
      title: draft.title.trim(),
      description: draft.description.trim(),
      force_weak_description: draft.forceWeak,
    })
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '创建失败')
      return
    }
    setDraft(null)
    await reload()
  }

  async function remove(item: SkillItem) {
    if (!window.confirm(`将删除 doc/.agent/skills/${item.name}/ 并更新索引，不可恢复。确定删除？`)) return
    setMsg('')
    const r = await skillAPI.remove(item.name)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败')
      return
    }
    if (detailName === item.name) {
      setDetailName(null)
      setContent('')
      setValidateResult(null)
      setEvalView(null)
    }
    await reload()
  }

  async function score(name: string) {
    setBusy(true)
    setMsg('')
    const r = await skillAPI.validate(name)
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '评分失败')
      return
    }
    const first = (r.results || [])[0]
    if (first) {
      setValidateResult(first)
      setEvalTab('score')
      if (detailName !== name) await openDetail(name, 'score')
      else setContent((await skillAPI.detail(name)).content || content)
    }
    await reload()
  }

  async function scoreAll() {
    setBusy(true)
    setMsg('')
    const r = await skillAPI.validate('all')
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '全部评分失败')
      return
    }
    setMsg(`已评分 ${(r.results || []).length} 个 Skill`)
    await reload()
  }

  async function applyHint(checkId: string) {
    if (!detailName) return
    if (!window.confirm(`将按建议自动改写 SKILL.md（${checkId}）。确定应用？`)) return
    setBusy(true)
    setMsg('')
    const prevGrade = validateResult?.grade || ''
    try {
      const r = await skillAPI.applyHint(detailName, checkId)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '应用建议失败')
        return
      }
      if (r.content) setContent(r.content)
      const wrote = Boolean(r.diff)
      setMsg(
        (r.message || (wrote ? '已应用建议' : '无需修改')) +
          (wrote && r.diff ? `（${r.diff.split('\n').filter(Boolean).length} 行变更）` : '') +
          '；正在重新评分…',
      )
      const vr = await skillAPI.validate(detailName)
      if (vr.error_code !== 0) {
        setMsg((r.message || '已处理') + '；但重新评分失败：' + (vr.error_msg || ''))
        return
      }
      const first = (vr.results || [])[0]
      if (first) setValidateResult(first)
      const d = await skillAPI.detail(detailName)
      if (d.error_code === 0 && d.content) setContent(d.content)
      const nextGrade = first?.grade || '-'
      const gradeTip =
        prevGrade && nextGrade && prevGrade !== nextGrade
          ? `等级 ${prevGrade} → ${nextGrade}`
          : `当前等级 ${nextGrade}`
      setMsg((r.message || '已处理') + `；${gradeTip}` + (wrote ? '' : '（内容未变，请确认建议是否仍适用）'))
      await reload()
    } catch (e) {
      const tip = e instanceof Error ? e.message : String(e)
      if (tip.includes('404')) {
        setMsg('应用建议接口 404：后端仍是旧二进制，请执行 futty_golang/scripts/start_all.sh start-be --rebuild --restart')
      } else if (/Failed to fetch|NetworkError|ECONNREFUSED|load failed/i.test(tip)) {
        setMsg('后端连不上（8882）。请执行 futty_golang/scripts/start_all.sh start-be --rebuild --restart 后重试')
      } else {
        setMsg(`应用建议失败：${tip}`)
      }
    } finally {
      setBusy(false)
    }
  }

  async function openEval(name: string) {
    await openDetail(name, 'eval')
  }

  async function seedEval() {
    if (!detailName) return
    setBusy(true)
    setMsg('')
    const r = await skillAPI.seedEval(detailName)
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '生成评测样例失败')
      return
    }
    setEvalView(r)
    setMsg('已补齐 ≥10 TP + ≥10 TN 样例，请按真实 Agent 行为勾选「会触发」')
  }

  function updateCase(kind: 'tp' | 'tn', idx: number, patch: Partial<SkillEvalCase>) {
    if (!evalView) return
    const next = { ...evalView }
    const arr = [...(kind === 'tp' ? next.tp || [] : next.tn || [])]
    arr[idx] = { ...arr[idx], ...patch }
    if (kind === 'tp') next.tp = arr
    else next.tn = arr
    setEvalView(next)
  }

  function addCase(kind: 'tp' | 'tn') {
    if (!evalView) return
    const next = { ...evalView }
    if (kind === 'tp') next.tp = [...(next.tp || []), { query: '' }]
    else next.tn = [...(next.tn || []), { query: '' }]
    setEvalView(next)
  }

  function removeCase(kind: 'tp' | 'tn', idx: number) {
    if (!evalView) return
    const next = { ...evalView }
    if (kind === 'tp') next.tp = (next.tp || []).filter((_, i) => i !== idx)
    else next.tn = (next.tn || []).filter((_, i) => i !== idx)
    setEvalView(next)
  }

  async function saveEval() {
    if (!detailName || !evalView) return
    setBusy(true)
    setMsg('')
    const r = await skillAPI.saveEval({
      name: detailName,
      tp: evalView.tp || [],
      tn: evalView.tn || [],
    })
    setBusy(false)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存评测集失败')
      return
    }
    setEvalView(r)
    setMsg(
      r.publish_ready
        ? `评测已保存：综合命中率 ${pct(r.overall_rate)}，达到发布门槛（≥80%）`
        : `评测已保存：综合命中率 ${pct(r.overall_rate)}（需 ≥10+10 条且勾选后综合 ≥80%）`,
    )
    await reload()
  }

  function renderCases(kind: 'tp' | 'tn', cases: SkillEvalCase[]) {
    const expectHit = kind === 'tp'
    return (
      <div className="skill-eval-list">
        <div className="skill-eval-list-head">
          <h3>{kind === 'tp' ? '应当命中（TP）' : '不应当命中（TN）'}</h3>
          <button className="skill-btn ghost" type="button" onClick={() => addCase(kind)}>加一条</button>
        </div>
        {cases.map((c, i) => (
          <div key={`${kind}-${i}`} className="skill-eval-row">
            <textarea
              value={c.query}
              rows={2}
              placeholder={expectHit ? '用户原话：应当触发本 Skill' : '用户原话：不应触发本 Skill'}
              onChange={(e) => updateCase(kind, i, { query: e.target.value })}
            />
            <label className="skill-eval-hit">
              <span>会触发？</span>
              <select
                value={c.actual_hit === true ? 'yes' : c.actual_hit === false ? 'no' : ''}
                onChange={(e) => {
                  const v = e.target.value
                  updateCase(kind, i, {
                    actual_hit: v === 'yes' ? true : v === 'no' ? false : null,
                  })
                }}
              >
                <option value="">未勾选</option>
                <option value="yes">会（Invoke）</option>
                <option value="no">不会</option>
              </select>
            </label>
            <button className="skill-btn danger" type="button" onClick={() => removeCase(kind, i)}>删</button>
          </div>
        ))}
      </div>
    )
  }

  return (
    <div className="skill-root">
      <div className="skill-wrap">
        <Link to="/" className="skill-back">← 返回作品墙</Link>
        <h1>Skill 管理</h1>
        <p className="skill-sub">展示、增删、L0/L1 评分与一键优化，以及 L2 触发命中率评测</p>

        <div className="skill-toolbar">
          <input
            className="skill-search"
            value={q}
            placeholder="搜索 name / 描述"
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') void reload(q)
            }}
          />
          <button className="skill-btn ghost" type="button" onClick={() => void reload(q)}>搜索</button>
          <button className="skill-btn" type="button" onClick={() => { setMsg(''); setDraft(emptyDraft()) }}>添加 Skill</button>
          <button className="skill-btn ghost" type="button" disabled={busy} onClick={() => void scoreAll()}>
            {busy ? '评分中…' : '全部评分'}
          </button>
        </div>

        {msg && <p className="skill-err">{msg}</p>}

        {draft && (
          <form
            className="skill-form"
            onSubmit={(e) => {
              e.preventDefault()
              void save()
            }}
          >
            <h2>添加 Skill 骨架</h2>
            <label>
              name（kebab-case）
              <input value={draft.name} maxLength={64} onChange={(e) => setDraft({ ...draft, name: e.target.value })} placeholder="report-exporter" />
            </label>
            <label>
              中文标题
              <input value={draft.title} maxLength={40} onChange={(e) => setDraft({ ...draft, title: e.target.value })} placeholder="报表导出助手" />
            </label>
            <label>
              description（须含 What + Invoke when …）
              <textarea
                value={draft.description}
                maxLength={1024}
                rows={4}
                onChange={(e) => setDraft({ ...draft, description: e.target.value })}
                placeholder="按规范导出报表。Invoke when user asks to export report."
              />
            </label>
            <label className="skill-check">
              <input type="checkbox" checked={draft.forceWeak} onChange={(e) => setDraft({ ...draft, forceWeak: e.target.checked })} />
              我知道会 FAIL，仍创建骨架
            </label>
            <div className="skill-actions">
              <button className="skill-btn" type="submit" disabled={busy}>{busy ? '创建中…' : '创建'}</button>
              <button className="skill-btn ghost" type="button" onClick={() => setDraft(null)}>取消</button>
            </div>
          </form>
        )}

        {!list.length && <p className="skill-empty">还没有 Skill，或搜索无结果。可以点「添加 Skill」。</p>}

        <div className="skill-list">
          {list.map((item) => (
            <article key={item.name} className="skill-card">
              <div className="skill-card-main">
                <div className="skill-card-head">
                  <strong>{item.name}</strong>
                  <span className={`skill-grade ${item.grade ? '' : 'none'}`}>{item.grade || '未评'}</span>
                  {item.publish_ready && <span className="skill-badge ok">L2 可发布</span>}
                  {item.eval_ready && !item.publish_ready && <span className="skill-badge">L2 集齐</span>}
                </div>
                <p className="skill-title">{item.title || item.name}</p>
                <p className="skill-desc">{item.description || '（无 description）'}</p>
                <p className="skill-meta">
                  L0 {item.l0_pass}/{item.l0_total || '-'} · L1 {item.l1_pass}/{item.l1_total || '-'}
                  {item.eval_rate != null && item.eval_rate > 0 && <> · L2 {pct(item.eval_rate)}</>}
                  {!item.has_skill_md && <span className="skill-bad"> · 缺 SKILL.md</span>}
                  {!item.symlink_ok && <span className="skill-warn"> · 软链不可读</span>}
                </p>
              </div>
              <div className="skill-card-actions">
                <button className="skill-btn ghost" type="button" onClick={() => void openDetail(item.name)}>详情/优化</button>
                <button className="skill-btn ghost" type="button" disabled={busy} onClick={() => void score(item.name)}>评分</button>
                <button className="skill-btn ghost" type="button" onClick={() => void openEval(item.name)}>评测</button>
                <button className="skill-btn danger" type="button" onClick={() => void remove(item)}>删除</button>
              </div>
            </article>
          ))}
        </div>

        {detailName && (
          <section className="skill-detail">
            <div className="skill-detail-head">
              <h2>{detailName}</h2>
              <button
                className="skill-btn ghost"
                type="button"
                onClick={() => {
                  setDetailName(null)
                  setValidateResult(null)
                  setEvalView(null)
                }}
              >
                关闭
              </button>
            </div>

            <div className="skill-tabs">
              <button
                type="button"
                className={`skill-tab ${evalTab === 'score' ? 'active' : ''}`}
                onClick={() => setEvalTab('score')}
              >
                评分与优化
              </button>
              <button
                type="button"
                className={`skill-tab ${evalTab === 'eval' ? 'active' : ''}`}
                onClick={() => {
                  setEvalTab('eval')
                  if (!evalView) void loadEval(detailName)
                }}
              >
                L2 评测
              </button>
            </div>

            {evalTab === 'score' && (
              <div className="skill-score-box">
                <div className="skill-actions" style={{ marginBottom: 8 }}>
                  <button className="skill-btn" type="button" disabled={busy} onClick={() => void score(detailName)}>
                    {busy ? '评分中…' : '重新评分'}
                  </button>
                </div>
                {validateResult ? (
                  <>
                    <p>
                      等级 <strong>{validateResult.grade || '-'}</strong>
                      {' · '}L0 {validateResult.l0_pass}/{validateResult.l0_total}
                      {' · '}L1 {validateResult.l1_pass}/{validateResult.l1_total}
                    </p>
                    {(validateResult.checks || []).length > 0 && (
                      <div className="skill-checks">
                        {(validateResult.checks || []).map((c) => (
                          <span key={c.id} className={`skill-check-pill ${c.status}`}>{c.id}:{c.status}</span>
                        ))}
                      </div>
                    )}
                    {(validateResult.hints || []).length > 0 ? (
                      <div className="skill-hints">
                        <h3>优化建议（可一键应用）</h3>
                        {(validateResult.hints as SkillHint[]).map((h, i) => (
                          <div key={`${h.check_id}-${i}`} className={`skill-hint ${h.severity}`}>
                            <strong>[{h.check_id}] {h.title}</strong>
                            <p>{h.suggestion}</p>
                            {h.example && <pre>{h.example}</pre>}
                            <span className="skill-anchor">{h.doc_anchor}</span>
                            <div className="skill-actions" style={{ marginTop: 8 }}>
                              <button
                                className="skill-btn"
                                type="button"
                                disabled={busy || !['L0-6', 'L0-7', 'L0-9', 'L1-1', 'L1-2', 'L1-3', 'L1-4'].includes(h.check_id)}
                                onClick={() => void applyHint(h.check_id)}
                              >
                                应用建议
                              </button>
                            </div>
                          </div>
                        ))}
                      </div>
                    ) : (
                      <p className="skill-empty">暂无 FAIL/WARN 建议。可点「重新评分」刷新。</p>
                    )}
                  </>
                ) : (
                  <p className="skill-empty">尚未评分。点「重新评分」跑 L0/L1。</p>
                )}
                <pre className="skill-pre">{content || '（无正文）'}</pre>
              </div>
            )}

            {evalTab === 'eval' && (
              <div className="skill-eval-box">
                <p className="skill-eval-help">
                  按规范构造 ≥10 TP + ≥10 TN。勾选「会触发」表示你预期 Agent 会 Invoke。
                  TP 正确=会触发；TN 正确=不会触发。综合命中率 ≥80% 且两边各勾满 10 条即可发布。
                </p>
                <div className="skill-actions">
                  <button className="skill-btn ghost" type="button" disabled={busy} onClick={() => void seedEval()}>
                    生成 10+10 样例
                  </button>
                  <button className="skill-btn" type="button" disabled={busy || !evalView} onClick={() => void saveEval()}>
                    {busy ? '保存中…' : '保存评测集'}
                  </button>
                </div>
                {evalView && (
                  <>
                    <p className="skill-eval-summary">
                      TP {evalView.tp_count || 0} 条（已勾 {evalView.tp_marked || 0}，命中率 {pct(evalView.tp_hit_rate)}）
                      {' · '}
                      TN {evalView.tn_count || 0} 条（已勾 {evalView.tn_marked || 0}，正确率 {pct(evalView.tn_ok_rate)}）
                      {' · '}
                      综合 {pct(evalView.overall_rate)}
                      {evalView.publish_ready ? ' · ✅ 可发布' : evalView.ready ? ' · 集齐但未达标/未勾满' : ' · 未集齐 10+10'}
                    </p>
                    {renderCases('tp', evalView.tp || [])}
                    {renderCases('tn', evalView.tn || [])}
                  </>
                )}
                {!evalView && <p className="skill-empty">评测集加载中…</p>}
              </div>
            )}
          </section>
        )}
      </div>
    </div>
  )
}

export default SkillAdmin
