import type { AnimationItem } from 'lottie-web'
import type { AnimHandle, PetAction, ResolvedPack } from '../types'

export async function createLottiePlayer(
  host: HTMLElement,
  pack: ResolvedPack,
): Promise<AnimHandle> {
  const lottieMod = await import('lottie-web')
  const lottie = lottieMod.default

  const box = document.createElement('div')
  box.style.width = '100%'
  box.style.height = '100%'
  host.appendChild(box)

  const cache = new Map<PetAction, unknown>()
  const paths = pack.meta.lottie || {}

  async function loadJson(action: PetAction): Promise<unknown | null> {
    if (cache.has(action)) return cache.get(action) ?? null
    const rel = paths[action] || paths.stand
    if (!rel) return null
    const url = pack.urls[rel]
    if (!url) return null
    const res = await fetch(url)
    if (!res.ok) return null
    const json = await res.json()
    cache.set(action, json)
    return json
  }

  let anim: AnimationItem | null = null
  let destroyed = false
  let facing: 1 | -1 = 1

  const applyFacing = () => {
    box.style.transform = facing === -1 ? 'scaleX(-1)' : 'none'
  }

  const setAction = async (action: PetAction) => {
    if (destroyed) return
    const data = await loadJson(action)
    if (!data || destroyed) return
    if (anim) {
      anim.destroy()
      anim = null
    }
    box.replaceChildren()
    anim = lottie.loadAnimation({
      container: box,
      renderer: 'svg',
      loop: action === 'walk' || action === 'sleep',
      autoplay: true,
      animationData: data,
    })
    applyFacing()
  }

  await setAction('stand')

  return {
    setAction: (a) => {
      void setAction(a)
    },
    setFacing: (f) => {
      facing = f
      applyFacing()
    },
    destroy: () => {
      destroyed = true
      anim?.destroy()
      host.replaceChildren()
    },
  }
}
