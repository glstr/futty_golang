import { Link } from 'react-router-dom'

export default function OpsHome() {
  return (
    <div className="app-shell narrow">
      <h1 className="brand" style={{ fontSize: '1.6rem' }}>
        GlstrWorld 运营配置
      </h1>
      <ul className="kv">
        <li>
          <Link to="/ops/layout">首页布局 / Tab</Link>
        </li>
        <li>
          <Link to="/ops/paywall">SKU / 营销活动</Link>
        </li>
        <li>
          <Link to="/ops/tasks">任务奖励</Link>
        </li>
        <li>
          <Link to="/ops/users">用户条件筛选</Link>
        </li>
        <li>
          <Link to="/">返回 C 端首页</Link>
        </li>
      </ul>
    </div>
  )
}
