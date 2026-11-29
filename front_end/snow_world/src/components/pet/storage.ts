import type { PetMode } from './types'

const HIDDEN = 'snow_pet_hidden'
const MODE = 'snow_pet_mode'
const SKIN = 'snow_pet_skin'
const SCALE = 'snow_pet_scale'

const BUILTIN_SKIN = 'builtin:puppy'

function safeGet(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function safeSet(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* privacy mode */
  }
}

function safeRemove(key: string) {
  try {
    localStorage.removeItem(key)
  } catch {
    /* ignore */
  }
}

export function readHidden(): boolean {
  return safeGet(HIDDEN) === '1'
}

export function writeHidden(hidden: boolean) {
  if (hidden) safeSet(HIDDEN, '1')
  else safeRemove(HIDDEN)
}

export function readMode(): PetMode {
  const v = safeGet(MODE)
  if (v === 'chase' || v === 'flee' || v === 'rest') return v
  return 'chase'
}

export function writeMode(mode: PetMode) {
  safeSet(MODE, mode)
}

export function readSkinId(): string {
  return safeGet(SKIN) || BUILTIN_SKIN
}

export function writeSkinId(id: string) {
  safeSet(SKIN, id)
}

export function readScale(): number {
  const n = Number(safeGet(SCALE))
  if (!Number.isFinite(n)) return 1
  return Math.min(1.6, Math.max(0.6, n))
}

export function writeScale(scale: number) {
  safeSet(SCALE, String(Math.min(1.6, Math.max(0.6, scale))))
}

export { BUILTIN_SKIN }
