import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { evaluate } from './evaluate.js'
import type { StageName } from './types.js'

function write(p: string, body: string) {
  fs.mkdirSync(path.dirname(p), { recursive: true })
  fs.writeFileSync(p, body, 'utf8')
}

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
修改点：ok.txt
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
  write(path.join(dir, 'requirement.md'), REQ)
  write(path.join(dir, 'tech-design.md'), TECH + techExtra)
  write(path.join(dir, 'tests/be.py'), BE_PY)
}

export function selfTest(root: string): number {
  const base = fs.mkdtempSync(path.join(os.tmpdir(), 'delivery-wf-'))
  const fail = { n: 0 }
  try {
    let dir = path.join(base, 'empty')
    fs.mkdirSync(dir)
    let report = assertState('缺需求文档', root, dir, 2, '需求文档', '未通过', fail)
    if (report.stages[1]?.state !== '未开始') {
      console.error('FAIL 缺需求文档时后续阶段应未开始')
      fail.n++
    }

    dir = path.join(base, 'no-accept')
    write(path.join(dir, 'requirement.md'), '### F01 示例\n')
    assertState('缺验收', root, dir, 2, '需求文档', '未通过', fail)

    dir = path.join(base, 'no-id')
    write(path.join(dir, 'requirement.md'), '验收：有说明但没有编号\n')
    assertState('缺功能编号', root, dir, 2, '需求文档', '未通过', fail)

    dir = path.join(base, 'no-journey')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：要有动线\n')
    assertState('缺用户动线', root, dir, 2, '需求文档', '未通过', fail)

    dir = path.join(base, 'no-tech')
    write(path.join(dir, 'requirement.md'), REQ)
    report = assertState('缺技术文档', root, dir, 2, '技术文档', '未通过', fail)
    if (report.stages[2]?.state !== '未开始') {
      console.error('FAIL 缺技术文档时执行方案应未开始')
      fail.n++
    }

    dir = path.join(base, 'miss-f')
    write(path.join(dir, 'requirement.md'), REQ.replace('### F01 甲', '### F01 甲\n### F02 乙'))
    write(path.join(dir, 'tech-design.md'), TECH)
    assertState('技术文档漏编号', root, dir, 2, '技术文档', '未通过', fail)

    dir = path.join(base, 'no-arch')
    write(path.join(dir, 'requirement.md'), REQ)
    write(path.join(dir, 'tech-design.md'), 'F01 已写，没有架构图\n')
    assertState('缺架构图', root, dir, 2, '技术文档', '未通过', fail)

    dir = path.join(base, 'no-http-script')
    passDocs(dir)
    fs.rmSync(path.join(dir, 'tests/be.py'))
    report = assertState('缺 HTTP 测试脚本', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('未落盘')) {
      console.error(`FAIL 缺 HTTP 测试脚本原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'script-miss-case')
    passDocs(dir)
    write(
      path.join(dir, 'tests/be.py'),
      '"""使用说明\\npython3 tests/be.py\\n"""\n# BE-01\nimport urllib.request\nprint("断言 code")\n',
    )
    report = assertState('脚本未包含用例', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('未包含用例')) {
      console.error(`FAIL 脚本未包含用例原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'no-usage')
    passDocs(dir)
    write(
      path.join(dir, 'tests/be.py'),
      '# BE-01\n# BE-02\nimport urllib.request\nprint("断言 code")\n',
    )
    report = assertState('脚本缺少使用说明', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('使用说明')) {
      console.error(`FAIL 脚本缺少使用说明原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'shell-script')
    write(path.join(dir, 'requirement.md'), REQ)
    write(path.join(dir, 'tech-design.md'), TECH.replace('tests/be.py', 'tests/be.sh'))
    write(path.join(dir, 'tests/be.sh'), '#!/bin/sh\ncurl -sS http://127.0.0.1/demo/item\n')
    report = assertState('HTTP 脚本不是 Python', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('Python')) {
      console.error(`FAIL HTTP 脚本不是 Python 原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'miss-negative')
    write(path.join(dir, 'requirement.md'), REQ)
    write(
      path.join(dir, 'tech-design.md'),
      TECH.replace(
        '| BE-02 参数为空 | POST /demo/item | 新增 | 反向 | code 非 0 |\n',
        '| BE-02 创建成功 | POST /demo/item | 新增 | 正向 | code=0 |\n',
      ),
    )
    write(path.join(dir, 'tests/be.py'), BE_PY)
    report = assertState('新增接口缺少反向', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('缺少反向')) {
      console.error(`FAIL 新增接口缺少反向原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'mod-miss')
    write(path.join(dir, 'requirement.md'), REQ)
    write(path.join(dir, 'tech-design.md'), TECH.replace('变更：新增', '变更：修改'))
    write(path.join(dir, 'tests/be.py'), BE_PY)
    report = assertState('修改接口未按变更列用例', root, dir, 2, '技术文档', '未通过', fail)
    if (!report.stages[1]?.reason?.includes('修改接口')) {
      console.error(`FAIL 修改接口未按变更列用例原因不对: ${report.stages[1]?.reason}`)
      fail.n++
    }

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
    if (report.stages[5]?.state !== '未开始') {
      console.error('FAIL CR 未过时测试应未开始')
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
      `code=${dir}/ok.txt\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    write(path.join(dir, 'cr.json'), CR_OK)
    report = assertState('自测失败', root, dir, 2, '自动化测试', '未通过', fail)
    if (!report.stages[5]?.reason?.includes('原因')) {
      console.error('FAIL 自测失败未给出原因')
      fail.n++
    }
    if (report.stages[6]?.state !== '未开始') {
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
      `code=${dir}/ok.txt\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    write(path.join(dir, 'cr.json'), CR_OK)
    report = assertState('测试报告缺少总结', root, dir, 2, '自动化测试', '未通过', fail)
    if (!report.stages[5]?.reason?.includes('总结')) {
      console.error(`FAIL 测试报告缺少总结原因不对: ${report.stages[5]?.reason}`)
      fail.n++
    }

    dir = path.join(base, 'bad-release')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\nexit 0\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), PROG)
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=false\n`,
    )
    write(path.join(dir, 'cr.json'), CR_OK)
    assertState('部署就绪失败', root, dir, 2, '部署', '未通过', fail)

    dir = path.join(base, 'all-pass')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'fe.sh'), '#!/bin/sh\nexit 0\n')
    write(path.join(dir, 'be.sh'), BE_OK)
    passDocs(dir)
    write(path.join(dir, 'progress.md'), '## 1. 功能 F01（1/1）\n\n- [x] A1 完成\n')
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\n`,
    )
    write(path.join(dir, 'cr.json'), CR_OK)
    report = assertState('七阶段通过', root, dir, 0, '部署', '通过', fail)
    if (!report.test_report?.includes('## 总结') || !report.test_report.includes('## 用例')) {
      console.error('FAIL 七阶段通过时没有带回测试报告')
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
      `code=${dir}/ok.txt\ntest_fe=bash ${dir}/fe.sh\ntest_be=bash ${dir}/be.sh\nrelease=true\ncr_skip=1\n`,
    )
    assertState('cr_skip 可通过', root, dir, 0, '代码评审', '通过', fail)

    dir = path.join(base, 'retry')
    fs.mkdirSync(dir)
    const first = evaluate(root, dir, { runCommands: true, recordRetry: true })
    const second = evaluate(root, dir, { runCommands: true, recordRetry: true })
    if (first.retry_count !== 1 || first.rewind_to !== '需求文档' || second.needs_human !== true) {
      console.error(
        `FAIL 连续失败回退: first=${first.retry_count}/${first.rewind_to} second_human=${second.needs_human}`,
      )
      fail.n++
    } else {
      console.log('PASS 连续失败两次后转人工')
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
