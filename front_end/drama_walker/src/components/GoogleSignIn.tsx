import { useEffect, useRef } from 'react'
import { loadGoogleIdentity } from '../config/google'

type Props = {
  clientId: string
  onCredential: (idToken: string) => void
  onError: (msg: string) => void
}

export default function GoogleSignIn({ clientId, onCredential, onError }: Props) {
  const box = useRef<HTMLDivElement>(null)
  const credentialRef = useRef(onCredential)
  const errorRef = useRef(onError)
  credentialRef.current = onCredential
  errorRef.current = onError

  useEffect(() => {
    let alive = true
    loadGoogleIdentity()
      .then((gis) => {
        if (!alive || !box.current) return
        gis.initialize({
          client_id: clientId,
          callback: (resp) => credentialRef.current(resp.credential),
        })
        gis.renderButton(box.current, {
          type: 'standard',
          theme: 'outline',
          text: 'signin_with',
          locale: 'zh_CN',
        })
      })
      .catch(() => {
        if (alive) errorRef.current('Google 登录脚本加载失败')
      })
    return () => {
      alive = false
    }
  }, [clientId])

  return <div ref={box} />
}
