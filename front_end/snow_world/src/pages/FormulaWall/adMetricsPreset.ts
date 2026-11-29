/**
 * 来源：飞书《公式关系》
 * https://m17ztitv4v8.feishu.cn/wiki/UO83wpxM2is9QNkUOBocOzTPn4d
 *
 * 约定：ARPU(t)/R(t) 等写作 ARPU_t / R_t，便于解析器处理。
 */

export type PresetFormula = {
  expression: string
  title: string
  note?: string
}

export const AD_METRICS_PRESET_TITLE = '广告指标公式关系（ROI / LTV / ARPU）'

export const AD_METRICS_PRESET_NOTE =
  '依据飞书《公式关系》：ROI(t)=LTV(t)/CPI=R(t)/Spend。符号 t 窗口写作 _t，D0 写作 _D0。'

/** 核心定义 + 恒等式（可联立求值） */
export const AD_METRICS_FORMULAS: PresetFormula[] = [
  { expression: 'ARPU_t = R_t / N', title: 'ARPU', note: '人均收入 R(t)/N' },
  { expression: 'LTV_t = R_t / N', title: 'LTV', note: '同期群窗口 LTV，与 ARPU_t 同式' },
  { expression: 'ARPPU_t = R_t / N_pay', title: 'ARPPU', note: '付费用户客单' },
  { expression: 'pay_rate = N_pay / N', title: '付费率', note: 'N_pay/N' },
  { expression: 'CPI = Spend / N', title: 'CPI', note: '获客成本 Spend/N' },
  { expression: 'ROI_t = R_t / Spend', title: 'ROI', note: '倍数口径回报' },
  { expression: 'ROI0 = R_D0 / Spend', title: 'ROI0', note: 'D0 当日回收倍数' },
  { expression: 'LTV_D0 = R_D0 / N', title: 'LTV_D0', note: '当日人均收入' },
  { expression: 'ROI_via_LTV = LTV_t / CPI', title: 'ROI=LTV/CPI', note: '核心恒等式' },
  { expression: 'R_via_LTV = N * LTV_t', title: 'R=N×LTV', note: '收入恒等式' },
  { expression: 'R_via_ROI = Spend * ROI_t', title: 'R=Spend×ROI', note: '收入恒等式' },
  { expression: 'LTV_via_pay = pay_rate * ARPPU_t', title: 'LTV=付费率×ARPPU', note: '付费分解' },
  { expression: 'ROI_via_pay = pay_rate * ARPPU_t / CPI', title: 'ROI=(付费率×ARPPU)/CPI', note: '付费分解' },
  { expression: 'CPI_max = LTV_t / ROI_target', title: 'CPI_max', note: '出价上限 LTV/目标ROI' },
  { expression: 'ROI_t_from_ROI0 = ROI0 * (LTV_t / LTV_D0)', title: 'ROI(t)≈ROI0×LTV比', note: '由 ROI0 外推后期 ROI' },
]

/** 文档数值小例子默认种子 */
export const AD_METRICS_DEFAULT_VARS: Record<string, number> = {
  Spend: 10000,
  N: 2000,
  N_pay: 400,
  R_t: 12000,
  R_D0: 3000,
  ROI_target: 1.2,
}

export function adMetricsExpressions(): string[] {
  return AD_METRICS_FORMULAS.map((f) => f.expression)
}
