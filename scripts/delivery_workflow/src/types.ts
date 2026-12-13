export const WORKFLOW = [
  '需求文档',
  '技术文档',
  '执行方案',
  '代码',
  '代码评审',
  '自动化测试',
  '部署',
] as const

export type StageName = (typeof WORKFLOW)[number]

export type StageState = '通过' | '未通过' | '未开始'

export interface Stage {
  name: StageName
  state: StageState
  reason?: string
}

export interface GateReport {
  workflow: StageName[]
  dir: string
  stages: Stage[]
  next_action: string
  all_passed: boolean
  /** 同一阶段连续未通过次数；仅 next 会计数 */
  retry_count?: number
  /** 第 1 次失败时应回到的阶段 */
  rewind_to?: StageName
  /** 同一阶段连续失败达到 2 次，停止自动回退 */
  needs_human?: boolean
  /** 后端自动化测试打出的测试报告；总结在前，用例明细在后 */
  test_report?: string
}

export interface WorkflowEnv {
  code: string[]
  test: string
  testFe: string
  testBe: string
  release: string
  cr: string
  crSkip: boolean
}
