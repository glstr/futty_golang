import apiConfig from './api.config'

export type ProductItem = {
  id: number
  kind: 1 | 2
  name: string
  description: string
  amount_cents: number
  currency: string
  interval: 0 | 1 | 2 | 3
  intro_amount_cents?: number
  intro_periods?: number
  on_paywall?: boolean
  sort_index?: number
  stripe_product_id?: string
  stripe_price_id?: string
}

export type PaywallItem = {
  id: number
  kind: 1 | 2
  name: string
  description: string
  amount_cents: number
  currency: string
  interval: 0 | 1 | 2 | 3
  intro_amount_cents?: number
  intro_periods?: number
}

export type PayProviderItem = {
  id: string
  title: string
  mock: boolean
  enabled: boolean
}

type PayResp = { error_code: number; error_msg?: string; success?: boolean; product?: ProductItem }

export type StripeCallbackItem = {
  id: number
  event_id: string
  event_type: string
  status: 'applied' | 'duplicate' | 'failed' | 'rejected'
  error_msg: string
  payload: string
  created_at: number
}

async function requestJSON<T>(method: string, url: string, body?: unknown): Promise<T> {
  const r = await fetch(url, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  return r.json() as Promise<T>
}

const host = apiConfig.host

export const payAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: ProductItem[] }>(
      'GET',
      `${host}/ops/product/list`,
    ),
  create: (body: {
    kind: 1 | 2
    name: string
    description: string
    amount_cents: number
    interval: number
    intro_amount_cents: number
    intro_periods: number
  }) => requestJSON<PayResp>('POST', `${host}/ops/product/create`, body),
  update: (body: {
    id: number
    name: string
    description: string
    amount_cents: number
    interval: number
    intro_amount_cents: number
    intro_periods: number
  }) => requestJSON<PayResp>('POST', `${host}/ops/product/update`, body),
  remove: (id: number) => requestJSON<PayResp>('POST', `${host}/ops/product/delete`, { id }),
  paywall: (id: number, onPaywall: boolean, sortIndex: number) =>
    requestJSON<PayResp>('POST', `${host}/ops/product/paywall`, {
      id,
      on_paywall: onPaywall,
      sort_index: sortIndex,
    }),
  wall: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: PaywallItem[] }>(
      'GET',
      `${host}/ops/paywall/list`,
    ),
  providers: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: PayProviderItem[] }>(
      'GET',
      `${host}/ops/pay/providers`,
    ),
  callbacks: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: StripeCallbackItem[] }>(
      'GET',
      `${host}/ops/stripe/callback/list`,
    ),
  checkout: (productId: number, provider = 'stripe') =>
    requestJSON<{
      error_code: number
      error_msg?: string
      url?: string
      session_id?: string
      provider?: string
      mock?: boolean
    }>('POST', `${host}/ops/pay/checkout`, { product_id: productId, provider }),
  confirmMock: (sessionId: string) =>
    requestJSON<{ error_code: number; error_msg?: string; status?: string; kind?: number; product_name?: string }>(
      'POST',
      `${host}/ops/pay/confirm_mock`,
      { session_id: sessionId },
    ),
  order: (sessionId: string) =>
    requestJSON<{ error_code: number; error_msg?: string; status?: string; kind?: number; product_name?: string }>(
      'GET',
      `${host}/ops/pay/order?session_id=${encodeURIComponent(sessionId)}`,
    ),
}
