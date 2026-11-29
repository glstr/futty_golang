import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import {
  codeLayerAPI,
  type CodeLayerEdge,
  type CodeLayerNode,
  type CodeLayerScan,
} from '../../config/api'
import './CodeLayer.css'

type Lang = 'go' | 'ts'
type Project = 'snow_world' | 'drama_walker' | 'drama_operations'
type Filter = 'all' | 'violation' | 'same' | 'cycle'

const RELATION_LABEL: Record<string, string> = {
  allow: '允许',
  same: '同层',
  violation: '违规',
}

function CodeLayer() {
  const [lang, setLang] = useState<Lang>('go')
  const [project, setProject] = useState<Project>('snow_world')
  const [data, setData] = useState<CodeLayerScan | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [filter, setFilter] = useState<Filter>('all')
  const [query, setQuery] = useState('')
  const [selected, setSelected] = useState<string | null>(null)

  async function load(nextLang: Lang, nextProject: Project) {
    setLoading(true)
    setError('')
    try {
      const r = await codeLayerAPI.scan(nextLang, nextLang === 'ts' ? nextProject : undefined)
      if (r.error_code !== 0) {
        setError(r.error_msg || '扫描失败')
        return
      }
      setData({
        ...r,
        layers: r.layers || [],
        edges: r.edges || [],
        summaries: r.summaries || [],
        failures: r.failures || [],
      })
      setSelected(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : '扫描请求失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load(lang, project)
  }, [lang, project])

  const nodeMap = useMemo(() => {
    const m = new Map<string, CodeLayerNode>()
    for (const layer of data?.layers || []) {
      for (const n of layer.nodes || []) m.set(n.id, n)
    }
    return m
  }, [data])

  const q = query.trim().toLowerCase()

  const visibleEdges = useMemo(() => {
    const edges = data?.edges || []
    return edges.filter((e) => {
      if (filter === 'violation' && e.relation !== 'violation') return false
      if (filter === 'same' && e.relation !== 'same') return false
      if (filter === 'cycle' && !e.cycle) return false
      if (!q) return true
      return e.from.toLowerCase().includes(q) || e.to.toLowerCase().includes(q)
    })
  }, [data, filter, q])

  const externalViolations = useMemo(() => {
    if (filter !== 'violation' || !data) return []
    const rows: { node: string; import: string }[] = []
    for (const layer of data.layers || []) {
      for (const n of layer.nodes || []) {
        if (q && !n.id.toLowerCase().includes(q)) continue
        for (const ext of n.externals || []) {
          if (ext.violation) rows.push({ node: n.id, import: ext.import })
        }
      }
    }
    return rows
  }, [data, filter, q])

  const selectedNode = selected ? nodeMap.get(selected) : undefined
  const deps = useMemo(() => (data?.edges || []).filter((e) => e.from === selected), [data, selected])
  const dependents = useMemo(() => (data?.edges || []).filter((e) => e.to === selected), [data, selected])

  function onLang(next: Lang) {
    setLang(next)
  }

  function matchNode(id: string) {
    return !q || id.toLowerCase().includes(q)
  }

  return (
    <div className="cl-root">
      <div className="cl-wrap">
        <Link className="cl-back" to="/">
          ← 返回作品墙
        </Link>
        <header className="cl-header">
          <div>
            <h1>代码分层</h1>
            <p className="cl-sub">查看本仓库 Go 与 TypeScript 的分包分层、依赖方向与违规边</p>
          </div>
          <button
            type="button"
            className="cl-btn"
            disabled={loading}
            onClick={() => void load(lang, project)}
          >
            {loading ? '扫描中…' : '重新扫描'}
          </button>
        </header>

        <div className="cl-toolbar">
          <div className="cl-seg" role="group" aria-label="语言">
            <button type="button" className={lang === 'go' ? 'on' : ''} onClick={() => onLang('go')}>
              Golang
            </button>
            <button type="button" className={lang === 'ts' ? 'on' : ''} onClick={() => onLang('ts')}>
              TypeScript
            </button>
          </div>
          {lang === 'ts' && (
            <div className="cl-seg" role="group" aria-label="工程">
              <button
                type="button"
                className={project === 'snow_world' ? 'on' : ''}
                onClick={() => setProject('snow_world')}
              >
                snow_world
              </button>
              <button
                type="button"
                className={project === 'drama_walker' ? 'on' : ''}
                onClick={() => setProject('drama_walker')}
              >
                drama_walker
              </button>
              <button
                type="button"
                className={project === 'drama_operations' ? 'on' : ''}
                onClick={() => setProject('drama_operations')}
              >
                drama_operations
              </button>
            </div>
          )}
          <input
            className="cl-search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="搜索包名"
            aria-label="搜索包名"
          />
        </div>

        <div className="cl-filters" role="group" aria-label="筛选">
          {(
            [
              ['all', '全部'],
              ['violation', '只看违规'],
              ['same', '只看同层'],
              ['cycle', '只看循环'],
            ] as const
          ).map(([k, label]) => (
            <button key={k} type="button" className={filter === k ? 'on' : ''} onClick={() => setFilter(k)}>
              {label}
            </button>
          ))}
        </div>

        {error && <p className="cl-err">{error}</p>}
        {loading && !data && <p className="cl-empty">扫描中…</p>}

        {data && (
          <div className="cl-body">
            <section className="cl-layers" aria-label="分层分栏">
              {data.layers.map((layer) => {
                const nodes = (layer.nodes || []).filter((n) => matchNode(n.id))
                return (
                  <div key={layer.id} className="cl-layer">
                    <h2>
                      {layer.title}
                      <span>{nodes.length}</span>
                    </h2>
                    {nodes.length === 0 ? (
                      <p className="cl-empty-sm">本层暂无包</p>
                    ) : (
                      <ul>
                        {nodes.map((n) => (
                          <li key={n.id}>
                            <button
                              type="button"
                              className={selected === n.id ? 'cl-card on' : 'cl-card'}
                              onClick={() => setSelected(n.id)}
                            >
                              <strong>{n.name}</strong>
                              <span>
                                出 {n.out_count} · 入 {n.in_count} · 违规 {n.violation_count}
                              </span>
                            </button>
                          </li>
                        ))}
                      </ul>
                    )}
                  </div>
                )
              })}
            </section>

            <aside className="cl-side">
              <section className="cl-panel">
                <h2>依赖表</h2>
                {visibleEdges.length === 0 && externalViolations.length === 0 ? (
                  <p className="cl-empty-sm">
                    {filter === 'cycle' ? '当前没有循环依赖' : '没有符合筛选的依赖边'}
                  </p>
                ) : (
                  <div className="cl-table-wrap">
                    <table className="cl-table">
                      <thead>
                        <tr>
                          <th>源包</th>
                          <th>目标包</th>
                          <th>关系</th>
                          <th>文件数</th>
                        </tr>
                      </thead>
                      <tbody>
                        {visibleEdges.map((e) => (
                          <tr key={`${e.from}->${e.to}`}>
                            <td>
                              <button type="button" className="cl-link" onClick={() => setSelected(e.from)}>
                                {e.from}
                              </button>
                            </td>
                            <td>
                              <button type="button" className="cl-link" onClick={() => setSelected(e.to)}>
                                {e.to}
                              </button>
                            </td>
                            <td>
                              <span className={`cl-tag ${e.relation}`}>
                                {RELATION_LABEL[e.relation] || e.relation}
                              </span>
                              {e.cycle && <span className="cl-tag cycle">循环</span>}
                            </td>
                            <td>{e.file_count}</td>
                          </tr>
                        ))}
                        {externalViolations.map((row) => (
                          <tr key={`${row.node}::${row.import}`}>
                            <td>
                              <button type="button" className="cl-link" onClick={() => setSelected(row.node)}>
                                {row.node}
                              </button>
                            </td>
                            <td>
                              <code>{row.import}</code>
                            </td>
                            <td>
                              <span className="cl-tag violation">违规</span>
                              <span className="cl-meta"> 外部</span>
                            </td>
                            <td>—</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </section>

              <section className="cl-panel">
                <h2>层汇总</h2>
                {(data.summaries || []).length === 0 ? (
                  <p className="cl-empty-sm">暂无层间依赖</p>
                ) : (
                  <div className="cl-table-wrap">
                    <table className="cl-table">
                      <thead>
                        <tr>
                          <th>源层</th>
                          <th>目标层</th>
                          <th>边数</th>
                        </tr>
                      </thead>
                      <tbody>
                        {data.summaries.map((s) => (
                          <tr key={`${s.from_layer}->${s.to_layer}`}>
                            <td>{s.from_layer}</td>
                            <td>{s.to_layer}</td>
                            <td>{s.count}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </section>

              <section className="cl-panel">
                <h2>包详情</h2>
                {!selectedNode ? (
                  <p className="cl-empty-sm">点击包卡片或依赖表中的包名查看详情</p>
                ) : (
                  <div className="cl-detail">
                    <h3>{selectedNode.name}</h3>
                    <p className="cl-meta">
                      层 {selectedNode.layer} · 出 {selectedNode.out_count} · 入 {selectedNode.in_count} · 违规{' '}
                      {selectedNode.violation_count}
                    </p>
                    <EdgeList title="依赖谁" edges={deps} pick="to" onPick={setSelected} />
                    <EdgeList title="被谁依赖" edges={dependents} pick="from" onPick={setSelected} />
                    <div>
                      <h4>外部依赖</h4>
                      {(selectedNode.externals || []).length === 0 ? (
                        <p className="cl-empty-sm">无</p>
                      ) : (
                        <ul className="cl-list">
                          {selectedNode.externals.map((ext) => (
                            <li key={ext.import}>
                              <code>{ext.import}</code>
                              <span className="cl-meta"> {ext.kind}</span>
                              {ext.violation && <span className="cl-tag violation">违规</span>}
                            </li>
                          ))}
                        </ul>
                      )}
                    </div>
                  </div>
                )}
              </section>

              {(data.failures || []).length > 0 && (
                <section className="cl-panel">
                  <h2>解析失败</h2>
                  <ul className="cl-list">
                    {data.failures.map((f) => (
                      <li key={`${f.path}:${f.reason}`}>
                        <code>{f.path}</code>
                        <span className="cl-meta"> — {f.reason}</span>
                      </li>
                    ))}
                  </ul>
                </section>
              )}
            </aside>
          </div>
        )}
      </div>
    </div>
  )
}

function EdgeList({
  title,
  edges,
  pick,
  onPick,
}: {
  title: string
  edges: CodeLayerEdge[]
  pick: 'from' | 'to'
  onPick: (id: string) => void
}) {
  return (
    <div>
      <h4>{title}</h4>
      {edges.length === 0 ? (
        <p className="cl-empty-sm">无</p>
      ) : (
        <ul className="cl-list">
          {edges.map((e) => {
            const id = pick === 'from' ? e.from : e.to
            return (
              <li key={`${e.from}->${e.to}`}>
                <button type="button" className="cl-link" onClick={() => onPick(id)}>
                  {id}
                </button>
                <span className={`cl-tag ${e.relation}`}>{RELATION_LABEL[e.relation] || e.relation}</span>
                {e.cycle && <span className="cl-tag cycle">循环</span>}
                <div className="cl-files">
                  {e.files.map((f) => (
                    <code key={f}>{f}</code>
                  ))}
                </div>
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
}

export default CodeLayer
