import type { CompareChoice, Dims, DocumentChoice } from "./types";

export type Effect = {
  dims?: Partial<Dims>;
  jiazi?: number;
};

/** RD §5.3 — 钱粮申文 options. */
export const DOCUMENT_EFFECTS: Record<DocumentChoice, Effect> = {
  approve: { dims: { wanliang: 4 } },
  reject: { dims: { jian: -5, minxin: -3 } },
  refer: { dims: { qingyu: 2 } },
};

/** RD §5.3 — 欠粮比较 options. */
export const COMPARE_EFFECTS: Record<CompareChoice, Effect> = {
  strict: { dims: { wanliang: 16, minxin: -7 } },
  lenient: { dims: { wanliang: -8, minxin: 8 } },
  runners: { dims: { wanliang: 8 }, jiazi: -5 },
};
