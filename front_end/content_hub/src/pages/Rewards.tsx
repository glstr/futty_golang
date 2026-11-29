import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { getToken, glstrAPI, type RewardTask } from '../config/api'

export default function Rewards() {
  const [checkedIn, setCheckedIn] = useState(false)
  const [reward, setReward] = useState(0)
  const [streak, setStreak] = useState(0)
  const [schedule, setSchedule] = useState<number[]>([])
  const [balance, setBalance] = useState(0)
  const [tasks, setTasks] = useState<RewardTask[]>([])
  const [adLeft, setAdLeft] = useState(0)
  const [err, setErr] = useState('')
  const [msg, setMsg] = useState('')

  const load = async () => {
    const r = await glstrAPI.rewardHome()
    if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
    setCheckedIn(r.checked_in_today)
    setReward(r.checkin_reward)
    setStreak(r.streak || 0)
    setSchedule(r.schedule || [])
    setBalance(r.balance)
    setTasks(r.tasks || [])
    setAdLeft(r.ad_coin_left || 0)
  }

  useEffect(() => {
    if (!getToken()) {
      setErr('请先登录后使用激励中心')
      return
    }
    let cancelled = false
    ;(async () => {
      try {
        await load()
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [])

  const checkin = async () => {
    setMsg('')
    setErr('')
    try {
      const r = await glstrAPI.rewardCheckin()
      if (r.error_code !== 0) throw new Error(r.error_msg || '签到失败')
      setMsg(`签到成功 +${r.reward} 金币`)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const adCoins = async () => {
    setMsg('')
    setErr('')
    try {
      const r = await glstrAPI.rewardAdCoins()
      if (r.error_code !== 0) throw new Error(r.error_msg || '今日次数已用完')
      setMsg(`领币成功 +${r.reward} 金币`)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const claim = async (code: string) => {
    setMsg('')
    setErr('')
    try {
      const r = await glstrAPI.rewardClaim(code)
      if (r.error_code !== 0) throw new Error(r.error_msg || '领取失败')
      setMsg(`领取成功 +${r.reward} 金币`)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  return (
    <div className="app-shell narrow">
      <Link className="back" to="/">
        ← 返回主页
      </Link>
      <h1 className="brand" style={{ fontSize: '1.8rem' }}>
        激励中心
      </h1>
      <p style={{ color: 'var(--muted)' }}>当前金币 {balance}</p>
      {err && (
        <p className="state error">
          {err} <Link to="/account">去登录</Link>
        </p>
      )}
      {msg && <p className="state ok">{msg}</p>}
      {!err && (
        <>
          <section className="section">
            <h2>每日签到</h2>
            <p style={{ color: 'var(--muted)' }}>
              {checkedIn ? `今日已签，连续第 ${streak} 天` : '断签后从 10 金币重新计算，满 7 天后再从 10 开始'}
            </p>
            <div className="ep-row">
              {schedule.map((n, i) => (
                <span key={n} className={`badge ${checkedIn && streak === i + 1 ? 'on' : ''}`}>
                  第{i + 1}天 +{n}
                </span>
              ))}
            </div>
            <button type="button" disabled={checkedIn} onClick={() => void checkin()}>
              {checkedIn ? '今日已签到' : `签到 +${reward}`}
            </button>
          </section>
          <section className="section">
            <h2>模拟看广告领币</h2>
            <p style={{ color: 'var(--muted)' }}>今日还可领 {adLeft} 次，每次 +10</p>
            <button type="button" disabled={adLeft <= 0} onClick={() => void adCoins()}>
              {adLeft <= 0 ? '今日已领完' : '模拟看广告领币'}
            </button>
          </section>
          <section className="section">
            <h2>任务</h2>
            <ul className="list">
              {tasks.map((t) => (
                <li key={t.task_code}>
                  <div>
                    <strong>{t.title}</strong>
                    <span>
                      {t.desc} ·{' '}
                      {t.reward_type === 'vip_days'
                        ? `会员 ${t.reward_value || t.reward_coins} 天`
                        : `+${t.reward_coins || t.reward_value || 0} 币`}
                    </span>
                  </div>
                  <button
                    type="button"
                    disabled={t.status !== 'claimable'}
                    onClick={() => void claim(t.task_code)}
                  >
                    {t.status === 'done' ? '已领' : t.status === 'claimable' ? '领取' : '未完成'}
                  </button>
                </li>
              ))}
            </ul>
          </section>
        </>
      )}
    </div>
  )
}
