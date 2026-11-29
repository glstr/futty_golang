export type PetAction =
  | 'stand'
  | 'walk'
  | 'yawn'
  | 'sleep'
  | 'drag'
  | 'fall'
  | 'land'

export type PetMode = 'chase' | 'flee' | 'rest'

export type PetEngine = 'rive' | 'lottie' | 'spritesheet'

export const PET_ACTIONS: PetAction[] = [
  'stand',
  'walk',
  'yawn',
  'sleep',
  'drag',
  'fall',
  'land',
]

export const ACTION_CODE: Record<PetAction, number> = {
  stand: 0,
  walk: 1,
  yawn: 2,
  sleep: 3,
  drag: 4,
  fall: 5,
  land: 6,
}

export type SpriteClip = {
  file: string
  frames: number
  fps: number
}

export type PetPackMeta = {
  id: string
  name: string
  engine: PetEngine
  version: number
  hit: number
  rive?: {
    file: string
    artboard?: string
    /** 可省略；播放器会自动选文件里的第一个状态机 */
    stateMachine?: string
    actionInput?: string
    facingInput?: string
    actionMap?: Partial<Record<PetAction, number>>
  }
  lottie?: Partial<Record<PetAction, string>>
  sprites?: Partial<Record<PetAction, SpriteClip>>
}

export type ResolvedPack = {
  meta: PetPackMeta
  /** path -> object URL or absolute public URL */
  urls: Record<string, string>
  /** for rive: array buffer of entry file */
  riveBuffer?: ArrayBuffer
  builtin: boolean
}

export type AnimHandle = {
  setAction: (action: PetAction) => void
  setFacing: (facing: 1 | -1) => void
  destroy: () => void
}
