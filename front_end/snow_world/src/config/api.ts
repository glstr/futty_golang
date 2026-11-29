import apiConfig from './api.config'
import { loadSession } from '../utils/accountSession'
export { apiConfig }

export type BabyCreateReq = {
  ownerUserId: number
  name: string
  nickname?: string
  gender?: 1 | 2 | 3
  birthDate: string
  birthTime?: string
  avatarMediaId?: number
  birthWeightG?: number
  birthHeightCm?: number
  birthPlace?: string
}

export type BabyUpdateReq = {
  id: number
  ownerUserId: number
  name: string
  nickname: string
  gender: 1 | 2 | 3
  birthDate: string
  birthTime: string
  avatarMediaId?: number
  birthWeightG?: number
  birthHeightCm?: number
  birthPlace: string
}

export type BabyDeleteReq = {
  id: number
  ownerUserId: number
}

export type BabyProfile = {
  id: number
  ownerUserId: number
  name: string
  nickname?: string
  gender: 1 | 2 | 3
  birthDate: string
  birthTime?: string
  avatarMediaId?: number
  zodiacSign?: string
  constellation?: string
  birthWeightG?: number
  birthHeightCm?: number
  birthPlace?: string
  ageDays?: number
  status?: number
  createdAt?: number
  updatedAt?: number
  deletedAt?: number
}

export type BabyCreateResp = {
  error_code: number
  error_msg: string
  request_id?: number
  baby_id?: number
  success?: boolean
}

export type BabyUpdateResp = {
  error_code: number
  error_msg: string
  request_id?: number
  success?: boolean
}

export type BabyDeleteResp = {
  error_code: number
  error_msg: string
  request_id?: number
  success?: boolean
  message?: string
}

export type BabyListResp = {
  error_code: number
  error_msg: string
  request_id?: number
  list?: BabyProfile[]
  success?: boolean
}

async function requestJSON<T>(
  method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE',
  url: string,
  body?: Record<string, unknown>,
): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  const token = loadSession()?.token
  if (token) headers.Authorization = `Bearer ${token}`
  const opts: RequestInit = { method, headers }
  if (method !== 'GET' && body) {
    opts.body = JSON.stringify(body)
  }
  const resp = await fetch(url, opts)
  if (!resp.ok) {
    throw new Error(`HTTP ${resp.status} ${resp.statusText}`)
  }
  return (await resp.json()) as T
}

function camelBaby(b: {
  id: number
  owner_user_id: number
  name: string
  nickname?: string
  gender: 1 | 2 | 3
  birth_date: string
  birth_time?: string
  avatar_media_id?: number
  zodiac_sign?: string
  constellation?: string
  birth_weight_g?: number
  birth_height_cm?: number
  birth_place?: string
  age_days?: number
  status?: number
  created_at?: number
  updated_at?: number
  deleted_at?: number
}): BabyProfile {
  return {
    id: b.id,
    ownerUserId: b.owner_user_id,
    name: b.name,
    nickname: b.nickname,
    gender: b.gender,
    birthDate: b.birth_date,
    birthTime: b.birth_time,
    avatarMediaId: b.avatar_media_id,
    zodiacSign: b.zodiac_sign,
    constellation: b.constellation,
    birthWeightG: b.birth_weight_g,
    birthHeightCm: b.birth_height_cm,
    birthPlace: b.birth_place,
    ageDays: b.age_days,
    status: b.status,
    createdAt: b.created_at,
    updatedAt: b.updated_at,
    deletedAt: b.deleted_at,
  }
}

export const babyAPI = {
  create: (req: BabyCreateReq) => {
    const createURL = `${apiConfig.host}${apiConfig.babyCreateEndpoint}`
    const body: Record<string, unknown> = {
      owner_user_id: req.ownerUserId,
      name: req.name,
      birth_date: req.birthDate,
    }
    if (req.nickname !== undefined) {
      body.nickname = req.nickname
    }
    if (req.gender !== undefined) {
      body.gender = req.gender
    }
    if (req.birthTime !== undefined) {
      body.birth_time = req.birthTime
    }
    if (req.avatarMediaId !== undefined) {
      body.avatar_media_id = req.avatarMediaId
    }
    if (req.birthWeightG !== undefined) {
      body.birth_weight_g = req.birthWeightG
    }
    if (req.birthHeightCm !== undefined) {
      body.birth_height_cm = req.birthHeightCm
    }
    if (req.birthPlace !== undefined) {
      body.birth_place = req.birthPlace
    }
    return requestJSON<BabyCreateResp>('POST', createURL, body)
  },

  update: (req: BabyUpdateReq) => {
    const updateURL = `${apiConfig.host}${apiConfig.babyUpdateEndpoint}`
    const body: Record<string, unknown> = {
      id: req.id,
      owner_user_id: req.ownerUserId,
    }
    const name = (req.name ?? '').trim()
    if (name !== '') {
      body.name = name
    }
    const nickname = (req.nickname ?? '').trim()
    if (nickname !== '') {
      body.nickname = nickname
    }
    if (req.gender !== undefined) {
      body.gender = req.gender
    }
    const birthDate = (req.birthDate ?? '').trim()
    if (birthDate !== '') {
      body.birth_date = birthDate
    }
    const birthTime = (req.birthTime ?? '').trim()
    if (birthTime !== '') {
      body.birth_time = birthTime
    }
    if (req.avatarMediaId !== undefined && req.avatarMediaId !== 0) {
      body.avatar_media_id = req.avatarMediaId
    }
    if (req.birthWeightG !== undefined && req.birthWeightG !== 0) {
      body.birth_weight_g = req.birthWeightG
    }
    if (req.birthHeightCm !== undefined && req.birthHeightCm !== 0) {
      body.birth_height_cm = req.birthHeightCm
    }
    const birthPlace = (req.birthPlace ?? '').trim()
    if (birthPlace !== '') {
      body.birth_place = birthPlace
    }
    return requestJSON<BabyUpdateResp>('POST', updateURL, body)
  },

  delete: (req: BabyDeleteReq) => {
    const deleteURL = `${apiConfig.host}${apiConfig.babyDeleteEndpoint}`
    const body: Record<string, unknown> = {
      id: req.id,
      owner_user_id: req.ownerUserId,
    }
    return requestJSON<BabyDeleteResp>('POST', deleteURL, body)
  },

  list: async (ownerUserId: number) => {
    const listURL = `${apiConfig.host}${apiConfig.babyListEndpoint}?owner_user_id=${encodeURIComponent(ownerUserId)}`
    const r = await requestJSON<
      BabyListResp & {
        list?: {
          id: number
          owner_user_id: number
          name: string
          nickname?: string
          gender: 1 | 2 | 3
          birth_date: string
          birth_time?: string
          avatar_media_id?: number
          zodiac_sign?: string
          constellation?: string
          birth_weight_g?: number
          birth_height_cm?: number
          birth_place?: string
          age_days?: number
          status?: number
          created_at?: number
          updated_at?: number
          deleted_at?: number
        }[]
      }
    >('GET', listURL)
    return {
      error_code: r.error_code,
      error_msg: r.error_msg,
      request_id: r.request_id,
      success: r.success,
      list: (r.list ?? []).map(camelBaby),
    } as BabyListResp
  },
}

// ---- Record (F02) ----

export type MediaItem = {
  media_type: 1 | 2 | 3
  storage_key: string
  sha256: string
  size_bytes: number
  width_px?: number
  height_px?: number
  duration_seconds?: number
  mime?: string
  exif_json?: string
  sort_index?: number
}

export type RecordCreateReq = {
  baby_id: number
  publisher_user_id: number
  type: 1 | 2 | 3 | 8
  content: string
  title?: string
  publish_at?: number
  location?: string
  location_lat?: number
  location_lng?: number
  mood?: string
  weather?: string
  tags?: string[]
  media?: MediaItem[]
}

export type RecordCreateResp = {
  error_code: number
  error_msg?: string
  record_id?: number
  publisher?: RecordPublisher
}

export type RecordPublisher = {
  user_id: number
  username: string
  identity: number
  identity_label: string
}

