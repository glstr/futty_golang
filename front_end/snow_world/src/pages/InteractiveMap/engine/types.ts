import type { DemoMap } from '../data/demoMap'

export type Note = { id: string; x: number; y: number; title: string; body: string }
export type InvStack = { key: string; qty: number }

export type GameState = {
  map: DemoMap
  regionId: string
  placeId: string
  revealed: string[]
  discovered: string[]
  questStep: Record<string, number>
  defeated: string[]
  groundTaken: string[]
  waypoint: { x: number; y: number } | null
  notes: Note[]
  inventory: InvStack[]
  equipped: { weapon?: string; armor?: string }
  hp: number
  trackQuestId: string | null
  layers: {
    landmark: boolean
    poi: boolean
    main: boolean
    side: boolean
    waypoint: boolean
    notes: boolean
    npc: boolean
    enemy: boolean
    terrain: boolean
  }
  msg: string
  combat: null | { enemyId: string; enemyHp: number; log: string }
}

export type SaveV1 = {
  v: 1
  mapId: string
  regionId: string
  placeId: string
  revealed: string[]
  discovered: string[]
  questStep: Record<string, number>
  defeated: string[]
  groundTaken: string[]
  waypoint: { x: number; y: number } | null
  notes: Note[]
  inventory: InvStack[]
  equipped: { weapon?: string; armor?: string }
  hp: number
  trackQuestId: string | null
}

export const SAVE_KEY = 'snow_imap_v1'
export const BASE_ATK = 3
export const BASE_HP = 10
