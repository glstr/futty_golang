// 开发默认走 Vite 同源代理（见 vite.config.ts），避免本机代理劫持 :8883
const API_HOST = (import.meta.env.VITE_DRAMA_WALKER_API as string | undefined)?.replace(/\/$/, '') ?? ''

export type ContentType = 'video' | 'novel' | 'comic'

export type Chapter = {
  id: string
  title: string
  content: string
  access?: string
  coin_price?: number
}

export type ComicPage = {
  id: string
  title: string
  image_url: string
  access?: string
  coin_price?: number
}

export type Episode = {
  id: string
  title: string
  play_url?: string
  access?: string
  coin_price?: number
  duration_sec?: number
  pages?: ComicPage[]
}

export type CatalogItem = {
  id: string
  type: ContentType
  genre?: 'short_drama' | 'short' | 'long' | 'series'
  heat?: number
  title: string
  cover_url: string
  summary: string
  duration_sec?: number
  play_url?: string
  chapter_count?: number
  chapters?: Chapter[]
  page_count?: number
  pages?: ComicPage[]
  episodes?: Episode[]
  episode_count?: number
  free_count?: number
  tags?: string[]
  released_at?: string
}

type ApiResp<T> = {
  error_code: number
  error_msg?: string
  request_id?: number
} & T

const DEVICE_KEY = 'glstr:device_id'
const TOKEN_KEY = 'glstr:token'

export function getDeviceId(): string {
  return localStorage.getItem(DEVICE_KEY) || ''
}

export function setDeviceId(id: string) {
  localStorage.setItem(DEVICE_KEY, id)
}

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token: string) {
  if (token) localStorage.setItem(TOKEN_KEY, token)
  else localStorage.removeItem(TOKEN_KEY)
}

function randomId(): string {
  const c = globalThis.crypto
  if (c && typeof c.randomUUID === 'function') return c.randomUUID()
  const bytes = new Uint8Array(16)
  if (c && typeof c.getRandomValues === 'function') c.getRandomValues(bytes)
  else {
    for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256)
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

function authHeaders(extra?: HeadersInit): HeadersInit {
  const h: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(extra as Record<string, string> | undefined),
  }
  const device = getDeviceId()
  if (device) h['X-Device-Id'] = device
  const token = getToken()
  if (token) h.Authorization = `Bearer ${token}`
  return h
}

async function getJSON<T>(path: string): Promise<ApiResp<T>> {
  const r = await fetch(`${API_HOST}${path}`, { headers: authHeaders() })
  if (!r.ok) throw new Error(`HTTP ${r.status}`)
  return r.json() as Promise<ApiResp<T>>
}