export type RecordUpdateReq = {
  id: number
  owner_user_id: number
  publisher_user_id?: number
  type: 1 | 2 | 3 | 8
  content: string
  title?: string
  publish_at?: number
  location?: string
  location_lat?: number
  location_lng?: number
  mood?: string
  weather?: string
  tags?: string[]
  replace_media?: boolean
  media?: MediaItem[]
}

export type RecordUpdateResp = {
  error_code: number
  error_msg?: string
  success?: boolean
}

export type RecordDeleteReq = {
  id: number
  owner_user_id: number
}

export type RecordDeleteResp = {
  error_code: number
  error_msg?: string
  success?: boolean
}

export type RecordEntry = {
  id: number
  baby_id: number
  publisher_user_id: number
  type: number
  title?: string
  content?: string
  publish_at?: number
  location?: string
  location_lat?: number
  location_lng?: number
  mood?: string
  weather?: string
  tags?: string[]
  status?: number
  created_at?: number
  updated_at?: number
  deleted_at?: number
  publisher?: RecordPublisher
}

export type RecordDetail = RecordEntry & {
  media?: Array<{
    id: number
    record_id: number
    baby_id: number
    media_type: number
    storage_key: string
    sha256: string
    size_bytes: number
    width_px?: number
    height_px?: number
    duration_seconds?: number
    mime?: string
    exif_json?: string
    sort_index?: number
    created_at?: number
  }>
}

export type RecordListResp = {
  error_code: number
  error_msg?: string
  list?: RecordEntry[]
  total?: number
  media?: Record<number, Array<{
    id: number
    record_id: number
    baby_id: number
    media_type: number
    storage_key: string
    sha256: string
    size_bytes: number
    width_px?: number
    height_px?: number
    duration_seconds?: number
    mime?: string
    exif_json?: string
    sort_index?: number
    created_at?: number
  }>>
}

export type RecordDetailResp = {
  error_code: number
  error_msg?: string
  record?: RecordDetail
}

export const recordAPI = {
  create: (req: RecordCreateReq) =>
    requestJSON<RecordCreateResp>('POST', `${apiConfig.host}${apiConfig.recordCreateEndpoint}`, req as unknown as Record<string, unknown>),

  update: (req: RecordUpdateReq) =>
    requestJSON<RecordUpdateResp>('POST', `${apiConfig.host}${apiConfig.recordUpdateEndpoint}`, req as unknown as Record<string, unknown>),

  delete: (req: RecordDeleteReq) =>
    requestJSON<RecordDeleteResp>('POST', `${apiConfig.host}${apiConfig.recordDeleteEndpoint}`, req as unknown as Record<string, unknown>),

  list: (
    babyId: number,
    ownerUserId: number,
    page = 1,
    size = 10,
    opts?: {
      timeStart?: number
      timeEnd?: number
      types?: number[]
      tags?: string[]
      tagLogic?: 'AND' | 'OR'
      keyword?: string
    },
  ) => {
    const params = new URLSearchParams()
    params.set('baby_id', String(babyId))
    params.set('owner_user_id', String(ownerUserId))
    params.set('page', String(page))
    params.set('size', String(size))
    if (opts) {
      if (opts.timeStart !== undefined) params.set('time_start', String(opts.timeStart))
      if (opts.timeEnd !== undefined) params.set('time_end', String(opts.timeEnd))
      if (opts.types && opts.types.length > 0) {
        opts.types.forEach((t) => params.append('types', String(t)))
      }
      if (opts.tags && opts.tags.length > 0) {
        opts.tags.forEach((t) => params.append('tags', t))
      }
      if (opts.tagLogic) params.set('tag_logic', opts.tagLogic)
      if (opts.keyword) params.set('keyword', opts.keyword)
    }
    return requestJSON<RecordListResp>(
      'GET',
      `${apiConfig.host}${apiConfig.recordListEndpoint}?${params.toString()}`,
    )
  },

  detail: (id: number, ownerUserId: number) =>
    requestJSON<RecordDetailResp>(
      'GET',
      `${apiConfig.host}${apiConfig.recordDetailEndpoint}?id=${encodeURIComponent(id)}&owner_user_id=${encodeURIComponent(ownerUserId)}`,
    ),

  mapPoints: (babyId: number) =>
    requestJSON<MapPointsResp>(
      'GET',
      `${apiConfig.host}${apiConfig.recordMapPointsEndpoint}?baby_id=${encodeURIComponent(babyId)}`,
    ),

  reverseGeocode: (lat: number, lng: number) =>
    requestJSON<ReverseGeocodeResp>(
      'GET',
      `${apiConfig.host}${apiConfig.recordReverseGeocodeEndpoint}?lat=${encodeURIComponent(lat)}&lng=${encodeURIComponent(lng)}`,
    ),
}

export type MapPoint = {
  id: number
  type: number
  title?: string
  content?: string
  location?: string
  location_lat: number
  location_lng: number
  publish_at?: number
  publisher?: RecordPublisher
}

export type MapPointsResp = {
  error_code: number
  error_msg?: string
  list?: MapPoint[]
}

export type ReverseGeocodeResp = {
  error_code: number
  error_msg?: string
  place?: string
}

export const IDENTITY_OPTIONS: { id: number; label: string }[] = [
  { id: 1, label: '爸爸' },
  { id: 2, label: '妈妈' },
  { id: 3, label: '爷爷' },
  { id: 4, label: '奶奶' },
  { id: 5, label: '姥姥' },
  { id: 6, label: '姥爷' },
  { id: 7, label: '宠物' },
]

export type AccountAuthResp = {
  error_code: number
  error_msg?: string
  user_id?: number
  username?: string
  identity?: number
  token?: string
  expire_at?: number
}

export type AccountMeResp = {
  error_code: number
  error_msg?: string
  user_id?: number
  username?: string
  identity?: number
  owned_baby_id?: number
  joined_baby_ids?: number[]
  journal_id?: number
  name?: string
  max_baby_count?: number
  opening_text?: string
  baby_count?: number
  joined_journal_ids?: number[]
  role?: number
}

export const accountAPI = {
  register: (username: string, identity: number, password: string) =>
    requestJSON<AccountAuthResp>('POST', `${apiConfig.host}${apiConfig.accountRegisterEndpoint}`, {
      username,
      identity,
      password,
    }),
  login: (username: string, password: string) =>
    requestJSON<AccountAuthResp>('POST', `${apiConfig.host}${apiConfig.accountLoginEndpoint}`, {
      username,
      password,
    }),
  logout: () => requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.accountLogoutEndpoint}`),
  me: () => requestJSON<AccountMeResp>('GET', `${apiConfig.host}${apiConfig.accountMeEndpoint}`),
}

export const journalAPI = {
  create: (name: string, maxBabyCount: number, openingText: string) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      journal_id?: number
      name?: string
      max_baby_count?: number
      opening_text?: string
    }>('POST', `${apiConfig.host}${apiConfig.journalCreateEndpoint}`, {
      name,
      max_baby_count: maxBabyCount,
      opening_text: openingText,
    }),
}

export type FamilyMember = {
  user_id: number
  nickname: string
  role: number
  joined_at: number
}

export const familyAPI = {
  invite: (role: number) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      invite_url?: string
      token?: string
      verify_code?: string
      expire_at?: number
      journal_id?: number
    }>('POST', `${apiConfig.host}${apiConfig.familyInviteEndpoint}`, { role }),
  join: (token: string, verifyCode: string) =>
    requestJSON<{ error_code: number; error_msg?: string; journal_id?: number; role?: number }>(
      'POST',
      `${apiConfig.host}${apiConfig.familyJoinEndpoint}`,
      { token, verify_code: verifyCode },
    ),
  members: () =>
    requestJSON<{ error_code: number; error_msg?: string; journal_id?: number; role?: number; list?: FamilyMember[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.familyMembersEndpoint}`,
    ),
  updateMember: (userId: number, action: 'remove' | 'role', role?: number) =>
    requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.familyUpdateEndpoint}`, {
      user_id: userId,
      action,
      role,
    }),
}

export type MilestoneItem = {
  id: number
  code: string
  title: string
  icon: string
  achieved: boolean
  achieved_at?: number
  linked_record_id?: number
}

export const milestoneAPI = {
  list: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; stages?: { stage: string; label: string; items: MilestoneItem[] }[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.milestoneListEndpoint}?baby_id=${babyId}`,
    ),
  mark: (babyId: number, milestoneId: number) =>
    requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.milestoneMarkEndpoint}`, {
      baby_id: babyId,
      milestone_id: milestoneId,
    }),
}

export type CurveLine = { month: number; value: number }
export type GrowthPoint = { date: string; month: number; value: number; bmi?: number; source: number; percentile?: number }

export const growthAPI = {
  add: (body: {
    baby_id: number
    record_date: string
    height_cm?: number
    weight_kg?: number
    head_circumference_cm?: number
    source: number
    note?: string
  }) => requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.growthAddEndpoint}`, body),
  curve: (babyId: number, metric: string, ageRange: string) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      unit?: string
      points?: GrowthPoint[]
      p3?: CurveLine[]
      p15?: CurveLine[]
      p50?: CurveLine[]
      p85?: CurveLine[]
      p97?: CurveLine[]
      alert?: { kind: string; text: string }
      disclaimer?: string
    }>('GET', `${apiConfig.host}${apiConfig.growthCurveEndpoint}?baby_id=${babyId}&metric=${metric}&age_range=${ageRange}`),
}

