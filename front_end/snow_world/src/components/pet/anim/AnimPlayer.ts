import type { AnimHandle, PetAction, ResolvedPack } from '../types'
import { createRivePlayer } from './RivePlayer'
import { createLottiePlayer } from './LottiePlayer'
import { createSpritePlayer } from './SpritePlayer'

export async function createAnimPlayer(
  host: HTMLElement,
  pack: ResolvedPack,
): Promise<AnimHandle> {
  host.replaceChildren()
  const engine = pack.meta.engine
  if (engine === 'rive') return createRivePlayer(host, pack)
  if (engine === 'lottie') return createLottiePlayer(host, pack)
  return createSpritePlayer(host, pack)
}

export type { AnimHandle, PetAction }
