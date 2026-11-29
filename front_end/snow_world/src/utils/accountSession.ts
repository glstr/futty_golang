const KEY = 'snow_account'
const CHANGE = 'snow-account'

const IDENTITY_LABEL: Record<number, string> = {
  1: '爸爸',
  2: '妈妈',
  3: '爷爷',
  4: '奶奶',
  5: '姥姥',
  6: '姥爷',
  7: '宠物',
}

export type AccountSession = {
  token: string
  userId: number
  username: string
  identity: number
}

export function identityLabel(identity: number): string {
  return IDENTITY_LABEL[identity] || ''
}

export function whoamiText(s: AccountSession | null = loadSession()): string {
  if (!s?.username) return ''
  const label = identityLabel(s.identity)
  return label ? `${label} · ${s.username}` : s.username
}

export function loadSession(): AccountSession | null {
  try {
    const raw = localStorage.getItem(KEY)
    if (!raw) return null
    const s = JSON.parse(raw) as AccountSession
    if (!s?.token || !s.userId) return null
    return s
  } catch {
    return null
  }
}

export function saveSession(s: AccountSession) {
  localStorage.setItem(KEY, JSON.stringify(s))
  window.dispatchEvent(new Event(CHANGE))
}

export function clearSession() {
  localStorage.removeItem(KEY)
  window.dispatchEvent(new Event(CHANGE))
}

export function onSessionChange(fn: () => void): () => void {
  window.addEventListener(CHANGE, fn)
  window.addEventListener('storage', fn)
  return () => {
    window.removeEventListener(CHANGE, fn)
    window.removeEventListener('storage', fn)
  }
}

export function currentUserId(): number {
  return loadSession()?.userId ?? 0
}