export function mediaURL(storageKey: string): string {
  const idx = storageKey.indexOf('/')
  if (idx < 0) return ''
  const container = storageKey.slice(0, idx)
  const key = storageKey.slice(idx + 1)
  return `${apiConfig.host}/snow/file/download?container=${encodeURIComponent(container)}&key=${encodeURIComponent(key)}`
}

export type CountdownItem = {
  code: string
  label: string
  date: string
  days_left: number
  passed: boolean
  remind: boolean
  message: string
}

export type CareItem = {
  id: number
  kind: string
  subtype: string
  started_at: number
  ended_at: number
  minutes: number
  note: string
}

export type CapsuleItem = {
  id: number
  title: string
  body?: string
  media_key?: string
  unlock_at: string
  locked: boolean
  mine: boolean
}

export type AlbumMedia = { id: number; storage_key: string; size_bytes: number; width_px: number; height_px: number }

export const giftAPI = {
  countdown: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; items?: CountdownItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.giftCountdownEndpoint}?baby_id=${babyId}`,
    ),
  saveGreeting: (babyId: number, code: string, message: string) =>
    requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.giftCountdownNoteEndpoint}`, {
      baby_id: babyId,
      code,
      message,
    }),
  addCare: (body: { baby_id: number; kind: string; subtype: string; started_at?: number; ended_at?: number; note?: string }) =>
    requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.giftCareAddEndpoint}`, body),
  listCare: (babyId: number, day: string) =>
    requestJSON<{ error_code: number; error_msg?: string; items?: CareItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.giftCareListEndpoint}?baby_id=${babyId}&day=${day}`,
    ),
  careReport: (babyId: number, day: string) =>
    requestJSON<{ error_code: number; error_msg?: string; markdown?: string }>(
      'GET',
      `${apiConfig.host}${apiConfig.giftCareReportEndpoint}?baby_id=${babyId}&day=${day}`,
    ),
  saveCapsule: (body: { id?: number; baby_id: number; title: string; body: string; media_key?: string; unlock_at: string }) =>
    requestJSON<{ error_code: number; error_msg?: string; id?: number }>('POST', `${apiConfig.host}${apiConfig.giftCapsuleSaveEndpoint}`, body),
  listCapsules: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; items?: CapsuleItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.giftCapsuleListEndpoint}?baby_id=${babyId}`,
    ),
  editCapsule: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string } & CapsuleItem>(
      'GET',
      `${apiConfig.host}${apiConfig.giftCapsuleEditEndpoint}?id=${id}`,
    ),
  album: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; groups?: { count: number; keep: AlbumMedia }[]; weekly?: AlbumMedia[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.giftAlbumEndpoint}?baby_id=${babyId}`,
    ),
  addComment: (recordId: number, content: string) =>
    requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.giftCommentEndpoint}`, {
      record_id: recordId,
      content,
    }),
  deleteComment: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.giftCommentDeleteEndpoint}`, { id }),
  listComments: (recordId: number) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      can_comment?: boolean
      can_delete_any?: boolean
      likes?: number
      liked?: boolean
      comments?: { id: number; user_id: number; username: string; content: string; created_at: number; mine: boolean }[]
      audits?: { comment_id: number; username: string; action: string; created_at: number }[]
    }>('GET', `${apiConfig.host}${apiConfig.giftCommentListEndpoint}?record_id=${recordId}`),
  like: (recordId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; liked?: boolean; likes?: number }>('POST', `${apiConfig.host}${apiConfig.giftLikeEndpoint}`, {
      record_id: recordId,
    }),
  printbook: (babyId: number, start: string, end: string) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      baby_name?: string
      birth_date?: string
      records?: { id: number; title: string; content: string; publish_at: number; type: number; media?: { storage_key: string; media_type: number }[] }[]
    }>('GET', `${apiConfig.host}${apiConfig.giftPrintEndpoint}?baby_id=${babyId}&start=${start}&end=${end}`),
}

export const backupAPI = {
  start: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; task_id?: number; status?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.backupExportEndpoint}`,
      { baby_id: babyId, with_media: true },
    ),
  status: (taskId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; status?: string; progress_pct?: number; sha256?: string; fail_reason?: string; added?: number; skipped?: number; conflicts?: number }>(
      'GET',
      `${apiConfig.host}${apiConfig.backupStatusEndpoint}?task_id=${taskId}`,
    ),
}

export const exploreAPI = {
  weekly: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; week_start?: string; body?: string; source?: string }>(
      'GET',
      `${apiConfig.host}${apiConfig.weeklyEndpoint}?baby_id=${babyId}`,
    ),
  generateWeekly: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; week_start?: string; body?: string; source?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.weeklyGenerateEndpoint}`,
      { baby_id: babyId },
    ),
  saveWeekly: (babyId: number, week: string, body: string) =>
    requestJSON<{ error_code: number; error_msg?: string }>('POST', `${apiConfig.host}${apiConfig.weeklySaveEndpoint}`, {
      baby_id: babyId,
      week_start: week,
      body,
    }),
  tree: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; nodes?: { id: number; parent_id: number; name: string; relation: string; photo_key: string; back_text: string }[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.treeListEndpoint}?baby_id=${babyId}`,
    ),
  addTree: (body: { baby_id: number; parent_id?: number; name: string; relation: string; photo_key?: string; back_text?: string }) =>
    requestJSON<{ error_code: number; error_msg?: string; id?: number }>('POST', `${apiConfig.host}${apiConfig.treeListEndpoint}`, body),
  physical: (babyId: number) =>
    requestJSON<{ error_code: number; error_msg?: string; items?: { id: number; kind: string; title: string; note: string; storage_key: string; sha256: string }[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.physicalListEndpoint}?baby_id=${babyId}`,
    ),
  addPhysical: (body: { baby_id: number; kind: string; title: string; note?: string; storage_key?: string }) =>
    requestJSON<{ error_code: number; error_msg?: string; sha256?: string }>('POST', `${apiConfig.host}${apiConfig.physicalAddEndpoint}`, body),
}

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

