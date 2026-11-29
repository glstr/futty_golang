import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { glstrAPI, type HomeModule, type TabConfig } from '../../config/api'

export default function OpsLayout() {
  const [modules, setModules] = useState<HomeModule[]>([])
  const [tabs, setTabs] = useState<TabConfig[]>([])
  const [msg, setMsg] = useState('')

  useEffect(() => {
    ;(async () => {
      const [h, t] = await Promise.all([glstrAPI.configHome(), glstrAPI.configTabs()])
      if (h.error_code === 0) setModules(h.modules || [])
      if (t.error_code === 0) setTabs(t.tabs || [])
    })()
  }, [])

  const save = async () => {
    const a = await glstrAPI.opsSaveHome(modules)
    const b = await glstrAPI.opsSaveTabs(tabs)
    setMsg(a.error_code === 0 && b.error_code === 0 ? '已保存，用户端下次拉取生效' : a.error_msg || b.error_msg || '失败')
  }

  return (
    <div className="app-shell narrow">
      <p>
        <Link to="/ops">← 运营首页</Link>
      </p>
      <h1>布局 / Tab</h1>
      <h3>首页模块</h3>
      {modules.map((m, i) => (
        <label key={m.key} style={{ display: 'block', marginBottom: 8 }}>
          <input
            type="checkbox"
            checked={m.enabled}
            onChange={(e) => {
              const next = [...modules]
              next[i] = { ...m, enabled: e.target.checked }
              setModules(next)
            }}
          />{' '}
          {m.key} (order {m.order})
        </label>
      ))}
      <h3>顶栏 Tab</h3>
      {tabs.map((t, i) => (
        <label key={t.key} style={{ display: 'block', marginBottom: 8 }}>
          <input
            type="checkbox"
            checked={t.enabled}
            disabled={t.key === 'home'}
            onChange={(e) => {
              const next = [...tabs]
              next[i] = { ...t, enabled: e.target.checked }
              setTabs(next)
            }}
          />{' '}
          {t.display_name} ({t.key})
        </label>
      ))}
      <button type="button" onClick={save}>
        保存
      </button>
      {msg && <p>{msg}</p>}
    </div>
  )
}
