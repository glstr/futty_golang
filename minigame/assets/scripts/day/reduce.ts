import { applyRegen } from "./action-points";
import {
  AP_MAX,
  type Action,
  type Phase,
  type Save,
  type TutorialStep,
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

export function reduce(save: Save, action: Action, now: number): Save {
  const current = applyRegen(save, now);
  const required = nextRequired(current);

  switch (action.type) {
    case "noop":
      return current;

    case "drum": {
      const phase = nextPhase(current.phase);
      if (!phase) return current;
      return { ...current, phase };
    }

    case "rollCall": {
      if (current.rollCalledToday) return current;
      if (required !== null && required !== "roll") return current;
      return {
        ...current,
        rollCalledToday: true,
        tutorial: { ...current.tutorial, roll: true },
      };
    }

    case "compare": {
      if (required !== null && required !== "compare") return current;
      if (current.phase !== "morning") return current;
      const spent = spendAp(current, 1);
      if (!spent) return current;
      return {
        ...spent,
        tutorial: { ...spent.tutorial, compare: true },
      };
    }

    case "file": {
      if (required !== null && required !== "file") return current;
      if (current.phase !== "midday") return current;
      const spent = spendAp(current, 1);
      if (!spent) return current;
      return {
        ...spent,
        tutorial: { ...spent.tutorial, file: true },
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

    case "courtAct": {
      // During first-day gate, only typed roll/compare/file/settle advance the tutorial.
      if (required !== null) return current;
      if (action.cost <= 0) return current;
      if (current.ap < action.cost) return current;
      return { ...current, ap: current.ap - action.cost };
    }

    default:
      return current;
  }
}
