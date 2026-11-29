import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { formulaAPI, type FormulaItem } from '../../config/api'
import FormulaRelationGraph from './FormulaRelationGraph'
import './FormulaWall.css'

function FormulaDetail() {
  const { id } = useParams()
  const nav = useNavigate()
  const [item, setItem] = useState<FormulaItem | null>(null)
  const [msg, setMsg] = useState('')

  useEffect(() => {
    const num = Number(id)
    if (!num) {
      setMsg('无效的公式 id')
      return
    }
    void (async () => {
      const r = await formulaAPI.detail(num)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '加载失败')
        setItem(null)
        return
      }
      setItem(r)
      setMsg('')
    })()
  }, [id])

  async function onDelete() {
    if (!item) return
    if (!window.confirm(`确认删除公式「${item.title}」？`)) return
    const r = await formulaAPI.remove(item.id)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '删除失败')
      return
    }
    nav('/formulas')
  }

  return (
    <div className="fw-root">
      <div className="fw-wrap">
        <Link className="fw-back" to="/formulas">
          ← 返回列表
        </Link>
        {msg && <p className="fw-err">{msg}</p>}
        {!item ? (
          <div className="fw-empty">公式不存在或加载中</div>
        ) : (
          <>
            <div className="fw-header">
              <div>
                <h1>{item.title}</h1>
              </div>
              <div className="fw-actions">
                <Link className="fw-ghost" to={`/formulas/${item.id}/edit`}>
                  编辑
                </Link>
                <button type="button" className="fw-btn danger" onClick={() => void onDelete()}>
                  删除
                </button>
              </div>
            </div>
            <div className="fw-card">
              <h2>公式组</h2>
              <pre className="fw-expr big fw-expr-pre">{item.expression}</pre>
              {item.note ? <p className="fw-note-text">{item.note}</p> : null}
            </div>
            <div className="fw-card">
              <h2>多公式变量关系</h2>
              <FormulaRelationGraph
                expression={item.expression}
                initialVars={
                  (item.title || '').includes('广告指标') || (item.note || '').includes('公式关系')
                    ? {
                        Spend: 10000,
                        N: 2000,
                        N_pay: 400,
                        R_t: 12000,
                        R_D0: 3000,
                        ROI_target: 1.2,
                      }
                    : undefined
                }
              />
            </div>
          </>
        )}
      </div>
    </div>
  )
}

export default FormulaDetail
