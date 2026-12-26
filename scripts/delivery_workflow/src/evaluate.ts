import { execFileSync, execSync } from 'node:child_process'
import { createHash } from 'node:crypto'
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

const CODE_DIR_PREFIXES = ['front_end/', 'ios_app/', 'back_end/', 'scripts/', 'sql/', 'minigame/']

function hasDeliveryScripts(dir: string): boolean {
  return (
    fs.existsSync(path.join(dir, 'scripts', 'delivery_workflow')) ||
    fs.existsSync(path.join(dir, 'futty_golang', 'scripts', 'delivery_workflow'))
  )
}

/** workspace 根：有 doc/rd，脚本在 futty_golang/scripts。futty_golang 自己的根仍可用 scripts/。 */
export function findRepoRoot(start = process.cwd()): string {
  let dir = path.resolve(start)
  for (;;) {
    if (fs.existsSync(path.join(dir, 'doc', 'rd')) && hasDeliveryScripts(dir)) {
      return dir
    }
    const parent = path.dirname(dir)
    if (parent === dir) break
    dir = parent
  }
  return path.resolve(start)
}

/** 把相对仓库根的路径解析成真实文件。代码目录在 workspace 下位于 futty_golang/。 */
export function resolveRepoPath(root: string, p: string): string {
  if (path.isAbsolute(p)) return p
  const direct = path.join(root, p)
  if (fs.existsSync(direct)) return direct
  if (p.startsWith('futty_golang/')) {
    const stripped = path.join(root, p.slice('futty_golang/'.length))
    if (fs.existsSync(stripped)) return stripped
  } else if (CODE_DIR_PREFIXES.some((pre) => p === pre.slice(0, -1) || p.startsWith(pre))) {
    const nested = path.join(root, 'futty_golang', p)
    if (fs.existsSync(nested)) return nested
  }
  return direct
}