export const payAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: ProductItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.productListEndpoint}`,
    ),
  create: (body: { kind: 1 | 2; name: string; description: string; amount_cents: number; interval: number; intro_amount_cents: number; intro_periods: number }) =>
    requestJSON<PayResp>('POST', `${apiConfig.host}${apiConfig.productCreateEndpoint}`, body),
  update: (body: { id: number; name: string; description: string; amount_cents: number; interval: number; intro_amount_cents: number; intro_periods: number }) =>
    requestJSON<PayResp>('POST', `${apiConfig.host}${apiConfig.productUpdateEndpoint}`, body),
  remove: (id: number) =>
    requestJSON<PayResp>('POST', `${apiConfig.host}${apiConfig.productDeleteEndpoint}`, { id }),
  paywall: (id: number, onPaywall: boolean, sortIndex: number) =>
    requestJSON<PayResp>('POST', `${apiConfig.host}${apiConfig.productPaywallEndpoint}`, {
      id,
      on_paywall: onPaywall,
      sort_index: sortIndex,
    }),
  wall: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: PaywallItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.paywallListEndpoint}`,
    ),
  providers: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: PayProviderItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.payProvidersEndpoint}`,
    ),
  callbacks: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: StripeCallbackItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.stripeCallbackListEndpoint}`,
    ),
  checkout: (productId: number, provider = 'stripe') =>
    requestJSON<{ error_code: number; error_msg?: string; url?: string; session_id?: string; provider?: string; mock?: boolean }>(
      'POST',
      `${apiConfig.host}${apiConfig.payCheckoutEndpoint}`,
      { product_id: productId, provider },
    ),
  confirmMock: (sessionId: string) =>
    requestJSON<{ error_code: number; error_msg?: string; status?: string; kind?: number; product_name?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.payConfirmMockEndpoint}`,
      { session_id: sessionId },
    ),
  order: (sessionId: string) =>
    requestJSON<{ error_code: number; error_msg?: string; status?: string; kind?: number; product_name?: string }>(
      'GET',
      `${apiConfig.host}${apiConfig.payOrderEndpoint}?session_id=${encodeURIComponent(sessionId)}`,
    ),
}

export type SkillItem = {
  name: string
  title?: string
  description?: string
  has_skill_md?: boolean
  symlink_ok?: boolean
  grade?: string
  l0_pass?: number
  l0_total?: number
  l1_pass?: number
  l1_total?: number
  scored_at?: number
  mtime_ms?: number
  eval_ready?: boolean
  eval_rate?: number
  publish_ready?: boolean
}

export type SkillHint = {
  check_id: string
  severity: string
  title: string
  suggestion: string
  example?: string
  doc_anchor?: string
}

export type SkillValidateResult = {
  name: string
  grade: string
  l0_pass: number
  l0_total: number
  l1_pass: number
  l1_total: number
  checks?: { id: string; level: string; status: string; message: string }[]
  hints?: SkillHint[]
  raw_exit_code?: number
  scored_at?: number
}

export type SkillEvalCase = {
  query: string
  actual_hit?: boolean | null
  note?: string
}

export type SkillEvalView = {
  name: string
  tp?: SkillEvalCase[]
  tn?: SkillEvalCase[]
  updated_at?: number
  tp_count?: number
  tn_count?: number
  tp_marked?: number
  tn_marked?: number
  tp_correct?: number
  tn_correct?: number
  tp_hit_rate?: number
  tn_ok_rate?: number
  overall_rate?: number
  ready?: boolean
  publish_ready?: boolean
}

export type DeliveryStage = {
  name: string
  state: string
  reason?: string
}

export type DeliverySummary = {
  id: string
  rd_no: string
  title: string
  current_stage: string
  current_state: string
  next_action: string
  progress_done: number
  progress_total: number
  all_passed?: boolean
  summary?: string
  source_dir?: string
  cr_status?: string
}

export type DeliveryDetail = DeliverySummary & {
  stages?: DeliveryStage[]
  documents?: {
    requirement?: boolean
    tech_design?: boolean
    progress?: boolean
    workflow_env?: boolean
    index?: boolean
    cr_json?: boolean
  }
  feature_ids?: string[]
  progress_summary?: string
  progress_markdown?: string
  requirement_markdown?: string
  gate_raw?: string
  deploy_note?: string
  workflow?: string[]
}

export type DeliveryStats = {
  workflow?: string[]
  total: number
  all_passed: number
  stuck_by_stage: Record<string, number>
}

export type NovelEffect = { stat_id: string; op: 'add' | 'sub' | 'set'; value: number }
export type NovelCondition = { stat_id: string; op: 'gte' | 'lte' | 'eq'; value: number }
export type NovelChoice = {
  id: string
  text: string
  image_url?: string
  target_id: string
  effects: NovelEffect[]
  condition?: NovelCondition | null
}
export type NovelBranch = { condition: NovelCondition; then_id: string; else_id: string }
export type NovelNode = {
  id: string
  title: string
  body: string
  note?: string
  is_start: boolean
  is_ending: boolean
  ending_name: string
  chapter_id: string
  speaker_id: string
  image_url: string
  far_url: string
  fore_url: string
  portrait_l: string
  portrait_c: string
  portrait_r: string
  inherit_visual: boolean
  effects: NovelEffect[]
  branch?: NovelBranch | null
  jump_id: string
  call_id?: string
  end_call?: boolean
  force_save?: boolean
  return_title: boolean
  bgm: string
  stop_bgm: boolean
  sfx: string
  weather: string
  pause_ms: number
  flash: boolean
  flash_color?: string
  shake: boolean
  shake_level?: number
  unlock_cg: boolean
  unlock_bgm: boolean
  choices: NovelChoice[]
}
export type NovelSlot = {
  index: number
  node_id: string
  title: string
  stats: Record<string, number>
  seen: string[]
  saved_at: number
}
export type NovelPlayState = {
  carry: Record<string, number>
  seen: string[]
  slots: NovelSlot[]
}
export type NovelStoryPoint = { x: number; y: number }
export type NovelLayerFlag = { visible: boolean; locked: boolean }
export type NovelStoryTerrain =
  | { id: string; kind: string; shape: 'blob'; x: number; y: number; r: number }
  | { id: string; kind: 'river'; shape: 'path'; points: NovelStoryPoint[]; width: number }
export type NovelStoryStamp = {
  id: string
  kind: 'city' | 'peak' | 'tree' | 'monster' | 'mark'
  x: number
  y: number
  scale: number
  flip_x?: boolean
  locked?: boolean
  node_id?: string
}
export type NovelStoryMap = {
  width: number
  height: number
  grid: 'none' | 'square' | 'hex'
  layers: Record<'terrain' | 'stamps' | 'vectors' | 'labels' | 'strokes', NovelLayerFlag>
  terrain: NovelStoryTerrain[]
  stamps: NovelStoryStamp[]
  polylines: { id: string; points: NovelStoryPoint[]; color: string; width: number; dashed?: boolean; locked?: boolean }[]
  polygons: { id: string; points: NovelStoryPoint[]; fill: string; locked?: boolean }[]
  labels: { id: string; text: string; x: number; y: number; size: number; locked?: boolean }[]
  strokes: { id: string; points: NovelStoryPoint[]; color: string; width: number }[]
}
export type NovelDoc = {
  id: string
  title: string
  summary: string
  world: string
  tone: string
  characters: { id: string; name: string; role: string; bio: string }[]
  chapters: { id: string; title: string; order: number }[]
  stats: { id: string; name: string; initial: number; new_game?: boolean }[]
  nodes: NovelNode[]
  story_map?: NovelStoryMap | null
  play_state?: NovelPlayState
  updated_at?: number
  issues?: { kind: string; node_id?: string; message: string }[]
}
export type NovelSummary = {
  id: string
  title: string
  summary: string
  tone: string
  node_count: number
  endings: number
  is_demo?: boolean
}

export const novelAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: NovelSummary[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.novelListEndpoint}`,
    ),
  create: (title: string) =>
    requestJSON<{ error_code: number; error_msg?: string } & NovelDoc>(
      'POST',
      `${apiConfig.host}${apiConfig.novelCreateEndpoint}`,
      { title },
    ),
  detail: (id: string) =>
    requestJSON<{ error_code: number; error_msg?: string } & NovelDoc>(
      'GET',
      `${apiConfig.host}${apiConfig.novelDetailEndpoint}?id=${encodeURIComponent(id)}`,
    ),
  save: (novel: NovelDoc) =>
    requestJSON<{ error_code: number; error_msg?: string } & NovelDoc>(
      'POST',
      `${apiConfig.host}${apiConfig.novelSaveEndpoint}`,
      novel as unknown as Record<string, unknown>,
    ),
  remove: (id: string) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean }>(
      'POST',
      `${apiConfig.host}${apiConfig.novelDeleteEndpoint}`,
      { id, confirm: true },
    ),
  ensureDemo: (reset = false) =>
    requestJSON<{ error_code: number; error_msg?: string } & NovelDoc>(
      'POST',
      `${apiConfig.host}${apiConfig.novelEnsureDemoEndpoint}`,
      { reset },
    ),
  playstate: (id: string, play_state: NovelPlayState) =>
    requestJSON<{ error_code: number; error_msg?: string; play_state?: NovelPlayState }>(
      'POST',
      `${apiConfig.host}${apiConfig.novelPlayStateEndpoint}`,
      { id, play_state },
    ),
}

