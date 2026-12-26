import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { evaluate } from './evaluate.js'
import type { StageName } from './types.js'

function write(p: string, body: string) {
  fs.mkdirSync(path.dirname(p), { recursive: true })
  fs.writeFileSync(p, body, 'utf8')
}

const CLARIFY = `# 需求澄清

## 提出人
张三

## 修改背景
现有流程缺这一步

## 修改的项目
drama_walker

## 具体内容
增加示例功能

## 边界
不做支付
`

const CLARIFY_TECH_ON = `${CLARIFY}
## 技术评审

开启
`

const REQ = `### F01 甲
验收：能看见
## 用户动线
从入口到完成。
\`\`\`mermaid
flowchart TD
  A-->B
\`\`\`
`

const TECH = `## 整体架构
架构图
\`\`\`mermaid
flowchart TD
  UI-->API
\`\`\`
## 功能流程
\`\`\`mermaid
sequenceDiagram
  FE->>BE: call
\`\`\`
## 详细设计
改动点：ok.txt
影响面：新增文件
现有流程：无
现有功能：无
依赖：无
实现顺序：1. ok.txt
## 接口
### 创建
变更：新增
请求 POST /demo/item
请求参数 id
返回参数 code
示例 {"code":0}
## 数据模型
索引 idx_id
\`\`\`sql
SELECT id FROM t WHERE id=1
\`\`\`
## 测试方案
### 前端测试
浏览器操作：打开页面并提交
### 后端测试
HTTP 接口测试脚本 tests/be.py。对返回参数做断言。
| 用例 | 接口 | 变更 | 方向 | 断言 |
| BE-01 创建成功 | POST /demo/item | 新增 | 正向 | code=0 |
| BE-02 参数为空 | POST /demo/item | 新增 | 反向 | code 非 0 |
F01 落在 ok.txt
`

const BE_PY = `"""使用说明
python3 tests/be.py
"""
# BE-01 创建成功
# BE-02 参数为空
import urllib.request
print("断言 code")
`

const BE_OK = `#!/bin/sh
cat <<'EOF'
# 测试报告

## 总结
用例总数: 2
通过: 2
未通过: 0
- BE-01 创建成功 | POST /demo/item | 通过
- BE-02 参数为空 | POST /demo/item | 通过

## 用例
### BE-01 创建成功
名称: BE-01 创建成功
测试接口: POST /demo/item
测试场景: 创建成功
测试预期: code=0
请求内容: {"id":"1"}
返回结果: {"code":0}
是否通过: 通过

### BE-02 参数为空
名称: BE-02 参数为空
测试接口: POST /demo/item
测试场景: 参数为空
测试预期: code 非 0
请求内容: {}
返回结果: {"code":1}
是否通过: 通过
EOF
`

const PROG = '## 1. 功能 F01（0/1）\n\n- [ ] A1 待做\n'
const CR_OK = '{"status":"approved","skill":"code-review","blocking":[]}\n'
const CR_REPORT = `# 代码评审报告

## 代码实现的功能
- F01 示例功能

## 对现有系统的影响
- 无

## 代码CR意见
无阻塞性问题
`

/** 建一个带裸远端的仓库：stage 决定开发分支推到哪一步。返回 deploy= 行。 */
function gitFixture(dir: string, stage: 'local' | 'pushed' | 'merged'): string {
  const run = (cwd: string, ...args: string[]) =>
    execFileSync('git', args, { cwd, stdio: 'ignore', env: { ...process.env, GIT_TERMINAL_PROMPT: '0' } })
  const remote = path.join(dir, 'remote.git')
  const repo = path.join(dir, 'repo')
  fs.mkdirSync(repo, { recursive: true })
  run(dir, 'init', '-q', '--bare', '-b', 'master', remote)
  run(repo, 'init', '-q', '-b', 'master')
  run(repo, 'config', 'user.email', 'gate@example.com')
  run(repo, 'config', 'user.name', 'gate')
  write(path.join(repo, 'a.txt'), 'a\n')
  run(repo, 'add', '.')
  run(repo, 'commit', '-q', '-m', 'base')
  run(repo, 'remote', 'add', 'origin', remote)
  run(repo, 'push', '-q', '-u', 'origin', 'master')
  run(repo, 'remote', 'set-head', 'origin', 'master')
  run(repo, 'checkout', '-q', '-b', 'feat-demo')
  write(path.join(repo, 'b.txt'), 'b\n')
  run(repo, 'add', '.')
  run(repo, 'commit', '-q', '-m', 'feature')
  if (stage !== 'local') run(repo, 'push', '-q', '-u', 'origin', 'feat-demo')
  if (stage === 'merged') {
    run(repo, 'checkout', '-q', 'master')
    run(repo, 'merge', '-q', 'feat-demo')
    run(repo, 'push', '-q', 'origin', 'master')
  }
  return `deploy=${repo} feat-demo\n`
}