async function postJSON<T>(path: string, body?: unknown): Promise<ApiResp<T>> {
  const r = await fetch(`${API_HOST}${path}`, {
    method: 'POST',
    headers: authHeaders(),
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!r.ok) throw new Error(`HTTP ${r.status}`)
  return r.json() as Promise<ApiResp<T>>
}

export type CatalogListQuery = {
  sort?: string
  offset?: number
  limit?: number
}

export const catalogAPI = {
  list: (type?: ContentType | '', q?: string, page?: CatalogListQuery) => {
    const p = new URLSearchParams()
    if (type) p.set('type', type)
    if (q) p.set('q', q)
    if (page?.sort) p.set('sort', page.sort)
    if (page?.offset !== undefined) p.set('offset', String(page.offset))
    if (page?.limit !== undefined) p.set('limit', String(page.limit))
    const qs = p.toString()
    return getJSON<{
      items: CatalogItem[]
      total?: number
      offset?: number
      limit?: number
      has_more?: boolean
    }>(`/drama_walker/catalog/list${qs ? `?${qs}` : ''}`)
  },
  detail: (type: ContentType, id: string, unitId?: string) => {
    const p = new URLSearchParams({ type, id })
    if (unitId) p.set('unit_id', unitId)
    return getJSON<{
      item: CatalogItem
      content_url: string
      play_url?: string
      lock_reason?: string
      allowed: boolean
    }>(`/drama_walker/catalog/detail?${p}`)
  },
}

export type MeBinding = {
  method: string
  username?: string
}

export type MeInfo = {
  user_id: number
  username: string
  nickname: string
  account_type?: string
  coins: number
  vip: boolean
  vip_expire_at: number
  device_id: string
  avatar_url?: string
  bindings?: MeBinding[]
  notify_enabled?: boolean
}

export const glstrAPI = {
  ensureDevice: async () => {
    let id = getDeviceId()
    if (id) return id
    const r = await postJSON<{ device_id: string }>('/drama_walker/device/register', {
      platform: 'web',
      app_ver: '0.1.0',
      fingerprint: `web-${randomId()}`,
    })
    if (r.error_code !== 0 || !r.device_id) throw new Error(r.error_msg || '设备注册失败')
    setDeviceId(r.device_id)
    return r.device_id
  },
  ensureGuest: async () => {
    const issue = async () => {
      await glstrAPI.ensureDevice()
      const r = await postJSON<{ token: string; account_type: string }>('/drama_walker/auth/guest', {
        device_id: getDeviceId(),
        platform: 'web',
        channel: 'organic',
      })
      if (r.error_code !== 0 || !r.token) throw new Error(r.error_msg || '游客签发失败')
      setToken(r.token)
      return r.token
    }
    const existing = getToken()
    if (existing) {
      try {
        const me = await getJSON<{ user_id: number }>('/drama_walker/me')
        if (me.error_code === 0 && me.user_id) return existing
      } catch {
        /* token 失效，重新签发 */
      }
      setToken('')
    }
    try {
      return await issue()
    } catch (e) {
      // API 重启后旧 device_id 失效：清空本地身份后重试一次
      setToken('')
      setDeviceId('')
      return issue()
    }
  },
  register: (username: string, password: string, nickname?: string) =>
    postJSON<{ user_id: number; username: string }>('/drama_walker/auth/register', {
      username,
      password,
      nickname: nickname || username,
    }),
  login: (username: string, password: string) =>
    postJSON<{ token: string; user_id: number; username: string; expire_at: number }>(
      '/drama_walker/auth/login',
      { username, password },
    ),
  oauthMock: (provider: 'google' | 'meta' | 'tiktok', subject: string) =>
    postJSON<{ token: string; user_id: number; nickname: string; account_type: string; avatar_url?: string }>(
      '/drama_walker/auth/oauth/mock',
      { provider, mock_id_token: `mock:${provider}:${subject}`, platform: 'web', channel: 'organic' },
    ),
  oauthGoogle: (idToken: string, deviceID?: string) =>
    postJSON<{
      token: string
      user_id: string
      device_id: string
      account_type: string
      refresh_token: string
      expire_at: number
    }>('/drama_walker/auth/oauth/google', {
      id_token: idToken,
      device_id: deviceID || getDeviceId(),
    }),
  logout: () => postJSON<Record<string, never>>('/drama_walker/auth/logout', {}),
  me: () => getJSON<MeInfo>('/drama_walker/me'),
  updateProfile: (nickname: string) =>
    postJSON<{ nickname: string; avatar_url: string }>('/drama_walker/profile/update', { nickname }),
  uploadAvatar: async (file: File) => {
    const body = new FormData()
    body.append('file', file)
    const headers: Record<string, string> = {}
    const device = getDeviceId()
    if (device) headers['X-Device-Id'] = device
    const token = getToken()
    if (token) headers.Authorization = `Bearer ${token}`
    const r = await fetch(`${API_HOST}/drama_walker/profile/avatar`, {
      method: 'POST',
      headers,
      body,
    })
    if (!r.ok) throw new Error(`HTTP ${r.status}`)
    return r.json() as Promise<ApiResp<{ nickname: string; avatar_url: string }>>
  },
  setNotify: (enabled: boolean) =>
    postJSON<{ notify_enabled: boolean; reward: number; coins: number }>('/drama_walker/settings/notify', {
      enabled,
    }),
  search: (q: string) =>
    getJSON<{ items: SearchHit[] }>(`/drama_walker/search?q=${encodeURIComponent(q)}`),
  configHome: () => getJSON<{ modules: HomeModule[] }>('/drama_walker/config/home'),
  configTabs: () => getJSON<{ tabs: TabConfig[] }>('/drama_walker/config/tabs'),
  historyList: () => getJSON<{ items: HistoryItem[] }>('/drama_walker/history/list'),
  historyUpsert: (body: HistoryUpsert) => postJSON<Record<string, never>>('/drama_walker/history/upsert', body),
  favoriteList: () => getJSON<{ items: FavoriteItem[] }>('/drama_walker/favorite/list'),
  favoriteAdd: (content_type: ContentType, content_id: string) =>
    postJSON<Record<string, never>>('/drama_walker/favorite/add', { content_type, content_id }),
  favoriteRemove: (content_type: ContentType, content_id: string) =>
    postJSON<Record<string, never>>('/drama_walker/favorite/remove', { content_type, content_id }),
  walletBalance: () => getJSON<{ balance: number }>('/drama_walker/wallet/balance'),
  walletLedger: () => getJSON<{ items: LedgerItem[] }>('/drama_walker/wallet/ledger'),
  vipStatus: () => getJSON<{ vip: boolean; expire_at: number }>('/drama_walker/vip/status'),
  unlockCoin: (unit_id: string, content_type: ContentType, content_id: string) =>
    postJSON<{ balance: number }>('/drama_walker/unlock/coin', { unit_id, content_type, content_id }),
  remainingPackQuote: (content_type: ContentType, content_id: string) =>
    getJSON<{
      quote: {
        content_id: string
        unit_ids: string[]
        unit_count: number
        sum_price: number
        pack_price: number
        already_done: boolean
      }
    }>(
      `/drama_walker/unlock/remaining_quote?content_type=${encodeURIComponent(content_type)}&content_id=${encodeURIComponent(content_id)}`,
    ),
  unlockRemainingPack: (content_type: ContentType, content_id: string) =>
    postJSON<{ balance: number; charged: number; unlocked: number }>('/drama_walker/unlock/remaining_pack', {
      content_type,
      content_id,
    }),
  playTicket: (type: ContentType, content_id: string, unit_id: string) =>
    postJSON<{ allowed: boolean; play_url?: string; reason?: string; coin_price?: number }>(
      '/drama_walker/play/ticket',
      { type, content_id, unit_id },
    ),
  paywallList: () => getJSON<{ items: SkuItem[] }>('/drama_walker/paywall/list'),
  campaignList: () => getJSON<{ items: CampaignItem[] }>('/drama_walker/campaign/list'),
  payCheckout: (sku_id: string) =>
    postJSON<{ order_id: string; checkout_url: string; mock: boolean }>('/drama_walker/pay/checkout', {
      sku_id,
    }),
  payConfirmMock: (order_id: string) =>
    postJSON<{ ok: boolean }>('/drama_walker/pay/confirm_mock', { order_id }),
  rewardHome: () =>
    getJSON<{
      checked_in_today: boolean
      checkin_reward: number
      streak: number
      schedule: number[]
      tasks: RewardTask[]
      balance: number
      ad_unlock_left: number
      ad_coin_left: number
      push_claimed: boolean
    }>('/drama_walker/reward/home'),
  rewardAdUnlock: (content_type: ContentType, content_id: string, unit_id: string) =>
    postJSON<{ left: number }>('/drama_walker/reward/ad/unlock', { content_type, content_id, unit_id }),
  rewardAdCoins: () => postJSON<{ balance: number; reward: number; left: number }>('/drama_walker/reward/ad/coins', {}),
  rewardShare: () => postJSON<{ balance: number; reward: number }>('/drama_walker/reward/share', {}),
  rewardPush: () => postJSON<{ balance: number; reward: number }>('/drama_walker/reward/push', {}),
  rewardCheckin: () => postJSON<{ balance: number; reward: number }>('/drama_walker/reward/checkin', {}),
  rewardClaim: (task_code: string) =>
    postJSON<{ balance: number; reward: number }>('/drama_walker/reward/task/claim', { task_code }),
}

export type HistoryItem = {
  content_type: ContentType
  content_id: string
  unit_id: string
  title: string
  progress: number
  updated_at: number
}

export type HistoryUpsert = {
  content_type: ContentType
  content_id: string
  unit_id: string
  title: string
  progress: number
}

export type FavoriteItem = {
  content_type: ContentType
  content_id: string
  title: string
  cover_url: string
  created_at: number
}

export type LedgerItem = {
  id: string
  delta: number
  biz_type: string
  biz_id: string
  created_at: number
}

export type SkuItem = {
  id: string
  kind: string
  title: string
  price_cents: number
  coins?: number
  vip_days?: number
  bonus_coins?: number
  desc: string
  list_price_cents?: number
  pay_cents?: number
  offer_label?: string
  campaign_id?: string
  extra_coins?: number
}

export type CampaignItem = {
  id: string
  title: string
  kind: string
  desc: string
  start_ms: number
  end_ms: number
  active: boolean
}

export type RewardTask = {
  task_code: string
  title: string
  reward_coins: number
  reward_type?: string
  reward_value?: number
  status: 'todo' | 'claimable' | 'done'
  desc: string
}

export type SearchHit = {
  id: string
  type: ContentType
  title: string
  summary: string
  cover_url: string
  title_highlight: string
  summary_highlight: string
}

export type HomeModule = {
  key: string
  enabled: boolean
  order: number
  banners?: { id: string; title: string; cover_url: string; content_id: string; type: string; sort: number; enabled: boolean }[]
}

export type TabConfig = {
  key: string
  display_name: string
  enabled: boolean
  sort: number
}

export type CampaignConfig = {
  id: string
  title: string
  kind: string
  desc: string
  sku_ids?: string
  start_ms: number
  end_ms: number
  enabled: boolean
  priority: number
}

export type TaskDef = {
  task_code: string
  title: string
  desc: string
  reward_type: string
  reward_value: number
  enabled: boolean
}

export type UserView = {
  user_id: number
  nickname: string
  account_type: string
  channel: string
  platform: string
  coins: number
  vip: boolean
  vip_expire_at: number
  last_active_at: number
}