export const deliveryAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; workflow?: string[]; list?: DeliverySummary[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.deliveryListEndpoint}`,
    ),
  detail: (id: string, run = false) =>
    requestJSON<{ error_code: number; error_msg?: string } & DeliveryDetail>(
      'GET',
      `${apiConfig.host}${apiConfig.deliveryDetailEndpoint}?id=${encodeURIComponent(id)}${run ? '&run=1' : ''}`,
    ),
  stats: () =>
    requestJSON<{ error_code: number; error_msg?: string } & DeliveryStats>(
      'GET',
      `${apiConfig.host}${apiConfig.deliveryStatsEndpoint}`,
    ),
  gateRun: (id: string) =>
    requestJSON<{ error_code: number; error_msg?: string } & DeliveryDetail>(
      'POST',
      `${apiConfig.host}${apiConfig.deliveryGateRunEndpoint}`,
      { id },
    ),
}

export const skillAPI = {
  list: (q?: string) =>
    requestJSON<{ error_code: number; error_msg?: string; skills?: SkillItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.skillListEndpoint}${q ? `?q=${encodeURIComponent(q)}` : ''}`,
    ),
  detail: (name: string) =>
    requestJSON<
      {
        error_code: number
        error_msg?: string
        content?: string
        checks?: SkillValidateResult['checks']
        hints?: SkillHint[]
      } & SkillItem
    >('GET', `${apiConfig.host}${apiConfig.skillDetailEndpoint}?name=${encodeURIComponent(name)}`),
  create: (body: { name: string; title: string; description: string; force_weak_description?: boolean }) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean; skill?: SkillItem }>(
      'POST',
      `${apiConfig.host}${apiConfig.skillCreateEndpoint}`,
      body,
    ),
  remove: (name: string) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean }>(
      'POST',
      `${apiConfig.host}${apiConfig.skillDeleteEndpoint}`,
      { name, confirm: true },
    ),
  validate: (name: string) =>
    requestJSON<{ error_code: number; error_msg?: string; results?: SkillValidateResult[] }>(
      'POST',
      `${apiConfig.host}${apiConfig.skillValidateEndpoint}`,
      { name },
    ),
  applyHint: (name: string, checkId: string) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      success?: boolean
      message?: string
      content?: string
      diff?: string
      check_id?: string
    }>('POST', `${apiConfig.host}${apiConfig.skillApplyHintEndpoint}`, { name, check_id: checkId }),
  getEval: (name: string) =>
    requestJSON<{ error_code: number; error_msg?: string } & SkillEvalView>(
      'GET',
      `${apiConfig.host}${apiConfig.skillEvalEndpoint}?name=${encodeURIComponent(name)}`,
    ),
  saveEval: (body: { name: string; tp: SkillEvalCase[]; tn: SkillEvalCase[] }) =>
    requestJSON<{ error_code: number; error_msg?: string } & SkillEvalView>(
      'POST',
      `${apiConfig.host}${apiConfig.skillEvalSaveEndpoint}`,
      body,
    ),
  seedEval: (name: string) =>
    requestJSON<{ error_code: number; error_msg?: string } & SkillEvalView>(
      'POST',
      `${apiConfig.host}${apiConfig.skillEvalSeedEndpoint}`,
      { name },
    ),
}

export type FormulaRelation = {
  nodes?: { id: string; label: string }[]
  edges?: { from: string; to: string; relation: string }[]
  output?: string
  footnote?: string
}

export type FormulaItem = {
  id: number
  title: string
  expression: string
  note?: string
  output_var?: string
  visibility?: string
  relation?: FormulaRelation
  var_count?: number
  edge_count?: number
  is_owner?: boolean
  updated_at?: number
  created_at?: number
}

export type FormulaUpsertBody = {
  id?: number
  title: string
  expression: string
  note?: string
  output_var?: string
  visibility?: 'private' | 'public'
}

export const formulaAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: FormulaItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.formulaListEndpoint}`,
    ),
  detail: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string } & FormulaItem>(
      'GET',
      `${apiConfig.host}${apiConfig.formulaDetailEndpoint}?id=${id}`,
    ),
  create: (body: FormulaUpsertBody) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean; formula?: FormulaItem }>(
      'POST',
      `${apiConfig.host}${apiConfig.formulaCreateEndpoint}`,
      body,
    ),
  update: (body: FormulaUpsertBody) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean; formula?: FormulaItem }>(
      'POST',
      `${apiConfig.host}${apiConfig.formulaUpdateEndpoint}`,
      body,
    ),
  remove: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean }>(
      'POST',
      `${apiConfig.host}${apiConfig.formulaDeleteEndpoint}`,
      { id },
    ),
  preview: (body: { expression: string; output_var?: string }) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      expression?: string
      output_var?: string
      relation?: FormulaRelation
    }>('POST', `${apiConfig.host}${apiConfig.formulaPreviewEndpoint}`, body),
}

export type DramaStageAgg = { stage: string; label: string; status: string }

export type DramaShot = {
  id: number
  shot_no: number
  duration_sec: number
  prompt: string
  ref_asset_ids?: number[]
  provider: string
  status: string
  result_url?: string
  attempts?: number
  error_msg?: string
}

export type DramaEpisode = {
  id: number
  ep_no: number
  title: string
  script_text: string
  status: string
  shots?: DramaShot[]
}

export type DramaAsset = {
  id: number
  kind: string
  name: string
  file_url: string
  meta?: string
}

export type DramaJob = {
  id: number
  shot_id?: number
  kind: string
  provider: string
  status: string
  attempts?: number
  cost_estimate?: number
  error_msg?: string
  started_at?: number
  finished_at?: number
}

export type DramaProjectSummary = {
  id: number
  title: string
  genre: string
  episode_count: number
  stage: string
  stage_label: string
  cost_estimate: number
  queue_paused: boolean
  updated_at: number
}

export type DramaProject = {
  id: number
  title: string
  genre: string
  episode_count: number
  seconds_per_ep: number
  stage: string
  queue_paused: boolean
  checklist?: Record<string, boolean>
  cost_estimate: number
  outline?: string
  provider_mock?: boolean
  default_video_provider?: string
  episodes?: DramaEpisode[]
  assets?: DramaAsset[]
  jobs?: DramaJob[]
  stage_bar?: DramaStageAgg[]
  recent_jobs?: DramaJob[]
  created_at?: number
  updated_at?: number
}

type DramaCommon = { error_code: number; error_msg?: string }

export const dramaAPI = {
  list: () =>
    requestJSON<DramaCommon & { list?: DramaProjectSummary[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.dramaProjectListEndpoint}`,
    ),
  create: (body: { title: string; genre?: string; episode_count?: number; seconds_per_ep?: number }) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaProjectCreateEndpoint}`, body),
  detail: (id: number) =>
    requestJSON<DramaCommon & DramaProject>(
      'GET',
      `${apiConfig.host}${apiConfig.dramaProjectDetailEndpoint}?id=${id}`,
    ),
  advance: (id: number) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaProjectAdvanceEndpoint}`, {
      id,
    }),
  pauseQueue: (id: number) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaQueuePauseEndpoint}`, { id }),
  resumeQueue: (id: number) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaQueueResumeEndpoint}`, { id }),
  generateScript: (id: number) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaScriptGenerateEndpoint}`, {
      id,
    }),
  saveScript: (body: { id: number; outline?: string; episodes?: DramaEpisode[] }) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaScriptSaveEndpoint}`, body),
  upsertAsset: (body: {
    project_id: number
    id?: number
    kind?: string
    name: string
    file_url?: string
    meta?: string
  }) => requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaAssetUpsertEndpoint}`, body),
  storyboard: (body: { project_id: number; episode_id?: number }) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaStoryboardEndpoint}`, body),
  shotAction: (body: {
    project_id: number
    shot_id: number
    action: 'enqueue' | 'retry' | 'cancel' | 'skip' | 'change_provider'
    provider?: string
  }) => requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaShotActionEndpoint}`, body),
  compose: (id: number) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaComposeEndpoint}`, { id }),
  submitQA: (body: { id: number; checklist: Record<string, boolean>; mark_ready?: boolean }) =>
    requestJSON<DramaCommon & DramaProject>('POST', `${apiConfig.host}${apiConfig.dramaQASubmitEndpoint}`, body),
  getProviderConfig: () =>
    requestJSON<
      DramaCommon & { mock_mode?: boolean; unit_cost_video?: number; providers?: string[] }
    >('GET', `${apiConfig.host}${apiConfig.dramaProviderConfigEndpoint}`),
  setProviderConfig: (body: { mock_mode?: boolean; unit_cost_video?: number }) =>
    requestJSON<
      DramaCommon & { mock_mode?: boolean; unit_cost_video?: number; providers?: string[] }
    >('POST', `${apiConfig.host}${apiConfig.dramaProviderConfigEndpoint}`, body),
}

