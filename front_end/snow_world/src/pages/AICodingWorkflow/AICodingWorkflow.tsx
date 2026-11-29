import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import {
  deliveryAPI,
  type DeliveryDetail,
  type DeliveryStage,
  type DeliverySummary,
} from '../../config/api'
import './AICodingWorkflow.css'

const STAGE_HINT =
  '顺序门禁：需求文档 → 技术文档 → 执行方案 → 代码 → 代码评审 → 自动化测试 → 部署就绪。前一阶段未通过时，后一阶段不推进。部署≠生产发布。'

function stateClass(state?: string) {
  if (!state) return 'pending'
  if (state.startsWith('通过')) return 'pass'
  if (state === '未开始') return 'pending'
  return 'fail'
}

function StagePipeline({
  workflow,
  stages,
  currentStage,
}: {
  workflow: string[]
  stages?: DeliveryStage[]
  currentStage?: string
}) {
  const byName = new Map((stages || []).map((s) => [s.name, s]))
  return (
    <ol className="acw-pipeline" aria-label="AI Coding 完整流程">
      {workflow.map((name, i) => {
        const st = byName.get(name)
        const active = currentStage === name || (!stages && i === 0)
        return (
          <li
            key={name}
            className={`acw-step ${stateClass(st?.state)} ${active ? 'active' : ''}`}
          >
            <span className="acw-step-idx">{i + 1}</span>
            <span className="acw-step-name">{name}</span>
            {st?.state && <span className="acw-step-state">{st.state}</span>}
          </li>
        )
      })}
    </ol>
  )
}

function DocFlags({ detail }: { detail: DeliveryDetail }) {
  const d = detail.documents
  const items: [string, boolean][] = [
    ['requirement.md', !!d?.requirement],
    ['tech-design.md', !!d?.tech_design],
    ['progress.md', !!d?.progress],
    ['workflow.env', !!d?.workflow_env],
    ['cr.json', !!d?.cr_json],
    ['index', !!d?.index],
  ]
  return (
    <ul className="acw-docs">
      {items.map(([label, ok]) => (
        <li key={label} className={ok ? 'ok' : 'miss'}>
          {ok ? '有' : '缺'} {label}
        </li>
      ))}
    </ul>
  )
}

