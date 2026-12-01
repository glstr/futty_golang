import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { COMPARE_EFFECTS, DOCUMENT_EFFECTS } from "../../assets/scripts/day/deltas";
import { createNewSave, nextRequired, reduce } from "../../assets/scripts/day/reduce";
import type { Save } from "../../assets/scripts/day/types";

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
  s = reduce(s, { type: "compare", choice: "strict" }, now);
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

  it("行动点 0 blocks morning 公文 but still allows 过堂鼓 and 日结", () => {
    let save: Save = freePlay({
      ...createNewSave(T0),
      ap: 0,
      apUpdatedAt: T0,
    });

    const blocked = reduce(save, { type: "signDocument", choice: "approve" }, T0);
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
  it("new save requires 点卯 first; compare/file/settle/drum are refused", () => {
    const save = createNewSave(T0);
    assert.equal(nextRequired(save), "roll");

    assert.deepEqual(reduce(save, { type: "compare", choice: "strict" }, T0), save);
    assert.deepEqual(reduce(save, { type: "file" }, T0), save);
    assert.deepEqual(reduce(save, { type: "settle" }, T0), save);
    assert.deepEqual(reduce(save, { type: "drum" }, T0), save);
    assert.deepEqual(
      reduce(save, { type: "signDocument", choice: "approve" }, T0),
      save,
    );

    const afterRoll = reduce(save, { type: "rollCall" }, T0);
    assert.equal(afterRoll.tutorial.roll, true);
    assert.equal(afterRoll.rollCalledToday, true);
    assert.equal(afterRoll.ap, 8);
    assert.equal(nextRequired(afterRoll), "compare");
  });

  it("after 点卯 过堂鼓 is refused until compare; after compare drum reaches midday for 放告", () => {
    let s = reduce(createNewSave(T0), { type: "rollCall" }, T0);
    assert.equal(nextRequired(s), "compare");
    assert.deepEqual(reduce(s, { type: "drum" }, T0), s);

    s = reduce(s, { type: "compare", choice: "strict" }, T0);
    assert.equal(nextRequired(s), "file");
    assert.equal(s.phase, "morning");

    const midday = reduce(s, { type: "drum" }, T0);
    assert.equal(midday.phase, "midday");
    assert.deepEqual(reduce(midday, { type: "drum" }, T0), midday);

    const filed = reduce(midday, { type: "file" }, T0);
    assert.equal(nextRequired(filed), "settle");
    const settlePhase = reduce(filed, { type: "drum" }, T0);
    assert.equal(settlePhase.phase, "settle");
  });

  it("after 点卯 must compare then file then settle; skipping is refused", () => {
    let s = reduce(createNewSave(T0), { type: "rollCall" }, T0);

    assert.deepEqual(reduce(s, { type: "file" }, T0), s);
    assert.deepEqual(reduce(s, { type: "settle" }, T0), s);

    s = reduce(s, { type: "compare", choice: "strict" }, T0);
    assert.equal(s.tutorial.compare, true);
    assert.equal(s.ap, 7);
    assert.equal(s.dims.wanliang, 76);
    assert.equal(s.dims.minxin, 53);
    assert.equal(nextRequired(s), "file");

    assert.deepEqual(reduce(s, { type: "settle" }, T0), s);
    assert.deepEqual(reduce(s, { type: "compare", choice: "strict" }, T0), s);

    s = reduce(s, { type: "drum" }, T0);
    assert.equal(s.phase, "midday");
    s = reduce(s, { type: "file" }, T0);
    assert.equal(s.tutorial.file, true);
    assert.equal(s.ap, 6);
    assert.equal(s.slips, 3);
    assert.equal(s.dims.jian, 63);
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

  it("点卯 is refused outside morning court", () => {
    let s = freePlay(createNewSave(T0));
    s = reduce(s, { type: "drum" }, T0);
    assert.equal(s.phase, "midday");
    assert.deepEqual(reduce(s, { type: "rollCall" }, T0), s);

    s = reduce(s, { type: "drum" }, T0);
    assert.equal(s.phase, "settle");
    assert.deepEqual(reduce(s, { type: "rollCall" }, T0), s);
  });

  it("after first-day settle, later days are not force-ordered", () => {
    const s = finishFirstDay(createNewSave(T0), T0);
    assert.equal(nextRequired(s), null);
    assert.equal(s.phase, "morning");

    const filedEarly = reduce(s, { type: "file" }, T0);
    assert.deepEqual(filedEarly, s);

    const compared = reduce(s, { type: "compare", choice: "strict" }, T0);
    assert.equal(compared.ap, 7);
    assert.equal(compared.tutorial.settle, true);

    const midday = reduce(compared, { type: "drum" }, T0);
    const filed = reduce(midday, { type: "file" }, T0);
    assert.equal(filed.ap, 6);
  });
});

describe("早堂公文与比较", () => {
  it("准发 raises 完粮 by 4 and spends 1 行动点", () => {
    const save = freePlay(createNewSave(T0));
    const next = reduce(save, { type: "signDocument", choice: "approve" }, T0);
    assert.equal(next.ap, 7);
    assert.equal(next.dims.wanliang, 64);
    assert.equal(next.dims.minxin, 60);
    assert.equal(next.dims.jian, 60);
    assert.equal(next.dims.qingyu, 60);
  });

  it("驳回 lowers 积案 by 5 and 民心 by 3, spends 1 行动点", () => {
    const save = freePlay(createNewSave(T0));
    const next = reduce(save, { type: "signDocument", choice: "reject" }, T0);
    assert.equal(next.ap, 7);
    assert.equal(next.dims.jian, 55);
    assert.equal(next.dims.minxin, 57);
    assert.equal(next.dims.wanliang, 60);
    assert.equal(next.dims.qingyu, 60);
  });

  it("请示 raises only 清誉 by 2, spends 1 行动点", () => {
    const save = freePlay(createNewSave(T0));
    const next = reduce(save, { type: "signDocument", choice: "refer" }, T0);
    assert.equal(next.ap, 7);
    assert.equal(next.dims.qingyu, 62);
    assert.equal(next.dims.minxin, 60);
    assert.equal(next.dims.wanliang, 60);
    assert.equal(next.dims.jian, 60);
  });

  it("严比 raises 完粮 by 16, lowers 民心 by 7, spends 1 行动点", () => {
    const save = freePlay(createNewSave(T0));
    const next = reduce(save, { type: "compare", choice: "strict" }, T0);
    assert.equal(next.ap, 7);
    assert.equal(next.dims.wanliang, 76);
    assert.equal(next.dims.minxin, 53);
    assert.equal(next.dims.jian, 60);
    assert.equal(next.dims.qingyu, 60);
  });

  it("宽限 lowers 完粮 by 8 and raises 民心 by 8, spends 1 行动点", () => {
    const save = freePlay(createNewSave(T0));
    const next = reduce(save, { type: "compare", choice: "lenient" }, T0);
    assert.equal(next.ap, 7);
    assert.equal(next.dims.wanliang, 52);
    assert.equal(next.dims.minxin, 68);
  });

  it("差役督催 raises 完粮 by 8 and lowers 家资 by 5, spends 1 行动点", () => {
    const save = freePlay(createNewSave(T0));
    const next = reduce(save, { type: "compare", choice: "runners" }, T0);
    assert.equal(next.ap, 7);
    assert.equal(next.dims.wanliang, 68);
    assert.equal(next.jiazi, 95);
    assert.equal(next.dims.minxin, 60);
  });

  it("四维 clamp to 0–100; 家资 is not clamped like 四维", () => {
    const low = freePlay({
      ...createNewSave(T0),
      dims: { minxin: 2, wanliang: 98, jian: 3, qingyu: 99 },
      jiazi: 3,
    });
    const afterStrict = reduce(low, { type: "compare", choice: "strict" }, T0);
    assert.equal(afterStrict.dims.wanliang, 100);
    assert.equal(afterStrict.dims.minxin, 0);

    const afterReject = reduce(low, { type: "signDocument", choice: "reject" }, T0);
    assert.equal(afterReject.dims.jian, 0);
    assert.equal(afterReject.dims.minxin, 0);

    const afterRunners = reduce(low, { type: "compare", choice: "runners" }, T0);
    assert.equal(afterRunners.jiazi, -2);

    const highQingyu = freePlay({
      ...createNewSave(T0),
      dims: { minxin: 60, wanliang: 60, jian: 60, qingyu: 99 },
    });
    const afterRefer = reduce(
      highQingyu,
      { type: "signDocument", choice: "refer" },
      T0,
    );
    assert.equal(afterRefer.dims.qingyu, 100);
  });

  it("morning acts are refused outside morning court", () => {
    let save = freePlay(createNewSave(T0));
    save = reduce(save, { type: "drum" }, T0);
    assert.equal(save.phase, "midday");

    assert.deepEqual(
      reduce(save, { type: "signDocument", choice: "approve" }, T0),
      save,
    );
    assert.deepEqual(
      reduce(save, { type: "compare", choice: "strict" }, T0),
      save,
    );
  });

  it("first-day gate still blocks 公文 until free play; gate compare applies 严比", () => {
    let s = reduce(createNewSave(T0), { type: "rollCall" }, T0);
    assert.equal(nextRequired(s), "compare");

    assert.deepEqual(
      reduce(s, { type: "signDocument", choice: "approve" }, T0),
      s,
    );

    s = reduce(s, { type: "compare", choice: "strict" }, T0);
    assert.equal(s.tutorial.compare, true);
    assert.equal(s.ap, 7);
    assert.equal(s.dims.wanliang, 76);
    assert.equal(s.dims.minxin, 53);
  });

  it("no morning option raises 民心、完粮、积案、清誉 together", () => {
    const effects = [
      ...Object.values(DOCUMENT_EFFECTS),
      ...Object.values(COMPARE_EFFECTS),
    ];
    for (const effect of effects) {
      const d = effect.dims ?? {};
      const allUp =
        (d.minxin ?? 0) > 0 &&
        (d.wanliang ?? 0) > 0 &&
        (d.jian ?? 0) > 0 &&
        (d.qingyu ?? 0) > 0;
      assert.equal(allUp, false);
    }
  });
});

describe("中堂放告与户婚纠葛", () => {
  it("放告 at midday adds 3 slips and +3 积案 for 1 行动点; morning file is refused", () => {
    let s = freePlay(createNewSave(T0));
    assert.deepEqual(reduce(s, { type: "file" }, T0), s);

    s = reduce(s, { type: "drum" }, T0);
    assert.equal(s.phase, "midday");
    assert.equal(s.slips, 0);
    assert.equal(s.dims.jian, 60);
    assert.equal(s.ap, 8);

    const filed = reduce(s, { type: "file" }, T0);
    assert.equal(filed.ap, 7);
    assert.equal(filed.slips, 3);
    assert.equal(filed.dims.jian, 63);
    assert.equal(filed.dims.minxin, 60);
    assert.equal(filed.dims.wanliang, 60);
    assert.equal(filed.dims.qingyu, 60);
  });

  it("户婚 is refused until first-day settle", () => {
    let s = createNewSave(T0);
    s = reduce(s, { type: "rollCall" }, T0);
    s = reduce(s, { type: "compare", choice: "strict" }, T0);
    s = reduce(s, { type: "drum" }, T0);
    assert.equal(s.tutorial.settle, false);
    assert.equal(s.phase, "midday");
    assert.deepEqual(reduce(s, { type: "case", verdict: "判离" }, T0), s);

    s = reduce(s, { type: "file" }, T0);
    s = reduce(s, { type: "drum" }, T0);
    assert.deepEqual(reduce(s, { type: "case", verdict: "判离" }, T0), s);
  });

  it("判离 raises 清誉 6, lowers 民心 4 and 积案 1, costs 2 行动点, slips −1", () => {
    let s = freePlay({
      ...createNewSave(T0),
      slips: 2,
      dims: { minxin: 60, wanliang: 60, jian: 60, qingyu: 60 },
    });
    s = reduce(s, { type: "drum" }, T0);

    const judged = reduce(s, { type: "case", verdict: "判离" }, T0);
    assert.equal(judged.ap, 6);
    assert.equal(judged.dims.qingyu, 66);
    assert.equal(judged.dims.minxin, 56);
    assert.equal(judged.dims.jian, 59);
    assert.equal(judged.dims.wanliang, 60);
    assert.equal(judged.slips, 1);
    assert.equal(judged.jiazi, 100);
  });

  it("判和 raises 民心 6, lowers 清誉 3 and 积案 1; 拒贿严断 raises 清誉 8, lowers 民心 2 and 积案 1", () => {
    let base = freePlay({
      ...createNewSave(T0),
      slips: 1,
      dims: { minxin: 60, wanliang: 60, jian: 60, qingyu: 60 },
    });
    base = reduce(base, { type: "drum" }, T0);

    const panhe = reduce(base, { type: "case", verdict: "判和" }, T0);
    assert.equal(panhe.ap, 6);
    assert.equal(panhe.dims.minxin, 66);
    assert.equal(panhe.dims.qingyu, 57);
    assert.equal(panhe.dims.jian, 59);
    assert.equal(panhe.slips, 0);

    const juhui = reduce(base, { type: "case", verdict: "拒贿严断" }, T0);
    assert.equal(juhui.ap, 6);
    assert.equal(juhui.dims.qingyu, 68);
    assert.equal(juhui.dims.minxin, 58);
    assert.equal(juhui.dims.jian, 59);
    assert.equal(juhui.slips, 0);
  });

  it("状匣 floors at 0 while 积案 still drops on verdict", () => {
    let s = freePlay({
      ...createNewSave(T0),
      slips: 0,
      dims: { minxin: 60, wanliang: 60, jian: 60, qingyu: 60 },
    });
    s = reduce(s, { type: "drum" }, T0);

    const judged = reduce(s, { type: "case", verdict: "判离" }, T0);
    assert.equal(judged.slips, 0);
    assert.equal(judged.dims.jian, 59);
  });

  it("every 户婚 verdict hurts at least one dim; none raise all four", () => {
    let s = freePlay({
      ...createNewSave(T0),
      slips: 3,
      dims: { minxin: 50, wanliang: 50, jian: 50, qingyu: 50 },
    });
    s = reduce(s, { type: "drum" }, T0);
    const before = s.dims;

    for (const verdict of ["判离", "判和", "拒贿严断"] as const) {
      const after = reduce(s, { type: "case", verdict }, T0).dims;
      const rises =
        (after.minxin > before.minxin ? 1 : 0) +
        (after.wanliang > before.wanliang ? 1 : 0) +
        (after.jian > before.jian ? 1 : 0) +
        (after.qingyu > before.qingyu ? 1 : 0);
      assert.ok(rises < 4, `${verdict} must not raise all four dims`);

      const hurtsDimOrJiazi =
        after.minxin < before.minxin ||
        after.wanliang < before.wanliang ||
        after.jian < before.jian ||
        after.qingyu < before.qingyu;
      assert.ok(hurtsDimOrJiazi, `${verdict} must hurt at least one dim`);
    }
  });

  it("case outside midday or with insufficient 行动点 is refused", () => {
    const morning = freePlay({
      ...createNewSave(T0),
      slips: 1,
    });
    assert.deepEqual(
      reduce(morning, { type: "case", verdict: "判离" }, T0),
      morning,
    );

    let lowAp = freePlay({
      ...createNewSave(T0),
      ap: 1,
      slips: 1,
    });
    lowAp = reduce(lowAp, { type: "drum" }, T0);
    assert.deepEqual(
      reduce(lowAp, { type: "case", verdict: "判离" }, T0),
      lowAp,
    );
  });

  it("四维 clamp to 0–100 on 放告 and 户婚", () => {
    let high = freePlay({
      ...createNewSave(T0),
      dims: { minxin: 60, wanliang: 60, jian: 99, qingyu: 98 },
      slips: 1,
    });
    high = reduce(high, { type: "drum" }, T0);
    const filed = reduce(high, { type: "file" }, T0);
    assert.equal(filed.dims.jian, 100);

    let edge = freePlay({
      ...createNewSave(T0),
      dims: { minxin: 1, wanliang: 60, jian: 0, qingyu: 99 },
      slips: 1,
      ap: 8,
    });
    edge = reduce(edge, { type: "drum" }, T0);
    const panli = reduce(edge, { type: "case", verdict: "判离" }, T0);
    assert.equal(panli.dims.minxin, 0);
    assert.equal(panli.dims.jian, 0);
    assert.equal(panli.dims.qingyu, 100);
  });
});
