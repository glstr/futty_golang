/** RD022 实验 SDK：入组查询 + 曝光/指标上报（封装 /snow/ab/assign|track） */

export type AbAssignment = {
  experiment_key: string
  variant_key: string
  params?: Record<string, unknown>
  from_whitelist?: boolean
  layer_key?: string
}

export type AssignOptions = {
  decisionId: string
  attrs?: Record<string, string>
  experimentKeys?: string[]
  autoExpose?: boolean
}

export type TrackBase = {
  decisionId: string
  experimentKey: string
  variantKey: string
}

export type AbClientOptions = {
  baseURL: string
  fetchImpl?: typeof fetch
}

type ApiErrorBody = {
  error_code?: number
  error_msg?: string
}

async function postJSON<T extends ApiErrorBody>(
  baseURL: string,
  path: string,
  body: unknown,
  fetchImpl: typeof fetch,
): Promise<T> {
  const res = await fetchImpl(`${baseURL.replace(/\/$/, '')}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  const data = (await res.json()) as T
  if (data.error_code !== 0 && data.error_code !== undefined) {
    throw new Error(data.error_msg || `ab sdk error_code=${data.error_code}`)
  }
  return data
}

export type AbClient = {
  assign: (opts: AssignOptions) => Promise<{ decisionId: string; assignments: AbAssignment[] }>
  getVariant: (
    decisionId: string,
    experimentKey: string,
    attrs?: Record<string, string>,
  ) => Promise<AbAssignment | null>
  trackExposure: (opts: TrackBase) => Promise<void>
  trackMetric: (opts: TrackBase & { metricKey: string; value?: number }) => Promise<void>
}

export function createAbClient(options: AbClientOptions): AbClient {
  const baseURL = options.baseURL
  const fetchImpl = options.fetchImpl ?? fetch.bind(globalThis)

  return {
    async assign(opts) {
      const data = await postJSON<{
        error_code: number
        decision_id: string
        assignments: AbAssignment[]
      }>(
        baseURL,
        '/snow/ab/assign',
        {
          decision_id: opts.decisionId,
          attrs: opts.attrs || {},
          experiment_keys: opts.experimentKeys || [],
          auto_expose: !!opts.autoExpose,
        },
        fetchImpl,
      )
      return {
        decisionId: data.decision_id || opts.decisionId,
        assignments: data.assignments || [],
      }
    },

    async getVariant(decisionId, experimentKey, attrs) {
      const { assignments } = await this.assign({
        decisionId,
        experimentKeys: [experimentKey],
        attrs,
        autoExpose: false,
      })
      return assignments.find((a) => a.experiment_key === experimentKey) || null
    },

    async trackExposure(opts) {
      await postJSON(
        baseURL,
        '/snow/ab/track',
        {
          decision_id: opts.decisionId,
          experiment_key: opts.experimentKey,
          variant_key: opts.variantKey,
          event_type: 'exposure',
          metric_key: '',
          value: 1,
        },
        fetchImpl,
      )
    },

    async trackMetric(opts) {
      if (!opts.metricKey) throw new Error('metricKey 必填')
      await postJSON(
        baseURL,
        '/snow/ab/track',
        {
          decision_id: opts.decisionId,
          experiment_key: opts.experimentKey,
          variant_key: opts.variantKey,
          event_type: 'metric',
          metric_key: opts.metricKey,
          value: opts.value ?? 1,
        },
        fetchImpl,
      )
    },
  }
}
