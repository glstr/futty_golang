import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { createNewSave, reduce } from "./reduce";
import type { Save, TutorialFlags } from "./types";

const T0 = 1_700_000_000_000;
const THIRTY_MIN = 30 * 60 * 1000;

const TUTORIAL_DONE: TutorialFlags = {
  roll: true,
  compare: true,
  file: true,
  settle: true,
};

describe("一日县政 day skeleton and 行动点", () => {
  it("new save starts on day 1 morning with 8 行动点", () => {
    const save = createNewSave(T0);
    assert.equal(save.dayIndex, 1);
    assert.equal(save.phase, "morning");
    assert.equal(save.ap, 8);
    assert.equal(save.apUpdatedAt, T0);
  });

  it("过堂鼓 advances morning → midday → settle without changing 行动点", () => {
    const save = createNewSave(T0);
    const spent: Save = { ...save, ap: 5, apUpdatedAt: T0 };

    const midday = reduce(spent, { type: "drum" }, T0);
    assert.equal(midday.phase, "midday");
    assert.equal(midday.ap, 5);

    const settle = reduce(midday, { type: "drum" }, T0);
    assert.equal(settle.phase, "settle");
    assert.equal(settle.ap, 5);
  });

  it("日结 advances day, returns to morning, resets 行动点 to 8 and regen clock", () => {
    let save: Save = { ...createNewSave(T0), tutorial: TUTORIAL_DONE };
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
    let save: Save = {
      ...createNewSave(T0),
      ap: 0,
      apUpdatedAt: T0,
      tutorial: TUTORIAL_DONE,
    };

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
  it("new save refuses compare, file, settle, and court acts until roll call", () => {
    const save = createNewSave(T0);

    assert.deepEqual(reduce(save, { type: "compare" }, T0), save);
    assert.deepEqual(reduce(save, { type: "file" }, T0), save);
    assert.deepEqual(reduce(save, { type: "courtAct", cost: 1 }, T0), save);

    const atSettle = reduce(reduce(save, { type: "drum" }, T0), { type: "drum" }, T0);
    assert.equal(atSettle.phase, "settle");
    assert.deepEqual(reduce(atSettle, { type: "settle" }, T0), atSettle);
  });

  it("roll call is free, once per game-day; second roll is a no-op", () => {
    const save = createNewSave(T0);
    const after = reduce(save, { type: "rollCall" }, T0);

    assert.equal(after.ap, 8);
    assert.equal(after.rollCalledToday, true);
    assert.equal(after.tutorial.roll, true);
    assert.equal(after.tutorial.compare, false);

    const again = reduce(after, { type: "rollCall" }, T0);
    assert.deepEqual(again, after);
  });

  it("after roll call, compare is required before file or settle", () => {
    let save = reduce(createNewSave(T0), { type: "rollCall" }, T0);

    const midday = reduce(save, { type: "drum" }, T0);
    assert.deepEqual(reduce(midday, { type: "file" }, T0), midday);

    const atSettle = reduce(midday, { type: "drum" }, T0);
    assert.deepEqual(reduce(atSettle, { type: "settle" }, T0), atSettle);

    save = reduce(save, { type: "compare" }, T0);
    assert.equal(save.tutorial.compare, true);
    assert.equal(save.tutorial.file, false);
  });

  it("after compare, file is required before settle; then settle completes the gate", () => {
    let save = createNewSave(T0);
    save = reduce(save, { type: "rollCall" }, T0);
    save = reduce(save, { type: "compare" }, T0);

    // file refused in morning / before midday
    assert.deepEqual(reduce(save, { type: "file" }, T0), save);

    save = reduce(save, { type: "drum" }, T0);
    assert.equal(save.phase, "midday");

    const prematureSettle = reduce(reduce(save, { type: "drum" }, T0), { type: "settle" }, T0);
    assert.equal(prematureSettle.dayIndex, 1);
    assert.equal(prematureSettle.tutorial.settle, false);

    save = reduce(save, { type: "file" }, T0);
    assert.equal(save.tutorial.file, true);

    save = reduce(save, { type: "drum" }, T0);
    assert.equal(save.phase, "settle");

    const settled = reduce(save, { type: "settle" }, T0);
    assert.equal(settled.dayIndex, 2);
    assert.equal(settled.phase, "morning");
    assert.equal(settled.rollCalledToday, false);
    assert.deepEqual(settled.tutorial, TUTORIAL_DONE);
  });

  it("after first successful settle, later days are not force-ordered", () => {
    let save: Save = {
      ...createNewSave(T0),
      dayIndex: 2,
      tutorial: TUTORIAL_DONE,
      rollCalledToday: false,
    };

    // Day 2: can drum and settle without roll/compare/file
    save = reduce(save, { type: "drum" }, T0);
    save = reduce(save, { type: "drum" }, T0);
    const settled = reduce(save, { type: "settle" }, T0);
    assert.equal(settled.dayIndex, 3);
    assert.equal(settled.phase, "morning");
    assert.deepEqual(settled.tutorial, TUTORIAL_DONE);

    // Day 2 morning: compare/file still phase-gated, but not tutorial-ordered
    let free: Save = {
      ...createNewSave(T0),
      dayIndex: 2,
      tutorial: TUTORIAL_DONE,
    };
    const compared = reduce(free, { type: "compare" }, T0);
    assert.equal(compared.tutorial.compare, true);

    free = reduce(free, { type: "drum" }, T0);
    const filed = reduce(free, { type: "file" }, T0);
    assert.equal(filed.tutorial.file, true);

    // court acts available after tutorial
    const spent = reduce(
      { ...createNewSave(T0), tutorial: TUTORIAL_DONE },
      { type: "courtAct", cost: 1 },
      T0,
    );
    assert.equal(spent.ap, 7);
  });
});
