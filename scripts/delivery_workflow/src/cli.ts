#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import {
  evaluate,
  exitCode,
  findRepoRoot,
  printHuman,
  resolveRdDir,
} from './evaluate.js'
import { selfTest } from './self_test.js'
import { WORKFLOW } from './types.js'

function usage(): never {
  console.error(`用法: npx tsx futty_golang/scripts/delivery_workflow/src/cli.ts status <需求目录>
      npx tsx futty_golang/scripts/delivery_workflow/src/cli.ts next <需求目录>
      npx tsx futty_golang/scripts/delivery_workflow/src/cli.ts self-test
      npx tsx futty_golang/scripts/delivery_workflow/src/cli.ts reset-retry <需求目录>
      npx tsx futty_golang/scripts/delivery_workflow/src/cli.ts print-stages`)
  process.exit(1)
}

function main() {
  const cmd = process.argv[2]
  const root = findRepoRoot()

  if (cmd === 'print-stages') {
    process.stdout.write(JSON.stringify({ workflow: [...WORKFLOW] }, null, 2) + '\n')
    process.exit(0)
  }

  if (cmd === 'self-test') {
    process.exit(selfTest(root))
  }

  if (cmd === 'reset-retry') {
    const arg = process.argv[3]
    if (!arg) usage()
    try {
      const dir = resolveRdDir(root, arg)
      const file = path.join(dir, '.gate-attempts.json')
      if (fs.existsSync(file)) fs.rmSync(file)
      process.stdout.write(JSON.stringify({ dir, reset: true }, null, 2) + '\n')
      process.exit(0)
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e)
      console.error(msg)
      process.exit(1)
    }
  }

  if (cmd === 'status' || cmd === 'next') {
    const arg = process.argv[3]
    if (!arg) usage()
    try {
      const dir = resolveRdDir(root, arg)
      const report = evaluate(root, dir, { runCommands: true, recordRetry: cmd === 'next' })
      // 机器可读：stdout JSON
      process.stdout.write(JSON.stringify(report, null, 2) + '\n')
      printHuman(report)
      process.exit(exitCode(report))
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e)
      console.error(msg)
      process.exit(1)
    }
  }

  usage()
}

main()
