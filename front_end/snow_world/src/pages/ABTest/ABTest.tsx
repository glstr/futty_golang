import { useCallback, useEffect, useMemo, useState } from 'react'
import apiConfig from '../../config/api.config'
import { createAbClient } from '../../sdk/abtest'
import './ABTest.css'

type Layer = {
  id: number
  layer_key: string
  name: string
  salt: string
  description: string
}

type Variant = {
  key: string
  name: string
  is_control: boolean
  weight: number
  params: Record<string, unknown>
}

type Experiment = {
  id: number
  experiment_key: string
  name: string
  layer_key: string
  traffic_percent: number
  status: string
  versions: Variant[]
  audience: Record<string, string>
}

type Whitelist = {
  id: number
  experiment_key: string
  decision_id: string
  variant_key: string
}

type Assignment = {
  experiment_key: string
  variant_key: string
  params: Record<string, unknown>
  from_whitelist: boolean
  layer_key: string
}

type Report = {
  experiment_key: string
  variants: {
    variant_key: string
    exposures: number
    metrics: Record<string, number>
    conversion: Record<string, number>
  }[]
  note: string
}

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${apiConfig.baseURL}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
  })
  return res.json()
}

const defaultVersions: Variant[] = [
  { key: 'control', name: '对照', is_control: true, weight: 50, params: { text: '开始' } },
  { key: 'treatment', name: '实验', is_control: false, weight: 50, params: { text: '立即体验' } },
]

type Tab = 'layers' | 'exps' | 'assign' | 'report'

