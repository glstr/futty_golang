/** 安全公式求值（递归下降，不使用 eval） */

export type EvalOk = { ok: true; value: number; normalized: string; output: string; inputs: string[] }
export type EvalErr = { ok: false; error: string }
export type ParseInfo = { ok: true; normalized: string; output: string; inputs: string[]; rhs: Ast } | EvalErr

type Ast =
  | { k: 'num'; v: number }
  | { k: 'id'; name: string }
  | { k: 'unary'; op: '-'; x: Ast }
  | { k: 'bin'; op: '+' | '-' | '*' | '/' | '^'; l: Ast; r: Ast }

function normalize(raw: string): string {
  const map: Record<string, string> = {
    '×': '*',
    '·': '*',
    '⋅': '*',
    '÷': '/',
    '＾': '^',
    'ˆ': '^',
    '（': '(',
    '）': ')',
    '＝': '=',
    '－': '-',
    '—': '-',
    '–': '-',
    '＋': '+',
  }
  let out = ''
  for (const ch of raw.trim()) {
    if (/\s/.test(ch) || ch === '$') continue
    out += map[ch] ?? ch
  }
  // ARPU(t) / R(D0) → ARPU_t / R_D0（保留普通数学括号）
  out = out.replace(/([A-Za-z_][A-Za-z0-9_]*)\(([A-Za-z_][A-Za-z0-9_]*)\)/g, '$1_$2')
  return out
}

/** A=B=C/D → [A=C/D, B=C/D] */
function expandChainEquals(line: string): string[] {
  const parts = line.split('=')
  if (parts.length <= 2) return [line]
  const rhs = parts[parts.length - 1]
  return parts.slice(0, -1).filter(Boolean).map((lhs) => `${lhs}=${rhs}`)
}

class Parser {
  s = ''
  i = 0
  nodes = 0

  constructor(s: string) {
    this.s = s
  }

  peek() {
    return this.s[this.i] || ''
  }
  bump() {
    return this.s[this.i++] || ''
  }
  alloc<T extends Ast>(n: T): T {
    this.nodes++
    if (this.nodes > 128) throw new Error('公式过于复杂')
    return n
  }

  parseExpr(): Ast {
    let left = this.parseTerm()
    for (;;) {
      const op = this.peek()
      if (op !== '+' && op !== '-') break
      this.bump()
      const right = this.parseTerm()
      left = this.alloc({ k: 'bin', op, l: left, r: right })
    }
    return left
  }

  parseTerm(): Ast {
    let left = this.parsePower()
    for (;;) {
      const op = this.peek()
      if (op !== '*' && op !== '/') break
      this.bump()
      const right = this.parsePower()
      left = this.alloc({ k: 'bin', op, l: left, r: right })
    }
    return left
  }

  parsePower(): Ast {
    const left = this.parseUnary()
    if (this.peek() === '^') {
      this.bump()
      const right = this.parseUnary()
      return this.alloc({ k: 'bin', op: '^', l: left, r: right })
    }
    return left
  }

  parseUnary(): Ast {
    if (this.peek() === '-') {
      this.bump()
      return this.alloc({ k: 'unary', op: '-', x: this.parseUnary() })
    }
    return this.parsePrimary()
  }

  parsePrimary(): Ast {
    const ch = this.peek()
    if (!ch) throw new Error('表达式不完整')
    if (ch === '(') {
      this.bump()
      const n = this.parseExpr()
      if (this.bump() !== ')') throw new Error('缺少右括号')
      return n
    }
    if (/[0-9.]/.test(ch)) return this.parseNumber()
    if (/[A-Za-z_]/.test(ch)) return this.parseIdent()
    throw new Error(`无法识别的字符 '${ch}'`)
  }

  parseNumber(): Ast {
    const start = this.i
    while (/[0-9.]/.test(this.peek())) this.bump()
    const lit = this.s.slice(start, this.i)
    if (lit === '.' || (lit.match(/\./g) || []).length > 1) throw new Error('数字格式错误')
    return this.alloc({ k: 'num', v: Number(lit) })
  }

  parseIdent(): Ast {
    const start = this.i
    while (/[A-Za-z0-9_]/.test(this.peek())) this.bump()
    return this.alloc({ k: 'id', name: this.s.slice(start, this.i) })
  }
}

function collectIds(n: Ast, out: Set<string>) {
  if (n.k === 'id') out.add(n.name)
  else if (n.k === 'unary') collectIds(n.x, out)
  else if (n.k === 'bin') {
    collectIds(n.l, out)
    collectIds(n.r, out)
  }
}

function evalAst(n: Ast, vars: Record<string, number>): number {
  switch (n.k) {
    case 'num':
      return n.v
    case 'id': {
      if (!(n.name in vars) || !Number.isFinite(vars[n.name])) {
        throw new Error(`缺少变量 ${n.name} 的数值`)
      }
      return vars[n.name]
    }
    case 'unary':
      return -evalAst(n.x, vars)
    case 'bin': {
      const l = evalAst(n.l, vars)
      const r = evalAst(n.r, vars)
      switch (n.op) {
        case '+':
          return l + r
        case '-':
          return l - r
        case '*':
          return l * r
        case '/':
          if (r === 0) throw new Error('除以 0')
          return l / r
        case '^':
          return l ** r
      }
    }
  }
}

