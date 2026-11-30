/** RD §5.3 deltas for midday 放告 and 户婚纠葛. */

export const FILE = {
  apCost: 1,
  slips: 3,
  jian: 3,
} as const;

export const CASE = {
  apCost: 2,
  slips: -1,
  jian: -1,
  verdicts: {
    判离: { qingyu: 6, minxin: -4 },
    判和: { minxin: 6, qingyu: -3 },
    拒贿严断: { qingyu: 8, minxin: -2 },
  },
} as const;
