import { nextRequired, reduce } from "../day/reduce";
import { Action, Phase, Save } from "../day/types";
import { saveToStorage } from "../save/local-save";
import { StorageLike } from "../save/local-save";

export type HallTab = "morning" | "midday" | "settle";

export type HallButtonId =
  | "rollCall"
  | "signApprove"
  | "signReject"
  | "signRefer"
  | "compareStrict"
  | "compareLenient"
  | "compareRunners"
  | "file"
  | "caseDivorce"
  | "caseReconcile"
  | "caseRefuse"
  | "drum"
  | "settle";

export type HallButton = {
  id: HallButtonId;
  label: string;
  /** False when reduce would no-op (wrong phase, gate, or 行动点). */
  enabled: boolean;
};

export type HallTabInfo = {
  id: HallTab;
  label: string;
};

export type HallView = {
  dayIndex: number;
  phaseLabel: string;
  ap: number;
  dims: Save["dims"];
  jiazi: number;
  slips: number;
  todo: string;
  tabs: HallTabInfo[];
  selectedTab: HallTab;
  buttons: HallButton[];
};

const TABS: HallTabInfo[] = [
  { id: "morning", label: "早堂" },
  { id: "midday", label: "中堂" },
  { id: "settle", label: "日结" },
];

const MORNING_BUTTON_DEFS: Array<{ id: HallButtonId; label: string }> = [
  { id: "rollCall", label: "点卯" },
  { id: "signApprove", label: "公文·准发" },
  { id: "signReject", label: "公文·驳回" },
  { id: "signRefer", label: "公文·请示" },
  { id: "compareStrict", label: "比较·严比" },
  { id: "compareLenient", label: "比较·宽限" },
  { id: "compareRunners", label: "比较·差役督催" },
  { id: "drum", label: "过堂鼓" },
];

const MIDDAY_BUTTON_DEFS: Array<{ id: HallButtonId; label: string }> = [
  { id: "file", label: "放告" },
  { id: "caseDivorce", label: "户婚·判离" },
  { id: "caseReconcile", label: "户婚·判和" },
  { id: "caseRefuse", label: "户婚·拒贿严断" },
  { id: "drum", label: "过堂鼓" },
];

const SETTLE_BUTTON_DEFS: Array<{ id: HallButtonId; label: string }> = [
  { id: "settle", label: "日结" },
];

export function phaseLabel(phase: Phase): string {
  if (phase === "morning") return "早堂";
  if (phase === "midday") return "中堂";
  return "日结";
}

/** Current to-do copy: first-day gate wins, else free-play phase hint. */
export function todoText(save: Save): string {
  const required = nextRequired(save);
  if (required === "roll") return "点卯";
  if (required === "compare") return "早堂比较";
  if (required === "file") return "中堂放告";
  if (required === "settle") return "日结";

  if (save.phase === "morning") return "公文";
  if (save.phase === "midday") return save.slips > 0 ? "户婚纠葛" : "放告";
  return "日结";
}

/** True when the action changes state beyond offline 行动点 regen. */
export function canAct(save: Save, action: Action, now: number): boolean {
  const baseline = reduce(save, { type: "noop" }, now);
  const next = reduce(save, action, now);
  return JSON.stringify(next) !== JSON.stringify(baseline);
}

export function buttonsForTab(save: Save, tab: HallTab, now: number): HallButton[] {
  const defs =
    tab === "morning"
      ? MORNING_BUTTON_DEFS
      : tab === "midday"
        ? MIDDAY_BUTTON_DEFS
        : SETTLE_BUTTON_DEFS;
  return defs.map((d) => ({
    ...d,
    enabled: canAct(save, actionForButton(d.id), now),
  }));
}

export function actionForButton(id: HallButtonId): Action {
  switch (id) {
    case "rollCall":
      return { type: "rollCall" };
    case "signApprove":
      return { type: "signDocument", choice: "approve" };
    case "signReject":
      return { type: "signDocument", choice: "reject" };
    case "signRefer":
      return { type: "signDocument", choice: "refer" };
    case "compareStrict":
      return { type: "compare", choice: "strict" };
    case "compareLenient":
      return { type: "compare", choice: "lenient" };
    case "compareRunners":
      return { type: "compare", choice: "runners" };
    case "file":
      return { type: "file" };
    case "caseDivorce":
      return { type: "case", verdict: "判离" };
    case "caseReconcile":
      return { type: "case", verdict: "判和" };
    case "caseRefuse":
      return { type: "case", verdict: "拒贿严断" };
    case "drum":
      return { type: "drum" };
    case "settle":
      return { type: "settle" };
  }
}

export function buildHallView(
  save: Save,
  selectedTab: HallTab,
  now: number = Date.now(),
): HallView {
  // Accrue offline 行动点 before display / enablement so reopen shows regen.
  const current = reduce(save, { type: "noop" }, now);
  return {
    dayIndex: current.dayIndex,
    phaseLabel: phaseLabel(current.phase),
    ap: current.ap,
    dims: current.dims,
    jiazi: current.jiazi,
    slips: current.slips,
    todo: todoText(current),
    tabs: TABS,
    selectedTab,
    buttons: buttonsForTab(current, selectedTab, now),
  };
}

/** Apply a hall button through reduce and always write the result to storage. */
export function commitHallAction(
  storage: StorageLike,
  save: Save,
  id: HallButtonId,
  now: number,
): Save {
  const next = reduce(save, actionForButton(id), now);
  saveToStorage(storage, next);
  return next;
}
