import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { glstrAPI, type TaskDef } from '../../config/api'

export default function OpsTasks() {
  const [items, setItems] = useState<TaskDef[]>([])
  const [msg, setMsg] = useState('')

  useEffect(() => {
    ;(async () => {
      const r = await glstrAPI.opsGetTasks()
      if (r.error_code === 0) setItems(r.items || [])
    })()
  }, [])

  const save = async () => {
    const r = await glstrAPI.opsSaveTasks(items)
    setMsg(r.error_code === 0 ? '已保存' : r.error_msg || '失败')
  }

  return (
    <div className="app-shell narrow">
      <p>
        <Link to="/ops">← 运营首页</Link>
      </p>
      <h1>任务奖励</h1>
      {items.map((t, i) => (
        <div key={t.task_code} style={{ marginBottom: 12, borderBottom: '1px solid #eee', paddingBottom: 8 }}>
          <strong>{t.title}</strong> ({t.task_code})
          <div>
            类型{' '}
            <select
              value={t.reward_type}
              onChange={(e) => {
                const next = [...items]
                next[i] = { ...t, reward_type: e.target.value }
                setItems(next)
              }}
            >
              <option value="coins">金币</option>
              <option value="vip_days">一次性会员(天)</option>
            </select>
          </div>
          <div>
            数值{' '}
            <input
              type="number"
              value={t.reward_value}
              onChange={(e) => {
                const next = [...items]
                next[i] = { ...t, reward_value: Number(e.target.value) }
                setItems(next)
              }}
            />
          </div>
          <label>
            <input
              type="checkbox"
              checked={t.enabled}
              onChange={(e) => {
                const next = [...items]
                next[i] = { ...t, enabled: e.target.checked }
                setItems(next)
              }}
            />{' '}
            启用
          </label>
        </div>
      ))}
      <button type="button" onClick={save}>
        保存
      </button>
      {msg && <p>{msg}</p>}
    </div>
  )
}
