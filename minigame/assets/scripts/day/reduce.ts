import { applyRegen } from "./action-points";
import { AP_MAX, type Action, type Phase, type Save } from "./types";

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

function nextPhase(phase: Phase): Phase | null {
  if (phase === "morning") return "midday";
  if (phase === "midday") return "settle";
  return null;
}

export function reduce(save: Save, action: Action, now: number): Save {
  const current = applyRegen(save, now);

  switch (action.type) {
    case "noop":
      return current;

    case "drum": {
      const phase = nextPhase(current.phase);
      if (!phase) return current;
      return { ...current, phase };
    }

    case "settle": {
      if (current.phase !== "settle") return current;
      return {
        ...current,
        dayIndex: current.dayIndex + 1,
        phase: "morning",
        ap: AP_MAX,
        apUpdatedAt: now,
        rollCalledToday: false,
      };
    }

    case "courtAct": {
      // Stub court act: refuse when 行动点 is insufficient; no ad path.
      if (action.cost <= 0) return current;
      if (current.ap < action.cost) return current;
      return { ...current, ap: current.ap - action.cost };
    }

    default:
      return current;
  }
}