export default function AICodingWorkflow() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [workflow, setWorkflow] = useState<string[]>([
    '需求文档',
    '技术文档',
    '执行方案',
    '代码',
    '代码评审',
    '自动化测试',
    '部署',
  ])
  const [list, setList] = useState<DeliverySummary[]>([])
  const [selected, setSelected] = useState<string | null>(null)
  const [detail, setDetail] = useState<DeliveryDetail | null>(null)
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)
  const autoOpened = useRef(false)

  async function loadList() {
    setMsg('')
    let r
    try {
      r = await deliveryAPI.list()
    } catch (e) {
      setMsg(e instanceof Error ? `需求列表加载失败：${e.message}` : '需求列表加载失败')
      return
    }
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载需求列表失败')
      return
    }
    if (r.workflow?.length) setWorkflow(r.workflow)
    const items = r.list || []
    setList(items)
    const qid = searchParams.get('id')
    if (qid && items.some((x) => x.id === qid)) {
      autoOpened.current = true
      void loadDetail(qid)
      return
    }
    if (!autoOpened.current && items.length) {
      autoOpened.current = true
      const prefer = items.find((x) => x.id.includes('RD026')) || items[0]
      void loadDetail(prefer.id)
    }
  }

  async function loadDetail(id: string) {
    setBusy(true)
    setMsg('')
    try {
      const r = await deliveryAPI.detail(id, false)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '加载详情失败')
        return
      }
      if (r.workflow?.length) setWorkflow(r.workflow)
      setDetail(r)
      setSelected(id)
      setSearchParams({ id }, { replace: true })
    } catch (e) {
      setMsg(e instanceof Error ? `需求详情加载失败：${e.message}` : '需求详情加载失败')
    } finally {
      setBusy(false)
    }
  }

  async function runGate(id: string) {
    setBusy(true)
    setMsg('')
    try {
      const r = await deliveryAPI.gateRun(id)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '跑门禁失败')
        return
      }
      if (r.workflow?.length) setWorkflow(r.workflow)
      setDetail(r)
      setSelected(id)
    } catch (e) {
      setMsg(e instanceof Error ? `跑门禁失败：${e.message}` : '跑门禁失败')
    } finally {
      setBusy(false)
    }
  }

  useEffect(() => {
    void loadList()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <div className="acw-root">
      <div className="acw-wrap">
        <div className="acw-nav-row">
          <Link to="/" className="acw-back">
            ← 返回作品墙
          </Link>
          <Link to="/ai-coding/projects" className="acw-back">
            项目管理 →
          </Link>
        </div>
        <h1>AI Coding 工作台</h1>
        <p className="acw-sub">{STAGE_HINT} 需求项目读取自仓库 doc/rd 下各 RD 目录。</p>

        <section className="acw-panel">
          <h2>完整流程（七段）</h2>
          <StagePipeline
            workflow={workflow}
            stages={detail?.stages}
            currentStage={detail?.current_stage}
          />
        </section>

        {msg && <div className="acw-err">{msg}</div>}

        <div className="acw-grid">
          <section className="acw-panel">
            <div className="acw-panel-head">
              <h2>需求项目</h2>
              <button type="button" className="acw-btn ghost" onClick={() => void loadList()} disabled={busy}>
                刷新列表
              </button>
            </div>
            {list.length === 0 ? (
              <p className="acw-empty">暂无 RD 目录</p>
            ) : (
              <ul className="acw-list">
                {list.map((item) => (
                  <li key={item.id}>
                    <button
                      type="button"
                      className={`acw-card ${selected === item.id ? 'selected' : ''}`}
                      onClick={() => void loadDetail(item.id)}
                    >
                      <div className="acw-card-top">
                        <span className="acw-rd">{item.rd_no || item.id}</span>
                        <span className={`acw-badge ${stateClass(item.current_state)}`}>
                          {item.all_passed ? '已完成' : item.current_stage}
                        </span>
                      </div>
                      <div className="acw-card-title">{item.title}</div>
                      {item.summary && <div className="acw-card-meta">{item.summary}</div>}
                      <div className="acw-card-meta">
                        步骤：{item.current_stage}
                        {item.current_state ? ` · ${item.current_state}` : ''}
                        {item.cr_status ? ` · CR ${item.cr_status}` : ''}
                        {item.progress_total > 0
                          ? ` · 进度 ${item.progress_done}/${item.progress_total}`
                          : ''}
                      </div>
                      {item.next_action && <div className="acw-card-next">下一动作：{item.next_action}</div>}
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="acw-panel acw-detail">
            <div className="acw-panel-head">
              <h2>完整情况</h2>
              {detail && (
                <button
                  type="button"
                  className="acw-btn"
                  disabled={busy}
                  onClick={() => void runGate(detail.id)}
                >
                  {busy ? '执行中…' : '跑门禁'}
                </button>
              )}
            </div>
            {!detail ? (
              <p className="acw-empty">选择左侧需求查看详情</p>
            ) : (
              <>
                <h3 className="acw-detail-title">
                  {detail.rd_no} · {detail.title}
                </h3>
                <p className="acw-detail-line">
                  当前步骤：<strong>{detail.current_stage}</strong>
                  {detail.current_state ? `（${detail.current_state}）` : ''}
                </p>
                <p className="acw-detail-line">来源：{detail.source_dir || `doc/rd/${detail.id}`}</p>
                <p className="acw-detail-line">下一动作：{detail.next_action || '—'}</p>
                {detail.feature_ids && detail.feature_ids.length > 0 && (
                  <p className="acw-detail-line">功能编号：{detail.feature_ids.join(' ')}</p>
                )}

                <h4>阶段明细</h4>
                <ul className="acw-stage-list">
                  {(detail.stages || []).map((st) => (
                    <li key={st.name} className={stateClass(st.state)}>
                      <span>{st.name}</span>
                      <span>{st.state}</span>
                      {st.reason && <em>{st.reason}</em>}
                    </li>
                  ))}
                </ul>

                <h4>文档清单</h4>
                <DocFlags detail={detail} />

                <h4>证据区</h4>
                <p className="acw-detail-line">
                  CR：{detail.cr_status || (detail.documents?.cr_json ? '已有 cr.json' : '无')}
                </p>
                <p className="acw-detail-line">
                  {detail.deploy_note || '部署段仅为就绪检查，不等于已生产发布'}
                </p>

                <h4>需求文档</h4>
                {detail.requirement_markdown ? (
                  <pre className="acw-md">{detail.requirement_markdown}</pre>
                ) : (
                  <p className="acw-detail-line">该目录下没有 requirement.md</p>
                )}

                <h4>进度摘要</h4>
                <p className="acw-detail-line">
                  {detail.progress_summary || '无 progress.md'}
                  {detail.progress_total > 0
                    ? `（勾选 ${detail.progress_done}/${detail.progress_total}）`
                    : ''}
                </p>
                {detail.progress_markdown && (
                  <pre className="acw-md">{detail.progress_markdown}</pre>
                )}
                {detail.gate_raw && (
                  <>
                    <h4>门禁输出</h4>
                    <pre className="acw-md">{detail.gate_raw}</pre>
                  </>
                )}
              </>
            )}
          </section>
        </div>
      </div>
    </div>
  )
}
