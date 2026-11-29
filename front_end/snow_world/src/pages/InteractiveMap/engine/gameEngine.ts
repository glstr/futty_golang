import { DEMO_MAP, ITEM_DEFS, ensureRegionArt, type DemoMap, type Place, type Region } from '../data/demoMap'
import { BASE_ATK, BASE_HP, SAVE_KEY, type GameState, type SaveV1 } from './types'

export function regionOf(state: GameState): Region {
  const reg = state.map.regions.find((r) => r.id === state.regionId) ?? state.map.regions[0]
  return ensureRegionArt(reg)
}

export function placeOf(state: GameState): Place | undefined {
  return regionOf(state).places.find((p) => p.id === state.placeId)
}

export function neighbors(state: GameState, placeId: string): string[] {
  const roads = regionOf(state).roads
  const out: string[] = []
  for (const r of roads) {
    if (r.from === placeId) out.push(r.to)
    if (r.to === placeId) out.push(r.from)
  }
  return out
}

export function isRevealed(state: GameState, placeId: string): boolean {
  return state.revealed.includes(placeId)
}

export function isDiscovered(state: GameState, placeId: string): boolean {
  return state.discovered.includes(placeId)
}

export function playerAtk(state: GameState): number {
  const w = state.equipped.weapon
  return BASE_ATK + (w && ITEM_DEFS[w]?.atk ? ITEM_DEFS[w].atk! : 0)
}

export function playerMaxHp(state: GameState): number {
  const a = state.equipped.armor
  return BASE_HP + (a && ITEM_DEFS[a]?.hp ? ITEM_DEFS[a].hp! : 0)
}

function uniq(xs: string[]): string[] {
  return Array.from(new Set(xs))
}

function revealAround(state: GameState, placeId: string): string[] {
  return uniq([...state.revealed, placeId, ...neighbors(state, placeId)])
}

function spawnPlace(map: DemoMap, regionId: string): Place {
  const reg = map.regions.find((r) => r.id === regionId) ?? map.regions[0]
  return reg.places.find((p) => p.spawn) ?? reg.places[0]
}

export function allQuests(state: GameState) {
  return state.map.regions.flatMap((r) => r.quests || [])
}

function firstMainQuestId(map: DemoMap): string | null {
  for (const r of map.regions) {
    const q = (r.quests || []).find((x) => x.kind === 'main')
    if (q) return q.id
  }
  return null
}

function regionIdOfPlace(state: GameState, placeId: string): string | null {
  const hit = state.map.regions.find((r) => r.places.some((p) => p.id === placeId))
  return hit?.id ?? null
}

export function newGame(map: DemoMap = DEMO_MAP): GameState {
  const regionId = map.regions[0].id
  const spawn = spawnPlace(map, regionId)
  const base: GameState = {
    map,
    regionId,
    placeId: spawn.id,
    revealed: [],
    discovered: [],
    questStep: {},
    defeated: [],
    groundTaken: [],
    waypoint: null,
    notes: [],
    inventory: [],
    equipped: {},
    hp: BASE_HP,
    trackQuestId: firstMainQuestId(map),
    layers: {
      landmark: true,
      poi: true,
      main: true,
      side: true,
      waypoint: true,
      notes: true,
      npc: true,
      enemy: true,
      terrain: true,
    },
    msg: '新游戏开始。走到相邻地点揭开迷雾。',
    combat: null,
  }
  return {
    ...base,
    revealed: revealAround(base, spawn.id),
    discovered: [spawn.id],
  }
}

export function toSave(state: GameState): SaveV1 {
  return {
    v: 1,
    mapId: state.map.id,
    regionId: state.regionId,
    placeId: state.placeId,
    revealed: state.revealed,
    discovered: state.discovered,
    questStep: state.questStep,
    defeated: state.defeated,
    groundTaken: state.groundTaken,
    waypoint: state.waypoint,
    notes: state.notes,
    inventory: state.inventory,
    equipped: state.equipped,
    hp: state.hp,
    trackQuestId: state.trackQuestId,
  }
}

export function persist(state: GameState): void {
  try {
    localStorage.setItem(SAVE_KEY, JSON.stringify(toSave(state)))
  } catch {
    /* ignore */
  }
}

