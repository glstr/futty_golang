const API_HOST = (import.meta.env.VITE_DRAMA_OPERATIONS_API as string | undefined)?.replace(/\/$/, '') ?? ''

type ApiResp<T> = {
  error_code: number
  error_msg?: string
  request_id?: number
} & T

async function getJSON<T>(path: string): Promise<ApiResp<T>> {
  const r = await fetch(`${API_HOST}${path}`, { headers: { 'Content-Type': 'application/json' } })
  if (!r.ok) throw new Error(`HTTP ${r.status}`)
  return r.json() as Promise<ApiResp<T>>
}

async function putJSON<T>(path: string, body?: unknown): Promise<ApiResp<T>> {
  const r = await fetch(`${API_HOST}${path}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!r.ok) throw new Error(`HTTP ${r.status}`)
  return r.json() as Promise<ApiResp<T>>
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

export const glstrAPI = {
  configHome: () => getJSON<{ modules: HomeModule[] }>('/ops/config/home'),
  configTabs: () => getJSON<{ tabs: TabConfig[] }>('/ops/config/tabs'),
  opsSaveHome: (modules: HomeModule[]) => putJSON<Record<string, never>>('/ops/config/home', { modules }),
  opsSaveTabs: (tabs: TabConfig[]) => putJSON<Record<string, never>>('/ops/config/tabs', { tabs }),
  opsGetSKU: () => getJSON<{ items: SkuItem[] }>('/ops/sku'),
  opsSaveSKU: (items: SkuItem[]) => putJSON<Record<string, never>>('/ops/sku', { items }),
  opsGetCampaigns: () => getJSON<{ items: CampaignConfig[] }>('/ops/campaigns'),
  opsSaveCampaigns: (items: CampaignConfig[]) => putJSON<Record<string, never>>('/ops/campaigns', { items }),
  opsGetTasks: () => getJSON<{ items: TaskDef[] }>('/ops/tasks'),
  opsSaveTasks: (items: TaskDef[]) => putJSON<Record<string, never>>('/ops/tasks', { items }),
  opsUsers: (qs: string) => getJSON<{ items: UserView[] }>(`/ops/users${qs ? `?${qs}` : ''}`),
}
