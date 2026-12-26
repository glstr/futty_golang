export const WORKFLOW = [
  '需求澄清',
  '需求文档',
  '需求评审',
  '技术文档',
  '技术评审',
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
  /** 导致本次失败的阶段。通过后从这里重新执行，并自动进入后续阶段 */
  rewind_to?: StageName
  /** 与 rewind_to 相同，写出「导致失败的阶段」 */
  cause_stage?: StageName
  /** 同一阶段连续失败达到 2 次，停止自动重做 */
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
  /** 部署：每个仓库的开发分支，须已推到远端并合入远端默认分支 */
  deploy: Array<{ repo: string; branch: string }>
  /** 自测前按 local-deployer 重编前后端并启动本地服务的命令 */
  deployLocal: string
  cr: string
  crSkip: boolean
  groups: string[]
}