export type FormulaUnit = {
  normalized: string
  output: string
  inputs: string[]
  rhs: Ast
}

export type FormulaSetInfo = {
  ok: true
  formulas: FormulaUnit[]
  /** 不被任何公式产出的变量（通常需手工赋值） */
  freeInputs: string[]
  outputs: string[]
}

function parseOneEquation(norm: string, outputHint = ''): ParseInfo {
  if (!norm) return { ok: false, error: '公式不能为空' }
  const eq = norm.indexOf('=')
  if (eq < 0) return { ok: false, error: '公式必须包含等号' }
  if (norm.indexOf('=', eq + 1) >= 0) {
    // 链式等号已在集合层展开；单条仍做兜底
    const parts = expandChainEquals(norm)
    return parseOneEquation(parts[0], outputHint)
  }
  const lhs = norm.slice(0, eq)
  const rhs = norm.slice(eq + 1)
  if (!lhs || !rhs) return { ok: false, error: '等号左右都不能为空' }

  const lp = new Parser(lhs)
  const lhsAst = lp.parseExpr()
  if (lp.i !== lp.s.length) return { ok: false, error: '左侧有无法识别的内容' }

  let output = outputHint.trim()
  if (!output) {
    if (lhsAst.k !== 'id') return { ok: false, error: '请指定输出变量' }
    output = lhsAst.name
  }

  const rp = new Parser(rhs)
  const rhsAst = rp.parseExpr()
  if (rp.i !== rp.s.length) return { ok: false, error: '右侧有无法识别的内容' }

  const ids = new Set<string>()
  collectIds(rhsAst, ids)
  ids.delete(output)
  return {
    ok: true,
    normalized: `${lhs}=${rhs}`,
    output,
    inputs: [...ids].sort(),
    rhs: rhsAst,
  }
}

