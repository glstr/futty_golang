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
}

export interface WorkflowEnv {
  code: string[]
  test: string
  release: string
  cr: string
  crSkip: boolean
}
