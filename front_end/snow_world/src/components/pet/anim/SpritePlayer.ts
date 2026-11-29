import type { AnimHandle, PetAction, ResolvedPack } from '../types'

export function createSpritePlayer(
  host: HTMLElement,
  pack: ResolvedPack,
): AnimHandle {
  const img = document.createElement('img')
  img.className = 'pet-sprite'
  img.alt = pack.meta.name || '宠物'
  img.draggable = false
  img.style.width = '100%'
  img.style.height = '100%'
  img.style.objectFit = 'contain'
  img.style.display = 'block'
  img.style.pointerEvents = 'none'
  img.style.userSelect = 'none'
  host.appendChild(img)

  const sprites = pack.meta.sprites || {}
  let facing: 1 | -1 = 1
  let current: PetAction = 'stand'
  let destroyed = false

  const clipOf = (action: PetAction) => sprites[action] || sprites.stand

  const paint = () => {
    const clip = clipOf(current)
    if (!clip) {
      img.removeAttribute('src')
      return
    }
    const url = pack.urls[clip.file]
    if (!url) return
    if (img.getAttribute('src') !== url) img.src = url
    img.style.transform = facing === -1 ? 'scaleX(-1)' : 'none'
  }

  paint()

  return {
    setAction: (action) => {
      if (destroyed || action === current) return
      current = action
      paint()
    },
    setFacing: (f) => {
      if (destroyed) return
      facing = f
      paint()
    },
    destroy: () => {
      destroyed = true
      host.replaceChildren()
    },
  }
}
