import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { evaluate } from './evaluate.js'
import type { StageName } from './types.js'

function write(p: string, body: string) {
  fs.mkdirSync(path.dirname(p), { recursive: true })
  fs.writeFileSync(p, body, 'utf8')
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
    console.error(`FAIL ${label}: 退出码 ${rc}，期望 ${expectRc}`)
    fail.n++
  }
  const st = report.stages.find((s) => s.name === stage)
  if (!st || st.state !== expectState) {
    console.error(`FAIL ${label}: ${stage} 是 ${st?.state}，期望 ${expectState}`)
    fail.n++
  } else {
    console.log(`PASS ${label}`)
  }
  return report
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

    dir = path.join(base, 'no-tech')
    write(path.join(dir, 'requirement.md'), '### F01 示例\n验收：能看见\n')
    report = assertState('缺技术文档', root, dir, 2, '技术文档', '未通过', fail)
    if (report.stages[2]?.state !== '未开始') {
      console.error('FAIL 缺技术文档时执行方案应未开始')
      fail.n++
    }

    dir = path.join(base, 'miss-f')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n### F02 乙\n验收：两条都要\n')
    write(path.join(dir, 'tech-design.md'), 'F01 已写\n')
    assertState('技术文档漏编号', root, dir, 2, '技术文档', '未通过', fail)

    dir = path.join(base, 'no-progress')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：要有进度\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落点\n')
    assertState('缺执行方案', root, dir, 2, '执行方案', '未通过', fail)

    dir = path.join(base, 'bad-progress')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：分组\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落点\n')
    write(path.join(dir, 'progress.md'), '# 进度\n没有分组也没有勾选\n')
    assertState('progress 无 F 分组', root, dir, 2, '执行方案', '未通过', fail)

    dir = path.join(base, 'miss-code')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：文件要在\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落在缺失文件\n')
    write(
      path.join(dir, 'progress.md'),
      '## 1. 功能 F01（0/1）\n\n- [ ] A1 待做\n',
    )
    write(path.join(dir, 'workflow.env'), `code=${dir}/missing.txt\n`)
    assertState('代码路径不存在', root, dir, 2, '代码', '未通过', fail)

    const marker = path.join(base, 'should-not-run')
    dir = path.join(base, 'skip-test')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：不要跑后面的命令\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落在缺失文件\n')
    write(
      path.join(dir, 'progress.md'),
      '## 1. 功能 F01（0/1）\n\n- [ ] A1 待做\n',
    )
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/missing.txt\ntest=touch ${marker}\nrelease=true\n`,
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
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：CR 要拦\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落在 ok.txt\n')
    write(
      path.join(dir, 'progress.md'),
      '## 1. 功能 F01（0/1）\n\n- [ ] A1 待做\n',
    )
    write(path.join(dir, 'workflow.env'), `code=${dir}/ok.txt\ntest=true\nrelease=true\n`)
    write(path.join(dir, 'cr.json'), '{"status":"pending"}\n')
    report = assertState('CR 未批准', root, dir, 2, '代码评审', '未通过', fail)
    if (report.stages[5]?.state !== '未开始') {
      console.error('FAIL CR 未过时测试应未开始')
      fail.n++
    }

    dir = path.join(base, 'bad-test')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：自测要失败\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落在 ok.txt\n')
    write(
      path.join(dir, 'progress.md'),
      '## 1. 功能 F01（0/1）\n\n- [ ] A1 待做\n',
    )
    write(path.join(dir, 'workflow.env'), `code=${dir}/ok.txt\ntest=false\nrelease=true\n`)
    write(path.join(dir, 'cr.json'), '{"status":"approved"}\n')
    report = assertState('自测失败', root, dir, 2, '自动化测试', '未通过', fail)
    if (report.stages[6]?.state !== '未开始') {
      console.error('FAIL 自测失败时部署应未开始')
      fail.n++
    }

    dir = path.join(base, 'bad-release')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：部署要失败\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落在 ok.txt\n')
    write(
      path.join(dir, 'progress.md'),
      '## 1. 功能 F01（0/1）\n\n- [ ] A1 待做\n',
    )
    write(path.join(dir, 'workflow.env'), `code=${dir}/ok.txt\ntest=true\nrelease=false\n`)
    write(path.join(dir, 'cr.json'), '{"status":"approved"}\n')
    assertState('部署就绪失败', root, dir, 2, '部署', '未通过', fail)

    dir = path.join(base, 'all-pass')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：全部通过\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落在 ok.txt\n')
    write(
      path.join(dir, 'progress.md'),
      '## 1. 功能 F01（1/1）\n\n- [x] A1 完成\n',
    )
    write(path.join(dir, 'workflow.env'), `code=${dir}/ok.txt\ntest=true\nrelease=true\n`)
    write(path.join(dir, 'cr.json'), '{"status":"approved"}\n')
    assertState('七阶段通过', root, dir, 0, '部署', '通过', fail)

    dir = path.join(base, 'cr-skip')
    write(path.join(dir, 'ok.txt'), 'ok\n')
    write(path.join(dir, 'requirement.md'), '### F01 甲\n验收：skip\n')
    write(path.join(dir, 'tech-design.md'), 'F01 落在 ok.txt\n')
    write(
      path.join(dir, 'progress.md'),
      '## 1. 功能 F01（0/1）\n\n- [ ] A1 待做\n',
    )
    write(
      path.join(dir, 'workflow.env'),
      `code=${dir}/ok.txt\ntest=true\nrelease=true\ncr_skip=1\n`,
    )
    assertState('cr_skip 可通过', root, dir, 0, '代码评审', '通过', fail)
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
