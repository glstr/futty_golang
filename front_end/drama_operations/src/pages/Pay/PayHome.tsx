import { useState } from 'react'
import { Link } from 'react-router-dom'
import Paywall from './Paywall'
import ProductAdmin from './ProductAdmin'
import CallbackLog from './CallbackLog'
import './Pay.css'

function PayHome() {
  const [tab, setTab] = useState<'wall' | 'admin' | 'callback'>('wall')
  return (
    <div className="pay-root">
      <div className="pay-wrap">
        <Link className="pay-back" to="/">← 返回配置首页</Link>
        <h1>商品与付费</h1>
        <p className="pay-sub">沙盒环境 snow tech sandbox。付款在 Stripe 托管页完成。</p>
        <div className="pay-tabs">
          <button type="button" className={tab === 'wall' ? 'on' : ''} onClick={() => setTab('wall')}>付费墙</button>
          <button type="button" className={tab === 'admin' ? 'on' : ''} onClick={() => setTab('admin')}>商品管理</button>
          <button type="button" className={tab === 'callback' ? 'on' : ''} onClick={() => setTab('callback')}>回调记录</button>
        </div>
        {tab === 'wall' && <Paywall />}
        {tab === 'admin' && <ProductAdmin />}
        {tab === 'callback' && <CallbackLog />}
      </div>
    </div>
  )
}

export default PayHome
