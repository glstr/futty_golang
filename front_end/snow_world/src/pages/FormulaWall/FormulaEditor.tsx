import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { formulaAPI } from '../../config/api'
import {
  AD_METRICS_DEFAULT_VARS,
  AD_METRICS_FORMULAS,
  AD_METRICS_PRESET_NOTE,
  AD_METRICS_PRESET_TITLE,
  adMetricsExpressions,
} from './adMetricsPreset'
import FormulaRelationGraph from './FormulaRelationGraph'
import { parseFormulaSet } from './formulaEval'
import './FormulaWall.css'

type Row = { expression: string; note: string }

function FormulaEditor() {
  const { id } = useParams()
  const editId = id ? Number(id) : 0
  const isEdit = Boolean(editId)
  const nav = useNavigate()

  const [title, setTitle] = useState('')
  const [note, setNote] = useState('')
  const [rows, setRows] = useState<Row[]>([{ expression: 'F = m * a', note: '' }])
  const [msg, setMsg] = useState('')
  const [busy, setBusy] = useState(false)
  const [useAdSeed, setUseAdSeed] = useState(false)

  useEffect(() => {
    if (!isEdit) return
    void (async () => {
      const r = await formulaAPI.detail(editId)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '加载失败')
        return
      }
      setTitle(r.title || '')
      setNote(r.note || '')
      const lines = (r.expression || '')
        .split('\n')
        .map((l) => l.trim())
        .filter(Boolean)
      setRows(lines.length ? lines.map((expression) => ({ expression, note: '' })) : [{ expression: '', note: '' }])
      setUseAdSeed((r.title || '').includes('广告指标') || (r.note || '').includes('公式关系'))
    })()
  }, [editId, isEdit])

  const joined = useMemo(
    () =>
      rows
        .map((r) => r.expression.trim())
        .filter(Boolean)
        .join('\n'),
    [rows],
  )

  const parsed = useMemo(() => parseFormulaSet(joined), [joined])

  function loadAdPreset() {
    setTitle(AD_METRICS_PRESET_TITLE)
    setNote(AD_METRICS_PRESET_NOTE)
    setRows(AD_METRICS_FORMULAS.map((f) => ({ expression: f.expression, note: f.note || '' })))
    setUseAdSeed(true)
    setMsg('已载入飞书《公式关系》中的广告指标公式组')
  }

  async function onSave() {
    if (!joined) {
      setMsg('请至少填写一条公式')
      return
    }
    if (!parsed.ok) {
      setMsg(parsed.error)
      return
    }
    setBusy(true)
    try {
      const body = {
        id: isEdit ? editId : undefined,
        title: title.trim() || '公式组',
        expression: joined,
        note,
        visibility: 'public' as const,
      }
      const r = isEdit ? await formulaAPI.update(body) : await formulaAPI.create(body)
      if (r.error_code !== 0) {
        setMsg(r.error_msg || '保存失败')
        return
      }
      nav(`/formulas/${r.formula?.id || editId}`)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="fw-root">
      <div className="fw-wrap">
        <Link className="fw-back" to="/formulas">
          ← 返回列表
        </Link>
        <h1>{isEdit ? '编辑公式组' : '新建公式组'}</h1>
        <p className="fw-sub">
          支持多条公式一起编辑；共享变量会自动联立求值。可将{' '}
          <code>ARPU(t)</code> 写成 <code>ARPU_t</code>，或直接写 <code>ARPU(t)</code>（会自动转换）。
        </p>
        {msg && <p className={msg.includes('已载入') ? 'fw-sub' : 'fw-err'}>{msg}</p>}

        <div className="fw-actions" style={{ marginBottom: 12 }}>
          <button type="button" className="fw-btn" onClick={loadAdPreset}>
            导入《公式关系》广告指标组
          </button>
          <a
            className="fw-ghost"
            href="https://m17ztitv4v8.feishu.cn/wiki/UO83wpxM2is9QNkUOBocOzTPn4d"
            target="_blank"
            rel="noreferrer"
          >
            打开飞书原文
          </a>
        </div>

        <div className="fw-form">
          <label>
            标题
            <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="例如：广告指标公式关系" />
          </label>
          <label>
            备注
            <textarea rows={2} value={note} onChange={(e) => setNote(e.target.value)} placeholder="可选说明" />
          </label>

          <div className="fw-multi-head">
            <h2>公式列表（{rows.length}）</h2>
            <button
              type="button"
              className="fw-ghost"
              onClick={() => setRows((prev) => [...prev, { expression: '', note: '' }])}
            >
              + 添加公式
            </button>
          </div>

          {rows.map((row, idx) => (
            <div key={idx} className="fw-multi-row">
              <div className="fw-multi-row-top">
                <span>#{idx + 1}</span>
                <button
                  type="button"
                  className="fw-btn danger"
                  disabled={rows.length <= 1}
                  onClick={() => setRows((prev) => prev.filter((_, i) => i !== idx))}
                >
                  删除
                </button>
              </div>
              <label>
                公式
                <input
                  value={row.expression}
                  onChange={(e) =>
                    setRows((prev) => prev.map((r, i) => (i === idx ? { ...r, expression: e.target.value } : r)))
                  }
                  placeholder="ROI_t = LTV_t / CPI"
                  list={idx === 0 ? 'fw-ad-suggest' : undefined}
                />
              </label>
              <label>
                行备注
                <input
                  value={row.note}
                  onChange={(e) =>
                    setRows((prev) => prev.map((r, i) => (i === idx ? { ...r, note: e.target.value } : r)))
                  }
                  placeholder="可选"
                />
              </label>
            </div>
          ))}

          <datalist id="fw-ad-suggest">
            {adMetricsExpressions().map((e) => (
              <option key={e} value={e} />
            ))}
          </datalist>

          {!parsed.ok && joined && <p className="fw-err">{parsed.error}</p>}
          {parsed.ok && (
            <p className="fw-sub">
              共 {parsed.formulas.length} 条有效公式；自由变量：{parsed.freeInputs.join('、') || '无'}；产出：
              {parsed.outputs.join('、')}
            </p>
          )}

          <div className="fw-actions">
            <button type="button" className="fw-btn" disabled={busy} onClick={() => void onSave()}>
              {busy ? '保存中…' : '保存公式组'}
            </button>
            <Link className="fw-ghost" to="/formulas">
              取消
            </Link>
          </div>
        </div>

        <div className="fw-card">
          <h2>多公式变量关系</h2>
          <FormulaRelationGraph
            expression={joined}
            initialVars={useAdSeed ? AD_METRICS_DEFAULT_VARS : undefined}
          />
        </div>
      </div>
    </div>
  )
}

export default FormulaEditor
