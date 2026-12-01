import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { createNewSave } from "../../assets/scripts/day/reduce";
import type { Save } from "../../assets/scripts/day/types";
import { STORAGE_KEY, dump, load, loadFromStorage, saveToStorage } from "../../assets/scripts/save/local-save";
import type { StorageLike } from "../../assets/scripts/save/local-save";

const T0 = 1_700_000_000_000;

function memoryStorage(initial: Record<string, string | null> = {}): StorageLike {
  const store = new Map<string, string>();
  for (const [k, v] of Object.entries(initial)) {
    if (v != null) store.set(k, v);
  }
  return {
    getItem(key: string) {
      return store.has(key) ? store.get(key)! : null;
    },
    setItem(key: string, value: string) {
      store.set(key, value);
    },
  };
}

describe("本地存档 local-save", () => {
  it("STORAGE_KEY is daming-xianling-v1", () => {
    assert.equal(STORAGE_KEY, "daming-xianling-v1");
  });

  it("round-trip dump/load preserves day/phase/ap/apUpdatedAt/dims/jiazi/slips/rollCalledToday/tutorial", () => {
    const save: Save = {
      v: 1,
      dayIndex: 3,
      phase: "midday",
      ap: 5,
      apUpdatedAt: T0 + 60_000,
      dims: { minxin: 40, wanliang: 55, jian: 70, qingyu: 88 },
      jiazi: 85,
      slips: 4,
      rollCalledToday: true,
      tutorial: { roll: true, compare: true, file: true, settle: false },
    };

    const raw = dump(save);
    const restored = load(raw, T0 + 120_000);

    assert.equal(restored.v, 1);
    assert.equal(restored.dayIndex, 3);
    assert.equal(restored.phase, "midday");
    assert.equal(restored.ap, 5);
    assert.equal(restored.apUpdatedAt, T0 + 60_000);
    assert.deepEqual(restored.dims, { minxin: 40, wanliang: 55, jian: 70, qingyu: 88 });
    assert.equal(restored.jiazi, 85);
    assert.equal(restored.slips, 4);
    assert.equal(restored.rollCalledToday, true);
    assert.deepEqual(restored.tutorial, {
      roll: true,
      compare: true,
      file: true,
      settle: false,
    });
  });

  it("missing, unreadable, or wrong-version raw becomes a new save", () => {
    const fresh = createNewSave(T0);

    assert.deepEqual(load(null, T0), fresh);
    assert.deepEqual(load(undefined, T0), fresh);
    assert.deepEqual(load("", T0), fresh);
    assert.deepEqual(load("{not-json", T0), fresh);
    assert.deepEqual(load(JSON.stringify({ v: 2, dayIndex: 9 }), T0), fresh);
    assert.deepEqual(load(JSON.stringify({ v: 0 }), T0), fresh);
    assert.deepEqual(load("null", T0), fresh);
    assert.deepEqual(load("[]", T0), fresh);
  });

  it("clamps out-of-range 行动点 and 四维 on read", () => {
    const raw = dump({
      v: 1,
      dayIndex: 2,
      phase: "morning",
      ap: 99,
      apUpdatedAt: T0,
      dims: { minxin: -5, wanliang: 150, jian: 0, qingyu: 100 },
      jiazi: 100,
      slips: 0,
      rollCalledToday: false,
      tutorial: { roll: false, compare: false, file: false, settle: false },
    });

    const restored = load(raw, T0);
    assert.equal(restored.ap, 8);
    assert.deepEqual(restored.dims, {
      minxin: 0,
      wanliang: 100,
      jian: 0,
      qingyu: 100,
    });

    const lowAp = load(
      dump({
        ...createNewSave(T0),
        ap: -3,
        dims: { minxin: 10, wanliang: 20, jian: 30, qingyu: 40 },
      }),
      T0,
    );
    assert.equal(lowAp.ap, 0);
  });

  it("storage adapter reads and writes under STORAGE_KEY without WeChat", () => {
    const storage = memoryStorage();
    const save: Save = {
      ...createNewSave(T0),
      dayIndex: 4,
      phase: "settle",
      ap: 2,
      slips: 1,
      rollCalledToday: true,
      tutorial: { roll: true, compare: true, file: true, settle: true },
    };

    saveToStorage(storage, save);
    assert.equal(storage.getItem(STORAGE_KEY), dump(save));

    const restored = loadFromStorage(storage, T0 + 1);
    assert.deepEqual(restored, save);

    const empty = memoryStorage();
    assert.deepEqual(loadFromStorage(empty, T0), createNewSave(T0));

    const corrupt = memoryStorage({ [STORAGE_KEY]: "{broken" });
    assert.deepEqual(loadFromStorage(corrupt, T0), createNewSave(T0));
  });
});
