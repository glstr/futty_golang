import { useCallback, useEffect, useMemo, useState } from 'react'
import apiConfig from '../../config/api.config'
import './DataDisplay.css'

type Column = { key: string; label: string; type: string }
type Dataset = {
  id: number
  name: string
  source_format: string
  file_name: string
  row_count: number
  col_count: number
  columns: Column[]
}
type Overview = {
  row_count: number
  col_count: number
  columns: { key: string; type: string; nulls: number; null_rate: number }[]
}
type Chart = { labels: string[]; values: number[]; type: string; x: string; y: string }

async function apiJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${apiConfig.baseURL}${path}`, init)
  return res.json()
}

export default function DataDisplay() {
  const [list, setList] = useState<Dataset[]>([])
  const [selected, setSelected] = useState<number | null>(null)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState(false)
  const [name, setName] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [q, setQ] = useState('')
  const [filterCol, setFilterCol] = useState('')
  const [filterQ, setFilterQ] = useState('')
  const [sort, setSort] = useState('')
  const [order, setOrder] = useState<'asc' | 'desc'>('asc')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [columns, setColumns] = useState<Column[]>([])
  const [rows, setRows] = useState<Record<string, unknown>[]>([])
  const [overview, setOverview] = useState<Overview | null>(null)
  const [chartX, setChartX] = useState('')
  const [chartY, setChartY] = useState('')
  const [chart, setChart] = useState<Chart | null>(null)

  const flash = (t: string, isErr = false) => {
    setMsg(t)
    setErr(isErr)
  }

  const loadList = useCallback(async () => {
    await apiJSON('/snow/dd/seed', { method: 'POST', body: '{}', headers: { 'Content-Type': 'application/json' } })
    const r = await apiJSON<{ error_code: number; error_msg: string; list: Dataset[] }>('/snow/dd/list')
    if (r.error_code !== 0) {
      flash(r.error_msg || '列表失败', true)
      return
    }
    setList(r.list || [])
    if (!selected && r.list?.length) setSelected(r.list[0].id)
  }, [selected])

  const loadRows = useCallback(async () => {
    if (!selected) return
    const qs = new URLSearchParams({
      id: String(selected),
      page: String(page),
      page_size: '50',
      q,
      sort,
      order,
      filter_col: filterCol,
      filter_q: filterQ,
    })
    const r = await apiJSON<{
      error_code: number
      error_msg: string
      total: number
      columns: Column[]
      rows: Record<string, unknown>[]
    }>(`/snow/dd/rows?${qs}`)
    if (r.error_code !== 0) {
      flash(r.error_msg || '查询失败', true)
      return
    }
    setTotal(r.total || 0)
    setColumns(r.columns || [])
    setRows(r.rows || [])
  }, [selected, page, q, sort, order, filterCol, filterQ])

  const loadOverview = useCallback(async () => {
    if (!selected) return
    const r = await apiJSON<Overview & { error_code: number; error_msg: string }>(
      `/snow/dd/overview?id=${selected}`,
    )
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    setOverview(r)
  }, [selected])

  useEffect(() => {
    loadList()
  }, [loadList])

  useEffect(() => {
    loadRows()
    loadOverview()
  }, [loadRows, loadOverview])

  useEffect(() => {
    setPage(1)
  }, [selected, q, filterCol, filterQ, sort, order])

  const current = useMemo(() => list.find((d) => d.id === selected) || null, [list, selected])

  const upload = async () => {
    if (!file) {
      flash('请选择文件', true)
      return
    }
    const fd = new FormData()
    fd.append('file', file)
    if (name.trim()) fd.append('name', name.trim())
    const r = await fetch(`${apiConfig.baseURL}/snow/dd/upload`, { method: 'POST', body: fd }).then((x) =>
      x.json(),
    )
    if (r.error_code !== 0) {
      flash(r.error_msg || '上传失败', true)
      return
    }
    flash(`已导入「${r.name}」· ${r.row_count} 行 × ${r.col_count} 列`)
    setFile(null)
    setSelected(r.id)
    loadList()
  }

  const remove = async (id: number) => {
    const r = await apiJSON<{ error_code: number; error_msg: string }>('/snow/dd/delete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id }),
    })
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    flash('已删除')
    if (selected === id) setSelected(null)
    loadList()
  }

  const toggleSort = (key: string) => {
    if (sort === key) setOrder(order === 'asc' ? 'desc' : 'asc')
    else {
      setSort(key)
      setOrder('asc')
    }
  }

  const exportFmt = (format: string) => {
    if (!selected) return
    window.open(`${apiConfig.baseURL}/snow/dd/export?id=${selected}&format=${format}`, '_blank')
  }

  const loadChart = async () => {
    if (!selected || !chartX || !chartY) {
      flash('请选择分类列与数值列', true)
      return
    }
    const qs = new URLSearchParams({ id: String(selected), x: chartX, y: chartY, type: 'bar' })
    const r = await apiJSON<Chart & { error_code: number; error_msg: string }>(`/snow/dd/chart?${qs}`)
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    setChart(r)
  }

  const maxVal = Math.max(1, ...(chart?.values || [1]))
  const pages = Math.max(1, Math.ceil(total / 50))

  return (
    <div className="dd-page">
      <h1>数据台</h1>
      <p className="dd-lead">
        上传 JSON / Excel / CSV / TXT，像常见表格工具一样分页浏览、搜索、筛选、排序与导出（非完整多维表）。
      </p>
      {msg && <div className={`dd-msg${err ? ' err' : ''}`}>{msg}</div>}

      <div className="dd-grid">
        <div>
          <div className="dd-card">
            <h2>上传</h2>
            <div className="dd-row">
              <input value={name} onChange={(e) => setName(e.target.value)} placeholder="数据集名称（可选）" />
            </div>
            <div className="dd-row">
              <input
                type="file"
                accept=".json,.csv,.tsv,.txt,.xlsx,.xls"
                onChange={(e) => setFile(e.target.files?.[0] || null)}
              />
              <button type="button" onClick={upload}>
                导入
              </button>
            </div>
          </div>

          <div className="dd-card" style={{ marginTop: '1rem' }}>
            <h2>数据集</h2>
            <ul className="dd-list">
              {list.map((d) => (
                <li
                  key={d.id}
                  className={selected === d.id ? 'active' : ''}
                  onClick={() => setSelected(d.id)}
                >
                  <div>{d.name}</div>
                  <div className="meta">
                    {d.source_format} · {d.row_count}×{d.col_count}
                  </div>
                  <div className="dd-row" style={{ marginTop: 6 }}>
                    <button
                      type="button"
                      className="danger"
                      onClick={(e) => {
                        e.stopPropagation()
                        remove(d.id)
                      }}
                    >
                      删除
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          </div>
        </div>

        <div className="dd-card">
          <h2>{current ? current.name : '请选择数据集'}</h2>
          {current && (
            <>
              <div className="dd-row">
                <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="全局搜索" />
                <select value={filterCol} onChange={(e) => setFilterCol(e.target.value)}>
                  <option value="">列筛选（可选）</option>
                  {columns.map((c) => (
                    <option key={c.key} value={c.key}>
                      {c.key}
                    </option>
                  ))}
                </select>
                <input
                  value={filterQ}
                  onChange={(e) => setFilterQ(e.target.value)}
                  placeholder="列包含"
                  disabled={!filterCol}
                />
                <button type="button" className="ghost" onClick={() => loadRows()}>
                  查询
                </button>
                <button type="button" className="ghost" onClick={() => exportFmt('csv')}>
                  导出 CSV
                </button>
                <button type="button" className="ghost" onClick={() => exportFmt('json')}>
                  导出 JSON
                </button>
              </div>

              {overview && (
                <p className="dd-stats">
                  概览：{overview.row_count} 行 × {overview.col_count} 列；空值示例：{' '}
                  {overview.columns
                    .slice(0, 4)
                    .map((c) => `${c.key} ${(c.null_rate * 100).toFixed(0)}%`)
                    .join(' · ')}
                </p>
              )}

              <div className="dd-table-wrap">
                <table className="dd-table">
                  <thead>
                    <tr>
                      {columns.map((c) => (
                        <th key={c.key} onClick={() => toggleSort(c.key)}>
                          {c.key}
                          {sort === c.key ? (order === 'asc' ? ' ↑' : ' ↓') : ''}
                          <span style={{ color: '#9ca3af', fontWeight: 400 }}> ({c.type})</span>
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((row, i) => (
                      <tr key={i}>
                        {columns.map((c) => (
                          <td key={c.key}>{String(row[c.key] ?? '')}</td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="dd-row" style={{ marginTop: '0.75rem' }}>
                <button type="button" className="ghost" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
                  上一页
                </button>
                <span>
                  {page} / {pages}（共 {total} 行）
                </span>
                <button
                  type="button"
                  className="ghost"
                  disabled={page >= pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  下一页
                </button>
              </div>

              <h2 style={{ marginTop: '1.25rem' }}>简易图</h2>
              <div className="dd-row">
                <select value={chartX} onChange={(e) => setChartX(e.target.value)}>
                  <option value="">分类列 X</option>
                  {columns.map((c) => (
                    <option key={c.key} value={c.key}>
                      {c.key}
                    </option>
                  ))}
                </select>
                <select value={chartY} onChange={(e) => setChartY(e.target.value)}>
                  <option value="">数值列 Y</option>
                  {columns.map((c) => (
                    <option key={c.key} value={c.key}>
                      {c.key}
                    </option>
                  ))}
                </select>
                <button type="button" onClick={loadChart}>
                  生成柱状
                </button>
              </div>
              {chart && (
                <div className="dd-chart">
                  {chart.labels.map((label, i) => (
                    <div
                      key={label + i}
                      className="dd-bar"
                      style={{ height: `${(chart.values[i] / maxVal) * 100}%` }}
                      title={`${label}: ${chart.values[i]}`}
                    >
                      <span>{label}</span>
                    </div>
                  ))}
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  )
}