export type ImapCommon = {
  error_code: number
  error_msg: string
  request_id?: number
}

export type ImapPlayer = {
  id: string
  nickname: string
  place_id: string
  color: string
}

export type ImapGroundItem = {
  id: string
  item_key: string
  place_id: string
}

export type ImapRoomResp = ImapCommon & {
  room_code?: string
  player_id?: string
  host_id?: string
  players?: ImapPlayer[]
  defeated_enemies?: string[]
  quest_step?: number
  ground_items?: ImapGroundItem[]
}

export type ImapRouteResp = ImapCommon & {
  points?: { lat: number; lng: number }[]
  distance_m?: number
  duration_s?: number
}

export const imapAPI = {
  roomCreate: (nickname: string, mapId?: string) =>
    requestJSON<ImapRoomResp>('POST', `${apiConfig.host}${apiConfig.imapRoomCreateEndpoint}`, {
      nickname,
      map_id: mapId || 'demo-valley',
    }),
  roomJoin: (roomCode: string, nickname: string) =>
    requestJSON<ImapRoomResp>('POST', `${apiConfig.host}${apiConfig.imapRoomJoinEndpoint}`, {
      room_code: roomCode,
      nickname,
    }),
  roomState: (roomCode: string, playerId: string) =>
    requestJSON<ImapRoomResp>(
      'GET',
      `${apiConfig.host}${apiConfig.imapRoomStateEndpoint}?room_code=${encodeURIComponent(roomCode)}&player_id=${encodeURIComponent(playerId)}`,
    ),
  roomLeave: (roomCode: string, playerId: string) =>
    requestJSON<ImapCommon>('POST', `${apiConfig.host}${apiConfig.imapRoomLeaveEndpoint}`, {
      room_code: roomCode,
      player_id: playerId,
    }),
  roomSync: (body: {
    room_code: string
    player_id: string
    place_id: string
    defeated_enemies?: string[]
    ground_taken?: string[]
    quest_step?: number
  }) => requestJSON<ImapRoomResp>('POST', `${apiConfig.host}${apiConfig.imapRoomSyncEndpoint}`, body),
  route: (fromLng: number, fromLat: number, toLng: number, toLat: number, mode: 'foot' | 'car' = 'foot') =>
    requestJSON<ImapRouteResp>(
      'GET',
      `${apiConfig.host}${apiConfig.imapRouteEndpoint}?from_lng=${encodeURIComponent(fromLng)}&from_lat=${encodeURIComponent(fromLat)}&to_lng=${encodeURIComponent(toLng)}&to_lat=${encodeURIComponent(toLat)}&mode=${encodeURIComponent(mode)}`,
    ),
}

export type DataCollectRecord = {
  id: number
  category: string
  kind: string
  source: string
  occurred_at: string
  payload: Record<string, unknown>
}

export type DataCollectPage = {
  error_code: number
  error_msg: string
  category: string
  product_type: string
  records: DataCollectRecord[]
  summary: {
    count: number
    revenue_sum: number
    avg_roi?: number | null
    avg_ltv?: number | null
    avg_arpu?: number | null
    market?: Record<string, unknown> | null
    buy_sum: number
    sell_sum: number
    platforms: number
    prices: Record<string, { count: number; min: number; max: number; avg: number }>
  }
  schedule: { mode: string; product_type: string; next_run_at?: string }
  run?: { ran_at: string; ok: boolean; added: number; updated: number; dropped: number; message: string } | null
  sources?: { title: string; url: string }[]
  types: string[]
}

export const dataCollectAPI = {
  page: (category: string, type?: string) =>
    requestJSON<DataCollectPage>(
      'GET',
      `${apiConfig.host}${apiConfig.dataCollectRecordsEndpoint}?category=${encodeURIComponent(category)}${type ? `&type=${encodeURIComponent(type)}` : ''}`,
    ),
  create: (body: { category: string; occurred_at: string; payload: Record<string, unknown> }) =>
    requestJSON<{ error_code: number; error_msg: string }>('POST', `${apiConfig.host}${apiConfig.dataCollectRecordEndpoint}`, body),
  update: (id: number, body: { occurred_at: string; payload: Record<string, unknown> }) =>
    requestJSON<{ error_code: number; error_msg: string }>(
      'PATCH',
      `${apiConfig.host}${apiConfig.dataCollectRecordEndpoint}/${id}`,
      body,
    ),
  remove: (id: number) =>
    requestJSON<{ error_code: number; error_msg: string }>(
      'DELETE',
      `${apiConfig.host}${apiConfig.dataCollectRecordEndpoint}/${id}`,
    ),
  run: (category: string, type?: string) =>
    requestJSON<{ error_code: number; error_msg: string; added: number; updated: number; dropped: number; message: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.dataCollectRunEndpoint}`,
      { category, type: type || '' },
    ),
  schedule: (category: string, mode: string, type?: string) =>
    requestJSON<{ error_code: number; error_msg: string }>('PUT', `${apiConfig.host}${apiConfig.dataCollectScheduleEndpoint}`, {
      category,
      mode,
      type: type || '',
    }),
}

export type TechInfoItem = {
  id: number
  title: string
  category: string
  side: string
  source_name: string
  source_url: string
  fetched_at: string
  application: string
  principle: string
  metrics: string
  limits: string
  summary_status: string
}

export type TechInfoPage = {
  error_code: number
  error_msg: string
  category: string
  items: TechInfoItem[]
  schedule: { mode: string; next_run_at?: string }
  run?: { ran_at: string; ok: boolean; added: number; skipped: number; message: string } | null
}

export const techInfoAPI = {
  list: (category: string) =>
    requestJSON<TechInfoPage>(
      'GET',
      `${apiConfig.host}${apiConfig.techInfoListEndpoint}?category=${encodeURIComponent(category)}`,
    ),
  run: (category?: string) =>
    requestJSON<{ error_code: number; error_msg: string; category: string; added: number; skipped: number; message: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.techInfoRunEndpoint}`,
      { category: category || '' },
    ),
  schedule: (category: string, mode: string) =>
    requestJSON<{ error_code: number; error_msg: string }>('PUT', `${apiConfig.host}${apiConfig.techInfoScheduleEndpoint}`, {
      category,
      mode,
    }),
  pending: (limit = 20) =>
    requestJSON<{ error_code: number; error_msg: string; items: TechInfoItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.techInfoPendingEndpoint}?limit=${encodeURIComponent(String(limit))}`,
    ),
  setSummary: (
    id: number,
    body: { application: string; principle: string; metrics: string; limits: string },
  ) =>
    requestJSON<{ error_code: number; error_msg: string }>(
      'PATCH',
      `${apiConfig.host}${apiConfig.techInfoSummaryEndpoint}/${id}/summary`,
      body,
    ),
}

export type StoryJokeItem = {
  id: number
  title: string
  category: string
  content: string
  source_name: string
  source_url: string
  fetched_at: string
}

export type StoryJokesPage = {
  error_code: number
  error_msg: string
  category: string
  items: StoryJokeItem[]
  schedule: { mode: string; next_run_at?: string }
  run?: { ran_at: string; ok: boolean; added: number; skipped: number; message: string } | null
  stats: { count: number; chars: number }
}

export const storyJokesAPI = {
  list: (category: string) =>
    requestJSON<StoryJokesPage>(
      'GET',
      `${apiConfig.host}${apiConfig.storyJokesListEndpoint}?category=${encodeURIComponent(category)}`,
    ),
  run: (category?: string) =>
    requestJSON<{ error_code: number; error_msg: string; category: string; added: number; skipped: number; message: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.storyJokesRunEndpoint}`,
      { category: category || '' },
    ),
  schedule: (category: string, mode: string) =>
    requestJSON<{ error_code: number; error_msg: string }>('PUT', `${apiConfig.host}${apiConfig.storyJokesScheduleEndpoint}`, {
      category,
      mode,
    }),
}

