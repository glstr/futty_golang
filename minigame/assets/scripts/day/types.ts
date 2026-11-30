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

export type DocumentChoice = "approve" | "reject" | "refer";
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

export type Action =
  | { type: "drum" }
  | { type: "settle" }
  | { type: "noop" }
  | { type: "courtAct"; cost: number }
  | { type: "rollCall" }
  | { type: "compare"; choice: CompareChoice }
  | { type: "signDocument"; choice: DocumentChoice }
  | { type: "file" };

export const AP_MAX = 8;
export const REGEN_MS = 30 * 60 * 1000;
