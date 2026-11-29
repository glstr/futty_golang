import imageCompression from 'browser-image-compression'

export const EXIF_TAGS = [
  'DateTimeOriginal',
  'CreateDate',
  'DateTimeDigitized',
  'ModifyDate',
  'DateTime',
  'GPSLatitude',
  'GPSLatitudeRef',
  'GPSLongitude',
  'GPSLongitudeRef',
  'latitude',
  'longitude',
  'Make',
  'Model',
  'LensModel',
  'FNumber',
  'ExposureTime',
  'ISO',
  'ISOSpeedRatings',
] as const

export type MediaType = 1 | 2 | 3

export const AUDIO_MAX_BYTES = 50 * 1024 * 1024
export const AUDIO_MAX_SECONDS = 600

export type ExifSuggestion = {
  publishAtMs?: number
  locationLat?: number
  locationLng?: number
  rawExifJSON?: string
}

export type ProcessedImage = {
  kind: 'image'
  ok: boolean
  originalFile: File
  compressedBlob: Blob
  compressedName: string
  mime: string
  sizeBytes: number
  widthPx: number
  heightPx: number
  sha256: string
  exif: ExifSuggestion
  storageContainer: string
  storageKey: string
}

export type ProcessedVideo = {
  kind: 'video'
  ok: boolean
  originalFile: File
  file: File
  mime: string
  sizeBytes: number
  widthPx: number
  heightPx: number
  durationSeconds: number
  sha256: string
  exif: ExifSuggestion
  storageContainer: string
  storageKey: string
}

export type ProcessedAudio = {
  kind: 'audio'
  ok: boolean
  originalFile: File
  file: File
  mime: string
  sizeBytes: number
  durationSeconds: number
  sha256: string
  exif: ExifSuggestion
  storageContainer: string
  storageKey: string
}

export type UploadedMedia = {
  mediaType: MediaType
  storageKey: string
  sha256: string
  sizeBytes: number
  widthPx: number
  heightPx: number
  durationSeconds: number
  mime: string
  exifJSON: string
  sortIndex: number
}

function fileExtLower(name: string): string {
  const i = name.lastIndexOf('.')
  return i >= 0 ? name.slice(i + 1).toLowerCase() : ''
}

function inferImageMime(file: File): string {
  if (file.type && file.type.startsWith('image/')) return file.type
  const ext = fileExtLower(file.name)
  if (ext === 'jpg' || ext === 'jpeg') return 'image/jpeg'
  if (ext === 'png') return 'image/png'
  if (ext === 'webp') return 'image/webp'
  if (ext === 'gif') return 'image/gif'
  if (ext === 'heic' || ext === 'heif') return 'image/heic'
  return 'application/octet-stream'
}

function inferVideoMime(file: File): string {
  if (file.type && file.type.startsWith('video/')) return file.type
  const ext = fileExtLower(file.name)
  if (ext === 'mp4') return 'video/mp4'
  if (ext === 'mov') return 'video/quicktime'
  if (ext === 'm4v') return 'video/x-m4v'
  return 'application/octet-stream'
}

function inferAudioMime(file: File): string {
  if (file.type && file.type.startsWith('audio/')) return file.type
  const ext = fileExtLower(file.name)
  if (ext === 'mp3') return 'audio/mpeg'
  if (ext === 'm4a' || ext === 'aac') return 'audio/mp4'
  if (ext === 'wav') return 'audio/wav'
  if (ext === 'ogg' || ext === 'oga') return 'audio/ogg'
  if (ext === 'webm') return 'audio/webm'
  if (ext === 'flac') return 'audio/flac'
  if (ext === 'amr') return 'audio/amr'
  return 'application/octet-stream'
}

export function isAllowedAudioFile(file: File): boolean {
  const mime = inferAudioMime(file)
  if (mime.startsWith('audio/')) return true
  const ext = fileExtLower(file.name)
  return ['mp3', 'm4a', 'aac', 'wav', 'ogg', 'oga', 'webm', 'flac', 'amr'].includes(ext)
}

