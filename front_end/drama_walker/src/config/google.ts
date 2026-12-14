export const GOOGLE_CLIENT_ID = (import.meta.env.VITE_GOOGLE_CLIENT_ID ?? '').trim()

const GIS_SRC = 'https://accounts.google.com/gsi/client'

let loading: Promise<GoogleAccountsId> | null = null

// 同页多次调用只插入一次脚本。
export function loadGoogleIdentity(): Promise<GoogleAccountsId> {
  if (window.google?.accounts?.id) return Promise.resolve(window.google.accounts.id)
  if (loading) return loading
  loading = new Promise<GoogleAccountsId>((resolve, reject) => {
    const script = document.createElement('script')
    script.src = GIS_SRC
    script.async = true
    script.onload = () => {
      const id = window.google?.accounts?.id
      if (id) resolve(id)
      else reject(new Error('Google Identity Services 不可用'))
    }
    script.onerror = () => reject(new Error('Google 登录脚本加载失败'))
    document.head.appendChild(script)
  })
  return loading
}
