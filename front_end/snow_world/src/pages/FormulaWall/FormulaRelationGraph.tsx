import { useEffect, useMemo, useRef, useState } from 'react'
import * as echarts from 'echarts'
import 'echarts-gl'
import {
  buildCrossEdges,
  directSensitivities,
  endToEndSensitivities,
  evaluateFormulaSet,
  formatNum,
  parseFormulaSet,
  type RelKind,
  type SensCell,
} from './formulaEval'
import './FormulaWall.css'

type Props = {
  /** 多行公式，每行一条 */
  expression: string
  compact?: boolean
  /** 初始种子变量（如广告文档例子） */
  initialVars?: Record<string, number>
}

type ViewMode = 'impact' | 'deps' | '2d' | '3d'

function relText(rel: RelKind) {
  if (rel === 'same') return '↑ 同向'
  if (rel === 'opposite') return '↓ 反向'
  return '≈ 几乎不变'
}

function cellOf(cells: SensCell[], from: string, to: string) {
  return cells.find((c) => c.from === from && c.to === to)
}

type VarRow = {
  name: string
  value: number
  role: 'seed' | 'sweep'
  min: number
  max: number
}

function FormulaRelationGraph({ expression, compact, initialVars }: Props) {
  const [view, setView] = useState<ViewMode>('impact')
  const [plotOutput, setPlotOutput] = useState('')
  const [rows, setRows] = useState<VarRow[]>([])
  const [seedKey, setSeedKey] = useState('')
  const hostRef = useRef<HTMLDivElement | null>(null)
  const chartRef = useRef<echarts.ECharts | null>(null)

  const setInfo = useMemo(() => parseFormulaSet(expression || ''), [expression])
  const cross = useMemo(() => buildCrossEdges(expression || ''), [expression])

  useEffect(() => {
    if (!setInfo.ok) {
      setRows([])
      setSeedKey('')
      return
    }
    const key = `${setInfo.freeInputs.join(',')}|${JSON.stringify(initialVars || {})}`
    if (key === seedKey) return
    setSeedKey(key)
    const seed = initialVars || {}
    setRows(
      setInfo.freeInputs.map((name, i) => ({
        name,
        value: Number.isFinite(seed[name]) ? seed[name] : name === 'Spend' ? 10000 : name === 'N' ? 2000 : 1,
        role: i === 0 ? 'sweep' : 'seed',
        min: 0,
        max: name === 'Spend' ? 20000 : name === 'N' || name === 'N_pay' ? 5000 : 20,
      })),
    )
    if (!plotOutput || !setInfo.outputs.includes(plotOutput)) {
      setPlotOutput(setInfo.outputs.includes('ROI_t') ? 'ROI_t' : setInfo.outputs[0] || '')
    }
  }, [setInfo, initialVars, seedKey, plotOutput])

  const seedMap = useMemo(() => {
    const m: Record<string, number> = {}
    for (const r of rows) m[r.name] = r.value
    return m
  }, [rows])

  const evaluated = useMemo(() => {
    if (!setInfo.ok) return null
    return evaluateFormulaSet(expression, seedMap)
  }, [setInfo, expression, seedMap])

  const e2e = useMemo(() => {
    if (!setInfo.ok) return []
    return endToEndSensitivities(expression, seedMap)
  }, [setInfo, expression, seedMap])

  const direct = useMemo(() => {
    if (!evaluated || !evaluated.ok) return []
    return directSensitivities(expression, evaluated.values)
  }, [evaluated, expression])

  const impactRows = useMemo(() => [...new Set(e2e.map((c) => c.from))], [e2e])
  const impactCols = useMemo(() => [...new Set(e2e.map((c) => c.to))], [e2e])

  const chartHeight = compact ? 260 : view === '3d' ? 440 : 380

  useEffect(() => {
    if (view === 'impact') return
    if (!hostRef.current || !setInfo.ok) return
    chartRef.current?.dispose()
    chartRef.current = echarts.init(hostRef.current, undefined, { renderer: 'canvas' })
    const chart = chartRef.current

    if (view === 'deps' && cross && 'nodes' in cross) {
      const g = cross
      const outSet = new Set(setInfo.outputs)
      chart.setOption(
        {
          tooltip: {
            formatter: (p: { dataType?: string; name?: string; data?: { via?: string } }) => {
              if (p.dataType === 'edge') return p.data?.via || ''
              return p.name || ''
            },
          },
          legend: { data: ['自变量/种子', '公式产出'], bottom: 0 },
          series: [
            {
              type: 'graph',
              layout: 'force',
              roam: true,
              draggable: true,
              categories: [{ name: '自变量/种子' }, { name: '公式产出' }],
              data: g.nodes.map((id) => ({
                id,
                name: id,
                category: outSet.has(id) ? 1 : 0,
                symbolSize: outSet.has(id) ? 36 : 28,
                itemStyle: {
                  color: outSet.has(id) ? '#3d8b6e' : '#fff',
                  borderColor: '#3d8b6e',
                  borderWidth: 2,
                },
                label: {
                  show: true,
                  color: outSet.has(id) ? '#fff' : '#2f3d36',
                  fontSize: 11,
                },
              })),
              links: g.edges.map((e) => {
                const hit = direct.find((c) => c.from === e.from && c.to === e.to)
                const rel = hit?.rel
                const color = rel === 'same' ? '#2f8f5b' : rel === 'opposite' ? '#c45c5c' : '#7a8f84'
                const mark = rel === 'same' ? '↑' : rel === 'opposite' ? '↓' : ''
                return {
                  source: e.from,
                  target: e.to,
                  via: e.via ? `${e.via}${mark ? ` · ${relText(rel!)}` : ''}` : '',
                  lineStyle: { color, width: rel && rel !== 'flat' ? 2.4 : 1.2, curveness: 0.12 },
                  label: { show: Boolean(mark), formatter: mark, color, fontSize: 12 },
                }
              }),
              edgeSymbol: ['none', 'arrow'],
              edgeSymbolSize: 8,
              force: { repulsion: 260, edgeLength: 90, gravity: 0.06 },
            },
          ],
        },
        true,
      )
    } else if (view === '2d' && evaluated?.ok && plotOutput) {
      const free = rows.find((r) => r.role === 'sweep') || rows[0]
      if (!free) return
      const points: [number, number][] = []
      const steps = 81
      for (let i = 0; i < steps; i++) {
        const x = free.min + ((free.max - free.min) * i) / (steps - 1)
        const seed = { ...seedMap, [free.name]: x }
        const r = evaluateFormulaSet(expression, seed)
        if (r.ok && Number.isFinite(r.values[plotOutput])) {
          points.push([x, r.values[plotOutput]])
        }
      }
      const curY = evaluated.values[plotOutput]
      const mark =
        Number.isFinite(curY) && Number.isFinite(seedMap[free.name])
          ? [[seedMap[free.name], curY as number]]
          : []
      chart.setOption(
        {
          grid: { left: 56, right: 24, top: 36, bottom: 48 },
          tooltip: { trigger: 'axis' },
          legend: { data: [`${plotOutput}(${free.name})`, '当前点'], bottom: 0 },
          xAxis: { type: 'value', name: free.name, nameGap: 28, nameLocation: 'middle' },
          yAxis: { type: 'value', name: plotOutput },
          series: [
            {
              name: `${plotOutput}(${free.name})`,
              type: 'line',
              showSymbol: false,
              smooth: true,
              data: points,
              lineStyle: { width: 3, color: '#3d8b6e' },
            },
            {
              name: '当前点',
              type: 'scatter',
              data: mark,
              symbolSize: 14,
              itemStyle: { color: '#c45c5c' },
              label: {
                show: true,
                formatter: (p: { data?: [number, number] }) => {
                  const d = p.data
                  if (!d) return ''
                  return `${free.name}=${formatNum(d[0])}\n${plotOutput}=${formatNum(d[1])}`
                },
                position: 'top',
                fontSize: 11,
                color: '#5a6e64',
              },
            },
          ],
        },
        true,
      )
    } else if (view === '3d' && evaluated?.ok && plotOutput) {
      const sweeps = rows.filter((r) => r.role === 'sweep')
      const frees = (sweeps.length >= 2 ? sweeps : rows).slice(0, 2)
      if (frees.length < 2) {
        chart.setOption(
          {
            title: {
              text: '三维需要两个扫描变量',
              left: 'center',
              top: 'middle',
              textStyle: { color: '#5a6e64', fontSize: 14 },
            },
          },
          true,
        )
      } else {
        const [vx, vy] = frees
        const data: number[][] = []
        const n = 22
        for (let i = 0; i < n; i++) {
          const x = vx.min + ((vx.max - vx.min) * i) / (n - 1)
          for (let j = 0; j < n; j++) {
            const y = vy.min + ((vy.max - vy.min) * j) / (n - 1)
            const r = evaluateFormulaSet(expression, { ...seedMap, [vx.name]: x, [vy.name]: y })
            if (r.ok && Number.isFinite(r.values[plotOutput])) {
              data.push([x, y, r.values[plotOutput]])
            }
          }
        }
        const z0 = evaluated.values[plotOutput]
        const cur =
          Number.isFinite(z0) && Number.isFinite(seedMap[vx.name]) && Number.isFinite(seedMap[vy.name])
            ? [[seedMap[vx.name], seedMap[vy.name], z0 as number]]
            : []
        chart.setOption(
          {
            visualMap: {
              show: true,
              dimension: 2,
              min: data.length ? Math.min(...data.map((d) => d[2])) : 0,
              max: data.length ? Math.max(...data.map((d) => d[2])) : 1,
              inRange: { color: ['#c8e6d8', '#3d8b6e', '#1f5c45'] },
              right: 8,
              top: 20,
            },
            xAxis3D: { type: 'value', name: vx.name },
            yAxis3D: { type: 'value', name: vy.name },
            zAxis3D: { type: 'value', name: plotOutput },
            grid3D: {
              boxWidth: 120,
              boxDepth: 120,
              boxHeight: 80,
              viewControl: { autoRotate: !compact, distance: 180, alpha: 25, beta: 40 },
              environment: '#f7fbf8',
            },
            series: [
              { type: 'surface', data, wireframe: { show: true }, shading: 'lambert' },
              { type: 'scatter3D', data: cur, symbolSize: 16, itemStyle: { color: '#c45c5c' } },
            ],
          } as echarts.EChartsCoreOption,
          true,
        )
      }
    }

    requestAnimationFrame(() => chart.resize())
    const onResize = () => chart.resize()
    window.addEventListener('resize', onResize)
    return () => {
      window.removeEventListener('resize', onResize)
      chart.dispose()
      if (chartRef.current === chart) chartRef.current = null
    }
  }, [view, setInfo, cross, evaluated, rows, seedMap, plotOutput, expression, compact, direct])

  if (!expression.trim()) {
    return <div className="fw-graph-empty">添加公式后可查看变量关系</div>
  }
  if (!setInfo.ok) {
    return <div className="fw-graph-empty">{setInfo.error}</div>
  }

  return (
    <div className={`fw-graph ${compact ? 'compact' : ''}`}>
      <div className="fw-chart-tabs">
        <button type="button" className={view === 'impact' ? 'on' : ''} onClick={() => setView('impact')}>
          变化关系
        </button>
        <button type="button" className={view === 'deps' ? 'on' : ''} onClick={() => setView('deps')}>
          跨公式依赖
        </button>
        <button type="button" className={view === '2d' ? 'on' : ''} onClick={() => setView('2d')}>
          二维数值
        </button>
        <button
          type="button"
          className={view === '3d' ? 'on' : ''}
          onClick={() => {
            setView('3d')
            setRows((prev) => prev.map((r, i) => ({ ...r, role: i < 2 ? 'sweep' : 'seed' })))
          }}
        >
          三维数值
        </button>
      </div>

      <div className="fw-formula-chips">
        {setInfo.formulas.map((f) => (
          <code key={f.normalized} className="fw-chip">
            {f.normalized}
          </code>
        ))}
      </div>

      {(view === '2d' || view === '3d') && (
        <label className="fw-plot-out">
          观察产出
          <select value={plotOutput} onChange={(e) => setPlotOutput(e.target.value)}>
            {setInfo.outputs.map((o) => (
              <option key={o} value={o}>
                {o}
              </option>
            ))}
          </select>
        </label>
      )}

      <div className="fw-var-panel">
        {rows.map((r) => (
          <div key={r.name} className="fw-var-card">
            <div className="fw-var-head">
              <strong>{r.name}</strong>
              <select
                value={r.role}
                onChange={(e) => {
                  const role = e.target.value as 'seed' | 'sweep'
                  setRows((prev) => {
                    let next = prev.map((x) => (x.name === r.name ? { ...x, role } : x))
                    if (role === 'sweep' && view === '2d') {
                      next = next.map((x) => (x.name !== r.name && x.role === 'sweep' ? { ...x, role: 'seed' } : x))
                    }
                    return next
                  })
                }}
              >
                <option value="seed">赋值</option>
                <option value="sweep">扫描</option>
              </select>
            </div>
            <label>
              当前值
              <input
                type="number"
                value={r.value}
                onChange={(e) =>
                  setRows((prev) =>
                    prev.map((x) => (x.name === r.name ? { ...x, value: Number(e.target.value) } : x)),
                  )
                }
              />
              <input
                type="range"
                min={Math.min(r.min, r.value)}
                max={Math.max(r.max, r.value)}
                step={Math.max(Math.abs(r.max - r.min) / 200, 1e-4)}
                value={r.value}
                onChange={(e) =>
                  setRows((prev) =>
                    prev.map((x) => (x.name === r.name ? { ...x, value: Number(e.target.value) } : x)),
                  )
                }
              />
            </label>
            {r.role === 'sweep' && (
              <div className="fw-var-range">
                <label>
                  最小
                  <input
                    type="number"
                    value={r.min}
                    onChange={(e) =>
                      setRows((prev) =>
                        prev.map((x) => (x.name === r.name ? { ...x, min: Number(e.target.value) } : x)),
                      )
                    }
                  />
                </label>
                <label>
                  最大
                  <input
                    type="number"
                    value={r.max}
                    onChange={(e) =>
                      setRows((prev) =>
                        prev.map((x) => (x.name === r.name ? { ...x, max: Number(e.target.value) } : x)),
                      )
                    }
                  />
                </label>
              </div>
            )}
          </div>
        ))}
      </div>

      <div className="fw-sample">
        {evaluated && evaluated.ok ? (
          <>
            <div>
              种子：
              {rows.map((r) => `${r.name}=${formatNum(r.value)}`).join('，') || '无'}
            </div>
            <div className="fw-sample-grid">
              {evaluated.computed.map((name) => (
                <span key={name}>
                  <strong>{name}</strong>={formatNum(evaluated.values[name])}
                </span>
              ))}
            </div>
            {evaluated.pending.length > 0 && (
              <div className="fw-err">尚无法求出：{evaluated.pending.join('、')}（缺依赖或存在环）</div>
            )}
          </>
        ) : (
          <span className="fw-err">{evaluated && !evaluated.ok ? evaluated.error : '求值失败'}</span>
        )}
      </div>

      {view === 'impact' ? (
        <div className="fw-impact">
          <div className="fw-legend">
            <span className="same">↑ 同向：种子变大，产出也变大</span>
            <span className="opp">↓ 反向：种子变大，产出变小</span>
            <span className="flat">≈ 几乎不变</span>
          </div>
          {impactRows.length === 0 || impactCols.length === 0 ? (
            <div className="fw-graph-empty">当前种子还推不出产出，先给自变量赋值</div>
          ) : (
            <div className="fw-matrix-wrap">
              <table className="fw-matrix">
                <thead>
                  <tr>
                    <th>种子 \\ 产出</th>
                    {impactCols.map((col) => (
                      <th key={col}>{col}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {impactRows.map((row) => (
                    <tr key={row}>
                      <th>{row}</th>
                      {impactCols.map((col) => {
                        const cell = cellOf(e2e, row, col)
                        const rel = cell?.rel || 'flat'
                        const tip = cell
                          ? `${relText(rel)}${
                              cell.elasticity != null ? ` · 弹性 ${formatNum(cell.elasticity)}` : ''
                            } · +1% 约 ${formatNum(cell.delta)}`
                          : ''
                        return (
                          <td key={col} className={`rel-${rel}`} title={tip}>
                            <strong>{rel === 'same' ? '↑' : rel === 'opposite' ? '↓' : '≈'}</strong>
                            <em>{relText(rel).slice(2)}</em>
                          </td>
                        )
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      ) : (
        <div ref={hostRef} className="fw-chart-host" style={{ height: chartHeight }} />
      )}

      {!compact && (
        <p className="fw-chart-hint">
          {view === 'impact' &&
            '在当前赋值点做 +1% 扰动，沿整组公式传播。格子颜色表示该种子对每个产出是同向还是反向；悬停可看弹性。'}
          {view === 'deps' && '绿箭头同向、红箭头反向，标的是这条公式内部的一步关系（不是整条链路）。'}
          {view === '2d' && `固定其余种子，扫描一个变量，观察 ${plotOutput || '产出'} 的数值变化。`}
          {view === '3d' && `扫描两个变量，绘制 ${plotOutput || '产出'} 曲面。`}
        </p>
      )}
    </div>
  )
}

export default FormulaRelationGraph
