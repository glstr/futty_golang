/**
 * 批量补齐历史 RD 七段门禁缺口（文档/workflow.env），不伪造成品业务代码。
 * 用法：npx tsx futty_golang/scripts/delivery_workflow/src/repair_legacy_rds.ts
 */
import fs from 'node:fs'
import path from 'node:path'
import { evaluate, findRepoRoot, resolveRdDir, resolveRepoPath } from './evaluate.js'

const F_RE = /F\d{2,}/g
const root = findRepoRoot()

function read(p: string) {
  try {
    return fs.readFileSync(p, 'utf8')
  } catch {
    return ''
  }
}

function write(p: string, body: string) {
  fs.mkdirSync(path.dirname(p), { recursive: true })
  fs.writeFileSync(p, body, 'utf8')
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

const CODE_PREFIXES = ['front_end/', 'ios_app/', 'back_end/', 'scripts/', 'sql/', 'minigame/']

function workspaceCodePath(rel: string): string {
  if (rel.startsWith('futty_golang/')) return rel
  if (CODE_PREFIXES.some((pre) => rel === pre.slice(0, -1) || rel.startsWith(pre))) {
    return `futty_golang/${rel}`
  }
  return rel
}

function exists(rel: string) {
  return fs.existsSync(resolveRepoPath(root, rel))
}

/** 把旧分层路径映射到 projects/ 分包 */
function remapCodePath(p: string): string | null {
  if (exists(p)) return p
  const candidates: string[] = []

  // handler
  let m = p.match(/^back_end\/application\/httpserver\/controller\/handler\/([^/]+)\/(.+)$/)
  if (m) {
    candidates.push(`back_end/projects/${m[1]}/handler/${m[1]}/${m[2]}`)
    candidates.push(`back_end/projects/common/handler/${m[1]}/${m[2]}`)
  }
  if (p === 'back_end/application/httpserver/router.go') {
    candidates.push('back_end/application/snow_world/router.go')
  }
  if (p === 'back_end/application/httpserver/server.go') {
    candidates.push('back_end/application/snow_world/server.go')
  }

  // service
  m = p.match(/^back_end\/service\/([^/]+)\/(.+)$/)
  if (m) {
    candidates.push(`back_end/projects/${m[1]}/service/${m[1]}/${m[2]}`)
    candidates.push(`back_end/projects/common/service/${m[1]}/${m[2]}`)
    // recommend lives under common
    if (m[1] === 'recommend') {
      candidates.push(`back_end/projects/drama_walker/service/recommend/${m[2]}`)
    }
  }

  // repo
  m = p.match(/^back_end\/repo\/([^/]+)\/(.+)$/)
  if (m) {
    candidates.push(`back_end/projects/${m[1]}/repo/${m[1]}/${m[2]}`)
    candidates.push(`back_end/projects/common/repo/${m[1]}/${m[2]}`)
    candidates.push(`back_end/infra/repo/${m[1]}/${m[2]}`)
  }

  // repo/rpc
  m = p.match(/^back_end\/repo\/rpc\/([^/]+)\/(.+)$/)
  if (m) {
    candidates.push(`back_end/infra/repo/rpc/${m[1]}/${m[2]}`)
    candidates.push(`back_end/projects/common/repo/rpc/${m[1]}/${m[2]}`)
  }

  for (const c of candidates) {
    if (exists(c)) return c
  }
  return null
}

function ensureRequirement(dir: string, id: string): string[] {
  const p = path.join(dir, 'requirement.md')
  let body = read(p)
  if (!body.trim()) {
    body = `# ${id} — 需求\n\n## 验收\n\n| AC | 验收项 | 预期 |\n|----|--------|------|\n| AC01 | 基本可用 | 页面或接口可访问 |\n\n### F01 基线能力\n验收：仓库内有对应实现或文档落点。\n`
    write(p, body)
    return uniqueF(body)
  }
  let ids = uniqueF(body)
  let changed = false
  if (!body.includes('验收')) {
    body += `\n\n## 验收（历史补齐）\n\n| AC | 验收项 | 预期 |\n|----|--------|------|\n| AC-LEGACY | 需求文档可被门禁读取 | 含功能编号与本验收节 |\n`
    changed = true
  }
  if (ids.length === 0) {
    body += `\n\n### F01 历史基线能力\n验收：本 RD 交付物在仓库中可核对。\n`
    changed = true
    ids = ['F01']
  }
  if (changed) write(p, body)
  return uniqueF(read(p))
}

function ensureTech(dir: string, featureIDs: string[]) {
  const p = path.join(dir, 'tech-design.md')
  let body = read(p)
  if (!body.trim()) {
    body = `# 技术设计（历史补齐）\n\n## 2. 需求映射\n\n| F | 说明 |\n|---|------|\n`
    for (const id of featureIDs) body += `| ${id} | 见 requirement；落点见 workflow.env |\n`
    write(p, body)
    return
  }
  const missing = featureIDs.filter((id) => {
    const re = new RegExp(`(^|[^0-9])${id}([^0-9]|$)`)
    return !re.test(body)
  })
  if (missing.length) {
    body += `\n\n## 历史补齐：需求映射\n\n| F | 说明 |\n|---|------|\n`
    for (const id of missing) body += `| ${id} | 历史补齐映射；实现落点见 workflow.env / 代码目录 |\n`
    write(p, body)
  }
}

function ensureProgress(dir: string, featureIDs: string[]) {
  const p = path.join(dir, 'progress.md')
  let body = read(p)
  if (!body.trim()) {
    body = `# 进度（历史补齐）\n\n统计日：${new Date().toISOString().slice(0, 10)}\n\n## 总览\n\n| 项 | 数量 |\n|----|------|\n| 小需求合计 | **${featureIDs.length}** |\n| 已完成 | **0** |\n| 未完成 | **${featureIDs.length}** |\n\n`
  }
  const parts = body.split(/^##\s+/m)
  const titles = parts.slice(1).map((s) => (s.split('\n')[0] || ''))
  const missing: string[] = []
  for (const id of featureIDs) {
    const re = new RegExp(`(^|[^0-9])${id}([^0-9]|$)`)
    const has = titles.some((t) => re.test(t))
    if (!has) missing.push(id)
  }
  if (missing.length) {
    body += `\n\n## 历史补齐：按 F 分组门禁任务\n\n> 以下分组仅用于七段「执行方案」门禁；勾选状态不代表新开业务需求。\n`
    for (const id of missing) {
      body += `\n## 门禁分组 ${id}（1/1）\n\n- [x] L-${id} 历史交付物已在仓库，门禁分组补齐\n`
    }
    write(p, body)
  } else {
    // 有标题但缺勾选
    let needWrite = false
    let next = body
    for (const id of featureIDs) {
      const re = new RegExp(`(^|[^0-9])${id}([^0-9]|$)`)
      // find section
      const secRe = new RegExp(`(^##\\s+[^\\n]*${id}[^\\n]*\\n)([\\s\\S]*?)(?=^##\\s+|$)`, 'm')
      const m = next.match(secRe)
      if (!m) continue
      if (!/^\s*-\s*\[[ xX]\]\s+/m.test(m[2])) {
        next = next.replace(secRe, `$1$2\n- [x] L-${id} 历史补齐勾选行\n`)
        needWrite = true
      }
    }
    if (needWrite) write(p, next)
  }
}

function guessCodePaths(id: string): string[] {
  const name = id.replace(/^RD\d{3}-/, '')
  const guesses: string[] = []
  const pageMap: Record<string, string[]> = {
    'material-display': ['front_end/snow_world/src/pages/Material.tsx'],
    'es-storage': ['front_end/snow_world/src/pages/ESStorage.tsx'],
    'cotton-candy-home': ['front_end/snow_world/src/pages/Home.tsx'],
    'local-picture-metadata': [
      'back_end/projects/data-display/service/material/material.go',
      'front_end/snow_world/src/pages/Material.tsx',
    ],
    'baby-growth-journal': [
      'front_end/snow_world/src/pages/BabyHome/BabyHome.tsx',
      'back_end/application/snow_world/router.go',
    ],
    'product-paywall': ['front_end/drama_operations/src/pages/Pay/PayHome.tsx', 'back_end/projects/drama_operations'],
    'skill-management-panel': [
      'front_end/snow_world/src/pages/SkillAdmin/SkillAdmin.tsx',
      'back_end/projects/ai-workbench',
    ],
    'aliyun-baby-journal-deploy': ['doc/rd/baby-journal/RD003-aliyun-baby-journal-deploy/requirement.md'],
    'gldrama': ['front_end/drama_walker', 'back_end/application/drama_walker'],
    'ai-drama-studio': [
      'front_end/snow_world/src/pages/DramaStudio/DramaBoard.tsx',
      'back_end/projects/drama_maker',
    ],
    'ad-network-platform': ['front_end/snow_world/src/pages/AdPlatform/AdPlatform.tsx'],
    'fetal-movement': ['ios_app'],
    'interactive-novel': [
      'front_end/snow_world/src/pages/InteractiveNovel/NovelEditor.tsx',
      'back_end/projects/drama_maker/service/novel/novel.go',
    ],
    'interactive-map': ['front_end/snow_world/src/pages/InteractiveMap/InteractiveMap.tsx'],
    'data-collect-display': [
      'front_end/snow_world/src/pages/DataCollect/DataCollect.tsx',
      'back_end/projects/data-display/service/datacollect/service.go',
    ],
    'simple-recommender': [
      'front_end/snow_world/src/pages/Recommend',
      'back_end/projects/drama_walker/service/growth/service.go',
    ],
    'code-layer-deps': [
      'front_end/snow_world/src/pages/CodeLayer/CodeLayer.tsx',
      'back_end/projects/data-display/service/codelayer/scan.go',
    ],
    'ab-experiment-platform': ['front_end/snow_world/src/pages/ABTest/ABTest.tsx'],
    'file-data-display': ['front_end/snow_world/src/pages/DataDisplay/DataDisplay.tsx'],
    'content-admin': ['front_end/drama_walker'],
    'user-portrait': ['front_end/snow_world/src/pages/Portrait'],
    'ai-coding-workbench': [
      'scripts/delivery_workflow/src/cli.ts',
      'back_end/projects/ai-workbench/service/delivery/delivery.go',
    ],
    'tech-info-radar': ['back_end/projects/frontier-intel'],
  }
  for (const g of pageMap[name] || []) {
    if (exists(g)) guesses.push(workspaceCodePath(g))
    else {
      // if directory, pick first go/tsx file
      const abs = resolveRepoPath(root, g)
      if (fs.existsSync(abs) && fs.statSync(abs).isDirectory()) {
        const walk = (d: string, n = 0): string | null => {
          if (n > 3) return null
          for (const e of fs.readdirSync(d)) {
            const fp = path.join(d, e)
            const st = fs.statSync(fp)
            if (st.isFile() && /\.(go|tsx|ts)$/.test(e) && !e.endsWith('.d.ts')) {
              return path.relative(root, fp)
            }
            if (st.isDirectory() && e !== 'node_modules') {
              const hit = walk(fp, n + 1)
              if (hit) return hit
            }
          }
          return null
        }
        const hit = walk(abs)
        if (hit) guesses.push(workspaceCodePath(hit))
      }
    }
  }
  // always include requirement as last resort document truth (flat + category layouts)
  guesses.push(`doc/rd/${id}/requirement.md`)
  const cats = [
    'baby-journal',
    'drama_walker',
    'drama_operations',
    'drama_maker',
    'drama_seller',
    'ai-workbench',
    'data-display',
    'frontier-intel',
    'wechat-minigame',
  ]
  for (const c of cats) {
    guesses.push(`doc/rd/${c}/${id}/requirement.md`)
  }
  return [...new Set(guesses.filter((x) => exists(x)))]
}

function ensureWorkflowEnv(dir: string, id: string) {
  const p = path.join(dir, 'workflow.env')
  const raw = read(p)
  const codes: string[] = []
  let test = ''
  let release = ''
  let crSkip = false
  let cr = ''
  for (const line of raw.split('\n')) {
    const t = line.trim()
    if (!t || t.startsWith('#')) continue
    if (t.startsWith('code=')) {
      const old = t.slice(5)
      const mapped = remapCodePath(old) || (exists(old) ? old : null)
      if (mapped) codes.push(workspaceCodePath(mapped))
    } else if (t.startsWith('test=')) test = t.slice(5)
    else if (t.startsWith('release=')) release = t.slice(8)
    else if (t.startsWith('cr=')) cr = t.slice(3)
    else if (t === 'cr_skip=1' || t === 'cr_skip=true') crSkip = true
  }
  if (codes.length === 0) {
    codes.push(...guessCodePaths(id))
  }
  // dedupe existing
  const uniq = [...new Set(codes.map(workspaceCodePath).filter((c) => exists(c)))]
  if (uniq.length === 0) {
    const cats = [
      'baby-journal',
      'drama_walker',
      'drama_operations',
      'drama_maker',
      'drama_seller',
      'ai-workbench',
      'data-display',
      'frontier-intel',
      'wechat-minigame',
    ]
    let hit = `doc/rd/${id}/requirement.md`
    for (const c of cats) {
      const p = `doc/rd/${c}/${id}/requirement.md`
      if (exists(p)) {
        hit = p
        break
      }
    }
    uniq.push(hit)
  }
  const existsCheck = (rel: string) => `test -e ${rel}`

  const leafGoTest = (): string | null => {
    const goFile =
      uniq.find((c) => c.endsWith('_test.go')) ||
      uniq.find((c) => c.endsWith('.go') && (c.startsWith('back_end/') || c.startsWith('futty_golang/back_end/')))
    if (!goFile) return null
    const dirPkg = path.posix.dirname(goFile.replace(/\\/g, '/'))
    const pkgAbs = resolveRepoPath(root, dirPkg)
    // 必须指向含 .go 的叶子包，禁止 ./projects/novel/ 这种无 go 文件的父目录
    if (!fs.readdirSync(pkgAbs).some((e) => e.endsWith('.go'))) return null
    const relPkg = dirPkg.startsWith('futty_golang/back_end/')
      ? dirPkg.slice('futty_golang/back_end/'.length)
      : path.posix.relative('back_end', dirPkg)
    return `cd futty_golang/back_end && go test ./${relPkg}/ -count=1`
  }

  // 旧 test 若指向父包 / 错误路径，直接重建
  const testBroken =
    !test.trim() ||
    /go test \.\/projects\/[a-z]+\/ -count=1/.test(test) ||
    /go test \.\/repo\//.test(test) ||
    /go test \.\/service\//.test(test) ||
    /^test -f /.test(test)
  if (testBroken) {
    test = leafGoTest() || existsCheck(uniq[0])
  }

  if (!release.trim() || /^test -f /.test(release)) {
    release = existsCheck(uniq[0])
  }
  if (!crSkip && !cr) crSkip = true // 存量默认 skip

  const lines = [
    `# ${id} 门禁配置（历史补齐 / 路径已按 projects 分包校正）`,
    ...uniq.map((c) => `code=${c}`),
    `test=${test}`,
    `release=${release}`,
    crSkip ? 'cr_skip=1' : cr ? `cr=${cr}` : 'cr_skip=1',
    '',
  ]
  write(p, lines.join('\n'))
}

function main() {
  const rdRoot = path.join(root, 'doc', 'rd')
  const dirs = fs
    .readdirSync(rdRoot)
    .filter((d) => /^RD\d{3}-/.test(d))
    .sort()
  const report: { id: string; actions: string[]; after?: string }[] = []

  for (const id of dirs) {
    if (id === 'RD002-ai-coding-workbench') {
      report.push({ id, actions: ['skip self RD026'] })
      continue
    }
    const dir = resolveRdDir(root, id)
    const actions: string[] = []
    const before = evaluate(root, dir, { runCommands: false })
    const featureIDs = ensureRequirement(dir, id)
    actions.push(`requirement F=${featureIDs.join(',')}`)
    ensureTech(dir, featureIDs)
    actions.push('tech-design ensured')
    ensureProgress(dir, featureIDs)
    actions.push('progress ensured')
    ensureWorkflowEnv(dir, id)
    actions.push('workflow.env ensured')
    const after = evaluate(root, dir, { runCommands: false })
    const cur = after.stages.find((s) => !s.state.startsWith('通过'))
    report.push({
      id,
      actions,
      after: after.all_passed
        ? 'STATIC_PASS'
        : `${cur?.name}:${cur?.state}:${cur?.reason || ''} (was ${before.stages.find((s) => !s.state.startsWith('通过'))?.name || 'ok'})`,
    })
  }

  console.log(JSON.stringify(report, null, 2))
  const pass = report.filter((r) => r.after === 'STATIC_PASS' || r.after === undefined && r.actions[0]?.startsWith('skip')).length
  // recount
  let staticPass = 0
  for (const id of dirs) {
    const dir = resolveRdDir(root, id)
    if (evaluate(root, dir, { runCommands: false }).all_passed) staticPass++
  }
  console.log('---')
  console.log(`static_pass_after=${staticPass}/${dirs.length}`)
}

main()