export function loadSave(map: DemoMap = DEMO_MAP): GameState | null {
  try {
    const raw = localStorage.getItem(SAVE_KEY)
    if (!raw) return null
    const s = JSON.parse(raw) as SaveV1
    if (s.v !== 1 || s.mapId !== map.id) return null
    const g = newGame(map)
    return {
      ...g,
      regionId: s.regionId || g.regionId,
      placeId: s.placeId || g.placeId,
      revealed: s.revealed || [],
      discovered: s.discovered || [],
      questStep: s.questStep || {},
      defeated: s.defeated || [],
      groundTaken: s.groundTaken || [],
      waypoint: s.waypoint ?? null,
      notes: s.notes || [],
      inventory: s.inventory || [],
      equipped: s.equipped || {},
      hp: typeof s.hp === 'number' ? s.hp : playerMaxHp(g),
      trackQuestId: s.trackQuestId ?? 'main_port',
      layers: { ...g.layers, ...(s as { layers?: GameState['layers'] }).layers, terrain: true },
      msg: '已恢复存档。',
    }
  } catch {
    return null
  }
}

export function clearSave(): void {
  localStorage.removeItem(SAVE_KEY)
}

export function enemyAt(state: GameState, placeId: string) {
  const e = regionOf(state).enemies.find((x) => x.placeId === placeId && !state.defeated.includes(x.id))
  return e
}

export function moveTo(state: GameState, targetId: string): GameState {
  if (state.combat) return { ...state, msg: '战斗中不能移动' }
  if (enemyAt(state, state.placeId)) return { ...state, msg: '敌人还在，这条路还走不通' }
  if (!neighbors(state, state.placeId).includes(targetId)) {
    return { ...state, msg: '没有通往那里的路' }
  }
  const place = regionOf(state).places.find((p) => p.id === targetId)
  if (!place) return { ...state, msg: '地点不存在' }

  let next: GameState = {
    ...state,
    placeId: targetId,
    revealed: revealAround(state, targetId),
    discovered: uniq([...state.discovered, targetId]),
    msg: `到达「${place.name}」`,
  }

  if (place.exitTo) {
    const destReg = state.map.regions.find((r) => r.id === place.exitTo!.regionId)
    if (destReg) {
      next = {
        ...next,
        regionId: destReg.id,
        placeId: place.exitTo.placeId,
        revealed: uniq([...next.revealed, place.exitTo.placeId, ...neighbors({ ...next, regionId: destReg.id, placeId: place.exitTo.placeId }, place.exitTo.placeId)]),
        discovered: uniq([...next.discovered, place.exitTo.placeId]),
        msg: `进入区域「${destReg.name}」`,
      }
    }
  }

  next = advanceQuests(next)
  const en = enemyAt(next, next.placeId)
  if (en) {
    next = {
      ...next,
      combat: { enemyId: en.id, enemyHp: en.hp, log: `${en.name}挡住了去路！` },
      msg: `遭遇 ${en.name}`,
    }
  }
  persist(next)
  return next
}

function advanceQuests(state: GameState): GameState {
  const quests = allQuests(state)
  const questStep = { ...state.questStep }
  let msg = state.msg
  for (const q of quests) {
    const step = questStep[q.id] ?? 0
    if (step >= q.steps.length) continue
    if (q.steps[step] === state.placeId) {
      questStep[q.id] = step + 1
      if (questStep[q.id] >= q.steps.length) {
        msg = q.kind === 'main' ? `主线「${q.title}」完成！` : `支线「${q.title}」完成！`
      } else {
        msg = `任务进度：${q.title}（${questStep[q.id]}/${q.steps.length}）`
      }
    }
  }
  return { ...state, questStep, msg }
}

export function trackedTargetPlace(state: GameState): string | null {
  const qid = state.trackQuestId
  if (!qid) return null
  const q = allQuests(state).find((x) => x.id === qid)
  if (!q) return null
  const step = state.questStep[qid] ?? 0
  if (step >= q.steps.length) return null
  const target = q.steps[step]
  const reg = regionOf(state)
  if (reg.places.some((p) => p.id === target)) return target
  const targetRegion = regionIdOfPlace(state, target)
  if (!targetRegion) return null
  const order = state.map.regions.map((r) => r.id)
  const here = order.indexOf(state.regionId)
  const there = order.indexOf(targetRegion)
  if (here < 0 || there < 0 || here === there) return target
  const toward = order[here + (there > here ? 1 : -1)]
  return reg.places.find((p) => p.exitTo?.regionId === toward)?.id ?? null
}