function passCr(dir: string) {
  write(path.join(dir, 'cr.json'), CR_OK)
  write(path.join(dir, 'cr-report.md'), CR_REPORT)
}

function passClarify(dir: string) {
  write(path.join(dir, 'clarification.md'), CLARIFY)
}

function approveReview(dir: string, file: string, doc: string) {
  const sha = createHash('sha256').update(fs.readFileSync(path.join(dir, doc))).digest('hex')
  write(
    path.join(dir, file),
    JSON.stringify({ status: 'approved', reviewer: '评审人', comments: [], sha256: sha }) + '\n',
  )
}

function passReq(dir: string, req = REQ) {
  passClarify(dir)
  write(path.join(dir, 'requirement.md'), req)
  approveReview(dir, 'requirement-review.json', 'requirement.md')
}

function assertState(
  label: string,
  root: string,
  dir: string,
  expectRc: number,
  stage: StageName,
  expectState: string,
  fail: { n: number },
) {
  const report = evaluate(root, dir, { runCommands: true })
  const rc = report.all_passed ? 0 : 2
  if (rc !== expectRc) {
    console.error(`FAIL ${label}: 退出码 ${rc}，期望 ${expectRc}；${report.next_action}`)
    fail.n++
  }
  const st = report.stages.find((s) => s.name === stage)
  if (!st || st.state !== expectState) {
    console.error(`FAIL ${label}: ${stage} 是 ${st?.state}（${st?.reason || ''}），期望 ${expectState}`)
    fail.n++
  } else {
    console.log(`PASS ${label}`)
  }
  return report
}

function passDocs(dir: string, techExtra = '') {
  passReq(dir)
  write(path.join(dir, 'tech-design.md'), TECH + techExtra)
  approveReview(dir, 'tech-review.json', 'tech-design.md')
  write(path.join(dir, 'tests/be.py'), BE_PY)
  write(path.join(dir, 'test-cases.md'), '现有流程：无\n现有功能：无\n')
}

