import apiConfig from '../../config/api.config'

const root = `${apiConfig.host}/snow/recommend`

export type RecItem = {
  id: string
  title: string
  category: string
  tags: string[]
  online: boolean
  listed_at: number
}

export type Scores = {
  hot: number
  latest: number
  content: number
  cf: number
  hot_hit: boolean
  latest_hit: boolean
  content_hit: boolean
  cf_hit: boolean
}

export type RecCard = {
  item: RecItem
  final: number
  main: string
  reason: string
  scores: Scores
  seed_title: string
}

export type Weights = { hot: number; latest: number; content: number; cf: number }

export type Profile = {
  empty: boolean
  categories: { name: string; weight: number }[]
  tags: { name: string; weight: number }[]
  neg_categories: string[]
  neg_tags: string[]
}

type Envelope = { error_code: number; error_msg: string }

async function call<T>(path: string, method: 'GET' | 'POST', body?: unknown): Promise<T> {
  const res = await fetch(root + path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: method === 'POST' ? JSON.stringify(body ?? {}) : undefined,
  })
  const data = (await res.json()) as T & Envelope
  if (data.error_code) {
    throw new Error(data.error_msg || '请求失败')
  }
  return data
}

export const recommendApi = {
  users: () => call<{ users: { id: string; name: string }[] }>('/users', 'GET'),
  items: () => call<{ items: RecItem[] }>('/items', 'GET'),
  saveItem: (body: { id?: string; title: string; category: string; tags: string[]; online?: boolean }) =>
    call<{ item: RecItem }>('/item/save', 'POST', body),
  setStatus: (id: string, online: boolean) => call<Envelope>('/item/status', 'POST', { id, online }),
  feed: (body: { user_id: string; scene?: string; category?: string; anchor_id?: string; exclude?: string[] }) =>
    call<{ feed_id: string; cards: RecCard[]; trace: RecCard[]; notice: string; weights: Weights; profile: Profile }>(
      '/feed',
      'POST',
      body,
    ),
  event: (body: { user_id: string; item_id: string; type: string; scene: string; position?: number; channel?: string }) =>
    call<Envelope>('/event', 'POST', body),
  profile: (userId: string) => call<{ profile: Profile }>(`/profile?user_id=${encodeURIComponent(userId)}`, 'GET'),
  activity: (userId: string) =>
    call<{ list: { id: number; type: string; scene: string; item_id: string; title: string; at: number; channel: string }[] }>(
      `/activity?user_id=${encodeURIComponent(userId)}`,
      'GET',
    ),
  weights: () => call<{ weights: Weights }>('/weights', 'GET'),
  setWeights: (w: Weights) => call<Envelope>('/weights', 'POST', w),
  pins: () => call<{ pins: { item_id: string; position: number }[] }>('/pins', 'GET'),
  setPin: (item_id: string, position: number) => call<Envelope>('/pin', 'POST', { item_id, position }),
  clearPin: (item_id: string) => call<Envelope>('/pin', 'POST', { item_id, clear: true }),
  blacklist: () => call<{ blacklist: string[] }>('/blacklist', 'GET'),
  setBlack: (item_id: string, on: boolean) => call<Envelope>('/blacklist', 'POST', { item_id, on }),
  metrics: (day?: string) => call<{ metrics: { day: string; expose: number; click: number; ctr: number | null; coverage: number; online: number; distinct_exposed: number; by_channel: { channel: string; expose: number }[] } }>(
    `/metrics${day ? `?day=${day}` : ''}`,
    'GET',
  ),
  replay: (userId: string) =>
    call<{ held_title: string; titles: string[]; hit: boolean }>(`/replay?user_id=${encodeURIComponent(userId)}`, 'GET'),
  reset: (user_id: string) => call<Envelope>('/reset', 'POST', { user_id }),
}