export function shortestPath(state: GameState, from: string, to: string): string[] | null {
  if (from === to) return [from]
  const q: string[] = [from]
  const prev = new Map<string, string | null>([[from, null]])
  while (q.length) {
    const cur = q.shift()!
    for (const n of neighbors(state, cur)) {
      if (prev.has(n)) continue
      if (!isRevealed(state, n) && n !== to) continue
      prev.set(n, cur)
      if (n === to) {
        const path = [n]
        let p = cur
        while (p) {
          path.unshift(p)
          p = prev.get(p) as string
          if (p === from) {
            path.unshift(from)
            break
          }
        }
        return path
      }
      q.push(n)
    }
  }
  return null
}

export function combatAction(state: GameState, action: 'attack' | 'defend' | 'flee' | 'potion'): GameState {
  if (!state.combat) return state
  const en = regionOf(state).enemies.find((e) => e.id === state.combat!.enemyId)
  if (!en) return { ...state, combat: null }

  if (action === 'flee') {
    const next = { ...state, combat: null, msg: '你逃跑了，敌人还在。' }
    persist(next)
    return next
  }

  let inventory = [...state.inventory]
  let hp = state.hp
  let enemyHp = state.combat.enemyHp
  let log = state.combat.log
  const atk = playerAtk(state)

  if (action === 'potion') {
    const idx = inventory.findIndex((x) => x.qty > 0 && (ITEM_DEFS[x.key]?.heal ?? 0) > 0)
    if (idx < 0) return { ...state, msg: '没有药水' }
    const heal = ITEM_DEFS[inventory[idx].key].heal ?? 5
    const max = playerMaxHp(state)
    hp = Math.min(max, hp + heal)
    const stack = { ...inventory[idx], qty: inventory[idx].qty - 1 }
    if (stack.qty <= 0) inventory = inventory.filter((_, i) => i !== idx)
    else inventory[idx] = stack
    log = `使用药水，生命 ${hp}/${max}`
    const dmg = en.atk
    hp = Math.max(0, hp - dmg)
    log += `；敌人反击 ${dmg}`
  } else if (action === 'attack') {
    enemyHp -= atk
    log = `你造成 ${atk} 点伤害`
    if (enemyHp > 0) {
      const dmg = en.atk
      hp = Math.max(0, hp - dmg)
      log += `；敌人反击 ${dmg}`
    }
  } else {
    const dmg = Math.max(1, Math.floor(en.atk / 2))
    hp = Math.max(0, hp - dmg)
    log = `防守，受到 ${dmg} 点伤害`
  }

  if (enemyHp <= 0) {
    let next: GameState = {
      ...state,
      inventory,
      hp: Math.min(hp, playerMaxHp(state)),
      defeated: uniq([...state.defeated, en.id]),
      combat: null,
      msg: `击败了 ${en.name}`,
    }
    if (en.drop) next = addItem(next, en.drop)
    next = advanceQuests(next)
    persist(next)
    return next
  }

  if (hp <= 0) {
    const spawn = spawnPlace(state.map, state.regionId)
    const next: GameState = {
      ...state,
      inventory,
      hp: playerMaxHp(state),
      placeId: state.discovered[state.discovered.length - 2] || spawn.id,
      combat: null,
      msg: '你倒下了，回到上一个已发现地标。',
    }
    persist(next)
    return next
  }

  const next: GameState = {
    ...state,
    inventory,
    hp,
    combat: { enemyId: en.id, enemyHp, log },
    msg: log,
  }
  persist(next)
  return next
}

export function addItem(state: GameState, key: string): GameState {
  const total = state.inventory.reduce((n, x) => n + x.qty, 0)
  if (total >= 20) return { ...state, msg: '背包已满' }
  const inv = [...state.inventory]
  const i = inv.findIndex((x) => x.key === key)
  if (i >= 0) inv[i] = { ...inv[i], qty: inv[i].qty + 1 }
  else inv.push({ key, qty: 1 })
  return { ...state, inventory: inv, msg: `获得 ${ITEM_DEFS[key]?.name || key}` }
}

export function pickupGround(state: GameState, itemId: string): GameState {
  const g = regionOf(state).items.find((x) => x.id === itemId)
  if (!g || state.groundTaken.includes(itemId)) return { ...state, msg: '已经没有这件物品' }
  if (g.placeId !== state.placeId) return { ...state, msg: '你不在这里' }
  let next = addItem(state, g.itemKey)
  if (next.msg === '背包已满') return next
  next = { ...next, groundTaken: uniq([...next.groundTaken, itemId]) }
  persist(next)
  return next
}

