import { unzipSync } from 'fflate'
import type { PetAction, PetEngine, PetPackMeta, ResolvedPack } from '../types'
import { PET_ACTIONS } from '../types'
import { totalBlobBytes, type StoredPack } from './packStore'

const MAX_RIV = 8 * 1024 * 1024
const MAX_ZIP = 12 * 1024 * 1024
const MAX_LOTTIE = 2 * 1024 * 1024
const MAX_FILES = 64

export class PackError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'PackError'
  }
}

function assertSafePath(p: string) {
  if (!p || p.includes('..') || p.startsWith('/') || p.includes('\\')) {
    throw new PackError(`非法路径：${p}`)
  }
}

function parseMeta(raw: unknown): PetPackMeta {
  if (!raw || typeof raw !== 'object') throw new PackError('pet.pack.json 无效')
  const o = raw as Record<string, unknown>
  const engine = o.engine as PetEngine
  if (engine !== 'rive' && engine !== 'lottie' && engine !== 'spritesheet') {
    throw new PackError('engine 只能是 rive / lottie / spritesheet')
  }
  const id = String(o.id || '').trim()
  const name = String(o.name || id || '未命名').trim()
  if (!id) throw new PackError('缺少 id')
  const hit = Number(o.hit)
  const meta: PetPackMeta = {
    id,
    name,
    engine,
    version: Number(o.version) || 1,
    hit: Number.isFinite(hit) && hit > 0 ? hit : 128,
  }
  if (engine === 'rive') {
    const r = o.rive as Record<string, unknown> | undefined
    if (!r?.file) throw new PackError('rive 包需要 file')
    assertSafePath(String(r.file))
    meta.rive = {
      file: String(r.file),
      artboard: r.artboard ? String(r.artboard) : undefined,
      stateMachine: r.stateMachine ? String(r.stateMachine) : undefined,
      actionInput: r.actionInput ? String(r.actionInput) : 'action',
      facingInput: r.facingInput ? String(r.facingInput) : 'facing',
      actionMap: (r.actionMap as PetPackMeta['rive'])?.actionMap,
    }
  }
  if (engine === 'lottie') {
    const l = o.lottie as Record<string, string> | undefined
    if (!l || typeof l !== 'object') throw new PackError('lottie 包需要 lottie 字段')
    for (const [k, v] of Object.entries(l)) {
      assertSafePath(v)
      if (!PET_ACTIONS.includes(k as PetAction)) throw new PackError(`未知动作 ${k}`)
    }
    meta.lottie = l
  }
  if (engine === 'spritesheet') {
    const s = o.sprites as PetPackMeta['sprites']
    if (!s || typeof s !== 'object') throw new PackError('spritesheet 包需要 sprites 字段')
    for (const [k, clip] of Object.entries(s)) {
      if (!clip) continue
      assertSafePath(clip.file)
      if (!PET_ACTIONS.includes(k as PetAction)) throw new PackError(`未知动作 ${k}`)
    }
    meta.sprites = s
  }
  return meta
}

function collectNeededPaths(meta: PetPackMeta): string[] {
  const paths: string[] = []
  if (meta.engine === 'rive' && meta.rive) paths.push(meta.rive.file)
  if (meta.engine === 'lottie' && meta.lottie) {
    for (const p of Object.values(meta.lottie)) if (p) paths.push(p)
  }
  if (meta.engine === 'spritesheet' && meta.sprites) {
    for (const c of Object.values(meta.sprites)) if (c?.file) paths.push(c.file)
  }
  return paths
}

export async function parseImportFile(file: File): Promise<StoredPack> {
  const name = file.name.toLowerCase()
  if (name.endsWith('.riv')) {
    if (file.size > MAX_RIV) throw new PackError(`riv 超过 ${MAX_RIV / 1024 / 1024} MB`)
    const id = `import-${Date.now()}`
    const meta: PetPackMeta = {
      id,
      name: file.name.replace(/\.riv$/i, '') || id,
      engine: 'rive',
      version: 1,
      hit: 128,
      rive: {
        file: 'pet.riv',
        // 不写死 PetSM；播放时自动探测 artboard / state machine
      },
    }
    return { meta, blobs: { 'pet.riv': file } }
  }

  if (name.endsWith('.zip')) {
    if (file.size > MAX_ZIP) throw new PackError(`ZIP 超过 ${MAX_ZIP / 1024 / 1024} MB`)
    const buf = new Uint8Array(await file.arrayBuffer())
    let files: Record<string, Uint8Array>
    try {
      files = unzipSync(buf)
    } catch {
      throw new PackError('无法解压 ZIP')
    }
    const entries = Object.keys(files).filter((k) => !k.endsWith('/'))
    if (entries.length > MAX_FILES) throw new PackError(`ZIP 内文件超过 ${MAX_FILES} 个`)
    const metaEntry = entries.find((k) => k === 'pet.pack.json' || k.endsWith('/pet.pack.json'))
    if (!metaEntry) throw new PackError('ZIP 内缺少 pet.pack.json')
    const rootPrefix = metaEntry === 'pet.pack.json' ? '' : metaEntry.slice(0, metaEntry.length - 'pet.pack.json'.length)
    const metaText = new TextDecoder().decode(files[metaEntry])
    let json: unknown
    try {
      json = JSON.parse(metaText)
    } catch {
      throw new PackError('pet.pack.json 不是合法 JSON')
    }
    const meta = parseMeta(json)
    meta.id = `import-${Date.now()}-${meta.id}`.slice(0, 80)
    const needed = collectNeededPaths(meta)
    const blobs: Record<string, Blob> = {}
    for (const rel of needed) {
      const key = rootPrefix + rel
      const data = files[key] ?? files[rel]
      if (!data) throw new PackError(`缺少文件 ${rel}`)
      if (rel.endsWith('.json') && data.byteLength > MAX_LOTTIE) {
        throw new PackError(`Lottie JSON 超过 ${MAX_LOTTIE / 1024 / 1024} MB`)
      }
      if (rel.endsWith('.riv') && data.byteLength > MAX_RIV) {
        throw new PackError(`riv 超过 ${MAX_RIV / 1024 / 1024} MB`)
      }
      const mime = rel.endsWith('.json')
        ? 'application/json'
        : rel.endsWith('.riv')
          ? 'application/octet-stream'
          : 'application/octet-stream'
                  const copy = new Uint8Array(data.byteLength)
      copy.set(data)
      blobs[rel] = new Blob([copy], { type: mime })
    }
    if (totalBlobBytes(blobs) > MAX_ZIP) throw new PackError('解压后资源过大')
    return { meta, blobs }
  }

  throw new PackError('仅支持 .riv 或 .zip')
}

export async function resolveStoredPack(pack: StoredPack, builtin = false): Promise<ResolvedPack> {
  const urls: Record<string, string> = {}
  for (const [path, blob] of Object.entries(pack.blobs)) {
    urls[path] = URL.createObjectURL(blob)
  }
  let riveBuffer: ArrayBuffer | undefined
  if (pack.meta.engine === 'rive' && pack.meta.rive) {
    const blob = pack.blobs[pack.meta.rive.file]
    if (blob) riveBuffer = await blob.arrayBuffer()
  }
  return { meta: pack.meta, urls, riveBuffer, builtin }
}

export function revokeResolved(pack: ResolvedPack) {
  for (const url of Object.values(pack.urls)) {
    if (url.startsWith('blob:')) URL.revokeObjectURL(url)
  }
}
