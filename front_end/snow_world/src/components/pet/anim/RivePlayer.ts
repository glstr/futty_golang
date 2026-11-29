import { Rive, Fit, Layout, EventType } from '@rive-app/canvas'
import type { AnimHandle, PetAction, ResolvedPack } from '../types'
import { ACTION_CODE } from '../types'

type SmInput = {
  name: string
  type?: number
  value?: number | boolean
  fire?: () => void
}

type FileContents = {
  artboards?: {
    name: string
    animations?: string[]
    stateMachines?: { name: string; inputs?: { name: string; type: number }[] }[]
  }[]
}

function pickArtboard(
  contents: FileContents | undefined,
  preferred?: string,
): string | undefined {
  const list = contents?.artboards || []
  if (!list.length) return preferred
  if (preferred && list.some((a) => a.name === preferred)) return preferred
  return list[0]?.name
}

function pickStateMachine(
  contents: FileContents | undefined,
  artboardName: string | undefined,
  preferred?: string,
): string | undefined {
  const ab =
    contents?.artboards?.find((a) => a.name === artboardName) || contents?.artboards?.[0]
  const sms = ab?.stateMachines || []
  if (!sms.length) return preferred
  if (preferred && sms.some((s) => s.name === preferred)) return preferred
  return sms[0]?.name
}

function loadRive(params: {
  buffer: ArrayBuffer
  canvas: HTMLCanvasElement
  autoplay?: boolean
  artboard?: string
  stateMachines?: string
  layout?: Layout
}): Promise<Rive> {
  return new Promise((resolve, reject) => {
    let settled = false
    const finish = (fn: () => void) => {
      if (settled) return
      settled = true
      fn()
    }
    const inst = new Rive({
      ...params,
      onLoad: () => finish(() => resolve(inst)),
      onLoadError: () => finish(() => reject(new Error('rive load error'))),
    })
    inst.on(EventType.LoadError, () => finish(() => reject(new Error('rive load error'))))
  })
}

export async function createRivePlayer(
  host: HTMLElement,
  pack: ResolvedPack,
): Promise<AnimHandle> {
  const cfg = pack.meta.rive
  if (!cfg) throw new Error('missing rive config')

  const canvas = document.createElement('canvas')
  const size = Math.max(128, pack.meta.hit) * 2
  canvas.width = size
  canvas.height = size
  canvas.style.width = '100%'
  canvas.style.height = '100%'
  canvas.style.display = 'block'
  host.appendChild(canvas)

  const buffer = pack.riveBuffer
  if (!buffer) throw new Error('missing rive buffer')

  // 先探测文件内容，避免写死 PetSM 导致第三方 .riv 加载失败
  const probeCanvas = document.createElement('canvas')
  probeCanvas.width = 8
  probeCanvas.height = 8
  const probe = await loadRive({
    buffer: buffer.slice(0),
    canvas: probeCanvas,
    autoplay: false,
  })
  const contents = probe.contents as FileContents | undefined
  const artboard = pickArtboard(contents, cfg.artboard)
  const stateMachine = pickStateMachine(contents, artboard, cfg.stateMachine)
  try {
    probe.cleanup()
  } catch {
    /* ignore */
  }

  let destroyed = false
  const rive = await loadRive({
    buffer,
    canvas,
    autoplay: true,
    artboard,
    stateMachines: stateMachine || undefined,
    layout: new Layout({ fit: Fit.Contain }),
  })
  rive.resizeDrawingSurfaceToCanvas()

  const activeSm = stateMachine || rive.stateMachineNames?.[0] || ''
  let inputs: SmInput[] = (activeSm ? rive.stateMachineInputs(activeSm) : []) as SmInput[]

  const actionInputName = cfg.actionInput || 'action'
  const facingInputName = cfg.facingInput || 'facing'
  const actionMap = cfg.actionMap || ACTION_CODE
  const hasFacingInput = inputs.some((i) => i.name === facingInputName)

  const aliases: Record<PetAction, string[]> = {
    stand: ['stand', 'idle', 'Idle', 'Stand', 'breathing', 'Breathing'],
    walk: ['walk', 'Walk', 'run', 'Run', 'move'],
    yawn: ['yawn', 'Yawn'],
    sleep: ['sleep', 'Sleep'],
    drag: ['drag', 'Drag', 'hold', 'Hold', 'pressed'],
    fall: ['fall', 'Fall', 'jump', 'Jump'],
    land: ['land', 'Land', 'drop'],
  }

  const findInput = (names: string[]) =>
    inputs.find((i) => names.some((n) => i.name.toLowerCase() === n.toLowerCase()))

  const setAction = (action: PetAction) => {
    if (destroyed) return
    // 运行时可能晚于 onLoad 才挂好 inputs
    if (!inputs.length && activeSm) {
      inputs = (rive.stateMachineInputs(activeSm) || []) as SmInput[]
    }
    const numbered = findInput([actionInputName])
    if (numbered && typeof numbered.value === 'number') {
      const code = actionMap[action]
      numbered.value = code !== undefined ? code : ACTION_CODE[action]
      return
    }
    const trigger = findInput([action, ...(aliases[action] || [])])
    if (trigger?.fire) {
      trigger.fire()
      return
    }
    const boolWalk = findInput(['isWalking', 'walking', 'Moving'])
    if (boolWalk && typeof boolWalk.value === 'boolean') {
      boolWalk.value = action === 'walk'
    }
  }

  const setFacing = (facing: 1 | -1) => {
    if (destroyed) return
    if (hasFacingInput) {
      const f = findInput([facingInputName, 'facing', 'Facing', 'direction'])
      if (f && typeof f.value === 'number') {
        f.value = facing
        return
      }
    }
    canvas.style.transform = facing === -1 ? 'scaleX(-1)' : 'none'
  }

  setAction('stand')
  setFacing(1)

  return {
    setAction,
    setFacing,
    destroy: () => {
      destroyed = true
      try {
        rive.cleanup()
      } catch {
        /* ignore */
      }
      host.replaceChildren()
    },
  }
}
