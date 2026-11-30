export type Phase = "morning" | "midday" | "settle";

export type Dims = {
  minxin: number;
  wanliang: number;
  jian: number;
  qingyu: number;
};

export type TutorialFlags = {
  roll: boolean;
  compare: boolean;
  file: boolean;
  settle: boolean;
};

export type TutorialStep = "roll" | "compare" | "file" | "settle";

/** 准发 / 驳回 / 请示 */
export type DocumentChoice = "approve" | "reject" | "refer";

/** 严比 / 宽限 / 差役督催 */
export type CompareChoice = "strict" | "lenient" | "runners";

export type Save = {
  v: 1;
  dayIndex: number;
  phase: Phase;
  ap: number;
  apUpdatedAt: number;
  dims: Dims;
  jiazi: number;
  slips: number;
  rollCalledToday: boolean;
  tutorial: TutorialFlags;
};

export type CaseVerdict = "判离" | "判和" | "拒贿严断";

export type Action =
  | { type: "drum" }
  | { type: "settle" }
  | { type: "noop" }
  | { type: "courtAct"; cost: number }
  | { type: "rollCall" }
  | { type: "signDocument"; choice: DocumentChoice }
  | { type: "compare"; choice: CompareChoice }
  | { type: "file" }
  | { type: "case"; verdict: CaseVerdict };

export const AP_MAX = 8;
export const REGEN_MS = 30 * 60 * 1000;
export const DIM_MIN = 0;
export const DIM_MAX = 100;