export type CodeLayerExternal = { import: string; kind: string; violation: boolean }
export type CodeLayerNode = {
  id: string
  name: string
  layer: string
  out_count: number
  in_count: number
  violation_count: number
  externals: CodeLayerExternal[]
}
export type CodeLayerEdge = {
  from: string
  to: string
  relation: 'allow' | 'same' | 'violation' | string
  cycle: boolean
  file_count: number
  files: string[]
}
export type CodeLayerScan = {
  error_code: number
  error_msg?: string
  lang: string
  project: string
  layers: { id: string; title: string; nodes: CodeLayerNode[] }[]
  edges: CodeLayerEdge[]
  summaries: { from_layer: string; to_layer: string; count: number }[]
  failures: { path: string; reason: string }[]
}

export const codeLayerAPI = {
  scan: (lang: 'go' | 'ts', project?: string) => {
    const q = new URLSearchParams({ lang })
    if (lang === 'ts' && project) q.set('project', project)
    return requestJSON<CodeLayerScan>('GET', `${apiConfig.host}${apiConfig.codeLayerScanEndpoint}?${q.toString()}`)
  },
}

export type BlogPost = {
  id: number
  slug?: string
  title: string
  subtitle?: string
  cover_url?: string
  content_json?: string
  status: 'draft' | 'published' | string
  published_at?: number
  word_count?: number
  read_minutes?: number
  pv?: number
  is_author?: boolean
  updated_at?: number
  created_at?: number
}

export type BlogRevision = {
  id: number
  revision_no: number
  title: string
  created_at: number
}

export type BlogReadingItem = {
  post_id: number
  title: string
  cover_url?: string
  progress_pct: number
  last_read_at: number
  status: string
}

export type BlogStats = {
  post_id: number
  pv: number
  uv_today: number
  uv_7d: number
  uv_30d: number
}

export type BlogSaveBody = {
  id?: number
  title: string
  subtitle?: string
  cover_url?: string
  content_json: string
}

export const blogAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; list?: BlogPost[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.blogListEndpoint}`,
    ),
  detail: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string } & BlogPost>(
      'GET',
      `${apiConfig.host}${apiConfig.blogDetailEndpoint}?id=${id}`,
    ),
  save: (body: BlogSaveBody) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean; post?: BlogPost }>(
      'POST',
      `${apiConfig.host}${apiConfig.blogSaveEndpoint}`,
      body,
    ),
  publish: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean; post?: BlogPost }>(
      'POST',
      `${apiConfig.host}${apiConfig.blogPublishEndpoint}`,
      { id },
    ),
  unpublish: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean; post?: BlogPost }>(
      'POST',
      `${apiConfig.host}${apiConfig.blogUnpublishEndpoint}`,
      { id },
    ),
  remove: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean }>(
      'POST',
      `${apiConfig.host}${apiConfig.blogDeleteEndpoint}`,
      { id },
    ),
  revisions: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; list?: BlogRevision[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.blogRevisionsEndpoint}?id=${id}`,
    ),
  restore: (id: number, revision_id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean; post?: BlogPost }>(
      'POST',
      `${apiConfig.host}${apiConfig.blogRestoreEndpoint}`,
      { id, revision_id },
    ),
  view: (post_id: number, device_key: string) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean }>(
      'POST',
      `${apiConfig.host}${apiConfig.blogViewEndpoint}`,
      { post_id, device_key },
    ),
  readingList: (device_key: string) =>
    requestJSON<{ error_code: number; error_msg?: string; list?: BlogReadingItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.blogReadingHistoryEndpoint}?device_key=${encodeURIComponent(device_key)}`,
    ),
  readingUpsert: (post_id: number, progress_pct: number, device_key: string) =>
    requestJSON<{ error_code: number; error_msg?: string; success?: boolean }>(
      'POST',
      `${apiConfig.host}${apiConfig.blogReadingHistoryEndpoint}`,
      { post_id, progress_pct, device_key },
    ),
  stats: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string } & BlogStats>(
      'GET',
      `${apiConfig.host}${apiConfig.blogStatsEndpoint}?id=${id}`,
    ),
}

export type ContractItem = {
  id: number
  title: string
  counterparty: string
  due_date: string
  status: string
  tags: string
  note: string
  days_left: number
  created_at: string
  updated_at: string
}

export type ContractWorkspace = {
  id: string
  name: string
  count: number
  free_limit: number
  is_pro: boolean
  locked: boolean
}

export type ContractListPage = {
  error_code: number
  error_msg?: string
  workspace: ContractWorkspace
  items: ContractItem[]
  reminders: ContractItem[]
}

export const contractAPI = {
  list: (remindDays = 30) =>
    requestJSON<ContractListPage>(
      'GET',
      `${apiConfig.host}${apiConfig.contractListEndpoint}?remind_days=${remindDays}`,
    ),
  create: (body: {
    title: string
    counterparty: string
    due_date: string
    status?: string
    tags?: string
    note?: string
  }) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: ContractItem }>(
      'POST',
      `${apiConfig.host}${apiConfig.contractCreateEndpoint}`,
      body,
    ),
  update: (
    id: number,
    body: {
      title: string
      counterparty: string
      due_date: string
      status?: string
      tags?: string
      note?: string
    },
  ) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: ContractItem }>(
      'PATCH',
      `${apiConfig.host}${apiConfig.contractItemEndpoint}/${id}`,
      body,
    ),
  remove: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'DELETE',
      `${apiConfig.host}${apiConfig.contractItemEndpoint}/${id}`,
    ),
  exportCSV: () =>
    requestJSON<{ error_code: number; error_msg?: string; csv?: string }>(
      'GET',
      `${apiConfig.host}${apiConfig.contractExportEndpoint}`,
    ),
  importCSV: (csv: string) =>
    requestJSON<{ error_code: number; error_msg?: string; added?: number; skipped?: number }>(
      'POST',
      `${apiConfig.host}${apiConfig.contractImportEndpoint}`,
      { csv },
    ),
  setPro: (is_pro: boolean) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.contractSetProEndpoint}`,
      { is_pro },
    ),
}

export type ClipItem = {
  id: number
  url: string
  title: string
  content: string
  created_at: string
}

export type ClipperListPage = {
  error_code: number
  error_msg?: string
  count: number
  free_limit: number
  is_pro: boolean
  locked: boolean
  items: ClipItem[]
}

