import type { PetPackMeta, ResolvedPack } from './types'

/** SVG 兜底（data/pet 下没有可用 riv 时） */
export const BUILTIN_PUPPY_META: PetPackMeta = {
  id: 'puppy',
  name: '默认小狗',
  engine: 'spritesheet',
  version: 1,
  hit: 128,
  sprites: {
    stand: { file: 'stand.svg', frames: 1, fps: 1 },
    walk: { file: 'walk.svg', frames: 1, fps: 8 },
    yawn: { file: 'yawn.svg', frames: 1, fps: 1 },
    sleep: { file: 'sleep.svg', frames: 1, fps: 1 },
    drag: { file: 'drag.svg', frames: 1, fps: 1 },
    fall: { file: 'fall.svg', frames: 1, fps: 1 },
    land: { file: 'land.svg', frames: 1, fps: 1 },
  },
}

/** 默认 Rive：仓库 data/pet/puppy.riv（由 Vite 挂到 /data/pet/） */
export const BUILTIN_RIVE_META: PetPackMeta = {
  id: 'puppy',
  name: '默认小狗',
  engine: 'rive',
  version: 1,
  hit: 160,
  rive: {
    file: 'puppy.riv',
    // artboard / stateMachine 留空，由 RivePlayer 自动探测
  },
}

const SPRITE_BASE = '/pets/puppy'
const RIVE_URL = '/data/pet/puppy.riv'

function looksLikeRive(buf: ArrayBuffer, contentType: string | null): boolean {
  if (buf.byteLength < 64) return false
  const ct = (contentType || '').toLowerCase()
  if (ct.includes('text/html') || ct.includes('text/plain') || ct.includes('application/json')) {
    return false
  }
  const head = new TextDecoder().decode(new Uint8Array(buf, 0, Math.min(16, buf.byteLength))).trimStart()
  if (head.startsWith('<!') || head.startsWith('<html') || head.startsWith('{')) return false
  // Rive 文件通常以 "RIVE" 魔术头开头
  const magic = new TextDecoder().decode(new Uint8Array(buf, 0, 4))
  if (magic === 'RIVE') return true
  return !head.startsWith('<')
}

async function loadSpritePack(): Promise<ResolvedPack> {
  const urls: Record<string, string> = {}
  const sprites = BUILTIN_PUPPY_META.sprites || {}
  for (const clip of Object.values(sprites)) {
    if (clip) urls[clip.file] = `${SPRITE_BASE}/${clip.file}`
  }
  return { meta: BUILTIN_PUPPY_META, urls, builtin: true }
}

export async function loadBuiltinPack(): Promise<ResolvedPack> {
  try {
    const bufRes = await fetch(RIVE_URL)
    if (bufRes.ok) {
      const riveBuffer = await bufRes.arrayBuffer()
      if (looksLikeRive(riveBuffer, bufRes.headers.get('content-type'))) {
        return {
          meta: BUILTIN_RIVE_META,
          urls: { 'puppy.riv': RIVE_URL },
          riveBuffer,
          builtin: true,
        }
      }
    }
  } catch {
    /* fall through to sprites */
  }

  return loadSpritePack()
}
