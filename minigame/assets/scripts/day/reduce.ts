import { applyRegen } from "./action-points";
import {
  AP_MAX,
  type Action,
  type Phase,
  type Save,
  type TutorialFlags,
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

function nextPhase(phase: Phase): Phase | null {
  if (phase === "morning") return "midday";
  if (phase === "midday") return "settle";
  return null;
}

/** First incomplete tutorial flag, or null once the first-day gate is done. */
function nextRequiredGate(tutorial: TutorialFlags): keyof TutorialFlags | null {
  if (!tutorial.roll) return "roll";
  if (!tutorial.compare) return "compare";
  if (!tutorial.file) return "file";
  if (!tutorial.settle) return "settle";
  return null;
}

function tutorialDone(tutorial: TutorialFlags): boolean {
  return nextRequiredGate(tutorial) === null;
}

export function reduce(save: Save, action: Action, now: number): Save {
  const current = applyRegen(save, now);
  const required = nextRequiredGate(current.tutorial);

  switch (action.type) {
    case "noop":
      return current;

    case "drum": {
      const phase = nextPhase(current.phase);
      if (!phase) return current;
      return { ...current, phase };
    }

    case "rollCall": {
      if (current.phase !== "morning") return current;
      if (current.rollCalledToday) return current;
      return {
        ...current,
        rollCalledToday: true,
        tutorial: { ...current.tutorial, roll: true },
      };
    }

    case "compare": {
      if (current.phase !== "morning") return current;
      if (required !== null && required !== "compare") return current;
      // Ticket 03 owns numeric deltas / AP spend; gate only marks progress.
      return {
        ...current,
        tutorial: { ...current.tutorial, compare: true },
      };
    }

    case "file": {
      if (current.phase !== "midday") return current;
      if (required !== null && required !== "file") return current;
      // Ticket 04 owns numeric deltas / AP spend; gate only marks progress.
      return {
        ...current,
        tutorial: { ...current.tutorial, file: true },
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
      // Stub court act: refuse while first-day gate is active, or when 行动点 is short.
      if (!tutorialDone(current.tutorial)) return current;
      if (action.cost <= 0) return current;
      if (current.ap < action.cost) return current;
      return { ...current, ap: current.ap - action.cost };
    }

    default:
      return current;
  }
}
