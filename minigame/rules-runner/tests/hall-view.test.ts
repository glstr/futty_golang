import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { createNewSave, reduce } from "../../assets/scripts/day/reduce";
import type { Save } from "../../assets/scripts/day/types";
import { STORAGE_KEY, type StorageLike } from "../../assets/scripts/save/local-save";
import {
  actionForButton,
  buildHallView,
  canAct,
  commitHallAction,
  todoText,
  type HallTab,
} from "../../assets/scripts/ui/hall-view";

const T0 = 1_700_000_000_000;

function memoryStorage(seed: Record<string, string> = {}): StorageLike {
  const data = { ...seed };
  return {
    getItem(key: string) {
      return key in data ? data[key]! : null;
    },
    setItem(key: string, value: string) {
      data[key] = value;
    },
  };
}

describe("hall view-model", () => {
  it("exposes only morning / midday / settle tabs", () => {
    const view = buildHallView(createNewSave(T0), "morning", T0);
    assert.deepEqual(
      view.tabs.map((t) => t.id),
      ["morning", "midday", "settle"],
    );
    assert.deepEqual(
      view.tabs.map((t) => t.label),
      ["早堂", "中堂", "日结"],
    );
  });

  it("top bar mirrors day, phase, 行动点, 四维, 家资, slips", () => {
    const save = createNewSave(T0);
    const view = buildHallView(save, "morning", T0);
    assert.equal(view.dayIndex, 1);
    assert.equal(view.phaseLabel, "早堂");
    assert.equal(view.ap, 8);
    assert.deepEqual(view.dims, save.dims);
    assert.equal(view.jiazi, 100);
    assert.equal(view.slips, 0);
  });

  it("待办 follows first-day gate then free-play phase hints", () => {
    let s = createNewSave(T0);
    assert.equal(todoText(s), "点卯");

    s = reduce(s, { type: "rollCall" }, T0);
    assert.equal(todoText(s), "早堂比较");

    s = reduce(s, { type: "compare", choice: "strict" }, T0);
    assert.equal(todoText(s), "中堂放告");

    s = reduce(s, { type: "drum" }, T0);
    s = reduce(s, { type: "file" }, T0);
    assert.equal(todoText(s), "日结");

    s = reduce(s, { type: "drum" }, T0);
    s = reduce(s, { type: "settle" }, T0);
    assert.equal(todoText(s), "公文");

    // First-day 放告 left slips; free-play midday prefers 户婚 when slips remain.
    s = reduce(s, { type: "drum" }, T0);
    assert.equal(todoText(s), "户婚纠葛");

    s = { ...s, slips: 0 };
    assert.equal(todoText(s), "放告");

    s = reduce(s, { type: "drum" }, T0);
    assert.equal(todoText(s), "日结");
  });

  it("morning tab lists 点卯, 公文, 比较, and 过堂鼓", () => {
    const view = buildHallView(createNewSave(T0), "morning", T0);
    assert.deepEqual(
      view.buttons.map((b) => b.id),
      [
        "rollCall",
        "signApprove",
        "signReject",
        "signRefer",
        "compareStrict",
        "compareLenient",
        "compareRunners",
        "drum",
      ],
    );
  });

  it("midday tab lists 放告, 户婚 verdicts, and 过堂鼓", () => {
    const view = buildHallView(createNewSave(T0), "midday", T0);
    assert.deepEqual(
      view.buttons.map((b) => b.id),
      [
        "file",
        "caseDivorce",
        "caseReconcile",
        "caseRefuse",
        "drum",
      ],
    );
  });

  it("settle tab lists only 日结", () => {
    const view = buildHallView(createNewSave(T0), "settle", T0);
    assert.deepEqual(
      view.buttons.map((b) => b.id),
      ["settle"],
    );
  });

  it("new-save morning enables 点卯; blocks 过堂鼓/compare/公文 until gate allows", () => {
    const view = buildHallView(createNewSave(T0), "morning", T0);
    const byId = Object.fromEntries(view.buttons.map((b) => [b.id, b.enabled]));
    assert.equal(byId.rollCall, true);
    assert.equal(byId.drum, false);
    assert.equal(byId.compareStrict, false);
    assert.equal(byId.signApprove, false);
    assert.equal(canAct(createNewSave(T0), { type: "settle" }, T0), false);
  });

  it("buildHallView applies 行动点 regen before showing AP and enabling buttons", () => {
    const THIRTY_MIN = 30 * 60 * 1000;
    const save: Save = {
      ...createNewSave(T0),
      tutorial: { roll: true, compare: true, file: true, settle: true },
      ap: 5,
      apUpdatedAt: T0,
    };
    const view = buildHallView(save, "morning", T0 + THIRTY_MIN);
    assert.equal(view.ap, 6);
    assert.equal(save.ap, 5);

    const low: Save = { ...save, ap: 0, apUpdatedAt: T0 };
    const beforeRegen = buildHallView(low, "morning", T0);
    assert.equal(beforeRegen.ap, 0);
    assert.equal(
      beforeRegen.buttons.find((b) => b.id === "signApprove")!.enabled,
      false,
    );

    const afterRegen = buildHallView(low, "morning", T0 + THIRTY_MIN);
    assert.equal(afterRegen.ap, 1);
    assert.equal(
      afterRegen.buttons.find((b) => b.id === "signApprove")!.enabled,
      true,
    );
  });

  it("maps button ids to reduce actions", () => {
    assert.deepEqual(actionForButton("rollCall"), { type: "rollCall" });
    assert.deepEqual(actionForButton("compareStrict"), {
      type: "compare",
      choice: "strict",
    });
    assert.deepEqual(actionForButton("signReject"), {
      type: "signDocument",
      choice: "reject",
    });
    assert.deepEqual(actionForButton("file"), { type: "file" });
    assert.deepEqual(actionForButton("caseDivorce"), {
      type: "case",
      verdict: "判离",
    });
    assert.deepEqual(actionForButton("drum"), { type: "drum" });
    assert.deepEqual(actionForButton("settle"), { type: "settle" });
  });

  it("commitHallAction persists legal acts and leaves illegal acts unchanged on disk", () => {
    const storage = memoryStorage();
    let save = createNewSave(T0);

    // Illegal: compare before 点卯 — save should not advance tutorial.
    save = commitHallAction(storage, save, "compareStrict", T0);
    assert.equal(save.tutorial.roll, false);
    assert.equal(save.tutorial.compare, false);
    assert.ok(storage.getItem(STORAGE_KEY));

    save = commitHallAction(storage, save, "rollCall", T0);
    assert.equal(save.tutorial.roll, true);
    assert.equal(todoText(save), "早堂比较");

    const raw = storage.getItem(STORAGE_KEY)!;
    assert.match(raw, /"roll":true/);
  });

  it("buildHallView keeps selected tab even when phase differs", () => {
    const save: Save = { ...createNewSave(T0), phase: "morning" };
    const tab: HallTab = "settle";
    const view = buildHallView(save, tab, T0);
    assert.equal(view.selectedTab, "settle");
    assert.equal(view.phaseLabel, "早堂");
  });
});
