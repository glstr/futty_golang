import apiConfig from '../../config/api.config'

const root = `${apiConfig.host}/snow/portrait`

export type Summary = {
  id: string
  name: string
  city: string
  language: string
  lifecycle: string
  pay_status: string
  interest: string
}

export type PortraitUser = {
  id: string
  name: string
  gender: string
  age_band: string
  city: string
  language: string
  device: string
  channel: string
  registered_at: number
}

export type Tags = {
  lifecycle: string
  pay_status: string
  interest: string
  unlock_habit: string
  active_slot: string
}

export type Detail = {
  user: PortraitUser
  tags: Tags
  manual_tags: string[]
  events: { type: string; genre?: string; text: string; at: number }[]
}

export type Segment = {
  id: string
  name: string
  lifecycle: string
  pay_status: string
  interest: string
  language: string
  city: string
  count: number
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

export const portraitApi = {
  users: (q: string) => call<{ users: Summary[] }>(`/users?q=${encodeURIComponent(q)}`, 'GET'),
  user: (id: string) => call<{ detail: Detail }>(`/user?id=${encodeURIComponent(id)}`, 'GET'),
  event: (user_id: string, type: string, genre: string) =>
    call<{ detail: Detail }>('/event', 'POST', { user_id, type, genre }),
  tag: (user_id: string, tag: string, op: 'add' | 'remove') =>
    call<{ detail: Detail }>('/tag', 'POST', { user_id, tag, op }),
  segments: () => call<{ segments: Segment[] }>('/segments', 'GET'),
  segment: (id: string) => call<{ segment: Segment; members: Summary[] }>(`/segment?id=${encodeURIComponent(id)}`, 'GET'),
  saveSegment: (body: {
    name: string
    lifecycle: string
    pay_status: string
    interest: string
    language: string
    city: string
  }) => call<{ segment: Segment; members: Summary[] }>('/segment/save', 'POST', body),
  deleteSegment: (id: string) => call<Envelope>('/segment/delete', 'POST', { id }),
  reset: () => call<Envelope>('/reset', 'POST'),
}
