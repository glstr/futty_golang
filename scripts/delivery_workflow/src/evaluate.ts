import { execSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import {
  WORKFLOW,
  type GateReport,
  type Stage,
  type StageName,
  type WorkflowEnv,
} from './types.js'

const F_RE = /F\d{2,}/g

export function findRepoRoot(start = process.cwd()): string {
  let dir = path.resolve(start)
  for (;;) {
    if (fs.existsSync(path.join(dir, 'doc', 'rd')) && fs.existsSync(path.join(dir, 'scripts'))) {
      return dir
    }
    const parent = path.dirname(dir)
    if (parent === dir) break
    dir = parent
  }
  return path.resolve(start)
}

export function resolveRdDir(root: string, arg: string): string {
  const candidates = [
    arg,
    path.join(root, arg),
    path.join(root, 'doc', 'rd', arg),
  ]
  for (const c of candidates) {
    if (fs.existsSync(path.join(c, 'requirement.md'))) {
      return path.resolve(c)
    }
  }
  throw new Error(`找不到需求目录: ${arg}`)
}

function readText(p: string): string {
  try {
    return fs.readFileSync(p, 'utf8')
  } catch {
    return ''
  }
}

function uniqueF(body: string): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const m of body.matchAll(F_RE)) {
    if (!seen.has(m[0])) {
      seen.add(m[0])
      out.push(m[0])
    }
  }
  return out.sort()
}

function missingF(ids: string[], tech: string): string[] {
  return ids.filter((id) => {
    const re = new RegExp(`(^|[^0-9])${id}([^0-9]|$)`)
    return !re.test(tech)
  })
}

function parseEnv(envPath: string): WorkflowEnv {
  const env: WorkflowEnv = { code: [], test: '', release: '', cr: '', crSkip: false }
  const body = readText(envPath)
  for (const raw of body.split('\n')) {
    const line = raw.trim()
    if (!line || line.startsWith('#')) continue
    if (line.startsWith('code=')) env.code.push(line.slice(5))
    else if (line.startsWith('test=')) env.test = line.slice(5)
    else if (line.startsWith('release=')) env.release = line.slice(8)
    else if (line.startsWith('cr=')) env.cr = line.slice(3)
    else if (line === 'cr_skip=1' || line === 'cr_skip=true') env.crSkip = true
  }
  return env
}

function absPath(root: string, p: string): string {
  return path.isAbsolute(p) ? p : path.join(root, p)
}