export function equipItem(state: GameState, key: string): GameState {
  const def = ITEM_DEFS[key]
  if (!def || (def.kind !== 'weapon' && def.kind !== 'armor')) return { ...state, msg: '不能装备' }
  const has = state.inventory.some((x) => x.key === key && x.qty > 0)
  if (!has) return { ...state, msg: '背包里没有' }
  let inventory = state.inventory.map((x) => ({ ...x }))
  const slot = def.kind === 'weapon' ? 'weapon' : 'armor'
  const prev = state.equipped[slot]
  const take = inventory.find((x) => x.key === key)!
  take.qty -= 1
  inventory = inventory.filter((x) => x.qty > 0)
  if (prev) {
    const total = inventory.reduce((n, x) => n + x.qty, 0)
    if (total >= 20) return { ...state, msg: '背包已满，无法替换装备' }
    inventory = addItem({ ...state, inventory }, prev).inventory
  }
  const equipped = { ...state.equipped, [slot]: key }
  const max = BASE_HP + (equipped.armor && ITEM_DEFS[equipped.armor]?.hp ? ITEM_DEFS[equipped.armor].hp! : 0)
  const next = { ...state, inventory, equipped, hp: Math.min(state.hp, max), msg: `已装备 ${def.name}` }
  persist(next)
  return next
}

export function usePotion(state: GameState): GameState {
  return combatAction(
    state.combat
      ? state
      : {
          ...state,
          combat: { enemyId: '__bag__', enemyHp: 1, log: '' },
        },
    'potion',
  )
}

export function usePotionOutOfCombat(state: GameState): GameState {
  const idx = state.inventory.findIndex((x) => x.qty > 0 && (ITEM_DEFS[x.key]?.heal ?? 0) > 0)
  if (idx < 0) return { ...state, msg: '没有药水' }
  const max = playerMaxHp(state)
  if (state.hp >= max) return { ...state, msg: '生命已满' }
  const heal = ITEM_DEFS[state.inventory[idx].key].heal ?? 5
  const inventory = [...state.inventory]
  const stack = { ...inventory[idx], qty: inventory[idx].qty - 1 }
  const inv = stack.qty <= 0 ? inventory.filter((_, i) => i !== idx) : inventory.map((x, i) => (i === idx ? stack : x))
  const next = { ...state, inventory: inv, hp: Math.min(max, state.hp + heal), msg: `回复生命至 ${Math.min(max, state.hp + heal)}` }
  persist(next)
  return next
}

export function fastTravel(state: GameState, placeId: string): GameState {
  if (state.combat) return { ...state, msg: '战斗中不能传送' }
  const p = regionOf(state).places.find((x) => x.id === placeId)
  if (!p || p.kind !== 'landmark' || !p.fastTravel) return { ...state, msg: '这里不能传送' }
  if (!isDiscovered(state, placeId)) return { ...state, msg: '这里还没发现，不能传送' }
  const next = {
    ...state,
    placeId,
    revealed: revealAround(state, placeId),
    msg: `快速旅行到「${p.name}」`,
  }
  persist(next)
  return next
}

export function setWaypoint(state: GameState, x: number, y: number): GameState {
  const next = { ...state, waypoint: { x, y }, msg: '已放置路点' }
  persist(next)
  return next
}

export function clearWaypoint(state: GameState): GameState {
  const next = { ...state, waypoint: null, msg: '已删除路点' }
  persist(next)
  return next
}

export function addNote(state: GameState, x: number, y: number, title: string, body: string): GameState {
  if (state.notes.length >= 20) return { ...state, msg: '笔记最多 20 条' }
  const t = title.trim().slice(0, 20)
  const b = body.trim().slice(0, 80)
  if (!t) return { ...state, msg: '标题不能为空' }
  const next = {
    ...state,
    notes: [...state.notes, { id: `n_${Date.now()}`, x, y, title: t, body: b }],
    msg: '已添加笔记',
  }
  persist(next)
  return next
}

export function placeVisible(state: GameState, p: Place, zoom: number): boolean {
  if (p.requireQuest) {
    const step = state.questStep[p.requireQuest] ?? 0
    const q = allQuests(state).find((x) => x.id === p.requireQuest)
    if (!q || step < q.steps.length) return false
  }
  if (!isRevealed(state, p.id) && p.kind === 'poi') return false
  if (p.kind === 'poi' && zoom < 1.05) return false
  if (p.kind === 'landmark' && !state.layers.landmark) return false
  if (p.kind === 'poi' && !state.layers.poi) return false
  return true
}
