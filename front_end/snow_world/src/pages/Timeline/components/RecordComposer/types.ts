import type { MediaItem } from '../../../../config/api'

export type RecordType = 1 | 2 | 3 | 8

export const RECORD_TYPE_LABELS: Record<RecordType, string> = {
  1: '图文',
  2: '视频',
  8: '音频',
  3: '纯文',
}

export const RECORD_TYPE_HINTS: Record<RecordType, string> = {
  1: '最多9张图片，自动识别拍摄信息',
  2: '1个视频，记录宝宝精彩瞬间',
  8: '1段音频，记录宝宝的声音',
  3: '纯文字记录，写下此刻心情',
}

export const RECORD_TYPE_TABS: RecordType[] = [1, 2, 8, 3]

export type RecordComposerProps = {
  babyId: number
  publisherUserId: number
  onClose: () => void
  onCreated: () => void
  existingTags?: string[]
  editRecord?: {
    id: number
    type: number
    content?: string
    publish_at?: number
    location?: string
    location_lat?: number
    location_lng?: number
    mood?: string
    weather?: string
    tags?: string[]
  }
  editMedia?: MediaItem[]
}

export type ToastState = {
  type: 'ok' | 'err'
  msg: string
}