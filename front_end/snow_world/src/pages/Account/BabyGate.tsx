import { useEffect, useState } from 'react'
import { accountAPI } from '../../config/api'
import { clearSession, loadSession } from '../../utils/accountSession'
import AccountPage from './Account'

function BabyGate({ children }: { children: React.ReactNode }) {
  const [state, setState] = useState<'check' | 'login' | 'ok'>('check')

  useEffect(() => {
    const s = loadSession()
    if (!s) {
      setState('login')
      return
    }
    void accountAPI.me().then((r) => {
      if (r.error_code !== 0) {
        clearSession()
        setState('login')
        return
      }
      setState('ok')
    }).catch(() => {
      setState('login')
    })
  }, [])

  if (state === 'check') {
    return <div style={{ padding: 80, textAlign: 'center', color: '#A9978B' }}>🌀 加载中...</div>
  }
  if (state === 'login') {
    return <AccountPage onLoggedIn={() => setState('ok')} />
  }
  return <>{children}</>
}

export default BabyGate