export default function ABTest() {
  const [tab, setTab] = useState<Tab>('layers')
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState(false)
  const [layers, setLayers] = useState<Layer[]>([])
  const [exps, setExps] = useState<Experiment[]>([])
  const [wl, setWl] = useState<Whitelist[]>([])

  const [layerKey, setLayerKey] = useState('ui')
  const [layerName, setLayerName] = useState('UI 层')
  const [layerSalt, setLayerSalt] = useState('salt_ui_v1')
  const [layerDesc, setLayerDesc] = useState('')

  const [expKey, setExpKey] = useState('home_cta_copy')
  const [expName, setExpName] = useState('首页 CTA')
  const [expLayer, setExpLayer] = useState('default')
  const [traffic, setTraffic] = useState(50)
  const [versionsJSON, setVersionsJSON] = useState(JSON.stringify(defaultVersions, null, 2))
  const [audienceJSON, setAudienceJSON] = useState('{}')
  const [selectedExp, setSelectedExp] = useState('demo_cta')

  const [wlDecision, setWlDecision] = useState('me_debug')
  const [wlVariant, setWlVariant] = useState('treatment')

  const [decisionID, setDecisionID] = useState('user_demo_1')
  const [attrsJSON, setAttrsJSON] = useState('{}')
  const [assignOut, setAssignOut] = useState('')
  const [report, setReport] = useState<Report | null>(null)
  const ab = useMemo(() => createAbClient({ baseURL: apiConfig.baseURL }), [])

  const flash = (text: string, isErr = false) => {
    setMsg(text)
    setErr(isErr)
  }

  const loadLayers = useCallback(async () => {
    const r = await api<{ error_code: number; error_msg: string; list: Layer[] }>('/snow/ab/layer/list')
    if (r.error_code !== 0) {
      flash(r.error_msg || '加载层失败', true)
      return
    }
    setLayers(r.list || [])
  }, [])

  const loadExps = useCallback(async () => {
    const r = await api<{ error_code: number; error_msg: string; list: Experiment[] }>(
      '/snow/ab/experiment/list',
    )
    if (r.error_code !== 0) {
      flash(r.error_msg || '加载实验失败', true)
      return
    }
    setExps(r.list || [])
    if (!selectedExp && r.list?.length) setSelectedExp(r.list[0].experiment_key)
  }, [selectedExp])

  const loadWl = useCallback(async (key: string) => {
    if (!key) return
    const r = await api<{ error_code: number; error_msg: string; list: Whitelist[] }>(
      `/snow/ab/whitelist/list?experiment_key=${encodeURIComponent(key)}`,
    )
    if (r.error_code !== 0) {
      flash(r.error_msg || '白名单加载失败', true)
      return
    }
    setWl(r.list || [])
  }, [])

  const bootstrap = useCallback(async () => {
    const seed = await api<{ error_code: number; error_msg: string; message?: string }>('/snow/ab/seed', {
      method: 'POST',
      body: '{}',
    })
    if (seed.error_code !== 0) {
      flash(seed.error_msg || 'seed 失败', true)
    }
    await loadLayers()
    await loadExps()
  }, [loadExps, loadLayers])

  useEffect(() => {
    bootstrap()
  }, [bootstrap])

  useEffect(() => {
    if (selectedExp) loadWl(selectedExp)
  }, [selectedExp, loadWl])

  const saveLayer = async () => {
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ab/layer/save', {
      method: 'POST',
      body: JSON.stringify({
        layer_key: layerKey,
        name: layerName,
        salt: layerSalt,
        description: layerDesc,
      }),
    })
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    flash('层已保存')
    loadLayers()
  }

  const deleteLayer = async (key: string) => {
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ab/layer/delete', {
      method: 'POST',
      body: JSON.stringify({ key }),
    })
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    flash('层已删除')
    loadLayers()
  }

  const saveExp = async () => {
    let versions: Variant[]
    let audience: Record<string, string>
    try {
      versions = JSON.parse(versionsJSON)
      audience = JSON.parse(audienceJSON)
    } catch {
      flash('versions / audience JSON 无效', true)
      return
    }
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ab/experiment/save', {
      method: 'POST',
      body: JSON.stringify({
        experiment_key: expKey,
        name: expName,
        layer_key: expLayer,
        traffic_percent: traffic,
        status: 'draft',
        versions,
        audience,
      }),
    })
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    flash('实验已保存为 draft')
    setSelectedExp(expKey)
    loadExps()
  }

  const setStatus = async (key: string, status: string) => {
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ab/experiment/status', {
      method: 'POST',
      body: JSON.stringify({ key, status }),
    })
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    flash(`状态 → ${status}`)
    loadExps()
  }

  const saveWl = async () => {
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ab/whitelist/save', {
      method: 'POST',
      body: JSON.stringify({
        experiment_key: selectedExp,
        decision_id: wlDecision,
        variant_key: wlVariant,
      }),
    })
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    flash('白名单已保存')
    loadWl(selectedExp)
  }

  const delWl = async (decisionId: string) => {
    const r = await api<{ error_code: number; error_msg: string }>('/snow/ab/whitelist/delete', {
      method: 'POST',
      body: JSON.stringify({ experiment_key: selectedExp, decision_id: decisionId }),
    })
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    flash('白名单已删除')
    loadWl(selectedExp)
  }

  const doAssign = async () => {
    let attrs: Record<string, string> = {}
    try {
      attrs = JSON.parse(attrsJSON)
    } catch {
      flash('attrs JSON 无效', true)
      return
    }
    try {
      const r = await ab.assign({
        decisionId: decisionID,
        attrs,
        experimentKeys: selectedExp ? [selectedExp] : [],
        autoExpose: true,
      })
      setAssignOut(JSON.stringify(r.assignments || [], null, 2))
      flash(`SDK 分流完成，命中 ${(r.assignments || []).length} 个实验`)
    } catch (e) {
      flash(e instanceof Error ? e.message : '分流失败', true)
    }
  }

  const trackMetric = async () => {
    let variant = 'control'
    try {
      const arr = JSON.parse(assignOut || '[]') as Assignment[]
      if (arr[0]?.variant_key) variant = arr[0].variant_key
    } catch {
      /* ignore */
    }
    try {
      await ab.trackMetric({
        decisionId: decisionID,
        experimentKey: selectedExp,
        variantKey: variant,
        metricKey: 'click_cta',
        value: 1,
      })
      flash('SDK 已上报 click_cta')
    } catch (e) {
      flash(e instanceof Error ? e.message : '上报失败', true)
    }
  }

  const loadReport = async () => {
    const r = await api<Report & { error_code: number; error_msg: string }>(
      `/snow/ab/report?experiment_key=${encodeURIComponent(selectedExp)}`,
    )
    if (r.error_code !== 0) {
      flash(r.error_msg, true)
      return
    }
    setReport(r)
    flash('报告已刷新')
  }

  return (
    <div className="ab-page">
      <h1>A/B 实验平台</h1>
      <p className="ab-lead">
        对齐火山编程实验主能力：实验层互斥、跨层正交、白名单、分流、曝光与指标汇总（无显著性）。
      </p>

      {msg && <div className={`ab-msg${err ? ' err' : ''}`}>{msg}</div>}

      <div className="ab-tabs">
        {(
          [
            ['layers', '实验层'],
            ['exps', '实验与白名单'],
            ['assign', '试分流'],
            ['report', '报告'],
          ] as [Tab, string][]
        ).map(([k, label]) => (
          <button key={k} className={tab === k ? 'active' : ''} onClick={() => setTab(k)} type="button">
            {label}
          </button>
        ))}
      </div>

      {tab === 'layers' && (
        <>
          <div className="ab-card">
            <h2>新建 / 更新层</h2>
            <div className="ab-row">
              <input value={layerKey} onChange={(e) => setLayerKey(e.target.value)} placeholder="layer_key" />
              <input value={layerName} onChange={(e) => setLayerName(e.target.value)} placeholder="名称" />
              <input value={layerSalt} onChange={(e) => setLayerSalt(e.target.value)} placeholder="salt（新建必填）" />
              <input value={layerDesc} onChange={(e) => setLayerDesc(e.target.value)} placeholder="描述" />
              <button type="button" onClick={saveLayer}>
                保存
              </button>
            </div>
          </div>
          <div className="ab-card">
            <h2>层列表</h2>
            <table className="ab-table">
              <thead>
                <tr>
                  <th>key</th>
                  <th>名称</th>
                  <th>salt</th>
                  <th>描述</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {layers.map((l) => (
                  <tr key={l.layer_key}>
                    <td>{l.layer_key}</td>
                    <td>{l.name}</td>
                    <td>{l.salt}</td>
                    <td>{l.description}</td>
                    <td>
                      <button type="button" className="danger" onClick={() => deleteLayer(l.layer_key)}>
                        删除
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      {tab === 'exps' && (
        <>
          <div className="ab-card">
            <h2>保存实验（draft）</h2>
            <div className="ab-row">
              <input value={expKey} onChange={(e) => setExpKey(e.target.value)} placeholder="experiment_key" />
              <input value={expName} onChange={(e) => setExpName(e.target.value)} placeholder="名称" />
              <select value={expLayer} onChange={(e) => setExpLayer(e.target.value)}>
                {layers.map((l) => (
                  <option key={l.layer_key} value={l.layer_key}>
                    {l.layer_key}
                  </option>
                ))}
              </select>
              <input
                type="number"
                min={1}
                max={100}
                value={traffic}
                onChange={(e) => setTraffic(Number(e.target.value))}
                placeholder="流量%"
              />
              <button type="button" onClick={saveExp}>
                保存
              </button>
            </div>
            <div className="ab-row">
              <textarea value={versionsJSON} onChange={(e) => setVersionsJSON(e.target.value)} />
            </div>
            <div className="ab-row">
              <textarea
                value={audienceJSON}
                onChange={(e) => setAudienceJSON(e.target.value)}
                placeholder='受众 JSON，如 {"country":"US"}'
              />
            </div>
          </div>

          <div className="ab-card">
            <h2>实验列表</h2>
            <table className="ab-table">
              <thead>
                <tr>
                  <th>key</th>
                  <th>层</th>
                  <th>流量%</th>
                  <th>状态</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {exps.map((e) => (
                  <tr key={e.experiment_key}>
                    <td>
                      <button type="button" className="ghost" onClick={() => setSelectedExp(e.experiment_key)}>
                        {e.experiment_key}
                      </button>
                    </td>
                    <td>{e.layer_key}</td>
                    <td>{e.traffic_percent}</td>
                    <td>{e.status}</td>
                    <td className="ab-row">
                      <button type="button" className="ghost" onClick={() => setStatus(e.experiment_key, 'debug')}>
                        调试
                      </button>
                      <button type="button" onClick={() => setStatus(e.experiment_key, 'running')}>
                        开跑
                      </button>
                      <button type="button" className="ghost" onClick={() => setStatus(e.experiment_key, 'paused')}>
                        暂停
                      </button>
                      <button type="button" className="danger" onClick={() => setStatus(e.experiment_key, 'ended')}>
                        结束
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="ab-card">
            <h2>白名单 · {selectedExp || '未选'}</h2>
            <div className="ab-row">
              <select value={selectedExp} onChange={(e) => setSelectedExp(e.target.value)}>
                {exps.map((e) => (
                  <option key={e.experiment_key} value={e.experiment_key}>
                    {e.experiment_key}
                  </option>
                ))}
              </select>
              <input value={wlDecision} onChange={(e) => setWlDecision(e.target.value)} placeholder="decision_id" />
              <input value={wlVariant} onChange={(e) => setWlVariant(e.target.value)} placeholder="variant_key" />
              <button type="button" onClick={saveWl}>
                加入白名单
              </button>
            </div>
            <table className="ab-table">
              <thead>
                <tr>
                  <th>decision_id</th>
                  <th>variant</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {wl.map((w) => (
                  <tr key={w.decision_id}>
                    <td>{w.decision_id}</td>
                    <td>{w.variant_key}</td>
                    <td>
                      <button type="button" className="danger" onClick={() => delWl(w.decision_id)}>
                        删除
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      {tab === 'assign' && (
        <div className="ab-card">
          <h2>试分流</h2>
          <div className="ab-row">
            <select value={selectedExp} onChange={(e) => setSelectedExp(e.target.value)}>
              {exps.map((e) => (
                <option key={e.experiment_key} value={e.experiment_key}>
                  {e.experiment_key} ({e.status})
                </option>
              ))}
            </select>
            <input value={decisionID} onChange={(e) => setDecisionID(e.target.value)} placeholder="decision_id" />
            <button type="button" onClick={doAssign}>
              SDK 分流并曝光
            </button>
            <button type="button" className="ghost" onClick={trackMetric}>
              SDK 上报 click_cta
            </button>
          </div>
          <div className="ab-row">
            <textarea value={attrsJSON} onChange={(e) => setAttrsJSON(e.target.value)} placeholder="attrs JSON" />
          </div>
          <pre className="ab-pre">{assignOut || '[]'}</pre>
        </div>
      )}

      {tab === 'report' && (
        <div className="ab-card">
          <h2>实验报告</h2>
          <div className="ab-note">本报告仅汇总计数与转化率，未做显著性检验（P-value / 置信区间）。</div>
          <div className="ab-row">
            <select value={selectedExp} onChange={(e) => setSelectedExp(e.target.value)}>
              {exps.map((e) => (
                <option key={e.experiment_key} value={e.experiment_key}>
                  {e.experiment_key}
                </option>
              ))}
            </select>
            <button type="button" onClick={loadReport}>
              刷新报告
            </button>
          </div>
          {report && (
            <>
              <p>{report.note}</p>
              <table className="ab-table">
                <thead>
                  <tr>
                    <th>版本</th>
                    <th>曝光</th>
                    <th>指标</th>
                    <th>转化率</th>
                  </tr>
                </thead>
                <tbody>
                  {report.variants.map((v) => (
                    <tr key={v.variant_key}>
                      <td>{v.variant_key}</td>
                      <td>{v.exposures}</td>
                      <td>{JSON.stringify(v.metrics)}</td>
                      <td>{JSON.stringify(v.conversion)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </>
          )}
        </div>
      )}
    </div>
  )
}
