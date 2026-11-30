import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { createNewSave, nextRequired, reduce } from "./reduce";
import type { Save } from "./types";

const T0 = 1_700_000_000_000;
const THIRTY_MIN = 30 * 60 * 1000;

function freePlay(save: Save): Save {
  return {
    ...save,
    tutorial: { roll: true, compare: true, file: true, settle: true },
  };
}

function finishFirstDay(save: Save, now: number): Save {
  let s = save;
  s = reduce(s, { type: "rollCall" }, now);
  s = reduce(s, { type: "compare" }, now);
  s = reduce(s, { type: "drum" }, now);
  s = reduce(s, { type: "file" }, now);
  s = reduce(s, { type: "drum" }, now);
  s = reduce(s, { type: "settle" }, now);
  return s;
}

describe("一日县政 day skeleton and 行动点", () => {
  it("new save starts on day 1 morning with 8 行动点", () => {
    const save = createNewSave(T0);
    assert.equal(save.dayIndex, 1);
    assert.equal(save.phase, "morning");
    assert.equal(save.ap, 8);
    assert.equal(save.apUpdatedAt, T0);
  });

  it("过堂鼓 advances morning → midday → settle without changing 行动点", () => {
    const save = freePlay(createNewSave(T0));
    const spent: Save = { ...save, ap: 5, apUpdatedAt: T0 };

    const midday = reduce(spent, { type: "drum" }, T0);
    assert.equal(midday.phase, "midday");
    assert.equal(midday.ap, 5);

    const settle = reduce(midday, { type: "drum" }, T0);
    assert.equal(settle.phase, "settle");
    assert.equal(settle.ap, 5);
  });

  it("日结 advances day, returns to morning, resets 行动点 to 8 and regen clock", () => {
    let save = freePlay(createNewSave(T0));
    save = reduce(save, { type: "drum" }, T0);
    save = reduce(save, { type: "drum" }, T0);
    save = { ...save, ap: 3, apUpdatedAt: T0 - THIRTY_MIN };

    const next = reduce(save, { type: "settle" }, T0 + 1000);
    assert.equal(next.dayIndex, 2);
    assert.equal(next.phase, "morning");
    assert.equal(next.ap, 8);
    assert.equal(next.apUpdatedAt, T0 + 1000);
  });

  it("full 30 minutes offline adds 1 行动点, partial adds none, never above 8", () => {
    const low: Save = {
      ...createNewSave(T0),
      ap: 5,
      apUpdatedAt: T0,
    };

    const afterPartial = reduce(low, { type: "noop" }, T0 + THIRTY_MIN - 1);
    assert.equal(afterPartial.ap, 5);

    const afterOne = reduce(low, { type: "noop" }, T0 + THIRTY_MIN);
    assert.equal(afterOne.ap, 6);
    assert.equal(afterOne.apUpdatedAt, T0 + THIRTY_MIN);

    const afterTwo = reduce(low, { type: "noop" }, T0 + 2 * THIRTY_MIN);
    assert.equal(afterTwo.ap, 7);

    const nearCap: Save = { ...low, ap: 7 };
    const capped = reduce(nearCap, { type: "noop" }, T0 + 3 * THIRTY_MIN);
    assert.equal(capped.ap, 8);
  });

  it("行动点 0 blocks court acts but still allows 过堂鼓 and 日结", () => {
    let save: Save = freePlay({
      ...createNewSave(T0),
      ap: 0,
      apUpdatedAt: T0,
    });

    const blocked = reduce(save, { type: "courtAct", cost: 1 }, T0);
    assert.equal(blocked.ap, 0);
    assert.equal(blocked.phase, "morning");
    assert.deepEqual(blocked, save);

    const midday = reduce(save, { type: "drum" }, T0);
    assert.equal(midday.phase, "midday");
    assert.equal(midday.ap, 0);

    const settlePhase = reduce(midday, { type: "drum" }, T0);
    assert.equal(settlePhase.phase, "settle");

    const settled = reduce(settlePhase, { type: "settle" }, T0);
    assert.equal(settled.dayIndex, 2);
    assert.equal(settled.ap, 8);
  });
});

describe("首日门禁", () => {
  it("new save requires 点卯 first; compare/file/settle/courtAct are refused", () => {
    const save = createNewSave(T0);
    assert.equal(nextRequired(save), "roll");

    assert.deepEqual(reduce(save, { type: "compare" }, T0), save);
    assert.deepEqual(reduce(save, { type: "file" }, T0), save);
    assert.deepEqual(reduce(save, { type: "settle" }, T0), save);
    assert.deepEqual(reduce(save, { type: "courtAct", cost: 1 }, T0), save);

    const afterRoll = reduce(save, { type: "rollCall" }, T0);
    assert.equal(afterRoll.tutorial.roll, true);
    assert.equal(afterRoll.rollCalledToday, true);
    assert.equal(afterRoll.ap, 8);
    assert.equal(nextRequired(afterRoll), "compare");
  });

  it("after 点卯 must compare then file then settle; skipping is refused", () => {
    let s = reduce(createNewSave(T0), { type: "rollCall" }, T0);

    assert.deepEqual(reduce(s, { type: "file" }, T0), s);
    assert.deepEqual(reduce(s, { type: "settle" }, T0), s);

    s = reduce(s, { type: "compare" }, T0);
    assert.equal(s.tutorial.compare, true);
    assert.equal(s.ap, 7);
    assert.equal(nextRequired(s), "file");

    assert.deepEqual(reduce(s, { type: "settle" }, T0), s);
    assert.deepEqual(reduce(s, { type: "compare" }, T0), s);

    s = reduce(s, { type: "drum" }, T0);
    assert.equal(s.phase, "midday");
    s = reduce(s, { type: "file" }, T0);
    assert.equal(s.tutorial.file, true);
    assert.equal(s.ap, 6);
    assert.equal(nextRequired(s), "settle");

    assert.deepEqual(reduce(s, { type: "file" }, T0), s);
    s = reduce(s, { type: "drum" }, T0);
    assert.equal(s.phase, "settle");
    s = reduce(s, { type: "settle" }, T0);
    assert.equal(s.tutorial.settle, true);
    assert.equal(s.dayIndex, 2);
    assert.equal(nextRequired(s), null);
  });

  it("点卯 is free once per game-day; second roll same day is no-op", () => {
    let s = reduce(createNewSave(T0), { type: "rollCall" }, T0);
    const again = reduce(s, { type: "rollCall" }, T0);
    assert.deepEqual(again, s);

    s = finishFirstDay(createNewSave(T0), T0);
    assert.equal(s.rollCalledToday, false);
    const day2Roll = reduce(s, { type: "rollCall" }, T0);
    assert.equal(day2Roll.rollCalledToday, true);
    assert.equal(day2Roll.ap, 8);
    const day2Again = reduce(day2Roll, { type: "rollCall" }, T0);
    assert.deepEqual(day2Again, day2Roll);
  });

  it("after first-day settle, later days are not force-ordered", () => {
    const s = finishFirstDay(createNewSave(T0), T0);
    assert.equal(nextRequired(s), null);
    assert.equal(s.phase, "morning");

    const filedEarly = reduce(s, { type: "file" }, T0);
    assert.deepEqual(filedEarly, s);

    const compared = reduce(s, { type: "compare" }, T0);
    assert.equal(compared.ap, 7);
    assert.equal(compared.tutorial.settle, true);

    const midday = reduce(compared, { type: "drum" }, T0);
    const filed = reduce(midday, { type: "file" }, T0);
    assert.equal(filed.ap, 6);
  });
});
