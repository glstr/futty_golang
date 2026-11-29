import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { payAPI } from '../../config/payApi'
import './Pay.css'

function PayResult() {
  const [q] = useSearchParams()
  const queryStatus = q.get('status') || ''
  const sessionId = q.get('session_id') || ''
  const isMock = q.get('mock') === '1'
  const [text, setText] = useState('正在确认…')
  const [name, setName] = useState('')

  useEffect(() => {
    if (!sessionId || sessionId.includes('{')) {
      setText(queryStatus === 'cancel' ? '你取消了这次支付，商品还在付费墙上。' : '没有找到这笔结账。')
      return
    }

    let cancelled = false
    async function confirm() {
      try {
        if (isMock && queryStatus === 'success') {
          const mock = await payAPI.confirmMock(sessionId)
          if (cancelled) return
          if (mock.error_code !== 0) {
            setText(mock.error_msg || '模拟确认失败')
            return
          }
          setName(mock.product_name || '')
          setText('已支付（模拟渠道）。这一版只确认付款，不会解锁站内其他功能。')
          return
        }
        const r = await payAPI.order(sessionId)
        if (cancelled) return
        if (r.error_code !== 0) {
          setText(r.error_msg || '暂时查不到这笔结账')
          return
        }
        setName(r.product_name || '')
        if (r.status === 'paid') {
          setText('已支付。这一版只确认付款，不会解锁站内其他功能。')
          return
        }
        if (queryStatus === 'cancel' || r.status === 'canceled') {
          setText('你取消了这次支付，商品还在付费墙上。')
          return
        }
        if (r.status === 'failed') {
          setText('这笔支付没有完成。')
          return
        }
        setText('结账已提交，到账确认中。')
      } catch {
        if (!cancelled) setText('暂时查不到这笔结账')
      }
    }
    void confirm()
    return () => {
      cancelled = true
    }
  }, [sessionId, queryStatus, isMock])

  return (
    <div className="pay-root">
      <div className="pay-wrap">
        <h1>支付结果</h1>
        {name && <p className="pay-price">{name}</p>}
        <p>{text}</p>
        <Link className="pay-btn" to="/pay" style={{ display: 'inline-block', textDecoration: 'none' }}>返回付费墙</Link>
      </div>
    </div>
  )
}

export default PayResult