/* Pure-JS SHA-256 – works in any browsing context (HTTP / HTTPS / localhost) */
function sha256Pure(buf: ArrayBuffer): string {
  const K = new Uint32Array([
    0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,
    0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,
    0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,
    0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,
    0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,
    0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,
    0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,
    0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2,
  ])
  const msg = new Uint8Array(buf)
  const mlBits = msg.length * 8
  const padBits = (512 - ((mlBits + 65) % 512)) % 512
  const totalLen = (mlBits + 1 + padBits + 64) / 8
  const padded = new Uint8Array(totalLen)
  padded.set(msg)
  padded[msg.length] = 0x80
  const dv = new DataView(padded.buffer)
  // store 64-bit big-endian length: upper 32 bits (always 0 for <4GB), lower 32 bits
  dv.setUint32(totalLen - 8, 0, false)
  dv.setUint32(totalLen - 4, mlBits, false)

  const H = new Uint32Array([0x6a09e667,0xbb67ae85,0x3c6ef372,0xa54ff53a,0x510e527f,0x9b05688c,0x1f83d9ab,0x5be0cd19])
  const w = new Uint32Array(64)
  for (let off = 0; off < padded.length; off += 64) {
    for (let i = 0; i < 16; i++) w[i] = dv.getUint32(off + i * 4, false)
    for (let i = 16; i < 64; i++) {
      const s0 = (rotr(w[i-15],7)^rotr(w[i-15],18)^(w[i-15]>>>3))
      const s1 = (rotr(w[i-2],17)^rotr(w[i-2],19)^(w[i-2]>>>10))
      w[i] = (w[i-16]+s0+w[i-7]+s1) | 0
    }
    let [a,b,c,d,e,f,g,h] = H
    for (let i = 0; i < 64; i++) {
      const S1 = (rotr(e,6)^rotr(e,11)^rotr(e,25))
      const ch = (e&f)^(~e&g)
      const t1 = (h+S1+ch+K[i]+w[i]) | 0
      const S0 = (rotr(a,2)^rotr(a,13)^rotr(a,22))
      const maj = (a&b)^(a&c)^(b&c)
      const t2 = (S0+maj) | 0
      h=g; g=f; f=e; e=(d+t1)|0; d=c; c=b; b=a; a=(t1+t2)|0
    }
    H[0]=(H[0]+a)|0; H[1]=(H[1]+b)|0; H[2]=(H[2]+c)|0; H[3]=(H[3]+d)|0
    H[4]=(H[4]+e)|0; H[5]=(H[5]+f)|0; H[6]=(H[6]+g)|0; H[7]=(H[7]+h)|0
  }
  const out = new Uint8Array(32)
  const dvOut = new DataView(out.buffer)
  for (let i = 0; i < 8; i++) dvOut.setUint32(i * 4, H[i], false)
  return Array.from(out)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

function rotr(x: number, n: number): number {
  return (x >>> n) | (x << (32 - n))
}

export function computeSHA256(blob: Blob): Promise<string> {
  return blob.arrayBuffer().then((buf) => sha256Pure(buf))
}

export function parseExifDateTime(s: unknown): number | undefined {
  if (s instanceof Date) {
    const t = s.getTime()
    return isFinite(t) && t > 0 ? t : undefined
  }
  if (typeof s === 'number' && isFinite(s) && s > 0) {
    return s < 1e12 ? s * 1000 : s
  }
  if (typeof s !== 'string' || s.length < 10) return undefined
  const norm = s.replace(/^(\d{4}):(\d{2}):(\d{2})[ T]/, '$1-$2-$3T')
  const t = Date.parse(norm)
  if (!isFinite(t) || t <= 0) return undefined
  return t
}

function gpsNumber(v: unknown, ref?: unknown): number | undefined {
  let n: number | undefined
  if (typeof v === 'number' && isFinite(v)) {
    n = v
  } else if (Array.isArray(v) && v.length >= 1 && v.every((x) => typeof x === 'number' && isFinite(x))) {
    const [deg, min = 0, sec = 0] = v as number[]
    n = deg + min / 60 + sec / 3600
  }
  if (n === undefined) return undefined
  const mark = typeof ref === 'string' ? ref.toUpperCase() : ''
  if (mark === 'S' || mark === 'W') n = -Math.abs(n)
  return n
}

export function readExifFields(raw: Record<string, unknown>): {
  publishAtMs?: number
  locationLat?: number
  locationLng?: number
} {
  let publishAtMs: number | undefined
  for (const k of ['DateTimeOriginal', 'CreateDate', 'DateTimeDigitized', 'ModifyDate', 'DateTime'] as const) {
    const t = parseExifDateTime(raw[k])
    if (t !== undefined) {
      publishAtMs = t
      break
    }
  }
  const lat = gpsNumber(raw.latitude ?? raw.GPSLatitude, raw.GPSLatitudeRef)
  const lng = gpsNumber(raw.longitude ?? raw.GPSLongitude, raw.GPSLongitudeRef)
  return {
    publishAtMs,
    locationLat: isValidLat(lat) ? lat : undefined,
    locationLng: isValidLng(lng) ? lng : undefined,
  }
}

export function formatGpsPlace(lat: number, lng: number): string {
  return `${lat.toFixed(6)}, ${lng.toFixed(6)}`
}

function isValidLat(v: unknown): v is number {
  return typeof v === 'number' && isFinite(v) && v >= -90 && v <= 90 && v !== 0
}
function isValidLng(v: unknown): v is number {
  return typeof v === 'number' && isFinite(v) && v >= -180 && v <= 180 && v !== 0
}

export function normalizeGPS(lat?: number, lng?: number): { lat: number | undefined; lng: number | undefined } {
  const outLat = isValidLat(lat) ? lat : undefined
  const outLng = isValidLng(lng) ? lng : undefined
  return { lat: outLat, lng: outLng }
}

export async function readImageSize(blob: Blob): Promise<{ w: number; h: number }> {
  return await new Promise((resolve) => {
    const url = URL.createObjectURL(blob)
    const img = new Image()
    img.onload = () => {
      resolve({ w: img.naturalWidth || 0, h: img.naturalHeight || 0 })
      URL.revokeObjectURL(url)
    }
    img.onerror = () => {
      resolve({ w: 0, h: 0 })
      URL.revokeObjectURL(url)
    }
    img.src = url
  })
}

export async function readAudioMeta(blob: Blob): Promise<{ durationSec: number }> {
  return await new Promise((resolve) => {
    const url = URL.createObjectURL(blob)
    const a = document.createElement('audio')
    a.preload = 'metadata'
    const done = (durationSec: number) => {
      resolve({ durationSec })
      URL.revokeObjectURL(url)
    }
    a.onloadedmetadata = () => {
      done(Math.max(0, Math.round(isFinite(a.duration) ? a.duration : 0)))
    }
    a.onerror = () => done(0)
    a.src = url
  })
}

export async function readVideoMeta(blob: Blob): Promise<{ w: number; h: number; durationSec: number }> {
  return await new Promise((resolve) => {
    const url = URL.createObjectURL(blob)
    const v = document.createElement('video')
    v.preload = 'metadata'
    v.muted = true
    const done = (r: { w: number; h: number; durationSec: number }) => {
      resolve(r)
      URL.revokeObjectURL(url)
    }
    v.onloadedmetadata = () => {
      done({
        w: v.videoWidth || 0,
        h: v.videoHeight || 0,
        durationSec: Math.max(0, Math.round(isFinite(v.duration) ? v.duration : 0)),
      })
    }
    v.onerror = () => done({ w: 0, h: 0, durationSec: 0 })
    v.src = url
  })
}

export async function parseExifSafe(file: File): Promise<ExifSuggestion> {
  const empty: ExifSuggestion = {
    publishAtMs: undefined,
    locationLat: undefined,
    locationLng: undefined,
    rawExifJSON: undefined,
  }
  try {
    const mod = await import('exifr')
    const exifr = (mod.default ?? (mod as unknown)) as unknown as {
      parse?: (f: Blob, o?: unknown) => Promise<Record<string, unknown>>
    }
    if (!exifr || typeof exifr.parse !== 'function') return empty
    const raw = (await exifr.parse(file, {
      pick: EXIF_TAGS as unknown as string[],
    })) as Record<string, unknown> | null | undefined
    if (!raw || typeof raw !== 'object') return empty
    const fields = readExifFields(raw)
    const serializable: Record<string, unknown> = {}
    for (const k of EXIF_TAGS) {
      if (k in raw) {
        const v = raw[k]
        const t = typeof v
        if (t === 'string' || t === 'number' || t === 'boolean' || v === null || v === undefined) {
          serializable[k] = v
        } else {
          try {
            serializable[k] = JSON.parse(JSON.stringify(v))
          } catch {
            serializable[k] = String(v)
          }
        }
      }
    }
    return {
      publishAtMs: fields.publishAtMs,
      locationLat: fields.locationLat,
      locationLng: fields.locationLng,
      rawExifJSON: JSON.stringify(serializable),
    }
  } catch {
    return empty
  }
}

function isHeicLike(file: File | Blob, name?: string): boolean {
  const mime = (file.type || '').toLowerCase()
  if (mime.startsWith('image/') && !mime.includes('heic') && !mime.includes('heif')) {
    return false
  }
  const ext = fileExtLower(name || (file instanceof File ? file.name : ''))
  return mime.includes('heic') || mime.includes('heif') || ext === 'heic' || ext === 'heif'
}

function compressorFileType(mime: string): 'image/jpeg' | 'image/png' | 'image/webp' {
  if (mime === 'image/png') return 'image/png'
  if (mime === 'image/webp') return 'image/webp'
  return 'image/jpeg'
}

function shouldUseImageWorker(): boolean {
  if (typeof navigator === 'undefined') return false
  const ua = navigator.userAgent || ''
  // iOS Safari / 微信内置浏览器里 Worker 经常卡住，导致“选了图却发不出去”
  if (/iP(hone|ad|od)|iOS|MicroMessenger|WeiBo/i.test(ua)) return false
  return typeof Worker !== 'undefined'
}

function withTimeout<T>(p: Promise<T>, ms: number): Promise<T> {
  return new Promise((resolve, reject) => {
    const t = window.setTimeout(() => reject(new Error('timeout')), ms)
    p.then(
      (v) => {
        window.clearTimeout(t)
        resolve(v)
      },
      (e) => {
        window.clearTimeout(t)
        reject(e)
      },
    )
  })
}

function scaleMax(w: number, h: number, maxSide: number): { w: number; h: number } {
  if (w <= 0 || h <= 0) return { w, h }
  const m = Math.max(w, h)
  if (m <= maxSide) return { w, h }
  const r = maxSide / m
  return { w: Math.max(1, Math.round(w * r)), h: Math.max(1, Math.round(h * r)) }
}

function canvasToJpeg(canvas: HTMLCanvasElement, quality: number): Promise<Blob | null> {
  return new Promise((resolve) => {
    canvas.toBlob((b) => resolve(b), 'image/jpeg', quality)
  })
}

async function blobToJpegViaCanvas(blob: Blob, maxSide: number, quality: number): Promise<Blob | null> {
  try {
    if (typeof createImageBitmap === 'function') {
      try {
        const bitmap = await createImageBitmap(blob)
        const { w, h } = scaleMax(bitmap.width, bitmap.height, maxSide)
        const canvas = document.createElement('canvas')
        canvas.width = w
        canvas.height = h
        const ctx = canvas.getContext('2d')
        if (!ctx) {
          bitmap.close()
          return null
        }
        ctx.drawImage(bitmap, 0, 0, w, h)
        bitmap.close()
        return await canvasToJpeg(canvas, quality)
      } catch {
        /* fall through to Image() */
      }
    }
    const size = await readImageSize(blob)
    if (size.w <= 0 || size.h <= 0) return null
    const url = URL.createObjectURL(blob)
    try {
      const img = await new Promise<HTMLImageElement>((resolve, reject) => {
        const el = new Image()
        el.onload = () => resolve(el)
        el.onerror = () => reject(new Error('decode'))
        el.src = url
      })
      const { w, h } = scaleMax(img.naturalWidth || size.w, img.naturalHeight || size.h, maxSide)
      const canvas = document.createElement('canvas')
      canvas.width = w
      canvas.height = h
      const ctx = canvas.getContext('2d')
      if (!ctx) return null
      ctx.drawImage(img, 0, 0, w, h)
      return await canvasToJpeg(canvas, quality)
    } finally {
      URL.revokeObjectURL(url)
    }
  } catch {
    return null
  }
}

function jpegName(name: string): string {
  const base = (name || 'image').replace(/\.[^.]+$/, '')
  return `${base || 'image'}.jpg`
}

export async function processOneImage(raw: File): Promise<ProcessedImage> {
  const base: ProcessedImage = {
    kind: 'image',
    ok: true,
    originalFile: raw,
    compressedBlob: raw,
    compressedName: raw.name || 'image',
    mime: inferImageMime(raw),
    sizeBytes: raw.size,
    widthPx: 0,
    heightPx: 0,
    sha256: '',
    exif: { publishAtMs: undefined, locationLat: undefined, locationLng: undefined, rawExifJSON: undefined },
    storageContainer: 'baby-growth/image',
    storageKey: '',
  }
  let exifPromise: Promise<ExifSuggestion> | null = null
  try {
    exifPromise = parseExifSafe(raw)
  } catch {
    exifPromise = Promise.resolve(base.exif)
  }
  let compressedBlob: Blob = raw
  if (isHeicLike(raw)) {
    try {
      const converted = await blobToJpegViaCanvas(raw, 2000, 0.82)
      if (converted) compressedBlob = converted
    } catch {
      compressedBlob = raw
    }
  }
  try {
    let srcFile: File
    if (compressedBlob instanceof File) {
      srcFile = compressedBlob
    } else {
      srcFile = new File([compressedBlob], jpegName(raw.name), { type: compressedBlob.type || 'image/jpeg' })
    }
    compressedBlob = await withTimeout(
      imageCompression(srcFile, {
        maxWidthOrHeight: 2000,
        initialQuality: 0.82,
        useWebWorker: shouldUseImageWorker(),
        fileType: isHeicLike(srcFile) ? 'image/jpeg' : compressorFileType(inferImageMime(srcFile)),
      }),
      12000,
    )
  } catch {
    /* 保留 canvas 转换结果或原图 */
  }
  if (isHeicLike(compressedBlob, compressedBlob instanceof File ? compressedBlob.name : raw.name)) {
    const converted = await blobToJpegViaCanvas(compressedBlob, 2000, 0.82)
    if (converted) compressedBlob = converted
  }
  const [exif, size, sha256] = await Promise.all([
    exifPromise.catch(() => base.exif),
    readImageSize(compressedBlob).catch(() => ({ w: 0, h: 0 })),
    computeSHA256(compressedBlob).catch(() => ''),
  ])
  base.compressedBlob = compressedBlob
  base.sizeBytes = compressedBlob.size
  base.mime = compressedBlob.type || (isHeicLike(compressedBlob, raw.name) ? base.mime : 'image/jpeg')
  if (base.mime.includes('heic') || base.mime.includes('heif') || compressedBlob.type === 'image/jpeg') {
    if (compressedBlob.type === 'image/jpeg' || compressedBlob.type === 'image/jpg') {
      base.mime = 'image/jpeg'
      base.compressedName = jpegName(raw.name)
    }
  }
  base.widthPx = size.w
  base.heightPx = size.h
  base.sha256 = sha256
  base.exif = exif ?? base.exif
  if (base.sha256) {
    const ext = base.mime === 'image/png' ? 'png' : base.mime === 'image/webp' ? 'webp' : base.mime === 'image/gif' ? 'gif' : 'jpg'
    base.storageKey = `${base.storageContainer}/${base.sha256}.${ext}`
    if (ext === 'jpg' && !base.compressedName.toLowerCase().endsWith('.jpg') && !base.compressedName.toLowerCase().endsWith('.jpeg')) {
      base.compressedName = jpegName(base.compressedName)
    }
  }
  return base
}

export async function processOneVideo(raw: File): Promise<ProcessedVideo> {
  const base: ProcessedVideo = {
    kind: 'video',
    ok: true,
    originalFile: raw,
    file: raw,
    mime: inferVideoMime(raw),
    sizeBytes: raw.size,
    widthPx: 0,
    heightPx: 0,
    durationSeconds: 0,
    sha256: '',
    exif: { publishAtMs: undefined, locationLat: undefined, locationLng: undefined, rawExifJSON: undefined },
    storageContainer: 'baby-growth/video',
    storageKey: '',
  }
  const [meta, sha256] = await Promise.all([
    readVideoMeta(raw).catch(() => ({ w: 0, h: 0, durationSec: 0 })),
    computeSHA256(raw).catch(() => ''),
  ])
  base.widthPx = meta.w
  base.heightPx = meta.h
  base.durationSeconds = meta.durationSec
  base.sha256 = sha256
  if (base.sha256) {
    const ext = fileExtLower(raw.name) || 'mp4'
    base.storageKey = `${base.storageContainer}/${base.sha256}.${ext}`
  }
  return base
}

export async function processOneAudio(raw: File): Promise<ProcessedAudio> {
  if (raw.size > AUDIO_MAX_BYTES) {
    throw new Error('音频最大 50MB')
  }
  if (!isAllowedAudioFile(raw)) {
    throw new Error('仅支持 mp3 / m4a / aac / wav / ogg / webm / flac / amr')
  }
  const base: ProcessedAudio = {
    kind: 'audio',
    ok: true,
    originalFile: raw,
    file: raw,
    mime: inferAudioMime(raw),
    sizeBytes: raw.size,
    durationSeconds: 0,
    sha256: '',
    exif: { publishAtMs: undefined, locationLat: undefined, locationLng: undefined, rawExifJSON: undefined },
    storageContainer: 'baby-growth/audio',
    storageKey: '',
  }
  const [meta, sha256] = await Promise.all([
    readAudioMeta(raw).catch(() => ({ durationSec: 0 })),
    computeSHA256(raw).catch(() => ''),
  ])
  base.durationSeconds = meta.durationSec
  if (base.durationSeconds > AUDIO_MAX_SECONDS) {
    throw new Error('音频最长 10 分钟')
  }
  base.sha256 = sha256
  if (base.sha256) {
    const ext = fileExtLower(raw.name) || 'mp3'
    base.storageKey = `${base.storageContainer}/${base.sha256}.${ext}`
  }
  return base
}

export function mergeExifSuggested(
  candidates: Array<{ exif?: ExifSuggestion }>,
): { publishAtMs: number | undefined; locationLat: number | undefined; locationLng: number | undefined } {
  let publishAtMs: number | undefined = undefined
  let locationLat: number | undefined = undefined
  let locationLng: number | undefined = undefined
  for (const c of candidates) {
    const e = c?.exif
    if (!e) continue
    if (publishAtMs === undefined && typeof e.publishAtMs === 'number' && isFinite(e.publishAtMs) && e.publishAtMs > 0) {
      publishAtMs = e.publishAtMs
    } else if (
      typeof e.publishAtMs === 'number' &&
      isFinite(e.publishAtMs) &&
      e.publishAtMs > 0 &&
      e.publishAtMs < (publishAtMs ?? Infinity)
    ) {
      publishAtMs = e.publishAtMs
    }
    if (locationLat === undefined && isValidLat(e.locationLat)) {
      locationLat = e.locationLat
    }
    if (locationLng === undefined && isValidLng(e.locationLng)) {
      locationLng = e.locationLng
    }
  }
  return { publishAtMs, locationLat, locationLng }
}

export type UploadResp = {
  error_code: number
  error_msg?: string
  key?: string
  file_name?: string
}

export async function uploadOneFile(
  uploadURL: string,
  storageKeyFull: string,
  blob: Blob,
  filename: string,
): Promise<UploadResp> {
  const [container, ...rest] = storageKeyFull.split('/')
  const key = rest.join('/') || filename
  const fd = new FormData()
  fd.append('container', container || 'baby-growth')
  fd.append('key', key)
  let part: Blob = blob
  try {
    part = new File([blob], filename || 'file', { type: blob.type || 'application/octet-stream' })
  } catch {
    part = blob
  }
  fd.append('file', part, filename || 'file')
  const resp = await fetch(uploadURL, { method: 'POST', body: fd })
  if (!resp.ok) {
    return { error_code: resp.status, error_msg: `HTTP ${resp.status}` }
  }
  let body: UploadResp
  try {
    body = (await resp.json()) as UploadResp
  } catch {
    return { error_code: 1, error_msg: '上传响应无法解析' }
  }
  if (body.error_code !== 0) return body
  if (!body.key) return { error_code: 1, error_msg: '文件没有保存成功' }
  return body
}

export async function uploadAll(
  items: Array<ProcessedImage | ProcessedVideo | ProcessedAudio>,
  uploadURL: string,
): Promise<Array<{ ok: boolean; uploaded: UploadedMedia | null; errorMsg?: string }>> {
  const results: Array<{ ok: boolean; uploaded: UploadedMedia | null; errorMsg?: string }> = []
  for (let i = 0; i < items.length; i++) {
    const it = items[i]
    if (!it.ok) {
      results.push({ ok: false, uploaded: null, errorMsg: 'item not ok' })
      continue
    }
    if (!it.sha256 || !it.storageKey) {
      results.push({ ok: false, uploaded: null, errorMsg: 'sha256/storageKey missing' })
      continue
    }
    try {
      const blob = it.kind === 'image' ? it.compressedBlob : it.file
      const name = it.kind === 'image' ? it.compressedName : it.originalFile.name
      const r = await uploadOneFile(uploadURL, it.storageKey, blob, name)
      if (r.error_code !== 0) {
        results.push({ ok: false, uploaded: null, errorMsg: r.error_msg || `upload failed ${r.error_code}` })
        continue
      }
      const mediaType: MediaType = it.kind === 'image' ? 1 : it.kind === 'video' ? 2 : 3
      results.push({
        ok: true,
        uploaded: {
          mediaType,
          storageKey: it.storageKey,
          sha256: it.sha256,
          sizeBytes: it.sizeBytes,
          widthPx: it.kind === 'image' || it.kind === 'video' ? it.widthPx : 0,
          heightPx: it.kind === 'image' || it.kind === 'video' ? it.heightPx : 0,
          durationSeconds: it.kind === 'video' || it.kind === 'audio' ? it.durationSeconds : 0,
          mime: it.mime,
          exifJSON: it.exif.rawExifJSON ?? '',
          sortIndex: i,
        },
      })
    } catch (e) {
      results.push({ ok: false, uploaded: null, errorMsg: e instanceof Error ? e.message : String(e) })
    }
  }
  return results
}
