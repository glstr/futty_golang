import { Link } from 'react-router-dom'

export default function OpsHome() {
  return (
    <div className="app-shell narrow">
      <h1 className="brand" style={{ fontSize: '1.6rem' }}>
        drama_operations 配置后台
      </h1>
      <ul className="kv">
        <li>
          <Link to="/ops/layout">页面展示模板</Link>
        </li>
        <li>
          <Link to="/ops/paywall">付费模板（SKU / 活动）</Link>
        </li>
        <li>
          <Link to="/product">商品与付费</Link>
        </li>
        <li>
          <Link to="/ads">广告配置</Link>
        </li>
        <li>
          <Link to="/portrait">用户画像配置</Link>
        </li>
        <li>
          <Link to="/recommend">推荐运营</Link>
        </li>
        <li>
          <Link to="/ops/tasks">任务奖励</Link>
        </li>
        <li>
          <Link to="/ops/users">用户筛选</Link>
        </li>
      </ul>
    </div>
  )
}