export function resolveRdDir(root: string, arg: string): string {
  const candidates = [
    arg,
    path.join(root, arg),
    path.join(root, 'doc', 'rd', arg),
  ]
  for (const c of candidates) {
    if (fs.existsSync(path.join(c, 'clarification.md')) || fs.existsSync(path.join(c, 'requirement.md'))) {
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
  const env: WorkflowEnv = {
    code: [],
    test: '',
    testFe: '',
    testBe: '',
    release: '',
    deploy: [] as Array<{ repo: string; branch: string }>,
    deployLocal: '',
    cr: '',
    crSkip: false,
    groups: [] as string[],
  }
  const body = readText(envPath)
  for (const raw of body.split('\n')) {
    const line = raw.trim()
    if (!line || line.startsWith('#')) continue
    if (line.startsWith('code=')) env.code.push(line.slice(5))
    else if (line.startsWith('test_fe=')) env.testFe = line.slice('test_fe='.length)
    else if (line.startsWith('test_be=')) env.testBe = line.slice('test_be='.length)
    else if (line.startsWith('test=')) env.test = line.slice(5)
    else if (line.startsWith('release=')) env.release = line.slice(8)
    else if (line.startsWith('deploy_local=')) env.deployLocal = line.slice('deploy_local='.length)
    else if (line.startsWith('deploy=')) {
      const [repo, branch] = line.slice('deploy='.length).trim().split(/\s+/)
      if (repo && branch) env.deploy.push({ repo, branch })
    }
    else if (line.startsWith('cr=')) env.cr = line.slice(3)
    else if (line === 'cr_skip=1' || line === 'cr_skip=true') env.crSkip = true
    else if (line.startsWith('groups=')) {
      env.groups = line
        .slice('groups='.length)
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)
    }
  }
  return env
}

function absPath(root: string, p: string): string {
  return resolveRepoPath(root, p)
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

/** 本地服务的请求不能经过 http_proxy，否则 localhost 会变成代理返回的 502。 */
function localEnv(): NodeJS.ProcessEnv {
  const local = '127.0.0.1,localhost,::1'
  const merge = (v?: string) => (v ? `${v},${local}` : local)
  return { ...process.env, NO_PROXY: merge(process.env.NO_PROXY), no_proxy: merge(process.env.no_proxy) }
}

function runShell(root: string, cmd: string): { ok: boolean; tail: string; text: string } {
  const tailOf = (text: string) => text.trim().split('\n').slice(-3).join(' ')
  try {
    const out = execSync(cmd, {
      cwd: root,
      encoding: 'utf8',
      shell: '/bin/bash',
      stdio: ['ignore', 'pipe', 'pipe'],
      env: localEnv(),
    })
    const text = String(out || '')
    return { ok: true, text, tail: tailOf(text) }
  } catch (e: unknown) {
    const err = e as { stdout?: string; stderr?: string; message?: string }
    const text = String(err.stdout || '')
    const combined = `${text}\n${err.stderr || ''}\n${err.message || ''}`
    return { ok: false, text, tail: tailOf(combined) }
  }
}

const REPORT_FIELDS = ['名称', '测试接口', '测试场景', '测试预期', '请求内容', '返回结果', '是否通过']

/** 后端自动化测试的 stdout 必须是「总结在前、用例明细在后」的测试报告。 */
function httpReportGap(output: string, ids: string[]): string | null {
  const summaryAt = output.indexOf('## 总结')
  const detailAt = output.indexOf('## 用例')
  if (summaryAt < 0 || detailAt < 0 || summaryAt > detailAt) {
    return '测试报告缺少放在用例明细之前的总结'
  }
  const summary = output.slice(summaryAt, detailAt)
  if (!/用例总数/.test(summary)) return '测试报告总结未给出用例总数'
  const missingSummary = caseMissingInScript(summary, ids)
  if (missingSummary.length) return `测试报告总结未列出用例 ${missingSummary.join(' ')}`
  const detail = output.slice(detailAt)
  for (const id of ids) {
    const block = detail.match(new RegExp(`### ${id}(?!\\d)[\\s\\S]*?(?=\\n### |$)`))
    if (!block) return `测试报告缺少用例 ${id} 的明细`
    const missing = REPORT_FIELDS.filter((field) => !new RegExp(`${field}\\s*[:：]`).test(block[0]))
    if (missing.length) return `测试报告用例 ${id} 缺少${missing.join('、')}`
  }
  return null
}

const LAYOUT_PREFIXES = [
  'front_end/',
  'ios_app/',
  'back_end/',
  'scripts/',
  'sql/',
  'minigame/',
  'agents/',
]

function hasMermaid(body: string, kind: RegExp): boolean {
  return kind.test(body)
}

const CLARIFY_FIELDS = [
  ['提出人', '需求澄清没有提出人'],
  ['修改背景', '需求澄清没有修改背景'],
  ['修改的项目', '需求澄清没有修改的项目'],
  ['具体内容', '需求澄清没有具体内容'],
  ['边界', '需求澄清没有边界'],
] as const

/** 技术评审默认关闭。只有澄清里写明开启才要人工确认。 */
function techReviewEnabled(clarifyBody: string): boolean {
  const chunk = sliceHeading(clarifyBody, '技术评审')
  const section = (chunk || '')
    .split('\n')
    .filter((line) => !/^#+\s*/.test(line.trim()))
    .join('\n')
    .trim()
  const inline = clarifyBody.match(/技术(?:文档)?(?:人工)?评审\s*[:：]\s*([^\n]+)/)
  const value = (section || inline?.[1] || '').replace(/\s+/g, '')
  if (!value) return false
  if (/不开启|关闭|否|不要|无需/.test(value)) return false
  return /开启|打开|^是$|需要人工/.test(value)
}

/** 需求澄清：提出人、背景、项目、具体内容、边界都要写明。 */
function clarifyGap(body: string): string | null {
  if (!body.trim()) return '没有 clarification.md'
  for (const [key, reason] of CLARIFY_FIELDS) {
    const chunk = sliceHeading(body, key)
    const text = (chunk || '')
      .split('\n')
      .filter((line) => !/^#+\s*/.test(line.trim()))
      .join('\n')
      .trim()
    if (!text || /^(待定|待补充)$/.test(text)) return reason
  }
  return null
}

interface HumanReview {
  status?: string
  reviewer?: string
  comments?: unknown
  sha256?: string
}

function docSha256(file: string): string {
  return createHash('sha256').update(fs.readFileSync(file)).digest('hex')
}

/** 人工评审：未确认则停；有意见则回到对应文档。文档改过必须重新确认。 */
function humanReviewGap(
  dir: string,
  file: string,
  docName: string,
  label: string,
): { ok: boolean; reason: string; rewindDoc: boolean } {
  const docPath = path.join(dir, docName)
  const reviewPath = path.join(dir, file)
  if (!fs.existsSync(reviewPath)) {
    return { ok: false, reason: `${label}尚未人工确认`, rewindDoc: false }
  }
  let j: HumanReview
  try {
    j = JSON.parse(readText(reviewPath)) as HumanReview
  } catch {
    return { ok: false, reason: `${file} 无法解析`, rewindDoc: false }
  }
  const comments = Array.isArray(j.comments) ? j.comments : null
  if (comments === null) return { ok: false, reason: `${file} 缺少 comments 列表`, rewindDoc: false }
  if (comments.length > 0) {
    return { ok: false, reason: `${label}有 ${comments.length} 条未关闭意见`, rewindDoc: true }
  }
  if (j.status !== 'approved') {
    return { ok: false, reason: `${label}未获人工明确通过`, rewindDoc: false }
  }
  const reviewer = (j.reviewer || '').trim()
  if (!reviewer || reviewer === '待定') {
    return { ok: false, reason: `${label}没有评审人`, rewindDoc: false }
  }
  if (!fs.existsSync(docPath) || j.sha256 !== docSha256(docPath)) {
    return { ok: false, reason: `${label}之后文档已改，须重新人工确认`, rewindDoc: false }
  }
  return { ok: true, reason: `${label}已由 ${reviewer} 确认`, rewindDoc: false }
}

/** 需求文档在编号与验收之外的门禁 */
function requirementExtra(body: string): string | null {
  if (!/用户动线/.test(body)) return '需求文档没有用户动线'
  if (!hasMermaid(body, /```mermaid[\s\S]*?(flowchart|graph )/i)) {
    return '用户动线缺少动线图（mermaid flowchart）'
  }
  const features = sliceHeading(body, '功能列表')
  if (features && /前端|页面|界面/.test(features)) {
    const proto = sliceHeading(body, '原型图')
    if (!proto) return '功能列表涉及前端，但没有原型图'
    if (/```mermaid[\s\S]*?(flowchart|graph )/i.test(proto)) {
      return '原型图不能是流程图，要画实际页面的示意图'
    }
    if (!/模块/.test(proto) || !/功能/.test(proto)) {
      return '原型图没有标出前端模块及其功能'
    }
    const interact = sliceHeading(body, '交互图')
    if (!interact || !/```mermaid/i.test(interact)) {
      return '功能列表涉及前端，但没有交互图'
    }
  }
  return null
}

interface HttpCase {
  id: string
  api: string
  change: '新增' | '修改'
  direction: '正向' | '反向'
}

/** 从某一级标题切到下一个同级或更高级标题。 */
function sliceHeading(body: string, keyword: string): string | null {
  const lines = body.split('\n')
  let start = -1
  let level = 0
  for (let i = 0; i < lines.length; i++) {
    const m = /^(#{1,6})\s+/.exec(lines[i])
    if (!m) continue
    if (start < 0) {
      if (lines[i].includes(keyword)) {
        start = i
        level = m[1].length
      }
      continue
    }
    if (m[1].length <= level) return lines.slice(start, i).join('\n')
  }
  if (start >= 0) return lines.slice(start).join('\n')
  return null
}

function classifyApis(iface: string): Array<{ api: string; change: '' | '新增' | '修改' }> {
  const chunks = iface.split(/^(?=#{2,6}\s)/m).filter((chunk) => chunk.trim())
  const found: Array<{ api: string; change: '' | '新增' | '修改' }> = []
  const seen = new Set<string>()
  for (const chunk of chunks) {
    const label = /变更\s*[:：]\s*(新增|修改)/.exec(chunk)?.[1] as '新增' | '修改' | undefined
    const re = /(POST|GET|PUT|PATCH|DELETE)\s+(\/[A-Za-z0-9_./{}-]+)/g
    let m: RegExpExecArray | null
    while ((m = re.exec(chunk))) {
      const api = `${m[1]} ${m[2]}`
      if (seen.has(api)) continue
      seen.add(api)
      found.push({ api, change: label || '' })
    }
  }
  return found
}

function parseHttpCases(section: string): { cases: HttpCase[]; error: string | null } {
  const cases: HttpCase[] = []
  const seen = new Set<string>()
  for (const line of section.split('\n')) {
    const idm = /BE-\d+/.exec(line)
    if (!idm) continue
    const id = idm[0]
    if (seen.has(id)) return { cases, error: `用例编号重复: ${id}` }
    seen.add(id)
    const pos = line.includes('正向')
    const neg = line.includes('反向')
    const add = line.includes('新增')
    const mod = line.includes('修改')
    if (pos === neg) return { cases, error: `用例 ${id} 须标明正向或反向` }
    if (add === mod) return { cases, error: `用例 ${id} 须标明新增或修改` }
    const mp = /(POST|GET|PUT|PATCH|DELETE)\s+(\/[A-Za-z0-9_./{}-]+)/.exec(line)
    if (!mp) return { cases, error: `用例 ${id} 未写 HTTP 接口` }
    cases.push({
      id,
      api: `${mp[1]} ${mp[2]}`,
      change: add ? '新增' : '修改',
      direction: pos ? '正向' : '反向',
    })
  }
  if (!cases.length) {
    return { cases, error: '后端测试未列举 HTTP 用例（需要 BE-编号、新增或修改、正向或反向）' }
  }
  return { cases, error: null }
}

function resolveHttpScript(
  dir: string,
  section: string,
): { file: string | null; named: string | null; shell: boolean } {
  const tokens = section.match(/(?:[A-Za-z0-9_./-]+)?tests\/[A-Za-z0-9_.-]+\.py|[A-Za-z0-9_./-]+\.py/g) || []
  if (!tokens.length) {
    const shell = section.match(/[A-Za-z0-9_./-]+\.sh/g)
    return { file: null, named: shell ? shell[0] : null, shell: Boolean(shell) }
  }
  for (const token of tokens) {
    const normalized = token.replace(/^\.\//, '')
    const base = path.basename(normalized)
    const relTests = normalized.includes('tests/')
      ? normalized.slice(normalized.lastIndexOf('tests/'))
      : path.join('tests', base)
    const candidates = [
      path.isAbsolute(normalized) ? normalized : '',
      path.join(dir, normalized),
      path.join(dir, relTests),
    ].filter(Boolean)
    for (const candidate of candidates) {
      if (fs.existsSync(candidate) && fs.statSync(candidate).isFile()) {
        return { file: candidate, named: token, shell: false }
      }
    }
  }
  return { file: null, named: tokens[0], shell: false }
}

function caseMissingInScript(script: string, ids: string[]): string[] {
  return ids.filter((id) => !new RegExp(`${id}(?!\\d)`).test(script))
}

/** 技术文档完成时，HTTP 脚本必须落盘，且新增/修改接口都有正向和反向用例。 */
function httpCaseGap(dir: string, body: string): string | null {
  const backend = sliceHeading(body, '后端测试')
  if (!backend) return '后端测试未单列 HTTP 用例'
  const iface = sliceHeading(body, '接口')
  if (!iface) return '接口设计未列出需要测试的 HTTP 接口'
  const apis = classifyApis(iface)
  if (!apis.length) return '接口设计未列出需要测试的 HTTP 接口'
  const parsed = parseHttpCases(backend)
  if (parsed.error) return parsed.error
  for (const api of apis) {
    if (!api.change) return `接口未标明新增或修改: ${api.api}`
    const rows = parsed.cases.filter((item) => item.api === api.api)
    if (!rows.some((item) => item.direction === '正向' && item.change === api.change)) {
      return `${api.change}接口 ${api.api} 缺少正向 case`
    }
    if (!rows.some((item) => item.direction === '反向' && item.change === api.change)) {
      return `${api.change}接口 ${api.api} 缺少反向 case`
    }
  }
  for (const item of parsed.cases) {
    if (!apis.some((api) => api.api === item.api)) {
      return `用例 ${item.id} 的接口未写入接口设计: ${item.api}`
    }
  }
  const script = resolveHttpScript(dir, backend)
  if (script.shell) return 'HTTP 接口测试脚本须用 Python 编写，并在脚本内写使用说明'
  if (!script.named) return '后端测试未给出 HTTP 接口测试脚本路径'
  if (!script.file) return `HTTP 接口测试脚本未落盘: ${script.named}`
  const text = readText(script.file)
  if (!text.trim()) return 'HTTP 接口测试脚本为空'
  if (!text.includes('使用说明')) return 'HTTP 接口测试脚本缺少使用说明'
  if (!/urllib\.request|import\s+requests|http\.client/.test(text)) {
    return 'HTTP 接口测试脚本未发起 HTTP 请求'
  }
  if (!/断言|code/.test(text)) return 'HTTP 接口测试脚本未对返回参数做断言'
  const missing = caseMissingInScript(text, parsed.cases.map((item) => item.id))
  if (missing.length) return `HTTP 接口测试脚本未包含用例 ${missing.join(' ')}`
  return null
}

/** 技术文档在功能编号覆盖之外的门禁。返回第一条缺失原因。 */
function techExtra(dir: string, body: string): string | null {
  if (!/架构/.test(body) || !hasMermaid(body, /```mermaid[\s\S]*?(flowchart|graph )/i)) {
    return '整体架构缺少架构图（mermaid flowchart 或 graph）'
  }
  if (!hasMermaid(body, /```mermaid[\s\S]*?sequenceDiagram/i)) {
    return '功能流程缺少时序图（mermaid sequenceDiagram）'
  }
  if (!/详细设计/.test(body)) return '缺少详细设计'
  if (!/修改点|改动点/.test(body)) return '详细设计未写清全部改动点'
  if (!/影响面/.test(body)) return '详细设计未写每个改动点的影响面'
  if (!/现有流程/.test(body) || !/现有功能/.test(body)) {
    return '详细设计未标明对现有流程和现有功能的影响'
  }
  if (!/依赖/.test(body) || !/实现顺序/.test(body)) {
    return '详细设计未写改动点的依赖关系和实现顺序'
  }
  if (/备选|方案\s*[AB2二]|方案一|方案二/.test(body)) {
    if (!/对比|优劣/.test(body) || !/选择|采用|选定/.test(body)) {
      return '存在多个方案，但未对比优劣并写明最终选择'
    }
  }
  if (!/接口/.test(body) || !/请求/.test(body) || !/返回/.test(body) || !/示例/.test(body)) {
    return '接口缺少请求参数、返回参数或示例'
  }
  if (!/索引/.test(body) || !(/SELECT\b/i.test(body) || /查询语句/.test(body) || /```sql/i.test(body))) {
    return '数据模型缺少索引或相关查询语句'
  }
  if (!/前端测试/.test(body) || !/浏览器/.test(body) || !/操作/.test(body)) {
    return '测试方案缺少前端浏览器操作的关键流程'
  }
  if (!/后端测试/.test(body) || !/HTTP/i.test(body) || !/断言/.test(body)) {
    return '测试方案缺少后端 HTTP 接口断言'
  }
  const httpGap = httpCaseGap(dir, body)
  if (httpGap) return httpGap
  const cases = readText(path.join(dir, 'test-cases.md'))
  if (!/现有流程|现有功能/.test(cases)) {
    return '测试 Case 未体现改动点对现有流程或现有功能的影响'
  }
  return null
}

function layoutIssue(root: string, codePath: string): string | null {
  const abs = absPath(root, codePath)
  const rel = path.relative(root, abs)
  if (rel.startsWith('..') || path.isAbsolute(rel)) return null
  let norm = rel.split(path.sep).join('/')
  if (norm.startsWith('futty_golang/')) norm = norm.slice('futty_golang/'.length)
  const allowed = LAYOUT_PREFIXES.some((pre) => norm === pre.slice(0, -1) || norm.startsWith(pre))
  if (!allowed) return `${norm} 不在知识库允许的落盘目录`
  if (norm.startsWith('back_end/') && norm.endsWith('.go')) {
    if (norm.startsWith('back_end/service/')) {
      return `${norm} 不符合分包规范（禁止 back_end 顶层 service/）`
    }
    if (norm.includes('/dal/') && !norm.includes('/repo/')) {
      return `${norm} 不符合分包规范（dal 只能放在 repo 下）`
    }
  }
  return null
}

function scriptFile(root: string, cmd: string): string | null {
  const skip = new Set(['bash', 'sh', 'npx', 'tsx', 'node', 'go', 'npm', 'pnpm'])
  for (const raw of cmd.split(/\s+/)) {
    const token = raw.replace(/^['"]|['"]$/g, '')
    if (!token || token.startsWith('-') || skip.has(token)) continue
    const abs = absPath(root, token)
    if (fs.existsSync(abs) && fs.statSync(abs).isFile()) return abs
  }
  return null
}

function scriptInCommand(root: string, cmd: string): boolean {
  return scriptFile(root, cmd) !== null
}

interface CrEvidence {
  status?: string
  skill?: string
  blocking?: unknown
}

function blockingCount(blocking: unknown): number | null {
  if (Array.isArray(blocking)) return blocking.length
  if (typeof blocking === 'number' && Number.isFinite(blocking)) return blocking
  return null
}

const CR_REPORT_SECTIONS = ['代码实现的功能', '对现有系统的影响', '代码CR意见'] as const

function sectionBody(body: string, title: string): string | null {
  const re = new RegExp(`^##\\s+${title}\\s*$`, 'm')
  const found = re.exec(body)
  if (!found) return null
  const rest = body.slice(found.index + found[0].length)
  const next = /^##\s+/m.exec(rest)
  return (next ? rest.slice(0, next.index) : rest).trim()
}

function opinionBlockers(section: string): number {
  let n = 0
  for (const line of section.split('\n')) {
    if (/无阻塞/.test(line)) continue
    if (/\*\*阻塞\*\*/.test(line) || /\|\s*阻塞\s*\|/.test(line) || /严重程度\s*[:：]\s*阻塞/.test(line)) n++
  }
  return n
}

function checkCrReport(dir: string): { ok: boolean; reason: string } {
  const reportPath = path.join(dir, 'cr-report.md')
  if (!fs.existsSync(reportPath)) {
    return {
      ok: false,
      reason: '无 cr-report.md。代码评审必须输出评审报告，包含代码实现的功能、对现有系统的影响、代码CR意见',
    }
  }
  const body = readText(reportPath)
  for (const title of CR_REPORT_SECTIONS) {
    const chunk = sectionBody(body, title)
    if (chunk === null) return { ok: false, reason: `代码评审报告缺少「${title}」` }
    if (!chunk) return { ok: false, reason: `代码评审报告「${title}」为空` }
  }
  const opinions = sectionBody(body, '代码CR意见') || ''
  const blockers = opinionBlockers(opinions)
  if (blockers > 0) return { ok: false, reason: `代码评审存在 ${blockers} 个阻塞性意见` }
  if (!/无阻塞性问题/.test(opinions)) {
    return { ok: false, reason: '代码CR意见未写明无阻塞性问题' }
  }
  return { ok: true, reason: '评审报告已包含功能、影响和 CR 意见，且无阻塞性意见' }
}

function checkCr(
  root: string,
  dir: string,
  env: WorkflowEnv,
  runShellCmd: boolean,
): { ok: boolean; reason: string } {
  if (env.crSkip) {
    return { ok: true, reason: 'cr_skip=1（仅存量）' }
  }
  const crPath = path.join(dir, 'cr.json')
  if (!fs.existsSync(crPath)) {
    return { ok: false, reason: '无 cr.json。代码评审必须使用 code-review skill 并写入证据（存量可 cr_skip=1）' }
  }
  let j: CrEvidence
  try {
    j = JSON.parse(readText(crPath)) as CrEvidence
  } catch {
    return { ok: false, reason: 'cr.json 无法解析' }
  }
  if (j.skill !== 'code-review') {
    return { ok: false, reason: 'cr.json 未标明 skill=code-review' }
  }
  const blockers = blockingCount(j.blocking)
  if (blockers === null) {
    return { ok: false, reason: 'cr.json 缺少 blocking 列表' }
  }
  if (blockers > 0) {
    return { ok: false, reason: `代码评审存在 ${blockers} 个阻塞性问题` }
  }
  if (j.status !== 'approved') {
    return { ok: false, reason: `cr.json status=${j.status || 'missing'}（需要 approved，且无阻塞项）` }
  }
  const reportGap = checkCrReport(dir)
  if (!reportGap.ok) return reportGap
  if (runShellCmd && env.cr.trim()) {
    const r = runShell(root, env.cr)
    if (!r.ok) return { ok: false, reason: `cr= 退出非 0: ${env.cr}；${r.tail}` }
  }
  for (const g of env.groups) {
    const file = path.join(dir, `cr-${g}.json`)
    if (!fs.existsSync(file)) return { ok: false, reason: `组 ${g} 没有 cr-${g}.json` }
    let gj: CrEvidence
    try {
      gj = JSON.parse(readText(file)) as CrEvidence
    } catch {
      return { ok: false, reason: `组 ${g} 的 cr-${g}.json 无法解析` }
    }
    if (gj.skill !== 'code-review') return { ok: false, reason: `组 ${g} 未标明 skill=code-review` }
    const n = blockingCount(gj.blocking)
    if (n === null) return { ok: false, reason: `组 ${g} 缺少 blocking 列表` }
    if (n > 0) return { ok: false, reason: `组 ${g} 代码评审存在 ${n} 个阻塞性问题` }
    if (gj.status !== 'approved') return { ok: false, reason: `组 ${g} 的评审未 approved` }
  }
  return { ok: true, reason: 'code-review skill，无阻塞项' }
}

const ATTEMPTS = '.gate-attempts.json'

/** 失败原因指向的阶段。对不上时，失败段自己就是原因。 */
export function causeStage(failed: StageName, reason: string): StageName {
  const text = reason || ''
  if (/没有 clarification|需求澄清没有/.test(text)) return '需求澄清'
  if (/需求评审有 .+未关闭意见/.test(text)) return '需求文档'
  if (/技术评审有 .+未关闭意见/.test(text)) return '技术文档'
  if (/需求评审|requirement-review/.test(text)) return '需求评审'
  if (/技术评审|tech-review/.test(text)) return '技术评审'
  if (/没有 requirement|没有「验收」|没有功能编号|用户动线|动线图|原型图|交互图/.test(text)) return '需求文档'
  if (/技术文档未点名|补进技术文档/.test(text)) return '技术文档'
  if (/代码评审存在 .+阻塞/.test(text)) return '代码'
  if (/未配置 deploy_local=/.test(text)) return '自动化测试'
  if (failed === '部署') return '部署'
  if (/本地部署失败/.test(text)) {
    return /error TS|go build|编译|build failed|cannot find|undefined:|syntax error|Build failed/i.test(text)
      ? '代码'
      : '自动化测试'
  }
  if (/无 cr\.json|cr\.json|无 cr-report|cr-report|代码评审报告|代码CR意见/.test(text)) return '代码评审'
  if (/不符合知识库|代码路径不存在|没有 workflow\.env|未配置 code=|未配置 release=|测试未配置 test_/.test(text)) {
    return '代码'
  }
  if (/后端测试脚本未包含|HTTP 接口测试脚本|后端测试未单列|后端测试未给出|测试报告缺少|测试报告总结/.test(text)) {
    return '技术文档'
  }
  if (/测试报告存在未通过用例|前端测试没通过|后端测试没通过/.test(text)) return '代码'
  if (/没有指向已落盘脚本/.test(text)) return /后端/.test(text) ? '技术文档' : '自动化测试'
  if (/就绪检查退出非 0/.test(text)) {
    if (/No such file|不存在|not found/i.test(text)) return '代码'
    return '部署'
  }
  if (/progress\.md|任务勾选/.test(text)) return '执行方案'
  if (
    /没有 tech-design|技术文档未覆盖|详细设计|影响面|现有流程|现有功能|测试 Case 未体现|接口未标明|缺少正向 case|缺少反向 case|接口未写入|整体架构|功能流程缺少|用例编号|须标明|未写 HTTP 接口|使用说明/.test(
      text,
    )
  ) {
    return '技术文档'
  }
  return failed
}

function applyRetry(dir: string, report: GateReport, record: boolean): GateReport {
  if (!record) return report
  const file = path.join(dir, ATTEMPTS)
  let counts: Record<string, number> = {}
  try {
    counts = (JSON.parse(readText(file)) as { counts?: Record<string, number> }).counts || {}
  } catch {
    counts = {}
  }
  for (const key of Object.keys(counts)) {
    if (!key.includes('\u0000')) delete counts[key]
  }
  for (const stage of report.stages) {
    if (stage.state !== '通过') continue
    for (const key of Object.keys(counts)) {
      if (key.startsWith(`${stage.name}\u0000`)) delete counts[key]
    }
  }
  const failed = report.stages.find((s) => s.state === '未通过')
  if (!failed) {
    if (fs.existsSync(file)) fs.rmSync(file)
    return report
  }
  const reasonKey = `${failed.name}\u0000${failed.reason || '未通过'}`
  const n = (counts[reasonKey] || 0) + 1
  counts[reasonKey] = n
  fs.mkdirSync(dir, { recursive: true })
  fs.writeFileSync(file, JSON.stringify({ counts }, null, 2) + '\n')
  report.retry_count = n
  const reason = failed.reason || '未通过'
  const cause = causeStage(failed.name, reason)
  report.rewind_to = cause
  report.cause_stage = cause
  if (n >= 2) {
    report.needs_human = true
    report.next_action = `「${failed.name}」已连续未通过 ${n} 次。停止自动重做，需人工判断从哪一段重新开始。原因：${reason}。导致失败的阶段是「${cause}」。`
    return report
  }
  if (cause === failed.name) {
    report.next_action = `「${failed.name}」未通过。原因：${reason}。导致失败的就是这一阶段，重新执行本阶段。通过后自动进入下一步。`
    return report
  }
  report.next_action = `「${failed.name}」未通过。原因：${reason}。导致失败的阶段是「${cause}」，从该阶段重新执行。该阶段通过后自动进入后续阶段。`
  return report
}

export interface EvaluateOptions {
  /** false = 静态：不执行 test/release/cr 命令（仍读 cr.json） */
  runCommands?: boolean
  /** true = 记录连续失败次数。仅 CLI 的 next 打开，避免 status 把次数打满 */
  recordRetry?: boolean
}

export function evaluate(
  root: string,
  dir: string,
  opts: EvaluateOptions = {},
): GateReport {
  const runCommands = opts.runCommands !== false
  const recordRetry = opts.recordRetry === true
  let testReport = ''
  const finish = (stagesArg: Stage[], nextArg: string) => {
    const base = report(dir, stagesArg, nextArg)
    if (testReport) base.test_report = testReport
    return applyRetry(dir, base, recordRetry)
  }
  const stages: Stage[] = WORKFLOW.map((name) => ({ name, state: '未开始' as const }))
  let next = ''
  let blocked = false

  const markRest = (from: number) => {
    for (let i = from; i < stages.length; i++) {
      stages[i].state = '未开始'
      stages[i].reason = '上一阶段未通过'
    }
  }

  const clarifyPath = path.join(dir, 'clarification.md')
  const reqPath = path.join(dir, 'requirement.md')
  const techPath = path.join(dir, 'tech-design.md')
  const progPath = path.join(dir, 'progress.md')
  const envPath = path.join(dir, 'workflow.env')

  const reqBody = readText(reqPath)
  const featureIDs = uniqueF(reqBody)

  // 0 需求澄清
  {
    const gap = clarifyGap(readText(clarifyPath))
    if (gap) {
      stages[0] = { name: '需求澄清', state: '未通过', reason: gap }
      next = '先写 clarification.md，写明提出人、修改背景、修改的项目、具体内容和边界'
      blocked = true
    } else {
      stages[0] = { name: '需求澄清', state: '通过' }
    }
  }
  if (blocked) {
    markRest(1)
    return finish(stages, next)
  }

  // 1 需求文档（基于已通过的需求澄清）
  if (!fs.existsSync(reqPath)) {
    stages[1] = { name: '需求文档', state: '未通过', reason: '没有 requirement.md' }
    next = '按 clarification.md 写 requirement.md，写上功能编号和验收'
    blocked = true
  } else if (!reqBody.includes('验收')) {
    stages[1] = { name: '需求文档', state: '未通过', reason: '需求文档没有「验收」' }
    next = '在 requirement.md 为功能补上验收'
    blocked = true
  } else if (featureIDs.length === 0) {
    stages[1] = { name: '需求文档', state: '未通过', reason: '需求文档没有功能编号' }
    next = '在 requirement.md 写上 F01 这类功能编号'
    blocked = true
  } else {
    const extra = requirementExtra(reqBody)
    if (extra) {
      stages[1] = { name: '需求文档', state: '未通过', reason: extra }
      next = extra
      blocked = true
    } else {
      stages[1] = { name: '需求文档', state: '通过' }
    }
  }
  if (blocked) {
    markRest(2)
    return finish(stages, next)
  }

  // 2 需求评审：人工明确通过之前不进入技术文档
  {
    const review = humanReviewGap(dir, 'requirement-review.json', 'requirement.md', '需求评审')
    if (review.ok) {
      stages[2] = { name: '需求评审', state: '通过', reason: review.reason }
    } else {
      stages[2] = { name: '需求评审', state: '未通过', reason: review.reason }
      next = review.rewindDoc
        ? '按人工意见修改 requirement.md，改完后重新提交需求评审'
        : '把 requirement.md 交给人工评审。有意见就改文档；人工明确通过后，按当前文档的 sha256 写入 requirement-review.json'
      blocked = true
    }
  }
  if (blocked) {
    markRest(3)
    return finish(stages, next)
  }

  // 3 技术文档
  const techBody = readText(techPath)
  if (!fs.existsSync(techPath)) {
    stages[3] = { name: '技术文档', state: '未通过', reason: '没有 tech-design.md' }
    next = '先写 tech-design.md，并点名需求里的每个功能编号'
    blocked = true
  } else {
    const miss = missingF(featureIDs, techBody)
    if (miss.length) {
      stages[3] = {
        name: '技术文档',
        state: '未通过',
        reason: `技术文档未覆盖 ${miss.join(' ')}`,
      }
      next = `在 tech-design.md 写上: ${miss.join(' ')}`
      blocked = true
    } else {
      const extra = techExtra(dir, techBody)
      if (extra) {
        stages[3] = { name: '技术文档', state: '未通过', reason: extra }
        next = extra
        blocked = true
      } else {
        stages[3] = { name: '技术文档', state: '通过' }
      }
    }
  }
  if (blocked) {
    markRest(4)
    return finish(stages, next)
  }

  // 4 技术评审：默认关闭；澄清写明开启后，人工明确通过之前不进入执行方案
  {
    if (!techReviewEnabled(readText(clarifyPath))) {
      stages[4] = { name: '技术评审', state: '通过', reason: '需求澄清未开启技术评审' }
    } else {
      const review = humanReviewGap(dir, 'tech-review.json', 'tech-design.md', '技术评审')
      if (review.ok) {
        stages[4] = { name: '技术评审', state: '通过', reason: review.reason }
      } else {
        stages[4] = { name: '技术评审', state: '未通过', reason: review.reason }
        next = review.rewindDoc
          ? '按人工意见修改 tech-design.md，改完后重新提交技术评审'
          : '把 tech-design.md 交给人工评审。有意见就改文档；人工明确通过后，按当前文档的 sha256 写入 tech-review.json'
        blocked = true
      }
    }
  }
  if (blocked) {
    markRest(5)
    return finish(stages, next)
  }

  // 5 执行方案
  const progBody = readText(progPath)
  if (!fs.existsSync(progPath)) {
    stages[5] = { name: '执行方案', state: '未通过', reason: '没有 progress.md' }
    next = '写 progress.md：按每个 F 分组并加任务勾选行'
    blocked = true
  } else {
    const gaps = progressGaps(featureIDs, progBody)
    if (gaps.length) {
      stages[5] = {
        name: '执行方案',
        state: '未通过',
        reason: `progress 缺少按 F 分组的任务勾选: ${gaps.join(' ')}`,
      }
      next = `在 progress.md 为这些 F 建分组并加 - [ ] 任务: ${gaps.join(' ')}`
      blocked = true
    } else {
      stages[5] = { name: '执行方案', state: '通过' }
    }
  }
  if (blocked) {
    markRest(6)
    return finish(stages, next)
  }

  // 6 代码
  const env = parseEnv(envPath)
  if (!fs.existsSync(envPath)) {
    stages[6] = { name: '代码', state: '未通过', reason: '没有 workflow.env' }
    next = '在需求目录写 workflow.env，用 code=、deploy_local=、test_fe=、test_be=、deploy= 声明路径和命令'
    blocked = true
  } else if (env.code.length === 0) {
    stages[6] = { name: '代码', state: '未通过', reason: '未配置 code=' }
    next = '在 workflow.env 增加 code=相对仓库根的路径'
    blocked = true
  } else {
    const missing = env.code.filter((p) => !fs.existsSync(absPath(root, p)))
    if (missing.length) {
      stages[6] = {
        name: '代码',
        state: '未通过',
        reason: `代码路径不存在: ${missing.join(' ')}`,
      }
      next = '补上这些文件，或改掉 workflow.env 里的 code='
      blocked = true
    } else {
      const layout = env.code.map((p) => layoutIssue(root, p)).filter((x): x is string => !!x)
      const offDesign = env.code.filter((p) => !techBody.includes(path.basename(p)))
      if (layout.length) {
        stages[6] = {
          name: '代码',
          state: '未通过',
          reason: `不符合知识库落盘/分包: ${layout.join('；')}`,
        }
        next = '把代码挪到知识库允许的目录，并按知识库分包规范重放（领域有专页则按领域）'
        blocked = true
      } else if (offDesign.length) {
        stages[6] = {
          name: '代码',
          state: '未通过',
          reason: `代码未按设计方案落盘，技术文档未点名: ${offDesign.join(' ')}`,
        }
        next = '只实现详细设计里写明的修改点，或把这些路径补进技术文档'
        blocked = true
      } else {
        stages[6] = { name: '代码', state: '通过' }
      }
    }
  }
  if (blocked) {
    markRest(7)
    return finish(stages, next)
  }

  // 7 代码评审（必须 code-review skill，且无阻塞项）
  {
    const cr = checkCr(root, dir, env, runCommands)
    if (cr.ok) {
      stages[7] = { name: '代码评审', state: '通过', reason: cr.reason }
    } else {
      stages[7] = { name: '代码评审', state: '未通过', reason: cr.reason }
      next = '用 code-review skill 评审，把无阻塞项的结论写入 cr.json'
      blocked = true
    }
  }
  if (blocked) {
    markRest(8)
    return finish(stages, next)
  }

  // 8 自动化测试：先按 local-deployer 重编前后端并启动本地服务，再跑前端浏览器 Case 与后端 HTTP Case
  {
    const gaps: string[] = []
    if (!env.deployLocal.trim()) {
      stages[8] = {
        name: '自动化测试',
        state: '未通过',
        reason: '未配置 deploy_local=（自测前须按 local-deployer 重编前后端并启动本地服务）',
      }
      next = '在 workflow.env 写 deploy_local=，命令要重新编译前后端并启动本地服务，然后再跑测试脚本'
      markRest(9)
      return finish(stages, next)
    }
    if (runCommands) {
      const dep = runShell(root, env.deployLocal)
      if (!dep.ok) {
        stages[8] = {
          name: '自动化测试',
          state: '未通过',
          reason: `本地部署失败，未执行测试脚本: ${env.deployLocal}；原因: ${dep.tail || '退出非 0'}`,
        }
        next = '先修好本地编译和启动，再跑测试脚本'
        markRest(9)
        return finish(stages, next)
      }
    }
    const runs: Array<{ label: string; cmd: string }> = [
      { label: '前端', cmd: env.testFe },
      { label: '后端', cmd: env.testBe },
    ]
    for (const item of runs) {
      if (!item.cmd.trim()) {
        gaps.push(`${item.label}测试未配置 test_${item.label === '前端' ? 'fe' : 'be'}=`)
        continue
      }
      const file = scriptFile(root, item.cmd)
      if (!file) {
        gaps.push(`${item.label}测试命令没有指向已落盘脚本: ${item.cmd}`)
        continue
      }
      if (item.label === '后端') {
        const ids = parseHttpCases(sliceHeading(techBody, '后端测试') || '').cases.map((row) => row.id)
        const missing = caseMissingInScript(readText(file), ids)
        if (missing.length) {
          gaps.push(`后端测试脚本未包含技术文档用例 ${missing.join(' ')}`)
        }
      }
      if (!runCommands) continue
      const r = runShell(root, item.cmd)
      if (item.label === '后端') {
        const ids = parseHttpCases(sliceHeading(techBody, '后端测试') || '').cases.map((row) => row.id)
        const gap = httpReportGap(r.text, ids)
        if (!gap && r.text.trim()) testReport = r.text.trim()
        if (gap) gaps.push(gap)
        else if (r.ok && /是否通过\s*[:：]\s*未通过/.test(r.text)) {
          gaps.push('测试报告存在未通过用例，但脚本退出码为 0')
        }
      }
      if (!r.ok) gaps.push(`${item.label}测试没通过: ${item.cmd}；原因: ${r.tail || '退出非 0'}`)
    }
    if (runCommands) {
      for (const g of env.groups) {
        const text = readText(path.join(dir, 'tests', `report-${g}.txt`))
        if (!/用例总数/.test(text) || !/是否通过/.test(text)) {
          gaps.push(`组 ${g} 没有单独的测试报告`)
        }
      }
    }
    if (gaps.length) {
      stages[8] = { name: '自动化测试', state: '未通过', reason: gaps.join('；') }
      next = gaps[0]
      markRest(9)
      return finish(stages, next)
    }
    stages[8] = {
      name: '自动化测试',
      state: '通过',
      reason: runCommands ? '前端与后端测试脚本通过' : '已配置前后端脚本（列表未执行）',
    }
  }

  // 9 部署：开发分支推到远端，并合入远端默认分支
  if (!env.deploy.length) {
    stages[9] = { name: '部署', state: '未通过', reason: '未配置 deploy=（仓库路径 开发分支）' }
    next = '在 workflow.env 为每个改动的仓库写 deploy=<仓库路径> <开发分支>'
    return finish(stages, next)
  }
  const merged: string[] = []
  for (const item of env.deploy) {
    const gap = deployGap(absPath(root, item.repo), item.branch, runCommands)
    if (gap) {
      stages[9] = { name: '部署', state: '未通过', reason: `${item.repo}: ${gap}` }
      next = '把开发分支推到远端，再合入默认分支并推送：git push -u origin <分支>；git checkout master && git pull && git merge <分支> && git push origin master'
      return finish(stages, next)
    }
    merged.push(`${item.repo}@${item.branch}`)
  }
  stages[9] = {
    name: '部署',
    state: '通过',
    reason: `开发分支已推到远端并合入默认分支: ${merged.join(' ')}（≠ 生产发布）`,
  }
  next = '十段都已通过：开发分支已推到远端并合入默认分支（生产发布须人工确认）'
  return finish(stages, next)
}

function git(repo: string, args: string[]): string | null {
  try {
    return execFileSync('git', ['-C', repo, ...args], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
      env: localEnv(),
    }).trim()
  } catch {
    return null
  }
}

/** 开发分支须已推到 origin，且被 origin 的默认分支包含。 */
function deployGap(repo: string, branch: string, fetch: boolean): string | null {
  if (git(repo, ['rev-parse', '--git-dir']) === null) return `不是 git 仓库: ${repo}`
  if (fetch) git(repo, ['fetch', '-q', 'origin'])
  const head = git(repo, ['symbolic-ref', '-q', '--short', 'refs/remotes/origin/HEAD'])
  const main =
    head ||
    ['origin/master', 'origin/main'].find((ref) => git(repo, ['rev-parse', '--verify', '-q', ref]) !== null) ||
    ''
  if (!main) return '找不到远端默认分支 origin/master'
  if (`origin/${branch}` === main) return `开发分支不能是默认分支 ${branch}`
  const remote = git(repo, ['rev-parse', '--verify', '-q', `refs/remotes/origin/${branch}`])
  if (remote === null) return `开发分支未推送到远端: ${branch}`
  const local = git(repo, ['rev-parse', '--verify', '-q', `refs/heads/${branch}`])
  if (local !== null && local !== remote && git(repo, ['merge-base', '--is-ancestor', local, remote]) === null) {
    return `本地开发分支有未推送的提交: ${branch}`
  }
  if (git(repo, ['merge-base', '--is-ancestor', remote, main]) === null) {
    return `开发分支未合入 ${main}: ${branch}`
  }
  return null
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
      return `${s.name.padEnd(10)} ${s.state}${reason}`
    }),
    `下一动作: ${report.next_action}`,
  ]
  if (report.cause_stage) lines.push(`导致失败的阶段: ${report.cause_stage}`)
  if (report.test_report) {
    lines.push('', '测试报告:', report.test_report)
  }
  process.stderr.write(lines.join('\n') + '\n')
}

export function exitCode(report: GateReport): number {
  return report.all_passed ? 0 : 2
}

export function stageIndex(name: StageName): number {
  return WORKFLOW.indexOf(name)
}
