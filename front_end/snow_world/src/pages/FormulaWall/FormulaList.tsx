import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { formulaAPI, type FormulaItem } from '../../config/api'
import './FormulaWall.css'

function FormulaList() {
  const [list, setList] = useState<FormulaItem[]>([])
  const [msg, setMsg] = useState('')

  async function reload() {
    const r = await formulaAPI.list()
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '加载失败')
      return
    }
    setList(r.list || [])
    setMsg('')
  }

  useEffect(() => {
    void reload()
  }, [])

  async function onDelete(item: FormulaItem) {
    if (!window.confirm(`确认删除公式「${item.title}」？删除后列表将不再显示。`)) return
    const r = await formulaAPI.remove(item.id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败')
      return
    }
    await reload()
  }

  return (
    <div className="fw-root">
      <div className="fw-wrap">
        <Link className="fw-back" to="/">
          ← 返回作品墙
        </Link>
        <div className="fw-header">
          <div>
            <h1>公式墙</h1>
            <p className="fw-sub">贴入公式，用图标看变量间的同向 / 反向关系（无需登录）</p>
          </div>
          <Link className="fw-btn" to="/formulas/new">
            新建公式组
          </Link>
        </div>
        {msg && <p className="fw-err">{msg}</p>}
        {list.length === 0 ? (
          <div className="fw-empty">还没有公式组。点「新建公式组」，或导入飞书《公式关系》广告指标。</div>
        ) : (
          <div className="fw-list">
            {list.map((item) => (
              <article key={item.id} className="fw-card">
                <div className="fw-card-top">
                  <h2>
                    <Link to={`/formulas/${item.id}`}>{item.title}</Link>
                  </h2>
                  <pre className="fw-expr fw-expr-pre">
                    {(item.expression || '').split('\n').slice(0, 4).join('\n')}
                    {(item.expression || '').split('\n').length > 4 ? '\n…' : ''}
                  </pre>
                  <p className="fw-meta">
                    {(item.expression || '').split('\n').filter(Boolean).length} 条公式 · {item.var_count ?? 0}{' '}
                    变量 · {item.edge_count ?? 0} 条边
                  </p>
                </div>
                <div className="fw-actions">
                  <Link className="fw-ghost" to={`/formulas/${item.id}`}>
                    查看
                  </Link>
                  <Link className="fw-ghost" to={`/formulas/${item.id}/edit`}>
                    编辑
                  </Link>
                  <button type="button" className="fw-btn danger" onClick={() => void onDelete(item)}>
                    删除
                  </button>
                </div>
              </article>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

export default FormulaList
