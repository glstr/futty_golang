import { useEffect, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { GOOGLE_CLIENT_ID, loadGoogleIdentity } from '../config/google'
import { getDeviceId, glstrAPI, setToken } from '../config/api'

function isGuestType(accountType?: string): boolean {
  return !accountType || accountType === 'guest'
}

export default function Login() {
  const nav = useNavigate()
  const gisBox = useRef<HTMLDivElement>(null)
  const finishRef = useRef<(token: string) => void>(() => {})
  const waitTimer = useRef<number>(0)
  const waitingGis = useRef(false)
  const blurredForGis = useRef(false)
  const credHandled = useRef(false)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [gisReady, setGisReady] = useState(false)
  const busyRef = useRef(false)
  busyRef.current = busy

  const finish = (token: string) => {
    setToken(token)
    nav('/me')
  }
  finishRef.current = finish

  const clearWait = () => {
    waitingGis.current = false
    blurredForGis.current = false
    if (waitTimer.current) {
      window.clearTimeout(waitTimer.current)
      waitTimer.current = 0
    }
  }

  const endGoogleWait = (msg?: string) => {
    if (!waitingGis.current && !busyRef.current) return
    clearWait()
    if (msg) setErr(msg)
    setBusy(false)
  }

  useEffect(() => {
    let alive = true
    void (async () => {
      try {
        await glstrAPI.ensureGuest()
        const me = await glstrAPI.me()
        if (!alive) return
        if (me.error_code === 0 && !isGuestType(me.account_type)) {
          nav('/me', { replace: true })
        }
      } catch {
        /* 资料读不到时仍按游客留在登录页 */
      }
    })()
    return () => {
      alive = false
    }
  }, [nav])

  useEffect(() => {
    const onBlur = () => {
      if (waitingGis.current) blurredForGis.current = true
    }
    const onFocus = () => {
      if (!waitingGis.current || !blurredForGis.current || credHandled.current) return
      window.setTimeout(() => {
        if (!waitingGis.current || credHandled.current) return
        endGoogleWait('Google 登录未完成')
      }, 400)
    }
    window.addEventListener('blur', onBlur)
    window.addEventListener('focus', onFocus)
    return () => {
      window.removeEventListener('blur', onBlur)
      window.removeEventListener('focus', onFocus)
      clearWait()
    }
  }, [])

  useEffect(() => {
    if (!GOOGLE_CLIENT_ID) return
    let alive = true
    void (async () => {
      try {
        const gis = await loadGoogleIdentity()
        if (!alive || !gisBox.current) return
        gis.initialize({
          client_id: GOOGLE_CLIENT_ID,
          callback: (resp) => {
            void (async () => {
              credHandled.current = true
              clearWait()
              setBusy(true)
              setErr('')
              try {
                if (!resp.credential) throw new Error('Google 登录失败')
                await glstrAPI.ensureGuest()
                const r = await glstrAPI.oauthGoogle(resp.credential, getDeviceId())
                const token = r.token || ''
                if ((r.error_code !== 0 && r.error_code !== undefined) || !token) {
                  throw new Error(r.error_msg || '登录失败')
                }
                finishRef.current(token)
              } catch (e) {
                setErr(e instanceof Error ? e.message : String(e))
              } finally {
                setBusy(false)
              }
            })()
          },
        })
        gisBox.current.innerHTML = ''
        gis.renderButton(gisBox.current, {
          type: 'standard',
          theme: 'outline',
          size: 'large',
          text: 'signin_with',
          width: 320,
          click_listener: () => {
            credHandled.current = false
            waitingGis.current = true
            blurredForGis.current = false
            setErr('')
            setBusy(true)
            if (waitTimer.current) window.clearTimeout(waitTimer.current)
            waitTimer.current = window.setTimeout(() => {
              if (!waitingGis.current || credHandled.current) return
              endGoogleWait('Google 登录未完成')
            }, 60000)
          },
        } as unknown as Record<string, string | number>)
        if (alive) setGisReady(true)
      } catch (e) {
        if (alive) setErr(e instanceof Error ? e.message : String(e))
      }
    })()
    return () => {
      alive = false
    }
  }, [])

  const loginMock = async (provider: 'meta' | 'tiktok') => {
    if (busy) return
    setBusy(true)
    setErr('')
    try {
      await glstrAPI.ensureGuest()
      const r = await glstrAPI.oauthMock(provider, `web-${Date.now()}`)
      if ((r.error_code !== 0 && r.error_code !== undefined) || !r.token) {
        throw new Error(r.error_msg || '登录失败')
      }
      finish(r.token)
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const onGoogleVisibleClick = () => {
    if (busy) return
    setErr('')
    if (!GOOGLE_CLIENT_ID) {
      setErr('未配置 Google 登录，暂不可用')
      return
    }
    if (!gisReady) {
      setErr('Google 登录加载中，请稍后再试')
    }
  }

  return (
    <div className="app-shell narrow">
      <div className="page-head">
        <Link className="back" to="/me">
          &lt; 返回
        </Link>
        <h1>登录</h1>
      </div>
      <div className="login-page">
        <p className="hint">选择登录方式</p>
        <div className="login-actions">
          <div className={`google-login-slot${busy ? ' is-busy' : ''}`}>
            <button type="button" disabled={busy} onClick={onGoogleVisibleClick}>
              Google
            </button>
            {GOOGLE_CLIENT_ID ? (
              <div
                ref={gisBox}
                className={`google-gis-overlay${gisReady ? '' : ' is-pending'}`}
                aria-hidden="true"
              />
            ) : null}
          </div>
          <button type="button" disabled={busy} onClick={() => void loginMock('meta')}>
            Facebook
          </button>
          <button type="button" disabled={busy} onClick={() => void loginMock('tiktok')}>
            TT
          </button>
        </div>
        {err && <p className="state error">{err}</p>}
      </div>
    </div>
  )
}
