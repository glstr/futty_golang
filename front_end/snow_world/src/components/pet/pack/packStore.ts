import type { PetPackMeta } from '../types'

const DB_NAME = 'snow_pet'
const DB_VER = 1
const PACKS = 'packs'
const ACTIVE = 'active'

export type StoredPack = {
  meta: PetPackMeta
  blobs: Record<string, Blob>
}

function openDb(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, DB_VER)
    req.onerror = () => reject(req.error ?? new Error('idb open failed'))
    req.onsuccess = () => resolve(req.result)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(PACKS)) db.createObjectStore(PACKS)
      if (!db.objectStoreNames.contains(ACTIVE)) db.createObjectStore(ACTIVE)
    }
  })
}

function txDone(tx: IDBTransaction): Promise<void> {
  return new Promise((resolve, reject) => {
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error ?? new Error('idb tx failed'))
    tx.onabort = () => reject(tx.error ?? new Error('idb tx aborted'))
  })
}

export async function savePack(pack: StoredPack): Promise<void> {
  const db = await openDb()
  const tx = db.transaction(PACKS, 'readwrite')
  tx.objectStore(PACKS).put(pack, pack.meta.id)
  await txDone(tx)
  db.close()
}

export async function getPack(id: string): Promise<StoredPack | null> {
  const db = await openDb()
  const tx = db.transaction(PACKS, 'readonly')
  const req = tx.objectStore(PACKS).get(id)
  const row = await new Promise<StoredPack | undefined>((resolve, reject) => {
    req.onsuccess = () => resolve(req.result as StoredPack | undefined)
    req.onerror = () => reject(req.error)
  })
  await txDone(tx)
  db.close()
  return row ?? null
}

export async function deletePack(id: string): Promise<void> {
  const db = await openDb()
  const tx = db.transaction([PACKS, ACTIVE], 'readwrite')
  tx.objectStore(PACKS).delete(id)
  const activeReq = tx.objectStore(ACTIVE).get('current')
  await new Promise<void>((resolve, reject) => {
    activeReq.onsuccess = () => {
      const cur = activeReq.result as { packId?: string } | undefined
      if (cur?.packId === id) tx.objectStore(ACTIVE).delete('current')
      resolve()
    }
    activeReq.onerror = () => reject(activeReq.error)
  })
  await txDone(tx)
  db.close()
}

export async function setActivePackId(packId: string | null): Promise<void> {
  const db = await openDb()
  const tx = db.transaction(ACTIVE, 'readwrite')
  if (packId) tx.objectStore(ACTIVE).put({ packId }, 'current')
  else tx.objectStore(ACTIVE).delete('current')
  await txDone(tx)
  db.close()
}

export async function getActivePackId(): Promise<string | null> {
  const db = await openDb()
  const tx = db.transaction(ACTIVE, 'readonly')
  const req = tx.objectStore(ACTIVE).get('current')
  const row = await new Promise<{ packId?: string } | undefined>((resolve, reject) => {
    req.onsuccess = () => resolve(req.result as { packId?: string } | undefined)
    req.onerror = () => reject(req.error)
  })
  await txDone(tx)
  db.close()
  return row?.packId ?? null
}

export async function listPackIds(): Promise<string[]> {
  const db = await openDb()
  const tx = db.transaction(PACKS, 'readonly')
  const req = tx.objectStore(PACKS).getAllKeys()
  const keys = await new Promise<IDBValidKey[]>((resolve, reject) => {
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  })
  await txDone(tx)
  db.close()
  return keys.map(String)
}

export function totalBlobBytes(blobs: Record<string, Blob>): number {
  return Object.values(blobs).reduce((n, b) => n + b.size, 0)
}
