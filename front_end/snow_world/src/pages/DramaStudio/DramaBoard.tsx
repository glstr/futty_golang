import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { dramaAPI, type DramaProject } from '../../config/api'
import './DramaStudio.css'

const QA_ITEMS: { key: string; label: string }[] = [
  { key: 'ai_label', label: '已添加 AI 生成内容标识' },
  { key: 'no_violation', label: '无违规擦边 / 敏感内容' },
  { key: 'vertical_ok', label: '竖屏比例与时长符合平台规范' },
]

export default function DramaBoard() {
  const { id } = useParams()
  const projectId = Number(id)
  const [p, setP] = useState<DramaProject | null>(null)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [assetName, setAssetName] = useState('主角定妆')
  const [outlineEdit, setOutlineEdit] = useState('')

  const apply = (r: DramaProject & { error_code: number; error_msg?: string }) => {
    if (r.error_code !== 0) {
      setErr(r.error_msg || '操作失败')
      return
    }
    setErr('')
    setP(r)
    if (r.outline != null) setOutlineEdit(r.outline)
  }

  const load = async () => {
    if (!projectId) return
    const r = await dramaAPI.detail(projectId)
    apply(r)
  }

  useEffect(() => {
    void load()
    const t = window.setInterval(() => {
      void load()
    }, 2000)
    return () => window.clearInterval(t)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectId])

  const run = async (fn: () => Promise<DramaProject & { error_code: number; error_msg?: string }>) => {
    setBusy(true)
    try {
      apply(await fn())
    } finally {
      setBusy(false)
    }
  }

  if (!projectId) {
    return (
      <div className="ds-root">
        <div className="ds-wrap">
          <p className="ds-err">无效项目</p>
        </div>
      </div>
    )
  }

  if (!p) {
    return (
      <div className="ds-root">
        <div className="ds-wrap">
          <Link className="ds-back" to="/drama">
            ← 项目列表
          </Link>
          <p className="ds-empty">{err || '加载中…'}</p>
        </div>
      </div>
    )
  }

  const checklist = p.checklist || {}
  const qaReady = QA_ITEMS.every((i) => checklist[i.key])
  const allShots = (p.episodes || []).flatMap((ep) =>
    (ep.shots || []).map((sh) => ({ ep, sh })),
  )

  return (
    <div className="ds-root">
      <div className="ds-wrap">
        <Link className="ds-back" to="/drama">
          ← 项目列表
        </Link>
        <div className="ds-header">
          <div>
            <h1>{p.title}</h1>
            <p className="ds-sub">
              {p.genre} · {p.episode_count} 集 · {p.seconds_per_ep}s/集 · 阶段 {p.stage}
            </p>
          </div>
        </div>

        <div className="ds-stage-bar">
          {(p.stage_bar || []).map((s) => (
            <span key={s.stage} className={`ds-stage ${s.status}`}>
              {s.label}
            </span>
          ))}
        </div>

        <div className="ds-toolbar">
          <button
            className="ds-btn"
            type="button"
            disabled={busy || p.stage === 'done'}
            onClick={() => void run(() => dramaAPI.advance(p.id))}
          >
            推进阶段
          </button>
          {p.queue_paused ? (
            <button
              className="ds-btn"
              type="button"
              disabled={busy}
              onClick={() => void run(() => dramaAPI.resumeQueue(p.id))}
            >
              继续队列
            </button>
          ) : (
            <button
              className="ds-ghost"
              type="button"
              disabled={busy}
              onClick={() => void run(() => dramaAPI.pauseQueue(p.id))}
            >
              暂停队列
            </button>
          )}
          <span className="ds-cost">累计预估成本 ¥{Number(p.cost_estimate || 0).toFixed(2)}</span>
        </div>
        {err && <p className="ds-err">{err}</p>}

        <section className="ds-panel">
          <h2>1. 剧本工程</h2>
          <div className="ds-toolbar">
            <button
              className="ds-btn"
              type="button"
              disabled={busy}
              onClick={() => void run(() => dramaAPI.generateScript(p.id))}
            >
              Mock 生成大纲+分集
            </button>
            <button
              className="ds-ghost"
              type="button"
              disabled={busy}
              onClick={() =>
                void run(() =>
                  dramaAPI.saveScript({
                    id: p.id,
                    outline: outlineEdit,
                    episodes: p.episodes,
                  }),
                )
              }
            >
              保存大纲
            </button>
          </div>
          <textarea value={outlineEdit} onChange={(e) => setOutlineEdit(e.target.value)} />
          <div style={{ marginTop: 10 }}>
            {(p.episodes || []).slice(0, 5).map((ep) => (
              <div key={ep.id} className="ds-meta" style={{ marginBottom: 6 }}>
                <strong>
                  {ep.title}（#{ep.ep_no}）
                </strong>
                <div style={{ whiteSpace: 'pre-wrap', color: '#d4c4b4', marginTop: 2 }}>
                  {(ep.script_text || '').slice(0, 160)}
                  {(ep.script_text || '').length > 160 ? '…' : ''}
                </div>
              </div>
            ))}
            {(p.episodes || []).length > 5 && (
              <p className="ds-meta">…共 {p.episodes!.length} 集</p>
            )}
          </div>
        </section>

        <section className="ds-panel">
          <h2>2. 资产库</h2>
          <div className="ds-form-row">
            <input value={assetName} onChange={(e) => setAssetName(e.target.value)} />
            <button
              className="ds-btn"
              type="button"
              disabled={busy || !assetName.trim()}
              onClick={() =>
                void run(() =>
                  dramaAPI.upsertAsset({
                    project_id: p.id,
                    kind: 'character',
                    name: assetName.trim(),
                  }),
                )
              }
            >
              添加角色资产
            </button>
          </div>
          <ul className="ds-meta">
            {(p.assets || []).map((a) => (
              <li key={a.id}>
                [{a.kind}] {a.name} — {a.file_url}
              </li>
            ))}
          </ul>
        </section>

        <section className="ds-panel">
          <h2>3. 分镜与渲染队列</h2>
          <div className="ds-toolbar">
            <button
              className="ds-btn"
              type="button"
              disabled={busy}
              onClick={() => void run(() => dramaAPI.storyboard({ project_id: p.id }))}
            >
              拆分镜头
            </button>
            <button
              className="ds-ghost"
              type="button"
              disabled={busy || allShots.length === 0}
              onClick={async () => {
                setBusy(true)
                try {
                  let last: (DramaProject & { error_code: number; error_msg?: string }) | null = null
                  for (const { sh } of allShots) {
                    if (sh.status === 'success' || sh.status === 'skipped') continue
                    last = await dramaAPI.shotAction({
                      project_id: p.id,
                      shot_id: sh.id,
                      action: 'enqueue',
                    })
                  }
                  if (last) apply(last)
                } finally {
                  setBusy(false)
                }
              }}
            >
              全部入队渲染
            </button>
          </div>
          {allShots.length === 0 ? (
            <p className="ds-empty">先生成剧本并拆分镜头</p>
          ) : (
            <table className="ds-table">
              <thead>
                <tr>
                  <th>集/镜</th>
                  <th>Prompt</th>
                  <th>Provider</th>
                  <th>状态</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {allShots.map(({ ep, sh }) => (
                  <tr key={sh.id}>
                    <td>
                      E{ep.ep_no}-S{sh.shot_no}
                    </td>
                    <td>{(sh.prompt || '').slice(0, 48)}</td>
                    <td>{sh.provider}</td>
                    <td>
                      <span className={`ds-status ${sh.status}`}>{sh.status}</span>
                      {sh.error_msg ? <div className="ds-err">{sh.error_msg}</div> : null}
                    </td>
                    <td>
                      <div className="ds-actions">
                        <button
                          className="ds-ghost"
                          type="button"
                          disabled={busy}
                          onClick={() =>
                            void run(() =>
                              dramaAPI.shotAction({
                                project_id: p.id,
                                shot_id: sh.id,
                                action: 'enqueue',
                              }),
                            )
                          }
                        >
                          入队
                        </button>
                        <button
                          className="ds-ghost"
                          type="button"
                          disabled={busy}
                          onClick={() =>
                            void run(() =>
                              dramaAPI.shotAction({
                                project_id: p.id,
                                shot_id: sh.id,
                                action: 'retry',
                              }),
                            )
                          }
                        >
                          重试
                        </button>
                        <button
                          className="ds-ghost"
                          type="button"
                          disabled={busy}
                          onClick={() =>
                            void run(() =>
                              dramaAPI.shotAction({
                                project_id: p.id,
                                shot_id: sh.id,
                                action: 'skip',
                              }),
                            )
                          }
                        >
                          跳过
                        </button>
                        <button
                          className="ds-ghost"
                          type="button"
                          disabled={busy}
                          onClick={() =>
                            void run(() =>
                              dramaAPI.shotAction({
                                project_id: p.id,
                                shot_id: sh.id,
                                action: 'change_provider',
                                provider: sh.provider === 'mock' ? 'kling' : 'mock',
                              }),
                            )
                          }
                        >
                          换工具
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>

        <section className="ds-panel">
          <h2>4. 合成导出</h2>
          <button
            className="ds-btn"
            type="button"
            disabled={busy}
            onClick={() => void run(() => dramaAPI.compose(p.id))}
          >
            Mock 配音占位 + 导出工程包
          </button>
        </section>

        <section className="ds-panel">
          <h2>5. 质检关卡</h2>
          <div className="ds-check">
            {QA_ITEMS.map((item) => (
              <label key={item.key}>
                <input
                  type="checkbox"
                  checked={!!checklist[item.key]}
                  onChange={(e) => {
                    const next = { ...checklist, [item.key]: e.target.checked }
                    void run(() =>
                      dramaAPI.submitQA({ id: p.id, checklist: next, mark_ready: false }),
                    )
                  }}
                />
                {item.label}
              </label>
            ))}
          </div>
          <div className="ds-toolbar" style={{ marginTop: 12 }}>
            <button
              className="ds-btn"
              type="button"
              disabled={busy || !qaReady || p.stage === 'done'}
              onClick={() =>
                void run(() =>
                  dramaAPI.submitQA({ id: p.id, checklist, mark_ready: true }),
                )
              }
            >
              标记可发布
            </button>
            {!qaReady && <span className="ds-meta">需勾选全部质检项</span>}
            {p.stage === 'done' && <span className="ds-badge">已完成</span>}
          </div>
        </section>

        <section className="ds-panel">
          <h2>最近任务</h2>
          {(p.recent_jobs || []).length === 0 ? (
            <p className="ds-empty">暂无任务日志</p>
          ) : (
            <table className="ds-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>类型</th>
                  <th>Provider</th>
                  <th>状态</th>
                  <th>成本</th>
                  <th>错误</th>
                </tr>
              </thead>
              <tbody>
                {(p.recent_jobs || []).map((j) => (
                  <tr key={j.id}>
                    <td>{j.id}</td>
                    <td>{j.kind}</td>
                    <td>{j.provider}</td>
                    <td>
                      <span className={`ds-status ${j.status}`}>{j.status}</span>
                    </td>
                    <td>{Number(j.cost_estimate || 0).toFixed(2)}</td>
                    <td className="ds-err">{j.error_msg || ''}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      </div>
    </div>
  )
}