export function selfTest(root: string): number {
  const base = fs.mkdtempSync(path.join(os.tmpdir(), 'delivery-wf-'))
  const fail = { n: 0 }
  try {
    let dir = path.join(base, 'empty')
    fs.mkdirSync(dir)
    let report = assertState('缺需求澄清', root, dir, 2, '需求澄清', '未通过', fail)
    if (report.stages[1]?.state !== '未开始') {
      console.error('FAIL 缺需求澄清时后续阶段应未开始')
      fail.n++
    }

    dir = path.join(base, 'clarify-no-owner')
    write(path.join(dir, 'clarification.md'), CLARIFY.replace('## 提出人\n张三\n', '## 提出人\n\n'))
    report = assertState('澄清缺提出人', root, dir, 2, '需求澄清', '未通过', fail)
    if (!report.stages[0]?.reason?.includes('提出人')) {
      console.error(`FAIL 澄清缺提出人原因不对: ${report.stages[0]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'no-req')
    passClarify(dir)
    report = assertState('缺需求文档', root, dir, 2, '需求文档', '未通过', fail)
    if (report.stages[2]?.state !== '未开始') {
      console.error('FAIL 缺需求文档时后续阶段应未开始')
      fail.n++
    }

    dir = path.join(base, 'no-accept')
    passClarify(dir)
    write(path.join(dir, 'requirement.md'), '### F01 示例\n')
    assertState('缺验收', root, dir, 2, '需求文档', '未通过', fail)

    dir = path.join(base, 'no-id')
    passClarify(dir)
    write(path.join(dir, 'requirement.md'), '验收：有说明但没有编号\n')
    assertState('缺功能编号', root, dir, 2, '需求文档', '未通过', fail)

    dir = path.join(base, 'no-journey')
    passClarify(dir)
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：要有动线\n')
    assertState('缺用户动线', root, dir, 2, '需求文档', '未通过', fail)

    dir = path.join(base, 'fe-no-proto')
    passClarify(dir)
    write(path.join(dir, 'requirement.md'), REQ + '\n## 功能列表\n前端登录页\n')
    report = assertState('功能列表缺原型图', root, dir, 2, '需求文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('原型图')) {
      console.error(`FAIL 功能列表缺原型图原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'fe-proto-flow')
    passClarify(dir)
    write(
      path.join(dir, 'requirement.md'),
      REQ + '\n## 功能列表\n前端登录页\n## 原型图\n```mermaid\nflowchart TB\n  A[模块：页头] --> B[功能：显示标题]\n```\n## 交互图\n```mermaid\nflowchart TB\n  A-->B\n```\n',
    )
    report = assertState('原型图不能是流程图', root, dir, 2, '需求文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('流程图')) {
      console.error(`FAIL 原型图不能是流程图原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'fe-proto-no-module')
    passClarify(dir)
    write(
      path.join(dir, 'requirement.md'),
      REQ + '\n## 功能列表\n前端登录页\n## 原型图\n登录页一块空白\n## 交互图\n```mermaid\nflowchart TB\n  A-->B\n```\n',
    )
    report = assertState('原型图未标模块', root, dir, 2, '需求文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('模块')) {
      console.error(`FAIL 原型图未标模块原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'no-req-review')
    passClarify(dir)
    write(path.join(dir, 'requirement.md'), REQ)
    report = assertState('需求文档未人工评审', root, dir, 2, '需求评审', '未通过', fail)
    if (!report.stages[2]?.reason?.includes('尚未人工确认')) {
      console.error(`FAIL 需求文档未人工评审原因不对: ${report.stages[2]?.reason}`)
      fail.n++
    }
    if (report.stages[3]?.state !== '未开始') {
      console.error('FAIL 需求评审未过时技术文档应未开始')
      fail.n++
    }

    dir = path.join(base, 'req-review-comment')
    passClarify(dir)
    write(path.join(dir, 'requirement.md'), REQ)
    write(
      path.join(dir, 'requirement-review.json'),
      '{"status":"changes_requested","reviewer":"评审人","comments":["验收要写清"],"sha256":"x"}\n',
    )
    report = assertState('需求评审有意见', root, dir, 2, '需求评审', '未通过', fail)
    const reqComment = evaluate(root, dir, { runCommands: true, recordRetry: true })
    if (reqComment.cause_stage !== '需求文档') {
      console.error(`FAIL 需求评审意见应回到需求文档: ${reqComment.cause_stage}`)
      fail.n++
    } else {
      console.log('PASS 需求评审意见回到需求文档')
    }
    void report

    dir = path.join(base, 'no-tech')
    passReq(dir)
    report = assertState('缺技术文档', root, dir, 2, '技术文档', '未通过', fail)
    if (report.stages[4]?.state !== '未开始') {
      console.error('FAIL 缺技术文档时技术评审应未开始')
      fail.n++
    }

    dir = path.join(base, 'miss-f')
    passReq(dir, REQ.replace('### F01 甲', '### F01 甲\n### F02 乙'))
    write(path.join(dir, 'tech-design.md'), TECH)
    assertState('技术文档漏编号', root, dir, 2, '技术文档', '未通过', fail)

    dir = path.join(base, 'no-arch')
    passReq(dir)
    write(path.join(dir, 'tech-design.md'), 'F01 已写，没有架构图\n')
    assertState('缺架构图', root, dir, 2, '技术文档', '未通过', fail)

    dir = path.join(base, 'no-impact')
    passReq(dir)
    write(path.join(dir, 'tech-design.md'), TECH.replace('影响面：新增文件\n', ''))
    write(path.join(dir, 'tests/be.py'), BE_PY)
    write(path.join(dir, 'test-cases.md'), '现有流程：无\n现有功能：无\n')
    report = assertState('详细设计缺影响面', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[3]?.reason?.includes('影响面')) {
      console.error(`FAIL 详细设计缺影响面原因不对: ${report.stages[3]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'no-http-script')
    passDocs(dir)
    fs.rmSync(path.join(dir, 'tests/be.py'))
    report = assertState('缺 HTTP 测试脚本', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[3]?.reason?.includes('未落盘')) {
      console.error(`FAIL 缺 HTTP 测试脚本原因不对: ${report.stages[3]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'script-miss-case')
    passDocs(dir)
    write(
      path.join(dir, 'tests/be.py'),
      '"""使用说明\\npython3 tests/be.py\\n"""\n# BE-01\nimport urllib.request\nprint("断言 code")\n',
    )
    report = assertState('脚本未包含用例', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[3]?.reason?.includes('未包含用例')) {
      console.error(`FAIL 脚本未包含用例原因不对: ${report.stages[3]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'no-usage')
    passDocs(dir)
    write(
      path.join(dir, 'tests/be.py'),
      '# BE-01\n# BE-02\nimport urllib.request\nprint("断言 code")\n',
    )
    report = assertState('脚本缺少使用说明', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[3]?.reason?.includes('使用说明')) {
      console.error(`FAIL 脚本缺少使用说明原因不对: ${report.stages[3]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'shell-script')
    passReq(dir)
    write(path.join(dir, 'tech-design.md'), TECH.replace('tests/be.py', 'tests/be.sh'))
    write(path.join(dir, 'tests/be.sh'), '#!/bin/sh\ncurl -sS http://127.0.0.1/demo/item\n')
    report = assertState('HTTP 脚本不是 Python', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[3]?.reason?.includes('Python')) {
      console.error(`FAIL HTTP 脚本不是 Python 原因不对: ${report.stages[3]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'miss-negative')
    passReq(dir)
    write(
      path.join(dir, 'tech-design.md'),
      TECH.replace(
        '| BE-02 参数为空 | POST /demo/item | 新增 | 反向 | code 非 0 |\n',
        '| BE-02 创建成功 | POST /demo/item | 新增 | 正向 | code=0 |\n',
      ),
    )
    write(path.join(dir, 'tests/be.py'), BE_PY)
    report = assertState('新增接口缺少反向', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[3]?.reason?.includes('缺少反向')) {
      console.error(`FAIL 新增接口缺少反向原因不对: ${report.stages[3]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'mod-miss')
    passReq(dir)
    write(path.join(dir, 'tech-design.md'), TECH.replace('变更：新增', '变更：修改'))
    write(path.join(dir, 'tests/be.py'), BE_PY)
    report = assertState('修改接口未按变更列用例', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[3]?.reason?.includes('修改接口')) {
      console.error(`FAIL 修改接口未按变更列用例原因不对: ${report.stages[3]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'tech-review-off')
    passReq(dir)
    write(path.join(dir, 'tech-design.md'), TECH)
    write(path.join(dir, 'tests/be.py'), BE_PY)
    write(path.join(dir, 'test-cases.md'), '现有流程：无\n现有功能：无\n')
    report = assertState('技术评审默认关闭', root, dir, 2, '技术评审', '通过', fail)
    if (!report.stages[4]?.reason?.includes('未开启技术评审')) {
      console.error(`FAIL 技术评审默认关闭原因不对: ${report.stages[4]?.reason}`)
      fail.n++
    }
    if (report.stages[5]?.state !== '未通过') {
      console.error('FAIL 技术评审默认关闭后应进入执行方案')
      fail.n++
    }

    dir = path.join(base, 'no-tech-review')
    passReq(dir)
    write(path.join(dir, 'clarification.md'), CLARIFY_TECH_ON)
    write(path.join(dir, 'tech-design.md'), TECH)
    write(path.join(dir, 'tests/be.py'), BE_PY)
    write(path.join(dir, 'test-cases.md'), '现有流程：无\n现有功能：无\n')
    report = assertState('技术文档未人工评审', root, dir, 2, '技术评审', '未通过', fail)
    if (!report.stages[4]?.reason?.includes('尚未人工确认')) {
      console.error(`FAIL 技术文档未人工评审原因不对: ${report.stages[4]?.reason}`)
      fail.n++
    }
    if (report.stages[5]?.state !== '未开始') {
      console.error('FAIL 技术评审未过时执行方案应未开始')
      fail.n++
    }

    dir = path.join(base, 'tech-review-comment')
    passDocs(dir)
    write(path.join(dir, 'clarification.md'), CLARIFY_TECH_ON)
    write(
      path.join(dir, 'tech-review.json'),
      '{"status":"changes_requested","reviewer":"评审人","comments":["影响面要写清"],"sha256":"x"}\n',
    )
    report = assertState('技术评审有意见', root, dir, 2, '技术评审', '未通过', fail)
    const techComment = evaluate(root, dir, { runCommands: true, recordRetry: true })
    if (techComment.cause_stage !== '技术文档') {
      console.error(`FAIL 技术评审意见应回到技术文档: ${techComment.cause_stage}`)
      fail.n++
    } else {
      console.log('PASS 技术评审意见回到技术文档')
    }
    void report

    dir = path.join(base, 'no-progress')
    passDocs(dir)
    assertState('缺执行方案', root, dir, 2, '执行方案', '未通过', fail)

    dir = path.join(base, 'bad-progress')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), '# 进度\n没有分组也没有勾选\n')
    assertState('progress 无 F 分组', root, dir, 2, '执行方案', '未通过', fail)

    dir = path.join(base, 'miss-code')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(path.join(dir, 'workflow.env'), `code=${dir}/missing.txt\n`)
    assertState('代码路径不存在', root, dir, 2, '代码', '未通过', fail)

    const marker = path.join(base, 'should-not-run')
    dir = path.join(base, 'skip-test')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/missing.txt\ntest_fe=touch ${marker}\ntest_be=true\nrelease=true\n`,
    )
    report = assertState('代码未过不跑自测', root, dir, 2, '自动化测试', '未开始', fail)
    if (fs.existsSync(marker)) {
      console.error('FAIL 代码未过时仍执行了自测命令')
      fail.n++
    } else {
      console.log('PASS 代码未过时没有执行自测命令')
    }
    void report

    dir = path.join(base, 'bad-cr')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(path.join(dir, 'workflow.env'), `code=${dir}/ok.txt\nrelease=true\n`)
    write(path.join(dir, 'cr.json'), '{"status":"pending"}\n')
    report = assertState('CR 未批准', root, dir, 2, '代码评审', '未通过', fail)
    if (report.stages[8]?.state !== '未开始') {
      console.error('FAIL CR 未过时测试应未开始')
      fail.n++
    }

    dir = path.join(base, 'group-cr')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ngroups=a\ntest_fe=true\ntest_be=true\nrelease=true\n`,
    )
    passCr(dir)
    report = assertState('分组缺少评审', root, dir, 2, '代码评审', '未通过', fail)
    if (!report.stages[7]?.reason?.includes('组 a')) {
      console.error(`FAIL 分组缺少评审原因不对: ${report.stages[7]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'bad-test')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\necho fe-fail\nexit 1\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ndeploy_local=true\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    passCr(dir)
    report = assertState('自测失败', root, dir, 2, '自动化测试', '未通过', fail)
    if (!report.stages[8]?.reason?.includes('原因')) {
      console.error('FAIL 自测失败未给出原因')
      fail.n++
    }
    if (report.stages[9]?.state !== '未开始') {
      console.error('FAIL 自测失败时部署应未开始')
      fail.n++
    }

    dir = path.join(base, 'no-report')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\nexit 0\n')
    write(path.join(dir, 'be.sh'), '#!/bin/sh\necho BE-01 BE-02\necho 断言 code\nexit 0\n')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ndeploy_local=true\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    passCr(dir)
    report = assertState('测试报告缺少总结', root, dir, 2, '自动化测试', '未通过', fail)
    if (!report.stages[8]?.reason?.includes('总结')) {
      console.error(`FAIL 测试报告缺少总结原因不对: ${report.stages[8]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'bad-release')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\nexit 0\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    const testEnv = `code=${dir}/ok.txt\ndeploy_local=true\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\n`
    write(path.join(dir, 'workflow.env'), testEnv)
    passCr(dir)
    report = assertState('缺部署分支', root, dir, 2, '部署', '未通过', fail)
    if (!report.stages[9]?.reason?.includes('deploy=')) {
      console.error(`FAIL 缺部署分支原因不对: ${report.stages[9]?.reason}`)
      fail.n++
    }
    for (const [stage, label, want] of [
      ['local', '开发分支未推送', '未推送'],
      ['pushed', '开发分支未合入默认分支', '未合入'],
    ] as const) {
      const sub = path.join(dir, stage)
      write(path.join(dir, 'workflow.env'), testEnv + gitFixture(sub, stage))
      report = assertState(label, root, dir, 2, '部署', '未通过', fail)
      if (!report.stages[9]?.reason?.includes(want)) {
        console.error(`FAIL ${label}原因不对: ${report.stages[9]?.reason}`)
        fail.n++
      }
    }

    dir = path.join(base, 'all-pass')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\nexit 0\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), '## 1. 功能 F01（1/1）\n\n- [x] A1 完成\n')
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ndeploy_local=true\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\n` +
        gitFixture(path.join(dir, 'git'), 'merged'),
    )
    passCr(dir)
    report = assertState('十段通过', root, dir, 0, '部署', '通过', fail)
    if (!report.test_report?.includes('## 总结') || !report.test_report.includes('## 用例')) {
      console.error('FAIL 十段通过时没有带回测试报告')
      fail.n++
    }

    dir = path.join(base, 'cr-skip')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\nexit 0\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ndeploy_local=true\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\ncr_skip=1\n` +
        gitFixture(path.join(dir, 'git'), 'merged'),
    )
    assertState('cr_skip 可通过', root, dir, 0, '代码评审', '通过', fail)

    dir = path.join(base, 'retry')
    fs.mkdirSync(dir)
    const first = evaluate(root, dir, { runCommands: true, recordRetry: true })
    const second = evaluate(root, dir, { runCommands: true, recordRetry: true })
    if (
      first.retry_count !== 1 ||
      first.cause_stage !== '需求澄清' ||
      first.rewind_to !== '需求澄清' ||
      second.needs_human !== true
    ) {
      console.error(
        `FAIL 连续失败回退: first=${first.retry_count}/${first.cause_stage} second_human=${second.needs_human}`,
      )
      fail.n++
    } else {
      console.log('PASS 连续失败两次后转人工')
    }

    dir = path.join(base, 'cr-cause')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ndeploy_local=true\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    const missingCr = evaluate(root, dir, { runCommands: false, recordRetry: true })
    if (missingCr.stages[7]?.state !== '未通过' || missingCr.cause_stage !== '代码评审') {
      console.error(`FAIL 缺 cr.json 应停在代码评审: ${missingCr.cause_stage} ${missingCr.next_action}`)
      fail.n++
    } else {
      console.log('PASS 缺 cr.json 的原因是代码评审')
    }
    write(path.join(dir, 'cr.json'), '{"status":"approved","skill":"code-review","blocking":[{"id":"b1"}]}\n')
    const blocking = evaluate(root, dir, { runCommands: false, recordRetry: true })
    if (!/阻塞/.test(blocking.stages[7]?.reason || '') || blocking.cause_stage !== '代码' || blocking.needs_human) {
      console.error(
        `FAIL 阻塞项应回到代码: cause=${blocking.cause_stage} human=${blocking.needs_human} ${blocking.stages[7]?.reason}`,
      )
      fail.n++
    } else {
      console.log('PASS 评审阻塞项回到代码')
    }

    dir = path.join(base, 'no-deploy')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\nexit 0\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    passCr(dir)
    report = assertState('缺本地部署', root, dir, 2, '自动化测试', '未通过', fail)
    if (!report.stages[8]?.reason?.includes('deploy_local')) {
      console.error(`FAIL 缺本地部署原因不对: ${report.stages[8]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'bad-deploy')
    const testMarker = path.join(dir, 'tested')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ndeploy_local=echo "go build failed: undefined: Foo" >&2; exit 1\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    write(path.join(dir, 'fe.sh'), `#!/bin/sh\ntouch ${testMarker}\nexit 0\n`)
    passCr(dir)
    const badDeploy = evaluate(root, dir, { runCommands: true, recordRetry: true })
    if (
      badDeploy.stages[8]?.state !== '未通过' ||
      !/本地部署失败/.test(badDeploy.stages[8]?.reason || '') ||
      badDeploy.cause_stage !== '代码' ||
      fs.existsSync(testMarker)
    ) {
      console.error(
        `FAIL 本地部署失败应不跑测试并回到代码: cause=${badDeploy.cause_stage} tested=${fs.existsSync(testMarker)} ${badDeploy.stages[8]?.reason}`,
      )
      fail.n++
    } else {
      console.log('PASS 本地编译失败时不跑测试并回到代码')
    }

    dir = path.join(base, 'cr-report-block')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(path.join(dir, 'workflow.env'), `code=${dir}/ok.txt\nrelease=true\n`)
    write(path.join(dir, 'cr.json'), CR_OK)
    write(
      path.join(dir, 'cr-report.md'),
      CR_REPORT.replace('无阻塞性问题', '- **阻塞** 示例问题必须先改\n'),
    )
    const reportBlock = evaluate(root, dir, { runCommands: false, recordRetry: true })
    if (reportBlock.cause_stage !== '代码' || !/阻塞性意见/.test(reportBlock.stages[7]?.reason || '')) {
      console.error(`FAIL 报告中的阻塞意见应回到代码: ${reportBlock.cause_stage} ${reportBlock.stages[7]?.reason}`)
      fail.n++
    } else {
      console.log('PASS 报告中的阻塞意见回到代码')
    }
  } finally {
    fs.rmSync(base, { recursive: true, force: true })
  }

  if (fail.n !== 0) {
    console.error(`self-test 失败 ${fail.n} 项`)
    return 1
  }
  console.log('self-test 通过')
  return 0
}
