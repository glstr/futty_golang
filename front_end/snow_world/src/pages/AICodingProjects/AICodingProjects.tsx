import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { deliveryAPI, type DeliveryStats, type DeliverySummary } from '../../config/api'
import './AICodingProjects.css'

const DEFAULT_STAGES = [
  '需求文档',
  '技术文档',
  '执行方案',
  '代码',
  '代码评审',
  '自动化测试',
  '部署',
]

/** 拖拽只改本地筛选列，不写回门禁状态 */
type FilterCol = string | 'all' | 'done'

export default function AICodingProjects() {
  const nav = useNavigate()
  const [workflow, setWorkflow] = useState<string[]>(DEFAULT_STAGES)
  const [list, setList] = useState<DeliverySummary[]>([])
  const [stats, setStats] = useState<DeliveryStats | null>(null)
  const [filter, setFilter] = useState<FilterCol>('all')
  const [msg, setMsg] = useState('')
  const [dragId, setDragId] = useState<string | null>(null)

  const [loading, setLoading] = useState(true)

  async function load() {
    setMsg('')
    setLoading(true)
    try {
      const [lr, sr] = await Promise.all([deliveryAPI.list(), deliveryAPI.stats()])
      if (lr.error_code !== 0) {
        setMsg(lr.error_msg || '加载列表失败')
        return
      }
      if (sr.error_code !== 0) {
        setMsg(sr.error_msg || '加载统计失败')
        return
      }
      if (lr.workflow?.length) setWorkflow(lr.workflow)
      setList(lr.list || [])
      setStats(sr)
    } catch (e) {
      const tip =
        e instanceof Error
          ? e.message === 'Failed to fetch'
            ? 'Failed to fetch：无法连接后端。请确认用本机打开时后端在 :8882，或用当前局域网 IP 访问前端。'
            : e.message
          : '加载失败'
      setMsg(tip)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [])

  const visible = useMemo(() => {
    if (filter === 'all') return list
    if (filter === 'done') return list.filter((x) => x.all_passed)
    return list.filter((x) => !x.all_passed && x.current_stage === filter)
  }, [list, filter])

  function onDropColumn(col: FilterCol) {
    if (!dragId) return
    // 仅切换筛选视图，绝不改写服务器状态
    setFilter(col)
    setDragId(null)
  }

  return (
    <div className="acp-root">
      <div className="acp-wrap">
        <div className="acp-nav">
          <Link to="/ai-coding" className="acp-link">
            ← 工作台
          </Link>
          <Link to="/" className="acp-link">
            作品墙
          </Link>
        </div>
        <h1>AI Coding 项目管理</h1>
        <p className="acp-sub">
          看板与拖拽只用于筛选查看。门禁真状态由 TypeScript CLI / Go 接口判定，拖到「部署」列不会变成通过。
        </p>

        {msg && <div className="acp-err">{msg}</div>}

        <section className="acp-panel">
          <div className="acp-panel-head">
            <h2>阶段卡住统计</h2>
            <button type="button" className="acp-btn ghost" onClick={() => void load()}>
              刷新
            </button>
          </div>
          {stats ? (
            <div className="acp-stats">
              <div className="acp-stat">
                <strong>{stats.total}</strong>
                <span>总需求</span>
              </div>
              <div className="acp-stat">
                <strong>{stats.all_passed}</strong>
                <span>已完成</span>
              </div>
              {workflow.map((name) => (
                <div key={name} className="acp-stat">
                  <strong>{stats.stuck_by_stage?.[name] ?? 0}</strong>
                  <span>{name}</span>
                </div>
              ))}
            </div>
          ) : (
            <p className="acp-empty">{loading ? '加载中…' : msg || '暂无统计'}</p>
          )}
        </section>

        <section className="acp-panel">
          <div className="acp-filters">
            <button
              type="button"
              className={filter === 'all' ? 'on' : ''}
              onClick={() => setFilter('all')}
            >
              全部
            </button>
            <button
              type="button"
              className={filter === 'done' ? 'on' : ''}
              onClick={() => setFilter('done')}
            >
              已完成
            </button>
            {workflow.map((name) => (
              <button
                key={name}
                type="button"
                className={filter === name ? 'on' : ''}
                onClick={() => setFilter(name)}
              >
                {name}
              </button>
            ))}
          </div>
        </section>

        <section className="acp-board" aria-label="七列看板（拖拽仅筛选）">
          {workflow.map((col) => {
            const cards = list.filter((x) =>
              x.all_passed ? false : x.current_stage === col,
            )
            return (
              <div
                key={col}
                className="acp-col"
                onDragOver={(e) => e.preventDefault()}
                onDrop={() => onDropColumn(col)}
              >
                <h3>
                  {col}
                  <em>{cards.length}</em>
                </h3>
                <ul>
                  {cards.map((item) => (
                    <li
                      key={item.id}
                      draggable
                      onDragStart={() => setDragId(item.id)}
                      onDragEnd={() => setDragId(null)}
                    >
                      <button
                        type="button"
                        className="acp-card"
                        onClick={() => nav(`/ai-coding?id=${encodeURIComponent(item.id)}`)}
                      >
                        <span className="acp-rd">{item.rd_no}</span>
                        <span className="acp-title">{item.title}</span>
                        <span className="acp-meta">
                          {item.progress_total > 0
                            ? `${item.progress_done}/${item.progress_total}`
                            : item.current_state}
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              </div>
            )
          })}
          <div
            className="acp-col done"
            onDragOver={(e) => e.preventDefault()}
            onDrop={() => onDropColumn('done')}
          >
            <h3>
              已完成
              <em>{list.filter((x) => x.all_passed).length}</em>
            </h3>
            <ul>
              {list
                .filter((x) => x.all_passed)
                .map((item) => (
                  <li key={item.id}>
                    <button
                      type="button"
                      className="acp-card"
                      onClick={() => nav(`/ai-coding?id=${encodeURIComponent(item.id)}`)}
                    >
                      <span className="acp-rd">{item.rd_no}</span>
                      <span className="acp-title">{item.title}</span>
                    </button>
                  </li>
                ))}
            </ul>
          </div>
        </section>

        <section className="acp-panel">
          <h2>列表（当前筛选：{filter === 'all' ? '全部' : filter === 'done' ? '已完成' : filter}）</h2>
          {visible.length === 0 ? (
            <p className="acp-empty">无匹配项</p>
          ) : (
            <table className="acp-table">
              <thead>
                <tr>
                  <th>编号</th>
                  <th>标题</th>
                  <th>阶段</th>
                  <th>进度</th>
                </tr>
              </thead>
              <tbody>
                {visible.map((item) => (
                  <tr key={item.id} onClick={() => nav(`/ai-coding?id=${encodeURIComponent(item.id)}`)}>
                    <td>{item.rd_no}</td>
                    <td>{item.title}</td>
                    <td>{item.all_passed ? '已完成' : item.current_stage}</td>
                    <td>
                      {item.progress_total > 0
                        ? `${item.progress_done}/${item.progress_total}`
                        : '—'}
                    </td>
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
