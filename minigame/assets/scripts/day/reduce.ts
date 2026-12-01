import { applyRegen } from "./action-points";
import { CASE, FILE } from "./config";
import { COMPARE_EFFECTS, DOCUMENT_EFFECTS } from "./deltas";
import { Effect } from "./deltas";
import { AP_MAX, DIM_MAX, DIM_MIN } from "./types";
import {
  Action,
  CaseVerdict,
  Dims,
  Phase,
  Save,
  TutorialStep,
} from "./types";

export function createNewSave(now: number): Save {
  return {
    v: 1,
    dayIndex: 1,
    phase: "morning",
    ap: AP_MAX,
    apUpdatedAt: now,
    dims: { minxin: 60, wanliang: 60, jian: 60, qingyu: 60 },
    jiazi: 100,
    slips: 0,
    rollCalledToday: false,
    tutorial: { roll: false, compare: false, file: false, settle: false },
  };
}

/** First unfinished first-day step, or null once the tutorial is done. */
export function nextRequired(save: Save): TutorialStep | null {
  const t = save.tutorial;
  if (!t.roll) return "roll";
  if (!t.compare) return "compare";
  if (!t.file) return "file";
  if (!t.settle) return "settle";
  return null;
}

function nextPhase(phase: Phase): Phase | null {
  if (phase === "morning") return "midday";
  if (phase === "midday") return "settle";
  return null;
}

function spendAp(save: Save, cost: number): Save | null {
  if (cost <= 0) return save;
  if (save.ap < cost) return null;
  return { ...save, ap: save.ap - cost };
}

function clampDim(n: number): number {
  return Math.max(DIM_MIN, Math.min(DIM_MAX, n));
}

function applyDimDelta(dims: Dims, delta: Partial<Dims>): Dims {
  return {
    minxin: clampDim(dims.minxin + (delta.minxin ?? 0)),
    wanliang: clampDim(dims.wanliang + (delta.wanliang ?? 0)),
    jian: clampDim(dims.jian + (delta.jian ?? 0)),
    qingyu: clampDim(dims.qingyu + (delta.qingyu ?? 0)),
  };
}

function applyEffect(save: Save, effect: Effect): Save {
  const dims = applyDimDelta(save.dims, effect.dims ?? {});
  // 家资 is not a 四维 score — do not clamp to 0–100.
  const jiazi =
    effect.jiazi === undefined ? save.jiazi : save.jiazi + effect.jiazi;
  return { ...save, dims, jiazi };
}

/** During first-day gate, drum only advances toward the required act's phase. */
function drumAllowedForTutorial(
  phase: Phase,
  required: TutorialStep,
): boolean {
  if (required === "file") return phase === "morning";
  if (required === "settle") return phase === "midday";
  return false;
}

export function reduce(save: Save, action: Action, now: number): Save {
  const current = applyRegen(save, now);
  const required = nextRequired(current);

  switch (action.type) {
    case "noop":
      return current;

    case "drum": {
      const phase = nextPhase(current.phase);
      if (!phase) return current;
      if (required !== null && !drumAllowedForTutorial(current.phase, required)) {
        return current;
      }
      return { ...current, phase };
    }

    case "rollCall": {
      if (current.phase !== "morning") return current;
      if (current.rollCalledToday) return current;
      if (required !== null && required !== "roll") return current;
      return {
        ...current,
        rollCalledToday: true,
        tutorial: { ...current.tutorial, roll: true },
      };
    }

    case "signDocument": {
      // First-day gate: documents stay locked until the tutorial path is done.
      if (required !== null) return current;
      if (current.phase !== "morning") return current;
      const spent = spendAp(current, 1);
      if (!spent) return current;
      return applyEffect(spent, DOCUMENT_EFFECTS[action.choice]);
    }

    case "compare": {
      if (required !== null && required !== "compare") return current;
      if (current.phase !== "morning") return current;
      const spent = spendAp(current, 1);
      if (!spent) return current;
      const applied = applyEffect(spent, COMPARE_EFFECTS[action.choice]);
      return {
        ...applied,
        tutorial: { ...applied.tutorial, compare: true },
      };
    }

    case "file": {
      if (required !== null && required !== "file") return current;
      if (current.phase !== "midday") return current;
      const spent = spendAp(current, FILE.apCost);
      if (!spent) return current;
      return {
        ...spent,
        slips: spent.slips + FILE.slips,
        dims: applyDimDelta(spent.dims, { jian: FILE.jian }),
        tutorial: { ...spent.tutorial, file: true },
      };
    }

    case "case": {
      // Locked until first settlement (tutorial.settle). Keep tutorial gate intact.
      if (!current.tutorial.settle) return current;
      if (current.phase !== "midday") return current;
      const spent = spendAp(current, CASE.apCost);
      if (!spent) return current;
      const verdictDelta = CASE.verdicts[action.verdict as CaseVerdict];
      if (!verdictDelta) return current;
      return {
        ...spent,
        slips: Math.max(0, spent.slips + CASE.slips),
        dims: applyDimDelta(spent.dims, {
          ...verdictDelta,
          jian: CASE.jian,
        }),
      };
    }

    case "settle": {
      if (current.phase !== "settle") return current;
      if (required !== null && required !== "settle") return current;
      return {
        ...current,
        dayIndex: current.dayIndex + 1,
        phase: "morning",
        ap: AP_MAX,
        apUpdatedAt: now,
        rollCalledToday: false,
        tutorial: { ...current.tutorial, settle: true },
      };
    }

    default:
      return current;
  }
}