export function parseFormula(raw: string, outputHint = ''): ParseInfo {
  try {
    const lines = raw
      .split(/\n|;/)
      .map((l) => l.replace(/#.*$/, '').trim())
      .filter(Boolean)
    if (lines.length === 0) return { ok: false, error: '公式不能为空' }
    if (lines.length > 1) {
      // 多公式时默认取第一条（集合请用 parseFormulaSet）
      const first = normalize(lines[0])
      const expanded = expandChainEquals(first)
      return parseOneEquation(expanded[0], outputHint)
    }
    const norm = normalize(lines[0])
    const expanded = expandChainEquals(norm)
    return parseOneEquation(expanded[0], outputHint)
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : '解析失败' }
  }
}

export function parseFormulaSet(text: string): FormulaSetInfo | EvalErr {
  try {
    const lines = text
      .split(/\n|;/)
      .map((l) => l.replace(/#.*$/, '').trim())
      .filter(Boolean)
    if (lines.length === 0) return { ok: false, error: '至少需要一条公式' }

    const formulas: FormulaUnit[] = []
    const seenOut = new Set<string>()
    for (const line of lines) {
      const norm = normalize(line)
      for (const eq of expandChainEquals(norm)) {
        const one = parseOneEquation(eq)
        if (!one.ok) return { ok: false, error: `${line} → ${one.error}` }
        if (seenOut.has(one.output)) {
          // 同名输出：保留后者（允许用恒等式覆盖展示名时改用 ROI_via_LTV 等）
          const idx = formulas.findIndex((f) => f.output === one.output)
          if (idx >= 0) formulas.splice(idx, 1)
        }
        seenOut.add(one.output)
        formulas.push({
          normalized: one.normalized,
          output: one.output,
          inputs: one.inputs,
          rhs: one.rhs,
        })
      }
    }

    const outputs = formulas.map((f) => f.output)
    const outSet = new Set(outputs)
    const free = new Set<string>()
    for (const f of formulas) {
      for (const inp of f.inputs) {
        if (!outSet.has(inp)) free.add(inp)
      }
    }
    return {
      ok: true,
      formulas,
      freeInputs: [...free].sort(),
      outputs,
    }
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : '解析失败' }
  }
}

export type SetEvalResult = {
  ok: true
  values: Record<string, number>
  computed: string[]
  pending: string[]
}

/** 按依赖传播求值：种子变量 + 可计算的公式输出 */
export function evaluateFormulaSet(
  text: string,
  seed: Record<string, number>,
): SetEvalResult | EvalErr {
  const set = parseFormulaSet(text)
  if (!set.ok) return set
  const values: Record<string, number> = { ...seed }
  const computed: string[] = []
  const pending = new Set(set.formulas.map((f) => f.output))
  let guard = 0
  while (pending.size > 0 && guard++ < 64) {
    let progress = false
    for (const f of set.formulas) {
      if (!pending.has(f.output)) continue
      const ready = f.inputs.every((inp) => Number.isFinite(values[inp]))
      if (!ready) continue
      try {
        const v = evalAst(f.rhs, values)
        if (!Number.isFinite(v)) continue
        values[f.output] = v
        pending.delete(f.output)
        computed.push(f.output)
        progress = true
      } catch {
        // 缺变量或除零，跳过
      }
    }
    if (!progress) break
  }
  return {
    ok: true,
    values,
    computed,
    pending: [...pending],
  }
}

export type RelKind = 'same' | 'opposite' | 'flat'

export type SensCell = {
  from: string
  to: string
  rel: RelKind
  /** 产出相对变化 / 驱动相对变化；无法定义时为 null */
  elasticity: number | null
  /** 驱动增加 1% 时产出的绝对变化 */
  delta: number
}

function bump(base: number): number {
  const mag = Math.abs(base)
  return mag > 1e-8 ? mag * 0.01 : 0.01
}

function classify(deltaIn: number, deltaOut: number, baseOut: number): RelKind {
  const scale = Math.max(1, Math.abs(baseOut))
  if (!Number.isFinite(deltaOut) || Math.abs(deltaOut) < 1e-9 * scale) return 'flat'
  return deltaOut * deltaIn > 0 ? 'same' : 'opposite'
}

function elasticityOf(baseIn: number, deltaIn: number, baseOut: number, deltaOut: number): number | null {
  if (!Number.isFinite(baseIn) || Math.abs(baseIn) < 1e-12) return null
  if (!Number.isFinite(baseOut) || Math.abs(baseOut) < 1e-12) return null
  return (deltaOut / baseOut) / (deltaIn / baseIn)
}

/** 一步关系：每个公式的直接自变量 → 该公式产出（在当前数值点） */
export function directSensitivities(text: string, values: Record<string, number>): SensCell[] {
  const set = parseFormulaSet(text)
  if (!set.ok) return []
  const cells: SensCell[] = []
  for (const f of set.formulas) {
    let base: number
    try {
      base = evalAst(f.rhs, values)
    } catch {
      continue
    }
    if (!Number.isFinite(base)) continue
    for (const inp of f.inputs) {
      if (!Number.isFinite(values[inp])) continue
      const dIn = bump(values[inp])
      let next: number
      try {
        next = evalAst(f.rhs, { ...values, [inp]: values[inp] + dIn })
      } catch {
        continue
      }
      if (!Number.isFinite(next)) continue
      const dOut = next - base
      cells.push({
        from: inp,
        to: f.output,
        rel: classify(dIn, dOut, base),
        elasticity: elasticityOf(values[inp], dIn, base, dOut),
        delta: dOut,
      })
    }
  }
  return cells
}

/** 端到端：只扰动种子变量，看所有已算出的产出如何变 */
export function endToEndSensitivities(
  text: string,
  seed: Record<string, number>,
): SensCell[] {
  const base = evaluateFormulaSet(text, seed)
  if (!base.ok) return []
  const cells: SensCell[] = []
  for (const name of Object.keys(seed)) {
    if (!Number.isFinite(seed[name])) continue
    const dIn = bump(seed[name])
    const next = evaluateFormulaSet(text, { ...seed, [name]: seed[name] + dIn })
    if (!next.ok) continue
    for (const out of base.computed) {
      const b = base.values[out]
      const n = next.values[out]
      if (!Number.isFinite(b) || !Number.isFinite(n)) continue
      const dOut = n - b
      cells.push({
        from: name,
        to: out,
        rel: classify(dIn, dOut, b),
        elasticity: elasticityOf(seed[name], dIn, b, dOut),
        delta: dOut,
      })
    }
  }
  return cells
}

export type CrossEdge = { from: string; to: string; via: string }

export function buildCrossEdges(text: string): { nodes: string[]; edges: CrossEdge[] } | EvalErr {
  const set = parseFormulaSet(text)
  if (!set.ok) return set
  const nodes = new Set<string>()
  const edges: CrossEdge[] = []
  for (const f of set.formulas) {
    nodes.add(f.output)
    for (const inp of f.inputs) {
      nodes.add(inp)
      edges.push({ from: inp, to: f.output, via: f.normalized })
    }
  }
  return { nodes: [...nodes].sort(), edges }
}

export function evaluateFormula(
  raw: string,
  vars: Record<string, number>,
  outputHint = '',
): EvalOk | EvalErr {
  const parsed = parseFormula(raw, outputHint)
  if (!parsed.ok) return parsed
  try {
    const value = evalAst(parsed.rhs, vars)
    if (!Number.isFinite(value)) return { ok: false, error: '计算结果无效' }
    return {
      ok: true,
      value,
      normalized: parsed.normalized,
      output: parsed.output,
      inputs: parsed.inputs,
    }
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : '求值失败' }
  }
}

export function formatNum(n: number): string {
  if (!Number.isFinite(n)) return '—'
  const a = Math.abs(n)
  if (a !== 0 && (a >= 1e6 || a < 1e-4)) return n.toExponential(4)
  const s = n.toFixed(6).replace(/\.?0+$/, '')
  return s === '-0' ? '0' : s
}
