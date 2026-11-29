import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { createNewSave, reduce } from "./reduce";
import type { Save } from "./types";

const T0 = 1_700_000_000_000;
const THIRTY_MIN = 30 * 60 * 1000;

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
    let save = createNewSave(T0);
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
