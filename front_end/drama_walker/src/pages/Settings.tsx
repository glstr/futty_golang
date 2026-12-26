import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { glstrAPI, setToken, type MeInfo } from '../config/api'
import { getLang, setLang, type Lang } from '../i18n'

export default function Settings() {
  const nav = useNavigate()
  const [lang, setLangState] = useState<Lang>(getLang())
  const [me, setMe] = useState<MeInfo | null>(null)
  const [notifyOn, setNotifyOn] = useState(false)
  const [err, setErr] = useState('')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      try {
        await glstrAPI.ensureGuest()
        const r = await glstrAPI.me()
        if (cancelled) return
        if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
        setMe(r)
        setNotifyOn(!!r.notify_enabled)
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      cancelled = true
    }
  }, [])

  const switchLang = (next: Lang) => {
    setLang(next)
    setLangState(next)
  }

  const guest = !me || !me.account_type || me.account_type === 'guest'

  const toggleNotify = async () => {
    if (busy) return
    const next = !notifyOn
    const prev = notifyOn
    setNotifyOn(next)
    setBusy(true)
    setErr('')
    setNote('')
    try {
      const r = await glstrAPI.setNotify(next)
      if (r.error_code !== 0) throw new Error(r.error_msg || '保存失败')
      setNotifyOn(!!r.notify_enabled)
      if (r.reward > 0) setNote(`+${r.reward} 金币`)
    } catch (e) {
      setNotifyOn(prev)
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const logout = async () => {
    if (!window.confirm('确认退出登录？')) return
    try {
      await glstrAPI.logout()
    } catch {
      /* 退出失败仍清除本地登录态 */
    }
    setToken('')
    nav('/me')
  }

  return (
    <div className="app-shell narrow">
      <div className="page-head">
        <Link className="back" to="/me">
          &lt; 返回
        </Link>
        <h1>设置</h1>
      </div>
      <section className="me-card settings-block">
        <div className="settings-line">
          <span>语言</span>
          <div className="lang-switch">
            <button type="button" className={lang === 'zh' ? 'on' : ''} onClick={() => switchLang('zh')}>
              中文
            </button>
            <button type="button" className={lang === 'en' ? 'on' : ''} onClick={() => switchLang('en')}>
              English
            </button>
          </div>
        </div>
      </section>
      {me && !guest && (
        <section className="me-card settings-block">
          <div className="settings-line">
            <span>通知</span>
            <button
              type="button"
              className={`notify-switch ${notifyOn ? 'on' : ''}`}
              disabled={busy}
              onClick={() => void toggleNotify()}
            >
              {notifyOn ? '开' : '关'}
            </button>
          </div>
          <p className="hint">首次开启可领取金币奖励</p>
        </section>
      )}
      {me && !guest && (
        <section className="me-card settings-block">
          <button type="button" className="danger" onClick={() => void logout()}>
            退出登录
          </button>
        </section>
      )}
      {note && <p className="state ok">{note}</p>}
      {err && <p className="state error">{err}</p>}
    </div>
  )
}