/** progress：每个 F 须出现在某 ## 标题中，且该节内至少一条勾选任务 */
function progressGaps(featureIDs: string[], progressBody: string): string[] {
  if (!progressBody.trim()) return featureIDs.slice()
  const sections = progressBody.split(/^##\s+/m).slice(1)
  const gaps: string[] = []
  for (const id of featureIDs) {
    let ok = false
    for (const sec of sections) {
      const nl = sec.indexOf('\n')
      const title = nl >= 0 ? sec.slice(0, nl) : sec
      const body = nl >= 0 ? sec.slice(nl + 1) : ''
      if (!title.includes(id) && !new RegExp(`(^|[^0-9])${id}([^0-9]|$)`).test(title)) {
        // also accept F in section body near group label
        if (!new RegExp(`(^|[^0-9])${id}([^0-9]|$)`).test(sec)) continue
      }
      if (/(^|\n)\s*-\s*\[[ xX]\]\s+/.test('\n' + body)) {
        ok = true
        break
      }
    }
    // fallback: file mentions F and has any checkbox (loose)
    if (!ok) {
      const hasF = new RegExp(`(^|[^0-9])${id}([^0-9]|$)`).test(progressBody)
      const hasCheck = /(^|\n)\s*-\s*\[[ xX]\]\s+/.test(progressBody)
      if (hasF && hasCheck) {
        // require heading-style grouping preferred; if F only in prose without section checkbox, fail
        const hasHeadingWithF = sections.some((sec) => {
          const title = sec.split('\n')[0] || ''
          return new RegExp(`(^|[^0-9])${id}([^0-9]|$)`).test(title)
        })
        ok = hasHeadingWithF
      }
    }
    if (!ok) gaps.push(id)
  }
  return gaps
}

function runShell(root: string, cmd: string): { ok: boolean; tail: string } {
  try {
    const out = execSync(cmd, {
      cwd: root,
      encoding: 'utf8',
      shell: '/bin/bash',
      stdio: ['ignore', 'pipe', 'pipe'],
    })
    const text = String(out || '')
    return { ok: true, tail: text.trim().split('\n').slice(-3).join(' ') }
  } catch (e: unknown) {
    const err = e as { stdout?: string; stderr?: string; message?: string }
    const text = `${err.stdout || ''}\n${err.stderr || ''}\n${err.message || ''}`
    return { ok: false, tail: text.trim().split('\n').slice(-3).join(' ') }
  }
}

function checkCr(root: string, dir: string, env: WorkflowEnv): { ok: boolean; reason: string } {
  if (env.crSkip) {
    return { ok: true, reason: 'cr_skip=1' }
  }
  const crPath = path.join(dir, 'cr.json')
  if (fs.existsSync(crPath)) {
    try {
      const j = JSON.parse(readText(crPath)) as { status?: string }
      if (j.status === 'approved') {
        return { ok: true, reason: 'cr.json approved' }
      }
      return { ok: false, reason: `cr.json status=${j.status || 'missing'}（需要 approved）` }
    } catch {
      return { ok: false, reason: 'cr.json 无法解析' }
    }
  }
  if (env.cr.trim()) {
    const r = runShell(root, env.cr)
    if (r.ok) return { ok: true, reason: 'cr= 退出 0' }
    return { ok: false, reason: `cr= 退出非 0: ${env.cr}；${r.tail}` }
  }
  return { ok: false, reason: '无 cr.json 且未配置 cr=（存量可加 cr_skip=1）' }
}

export interface EvaluateOptions {
  /** false = 静态：不执行 test/release/cr 命令（仍读 cr.json） */
  runCommands?: boolean
}

export function evaluate(
  root: string,
  dir: string,
  opts: EvaluateOptions = {},
): GateReport {
  const runCommands = opts.runCommands !== false
  const stages: Stage[] = WORKFLOW.map((name) => ({ name, state: '未开始' as const }))
  let next = ''
  let blocked = false

  const markRest = (from: number) => {
    for (let i = from; i < stages.length; i++) {
      stages[i].state = '未开始'
      stages[i].reason = '上一阶段未通过'
    }
  }

  const reqPath = path.join(dir, 'requirement.md')
  const techPath = path.join(dir, 'tech-design.md')
  const progPath = path.join(dir, 'progress.md')
  const envPath = path.join(dir, 'workflow.env')

  const reqBody = readText(reqPath)
  const featureIDs = uniqueF(reqBody)

  // 0 需求文档
  if (!fs.existsSync(reqPath)) {
    stages[0] = { name: '需求文档', state: '未通过', reason: '没有 requirement.md' }
    next = '先写 requirement.md，写上功能编号和验收'
    blocked = true
  } else if (!reqBody.includes('验收')) {
    stages[0] = { name: '需求文档', state: '未通过', reason: '需求文档没有「验收」' }
    next = '在 requirement.md 为功能补上验收'
    blocked = true
  } else if (featureIDs.length === 0) {
    stages[0] = { name: '需求文档', state: '未通过', reason: '需求文档没有功能编号' }
    next = '在 requirement.md 写上 F01 这类功能编号'
    blocked = true
  } else {
    stages[0] = { name: '需求文档', state: '通过' }
  }
  if (blocked) {
    markRest(1)
    return report(dir, stages, next)
  }

  // 1 技术文档
  const techBody = readText(techPath)
  if (!fs.existsSync(techPath)) {
    stages[1] = { name: '技术文档', state: '未通过', reason: '没有 tech-design.md' }
    next = '先写 tech-design.md，并点名需求里的每个功能编号'
    blocked = true
  } else {
    const miss = missingF(featureIDs, techBody)
    if (miss.length) {
      stages[1] = {
        name: '技术文档',
        state: '未通过',
        reason: `技术文档未覆盖 ${miss.join(' ')}`,
      }
      next = `在 tech-design.md 写上: ${miss.join(' ')}`
      blocked = true
    } else {
      stages[1] = { name: '技术文档', state: '通过' }
    }
  }
  if (blocked) {
    markRest(2)
    return report(dir, stages, next)
  }

  // 2 执行方案
  const progBody = readText(progPath)
  if (!fs.existsSync(progPath)) {
    stages[2] = { name: '执行方案', state: '未通过', reason: '没有 progress.md' }
    next = '写 progress.md：按每个 F 分组并加任务勾选行'
    blocked = true
  } else {
    const gaps = progressGaps(featureIDs, progBody)
    if (gaps.length) {
      stages[2] = {
        name: '执行方案',
        state: '未通过',
        reason: `progress 缺少按 F 分组的任务勾选: ${gaps.join(' ')}`,
      }
      next = `在 progress.md 为这些 F 建分组并加 - [ ] 任务: ${gaps.join(' ')}`
      blocked = true
    } else {
      stages[2] = { name: '执行方案', state: '通过' }
    }
  }
  if (blocked) {
    markRest(3)
    return report(dir, stages, next)
  }

  // 3 代码
  const env = parseEnv(envPath)
  if (!fs.existsSync(envPath)) {
    stages[3] = { name: '代码', state: '未通过', reason: '没有 workflow.env' }
    next = '在需求目录写 workflow.env，用 code=、test=、release= 声明路径和命令'
    blocked = true
  } else if (env.code.length === 0) {
    stages[3] = { name: '代码', state: '未通过', reason: '未配置 code=' }
    next = '在 workflow.env 增加 code=相对仓库根的路径'
    blocked = true
  } else {
    const missing = env.code.filter((p) => !fs.existsSync(absPath(root, p)))
    if (missing.length) {
      stages[3] = {
        name: '代码',
        state: '未通过',
        reason: `代码路径不存在: ${missing.join(' ')}`,
      }
      next = '补上这些文件，或改掉 workflow.env 里的 code='
      blocked = true
    } else {
      stages[3] = { name: '代码', state: '通过' }
    }
  }
  if (blocked) {
    markRest(4)
    return report(dir, stages, next)
  }

  // 4 代码评审
  if (!runCommands) {
    const crPath = path.join(dir, 'cr.json')
    if (env.crSkip) {
      stages[4] = { name: '代码评审', state: '通过', reason: '已配置 cr_skip（未执行）' }
    } else if (fs.existsSync(crPath)) {
      try {
        const j = JSON.parse(readText(crPath)) as { status?: string }
        if (j.status === 'approved') {
          stages[4] = { name: '代码评审', state: '通过', reason: 'cr.json approved（静态）' }
        } else {
          stages[4] = {
            name: '代码评审',
            state: '未通过',
            reason: `cr.json status=${j.status || 'missing'}（需要 approved）`,
          }
          next = '将 cr.json status 改为 approved，或配置 cr='
          blocked = true
        }
      } catch {
        stages[4] = { name: '代码评审', state: '未通过', reason: 'cr.json 无法解析' }
        next = '修复 cr.json'
        blocked = true
      }
    } else if (env.cr.trim()) {
      stages[4] = { name: '代码评审', state: '通过', reason: '已配置 cr=（列表未执行）' }
    } else {
      stages[4] = {
        name: '代码评审',
        state: '未通过',
        reason: '无 cr.json 且未配置 cr=',
      }
      next = '增加 cr.json 或 cr=；存量可 cr_skip=1'
      blocked = true
    }
  } else {
    const cr = checkCr(root, dir, env)
    if (cr.ok) {
      stages[4] = { name: '代码评审', state: '通过', reason: cr.reason }
    } else {
      stages[4] = { name: '代码评审', state: '未通过', reason: cr.reason }
      next = '完成代码评审证据（cr.json approved 或 cr=）'
      blocked = true
    }
  }
  if (blocked) {
    markRest(5)
    return report(dir, stages, next)
  }

  // 5 自动化测试
  if (!env.test.trim()) {
    stages[5] = { name: '自动化测试', state: '未通过', reason: '未配置 test=' }
    next = '在 workflow.env 写一条 test=自测命令'
    markRest(6)
    return report(dir, stages, next)
  }
  if (!runCommands) {
    stages[5] = { name: '自动化测试', state: '通过', reason: '已配置（列表未执行）' }
  } else {
    const r = runShell(root, env.test)
    if (r.ok) {
      stages[5] = { name: '自动化测试', state: '通过' }
    } else {
      stages[5] = {
        name: '自动化测试',
        state: '未通过',
        reason: `自测命令退出非 0: ${env.test}`,
      }
      next = `修复自测后重跑。输出末尾: ${r.tail}`
      markRest(6)
      return report(dir, stages, next)
    }
  }

  // 6 部署（就绪检查）
  if (!env.release.trim()) {
    stages[6] = { name: '部署', state: '未通过', reason: '未配置 release=' }
    next = '在 workflow.env 写一条 release=就绪检查命令（非生产发布）'
    return report(dir, stages, next)
  }
  if (!runCommands) {
    stages[6] = {
      name: '部署',
      state: '通过',
      reason: '已配置就绪检查（列表未执行）',
    }
    next = '七段文档门禁已就绪（可用「跑门禁」执行测试/部署就绪检查）'
    return report(dir, stages, next)
  }
  const rel = runShell(root, env.release)
  if (rel.ok) {
    stages[6] = {
      name: '部署',
      state: '通过',
      reason: '就绪检查通过（≠ 已生产发布）',
    }
    next = '七阶段都已通过（部署仅为就绪检查，生产须人工确认）'
    return report(dir, stages, next)
  }
  stages[6] = {
    name: '部署',
    state: '未通过',
    reason: `就绪检查退出非 0: ${env.release}`,
  }
  next = `修复部署就绪检查后重跑。输出末尾: ${rel.tail}`
  return report(dir, stages, next)
}

function report(dir: string, stages: Stage[], next: string): GateReport {
  const all_passed = stages.every((s) => s.state === '通过' || s.state.startsWith('通过'))
  return {
    workflow: [...WORKFLOW],
    dir,
    stages,
    next_action: next,
    all_passed,
  }
}

export function printHuman(report: GateReport): void {
  const lines = [
    `需求目录: ${report.dir}`,
    ...report.stages.map((s) => {
      const reason = s.reason ? ` ${s.reason}` : ''
      return `${s.name.padEnd(8)} ${s.state}${reason}`
    }),
    `下一动作: ${report.next_action}`,
  ]
  process.stderr.write(lines.join('\n') + '\n')
}

export function exitCode(report: GateReport): number {
  return report.all_passed ? 0 : 2
}

export function stageIndex(name: StageName): number {
  return WORKFLOW.indexOf(name)
}