export const clipperAPI = {
  list: () =>
    requestJSON<ClipperListPage>('GET', `${apiConfig.host}${apiConfig.clipperListEndpoint}`),
  create: (body: { url?: string; title?: string; content?: string }) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: ClipItem }>(
      'POST',
      `${apiConfig.host}${apiConfig.clipperCreateEndpoint}`,
      body,
    ),
  remove: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'DELETE',
      `${apiConfig.host}${apiConfig.clipperItemEndpoint}/${id}`,
    ),
  setPro: (is_pro: boolean) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.clipperSetProEndpoint}`,
      { is_pro },
    ),
}

export type DevtoolUsage = {
  api_key: string
  usage_date: string
  usage_count: number
  daily_quota: number
  remaining: number
}

export const devtoolAPI = {
  usage: () =>
    requestJSON<{ error_code: number; error_msg?: string } & DevtoolUsage>(
      'GET',
      `${apiConfig.host}${apiConfig.devtoolUsageEndpoint}`,
    ),
  ensureKey: () =>
    requestJSON<{ error_code: number; error_msg?: string } & DevtoolUsage>(
      'POST',
      `${apiConfig.host}${apiConfig.devtoolKeyEndpoint}`,
      {},
    ),
  convert: (markdown: string, api_key?: string) =>
    requestJSON<{ error_code: number; error_msg?: string; html?: string; usage?: DevtoolUsage }>(
      'POST',
      `${apiConfig.host}${apiConfig.devtoolConvertEndpoint}`,
      { markdown, api_key },
    ),
}

export type TemplateItem = {
  id: string
  title: string
  description: string
  tier: string
  unlocked: boolean
}

export const templatesAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; has_pack: boolean; items: TemplateItem[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.templatesListEndpoint}`,
    ),
  detail: (id: string) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: TemplateItem; preview?: string }>(
      'GET',
      `${apiConfig.host}${apiConfig.templatesDetailEndpoint}/${id}`,
    ),
  unlock: (id: string, full_pack = false) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.templatesUnlockEndpoint}`,
      { id, full_pack },
    ),
  download: (id: string) =>
    requestJSON<{ error_code: number; error_msg?: string; filename?: string; content?: string }>(
      'GET',
      `${apiConfig.host}${apiConfig.templatesDownloadEndpoint}/${id}`,
    ),
}

export type BrainNote = {
  id: number
  title: string
  body: string
  tags: string[]
  share_token?: string
  created_at: string
  updated_at: string
}

export const secondBrainAPI = {
  list: (q = '', tag = '') =>
    requestJSON<{ error_code: number; error_msg?: string; credits: number; items: BrainNote[] }>(
      'GET',
      `${apiConfig.host}${apiConfig.secondBrainListEndpoint}?q=${encodeURIComponent(q)}&tag=${encodeURIComponent(tag)}`,
    ),
  create: (body: { title: string; body: string; tags?: string[] }) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: BrainNote }>(
      'POST',
      `${apiConfig.host}${apiConfig.secondBrainCreateEndpoint}`,
      body,
    ),
  patch: (id: number, body: { title: string; body: string; tags?: string[] }) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: BrainNote }>(
      'PATCH',
      `${apiConfig.host}${apiConfig.secondBrainItemEndpoint}/${id}`,
      body,
    ),
  remove: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'DELETE',
      `${apiConfig.host}${apiConfig.secondBrainItemEndpoint}/${id}`,
    ),
  share: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: BrainNote }>(
      'POST',
      `${apiConfig.host}${apiConfig.secondBrainShareEndpoint}/${id}`,
      {},
    ),
  getShare: (token: string) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: BrainNote }>(
      'GET',
      `${apiConfig.host}${apiConfig.secondBrainShareEndpoint}/${token}`,
    ),
}

export type NewsletterArticle = {
  id: number
  title: string
  body: string
  excerpt: string
  topic: string
  status: string
  paid: boolean
  paywalled: boolean
  created_at: string
  updated_at: string
  published_at?: string
}

export const newsletterAPI = {
  list: (author = false, topic = '') =>
    requestJSON<{
      error_code: number
      error_msg?: string
      items: NewsletterArticle[]
      subscriber_count: number
      topics: string[]
    }>(
      'GET',
      `${apiConfig.host}${apiConfig.newsletterListEndpoint}?author=${author ? '1' : '0'}&topic=${encodeURIComponent(topic)}`,
    ),
  detail: (id: number, author = false) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: NewsletterArticle }>(
      'GET',
      `${apiConfig.host}${apiConfig.newsletterDetailEndpoint}?id=${id}&author=${author ? '1' : '0'}`,
    ),
  save: (body: {
    id?: number
    title: string
    body: string
    excerpt?: string
    topic?: string
    paid?: boolean
  }) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: NewsletterArticle }>(
      'POST',
      `${apiConfig.host}${apiConfig.newsletterSaveEndpoint}`,
      body,
    ),
  publish: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: NewsletterArticle }>(
      'POST',
      `${apiConfig.host}${apiConfig.newsletterPublishEndpoint}`,
      { id },
    ),
  subscribe: (email: string) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.newsletterSubscribeEndpoint}`,
      { email },
    ),
  rssURL: () => `${apiConfig.host}${apiConfig.newsletterRssEndpoint}`,
}

export type AIResumeHistoryItem = {
  id: number
  name: string
  target_role: string
  experience: string
  skills: string
  result: string
  created_at: string
}

export const aiResumeAPI = {
  workspace: () =>
    requestJSON<{
      error_code: number
      error_msg?: string
      credits: number
      is_pro: boolean
      history: AIResumeHistoryItem[]
    }>('GET', `${apiConfig.host}${apiConfig.aiResumeWorkspaceEndpoint}`),
  rewrite: (body: { name: string; target_role: string; experience?: string; skills?: string }) =>
    requestJSON<{
      error_code: number
      error_msg?: string
      item?: AIResumeHistoryItem
      credits: number
      mode: string
    }>('POST', `${apiConfig.host}${apiConfig.aiResumeRewriteEndpoint}`, body),
  setPro: (is_pro: boolean) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.aiResumeSetProEndpoint}`,
      { is_pro },
    ),
  buyCredits: (n = 5) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.aiResumeBuyCreditsEndpoint}`,
      { n },
    ),
}

export type CourseCard = {
  id: string
  title: string
  summary: string
  price: number
  early_bird: number
  early_bird_end: string
  display_price: number
  is_early_bird: boolean
  lesson_count: number
  done_count: number
}

export type CourseLesson = {
  id: string
  title: string
  content: string
  order: number
  done: boolean
}

export type CourseDetail = CourseCard & {
  lessons: CourseLesson[]
  is_pro: boolean
  error_code?: number
  error_msg?: string
}

export const coursesAPI = {
  list: () =>
    requestJSON<{ error_code: number; error_msg?: string; items: CourseCard[]; is_pro: boolean }>(
      'GET',
      `${apiConfig.host}${apiConfig.coursesListEndpoint}`,
    ),
  detail: (id: string) =>
    requestJSON<CourseDetail & { error_code: number; error_msg?: string }>(
      'GET',
      `${apiConfig.host}${apiConfig.coursesDetailEndpoint}/${id}`,
    ),
  markLesson: (course_id: string, lesson_id: string, done: boolean) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.coursesMarkLessonEndpoint}`,
      { course_id, lesson_id, done },
    ),
  setPro: (is_pro: boolean) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.coursesSetProEndpoint}`,
      { is_pro },
    ),
}

export type IntelRule = {
  id: number
  keyword: string
  enabled: boolean
  created_at: string
}

export type IntelItem = {
  id: number
  title: string
  summary: string
  source_url: string
  keyword: string
  fetched_at: string
}

export const intelAPI = {
  list: () =>
    requestJSON<{
      error_code: number
      error_msg?: string
      items: IntelItem[]
      rules: IntelRule[]
      is_pro: boolean
      today_new: number
      free_daily_limit: number
      locked: boolean
    }>('GET', `${apiConfig.host}${apiConfig.intelListEndpoint}`),
  createRule: (keyword: string) =>
    requestJSON<{ error_code: number; error_msg?: string; item?: IntelRule }>(
      'POST',
      `${apiConfig.host}${apiConfig.intelRulesEndpoint}`,
      { keyword },
    ),
  updateRule: (id: number, body: { keyword?: string; enabled: boolean }) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'PATCH',
      `${apiConfig.host}${apiConfig.intelRulesEndpoint}/${id}`,
      body,
    ),
  deleteRule: (id: number) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'DELETE',
      `${apiConfig.host}${apiConfig.intelRulesEndpoint}/${id}`,
    ),
  run: () =>
    requestJSON<{ error_code: number; error_msg?: string; added: number; message: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.intelRunEndpoint}`,
      {},
    ),
  setPro: (is_pro: boolean) =>
    requestJSON<{ error_code: number; error_msg?: string }>(
      'POST',
      `${apiConfig.host}${apiConfig.intelSetProEndpoint}`,
      { is_pro },
    ),
}
