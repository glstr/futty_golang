import { useEffect, useRef, useState } from 'react'
import type { PetMode } from './types'
import {
  BUILTIN_SKIN,
  readHidden,
  readMode,
  readScale,
  readSkinId,
  writeHidden,
  writeMode,
  writeScale,
  writeSkinId,
} from './storage'
import { getPack, savePack, setActivePackId, deletePack } from './pack/packStore'
import { parseImportFile, resolveStoredPack, revokeResolved } from './pack/parsePack'
import { loadBuiltinPack } from './skins'
import type { AnimHandle } from './anim/AnimPlayer'
import { createAnimPlayer } from './anim/AnimPlayer'
import { BehaviorController, defaultPetPos } from './behaviorLoop'
import type { ResolvedPack } from './types'
import DesktopPetStyle from './DesktopPetStyle'
import './DesktopPet.css'

function nextMode(m: PetMode): PetMode {
  if (m === 'chase') return 'flee'
  if (m === 'flee') return 'rest'
  return 'chase'
}

function modeLabel(m: PetMode): string {
  if (m === 'chase') return '追'
  if (m === 'flee') return '躲'
  return '歇'
}

function hitSize(base: number, scale: number) {
  return Math.min(200, Math.max(80, Math.round(base * scale)))
}

export default function DesktopPet() {
  const rootRef = useRef<HTMLDivElement>(null)
  const hitRef = useRef<HTMLDivElement>(null)
  const stageRef = useRef<HTMLDivElement>(null)
  const animRef = useRef<AnimHandle | null>(null)
  const behaviorRef = useRef<BehaviorController | null>(null)
  const packRef = useRef<ResolvedPack | null>(null)
  const modeRef = useRef<PetMode>(readMode())

  const [reloadToken, setReloadToken] = useState(0)
  const [hidden, setHidden] = useState(readHidden)
  const [mode, setMode] = useState<PetMode>(readMode)
  const [scale, setScale] = useState(readScale)
  const [panelOpen, setPanelOpen] = useState(false)
  const [skinLabel, setSkinLabel] = useState('默认小狗')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [pos, setPos] = useState(() => {
    const hit = hitSize(128, readScale())
    const p = defaultPetPos(hit)
    return { x: p.x, y: p.y, facing: 1 as 1 | -1 }
  })

  modeRef.current = mode

  const reducedMotion =
    typeof window !== 'undefined' &&
    window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  const coarsePointer =
    typeof window !== 'undefined' && window.matchMedia?.('(pointer: coarse)').matches

  useEffect(() => {
    if (hidden) {
      animRef.current?.destroy()
      animRef.current = null
      behaviorRef.current?.destroy()
      behaviorRef.current = null
      if (packRef.current) {
        revokeResolved(packRef.current)
        packRef.current = null
      }
      return
    }

    let cancelled = false

    async function boot() {
      setBusy(true)
      setErr('')
      try {
        const skin = readSkinId()
        let pack: ResolvedPack
        if (skin.startsWith('import:')) {
          const id = skin.slice('import:'.length)
          const stored = await getPack(id)
          if (!stored) {
            writeSkinId(BUILTIN_SKIN)
            pack = await loadBuiltinPack()
          } else {
            pack = await resolveStoredPack(stored, false)
          }
        } else {
          pack = await loadBuiltinPack()
        }
        if (cancelled) {
          revokeResolved(pack)
          return
        }
        if (packRef.current) revokeResolved(packRef.current)
        packRef.current = pack
        setSkinLabel(pack.meta.name)

        const hit = hitSize(pack.meta.hit, readScale())
        const corner = defaultPetPos(hit)
        setPos({ x: corner.x, y: corner.y, facing: 1 })
        if (rootRef.current) {
          rootRef.current.style.transform = `translate(${corner.x}px, ${corner.y}px)`
        }
        const stage = stageRef.current
        const hitEl = hitRef.current
        if (!stage || !hitEl) return

        animRef.current?.destroy()
        let anim: AnimHandle
        try {
          anim = await createAnimPlayer(stage, pack)
        } catch {
          // Rive/导入失败时回退到内置 SVG 小狗
          if (packRef.current && !packRef.current.builtin) revokeResolved(packRef.current)
          pack = await loadBuiltinPack()
          packRef.current = pack
          setSkinLabel(pack.meta.name)
          writeSkinId(BUILTIN_SKIN)
          anim = await createAnimPlayer(stage, pack)
        }
        if (cancelled) {
          anim.destroy()
          return
        }
        animRef.current = anim

        behaviorRef.current?.destroy()
        const behavior = new BehaviorController({
          hit,
          reducedMotion: !!reducedMotion,
          coarsePointer: !!coarsePointer,
          getMode: () => modeRef.current,
          onChange: (s) => {
            setPos({ x: s.x, y: s.y, facing: s.facing })
            animRef.current?.setAction(s.action)
            animRef.current?.setFacing(s.facing)
            if (rootRef.current) {
              rootRef.current.style.transform = `translate(${s.x}px, ${s.y}px)`
            }
          },
        })
        behavior.attach(hitEl)
        behaviorRef.current = behavior
        const snap = behavior.getSnapshot()
        setPos({ x: snap.x, y: snap.y, facing: snap.facing })
        if (rootRef.current) {
          rootRef.current.style.transform = `translate(${snap.x}px, ${snap.y}px)`
        }
      } catch (e) {
        setErr(e instanceof Error ? e.message : '宠物加载失败')
      } finally {
        if (!cancelled) setBusy(false)
      }
    }

    void boot()
    return () => {
      cancelled = true
      animRef.current?.destroy()
      animRef.current = null
      behaviorRef.current?.destroy()
      behaviorRef.current = null
      if (packRef.current) {
        revokeResolved(packRef.current)
        packRef.current = null
      }
    }
  }, [hidden, coarsePointer, reducedMotion, reloadToken])

  useEffect(() => {
    const hit = hitRef.current
    if (!hit) return
    const onTap = () => {
      const n = nextMode(modeRef.current)
      setMode(n)
      writeMode(n)
    }
    hit.addEventListener('pet-tap', onTap)
    return () => hit.removeEventListener('pet-tap', onTap)
  }, [hidden])

  useEffect(() => {
    behaviorRef.current?.setPaused(panelOpen)
  }, [panelOpen])

  useEffect(() => {
    const pack = packRef.current
    if (!pack || !behaviorRef.current) return
    const hit = hitSize(pack.meta.hit, scale)
    behaviorRef.current.setHit(hit)
  }, [scale])

  const size = hitSize(packRef.current?.meta.hit || 128, scale)

  if (hidden) {
    return (
      <button
        type="button"
        className="desktop-pet__toggle"
        onClick={() => {
          writeHidden(false)
          setHidden(false)
        }}
      >
        宠物
      </button>
    )
  }

  return (
    <>
      <div
        ref={rootRef}
        className="desktop-pet"
        style={{
          width: size,
          height: size,
          transform: `translate(${pos.x}px, ${pos.y}px)`,
        }}
      >
        <div ref={hitRef} className="desktop-pet__hit" style={{ width: size, height: size }}>
          <div ref={stageRef} className="desktop-pet__stage" />
          {busy && <div className="desktop-pet__hint">加载中…</div>}
        </div>
        <div className="desktop-pet__toolbar">
          <button
            type="button"
            className="desktop-pet__btn"
            title="外观"
            onClick={() => setPanelOpen(true)}
          >
            外观
          </button>
          <button
            type="button"
            className="desktop-pet__btn"
            title={`模式：${modeLabel(mode)}（短按宠物切换）`}
            onClick={() => {
              const n = nextMode(mode)
              setMode(n)
              writeMode(n)
            }}
          >
            {modeLabel(mode)}
          </button>
          <button
            type="button"
            className="desktop-pet__btn"
            title="收起"
            onClick={() => {
              writeHidden(true)
              setHidden(true)
              setPanelOpen(false)
            }}
          >
            收起
          </button>
        </div>
      </div>

      {panelOpen && (
        <DesktopPetStyle
          skinLabel={skinLabel}
          scale={scale}
          error={err}
          onClose={() => setPanelOpen(false)}
          onScale={(v) => {
            setScale(v)
            writeScale(v)
          }}
          onImport={async (file) => {
            setErr('')
            setBusy(true)
            try {
              const stored = await parseImportFile(file)
              await savePack(stored)
              await setActivePackId(stored.meta.id)
              writeSkinId(`import:${stored.meta.id}`)
              setReloadToken((n) => n + 1)
              setPanelOpen(false)
            } catch (e) {
              setErr(e instanceof Error ? e.message : '导入失败')
            } finally {
              setBusy(false)
            }
          }}
          onReset={async () => {
            setErr('')
            const skin = readSkinId()
            if (skin.startsWith('import:')) {
              await deletePack(skin.slice('import:'.length))
            }
            await setActivePackId(null)
            writeSkinId(BUILTIN_SKIN)
            writeScale(1)
            setScale(1)
            setReloadToken((n) => n + 1)
            setPanelOpen(false)
          }}
        />
      )}
    </>
  )
}
