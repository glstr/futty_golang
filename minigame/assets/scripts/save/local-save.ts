import { createNewSave } from "../day/reduce";
import { AP_MAX, type Dims, type Phase, type Save, type TutorialFlags } from "../day/types";

/** Local storage key for 《大明县令》 v1 saves. */
export const STORAGE_KEY = "daming-xianling-v1";

const DIM_MIN = 0;
const DIM_MAX = 100;

const PHASES: ReadonlySet<string> = new Set(["morning", "midday", "settle"]);

export type StorageLike = {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
};

function clamp(n: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, n));
}

function isFiniteNumber(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value);
}

function isBoolean(value: unknown): value is boolean {
  return typeof value === "boolean";
}

function parseDims(raw: unknown): Dims | null {
  if (raw == null || typeof raw !== "object") return null;
  const o = raw as Record<string, unknown>;
  if (
    !isFiniteNumber(o.minxin) ||
    !isFiniteNumber(o.wanliang) ||
    !isFiniteNumber(o.jian) ||
    !isFiniteNumber(o.qingyu)
  ) {
    return null;
  }
  return {
    minxin: clamp(o.minxin, DIM_MIN, DIM_MAX),
    wanliang: clamp(o.wanliang, DIM_MIN, DIM_MAX),
    jian: clamp(o.jian, DIM_MIN, DIM_MAX),
    qingyu: clamp(o.qingyu, DIM_MIN, DIM_MAX),
  };
}

function parseTutorial(raw: unknown): TutorialFlags | null {
  if (raw == null || typeof raw !== "object") return null;
  const o = raw as Record<string, unknown>;
  if (
    !isBoolean(o.roll) ||
    !isBoolean(o.compare) ||
    !isBoolean(o.file) ||
    !isBoolean(o.settle)
  ) {
    return null;
  }
  return {
    roll: o.roll,
    compare: o.compare,
    file: o.file,
    settle: o.settle,
  };
}

function parseSaveObject(data: unknown): Save | null {
  if (data == null || typeof data !== "object" || Array.isArray(data)) {
    return null;
  }
  const o = data as Record<string, unknown>;
  if (o.v !== 1) return null;
  if (!isFiniteNumber(o.dayIndex)) return null;
  if (typeof o.phase !== "string" || !PHASES.has(o.phase)) return null;
  if (!isFiniteNumber(o.ap)) return null;
  if (!isFiniteNumber(o.apUpdatedAt)) return null;
  if (!isFiniteNumber(o.jiazi)) return null;
  if (!isFiniteNumber(o.slips)) return null;
  if (!isBoolean(o.rollCalledToday)) return null;

  const dims = parseDims(o.dims);
  if (!dims) return null;
  const tutorial = parseTutorial(o.tutorial);
  if (!tutorial) return null;

  return {
    v: 1,
    dayIndex: o.dayIndex,
    phase: o.phase as Phase,
    ap: clamp(o.ap, 0, AP_MAX),
    apUpdatedAt: o.apUpdatedAt,
    dims,
    jiazi: o.jiazi,
    slips: o.slips,
    rollCalledToday: o.rollCalledToday,
    tutorial,
  };
}

/** Serialize a Save to the JSON string stored under STORAGE_KEY. */
export function dump(save: Save): string {
  return JSON.stringify(save);
}

/**
 * Parse a raw storage string into a Save.
 * Missing, unreadable, or wrong-version documents become a new save.
 * Out-of-range 行动点 and 四维 are clamped on read.
 */
export function load(raw: string | null | undefined, now: number): Save {
  if (raw == null || raw === "") {
    return createNewSave(now);
  }
  try {
    const parsed = parseSaveObject(JSON.parse(raw));
    if (!parsed) return createNewSave(now);
    return parsed;
  } catch {
    return createNewSave(now);
  }
}

/** Read save from injected storage (tests / Cocos localStorage adapter). */
export function loadFromStorage(storage: StorageLike, now: number): Save {
  return load(storage.getItem(STORAGE_KEY), now);
}

/** Persist save to injected storage under STORAGE_KEY. */
export function saveToStorage(storage: StorageLike, save: Save): void {
  storage.setItem(STORAGE_KEY, dump(save));
}
