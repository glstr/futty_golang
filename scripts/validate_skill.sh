#!/usr/bin/env bash
# =============================================================
# scripts/validate_skill.sh — Skill 构建合规性自动化验证脚本
# =============================================================
# 用途：对 doc/.agent/skills/<name>/ 做 L0 静态 + L1 启发式检查
#       覆盖 skill-build-and-validate.md §5.0 L0(12项)+L1(6项)
#
# 用法：
#   ./scripts/validate_skill.sh <skill-name>      # 验证单个 skill
#   ./scripts/validate_skill.sh all                # 验证全部 skill
#   ./scripts/validate_skill.sh <name|all> --json  # 机器可读 JSON（人类日志走 stderr）
#
# 退出码：0 = 全绿，≥1 = 有 FAIL 项
# =============================================================
set -u
set -o pipefail

JSON_MODE=0
JSON_SKILLS_BUF=""
CUR_CHECKS_BUF=""
CUR_L0_PASS=0
CUR_L0_FAIL=0
CUR_L1_PASS=0
CUR_L1_FAIL=0
CUR_L1_WARN=0
CUR_SNAME=""

json_escape() {
  local s=$1
  s=${s//\\/\\\\}
  s=${s//\"/\\\"}
  s=${s//$'\n'/\\n}
  s=${s//$'\r'/\\r}
  s=${s//$'\t'/\\t}
  printf '%s' "$s"
}

json_record() {
  local status="$1"
  local msg="$2"
  local id
  id=$(printf '%s' "$msg" | grep -oE 'L[01]-[0-9]+' | head -n1 || true)
  [ -z "$id" ] && id="misc"
  local esc
  esc=$(json_escape "$msg")
  if [ -n "$CUR_CHECKS_BUF" ]; then
    CUR_CHECKS_BUF="${CUR_CHECKS_BUF},"
  fi
  CUR_CHECKS_BUF="${CUR_CHECKS_BUF}{\"id\":\"${id}\",\"level\":\"${id%%-*}\",\"status\":\"${status}\",\"message\":\"${esc}\"}"
}

# ============ 颜色 ============
RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[0;33m'; CYAN='\033[0;36m'; NC='\033[0m'
ok() {
  local msg="$*"
  if [ "$JSON_MODE" = 1 ]; then
    printf "  ${GREEN}✅%s${NC}\n" " $msg" >&2
    json_record "pass" "$msg"
  else
    printf "  ${GREEN}✅%s${NC}\n" " $msg"
  fi
}
warn() {
  local msg="$*"
  if [ "$JSON_MODE" = 1 ]; then
    printf "  ${YELLOW}⚠️ %s${NC}\n" "$msg" >&2
    json_record "warn" "$msg"
  else
    printf "  ${YELLOW}⚠️ %s${NC}\n" "$msg"
  fi
}
fail() {
  local msg="$*"
  ((FAIL++)) || true
  if [ "$JSON_MODE" = 1 ]; then
    printf "  ${RED}❌%s${NC}\n" " $msg" >&2
    json_record "fail" "$msg"
  else
    printf "  ${RED}❌%s${NC}\n" " $msg"
  fi
}
passx() { ((PASS++)) || true; }
heading(){
  if [ "$JSON_MODE" = 1 ]; then
    printf "\n${CYAN}%s${NC}\n" "$*" >&2
  else
    printf "\n${CYAN}%s${NC}\n" "$*"
  fi
}
sep() {
  if [ "$JSON_MODE" = 1 ]; then
    printf "===============================================\n" >&2
  else
    printf "===============================================\n"
  fi
}

# ============ 路径常量 ============
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SKILLS_SRC="${PROJECT_ROOT}/doc/.agent/skills"
SKILLS_LINK="${PROJECT_ROOT}/.trae/skills"

PASS=0
FAIL=0
WARN=0
L0_TOTAL=0
L0_OK=0
L1_TOTAL=0
L1_OK=0

# ============ 工具函数 ============
inlist() { local k="$1"; shift; for x; do [ "$x" = "$k" ] && return 0; done; return 1; }
file_count_lines() { wc -l < "$1" | tr -d ' '; }
file_chars() { wc -c < "$1" | tr -d ' '; }
# 提取 frontmatter（从第一个 --- 到第二个 --- 之间）
extract_frontmatter() {
  awk '/^---$/{n++; next} n==1{print} n>=2{exit}' "$1"
}
frontmatter_get() {
  # $1=file $2=key
  extract_frontmatter "$1" \
    | grep -E "^[[:space:]]*${2}[[:space:]]*:" \
    | head -n1 \
    | sed -E "s/^[[:space:]]*${2}[[:space:]]*:[[:space:]]*//" \
    | sed -E 's/^"(.*)"$/\1/' \
    | sed -E "s/^'(.*)'$/\1/"
}

# ============ L0 验证单个 Skill ============
validate_skill() {
  local SNAME="$1"
  local SDIR="${SKILLS_SRC}/${SNAME}"
  local SFILE="${SDIR}/SKILL.md"
  local SFILE_LOWER="${SDIR}/skill.md"
  local L0_PASS=0 L0_FAIL=0 L1_PASS=0 L1_FAIL=0 L1_WARN=0
  CUR_SNAME="$SNAME"
  CUR_CHECKS_BUF=""
  CUR_L0_PASS=0
  CUR_L0_FAIL=0
  CUR_L1_PASS=0
  CUR_L1_FAIL=0
  CUR_L1_WARN=0

  if [ "$JSON_MODE" = 1 ]; then
    printf "\n" >&2
    sep
    printf "🛠️   VALIDATING SKILL: ${CYAN}%s${NC}\n" "$SNAME" >&2
    sep
  else
    echo ""
    sep
    printf "🛠️   VALIDATING SKILL: ${CYAN}%s${NC}\n" "$SNAME"
    sep
  fi

  # ---------- L0 静态结构 ----------
  heading "L0 静态结构验证（12 项）"

  # L0-0: 目录存在
  if [ -d "$SDIR" ]; then
    :
  else
    fail "目录不存在: $SDIR"
    return 1
  fi

  # L0-1: 目录名 kebab-case & 长度 <=64
  local len=${#SNAME}
  if [[ "$len" -le 64 ]] && echo "$SNAME" | grep -Eq '^[a-z0-9]([a-z0-9-]*[a-z0-9])?$|^[a-z0-9]$' \
    && [[ "$SNAME" != *--* ]] && [[ "$SNAME" != -* ]] && [[ "$SNAME" != *- ]]
  then
    ok "L0-1 目录名: ${SNAME}（kebab-case, length=${len}, ≤64）"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-1 目录名非法：${SNAME}（须 kebab-case、≤64、无连续/前后 -、无下划线/大写）"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-2: SKILL.md 存在
  if [ -f "$SFILE" ]; then
    ok "L0-2 SKILL.md 存在"
    L0_PASS=$((L0_PASS+1)); passx
  elif [ -f "$SFILE_LOWER" ]; then
    warn "L0-2 以小写 skill.md 存在（推荐大写 SKILL.md，fallback 可接受）"
    WARN=$((WARN+1))
    SFILE="$SFILE_LOWER"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-2 SKILL.md 不存在：$SFILE"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-3: frontmatter 合法（以 --- 开头 + 有闭合 ---）
  local FM_OPEN FM_CLOSE
  FM_OPEN=$(head -n1 "$SFILE" 2>/dev/null | tr -d '\r')
  FM_CLOSE=$(awk 'NR>1 && /^---$/{print NR; exit}' "$SFILE" 2>/dev/null)
  if [ "$FM_OPEN" = "---" ] && [ -n "$FM_CLOSE" ]; then
    ok "L0-3 frontmatter 合法（--- 开头/闭合，闭合行号=${FM_CLOSE}）"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-3 frontmatter 非法：必须第 1 行 --- + 后续有闭合 ---"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-4: name 字段存在 + 与目录名一致
  local FM_NAME
  FM_NAME=$(frontmatter_get "$SFILE" "name")
  if [ -n "$FM_NAME" ] && [ "$FM_NAME" = "$SNAME" ]; then
    ok "L0-4 name=${FM_NAME}，与目录名一致"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-4 name 字段缺失或与目录名不一致（frontmatter.name=\"${FM_NAME}\" vs 目录=${SNAME}）"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-5: name 字符合规（kebab-case 再校验一次，防止 frontmatter 与目录用不一致写法）
  if [[ "$FM_NAME" =~ ^[a-z0-9]([a-z0-9-]*[a-z0-9])?$|^[a-z0-9]$ ]] && [[ "$FM_NAME" != *--* ]]; then
    ok "L0-5 frontmatter.name 字符集合规（[a-z0-9-]，无连续/-前后）"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-5 frontmatter.name 字符集合规性失败：${FM_NAME}"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-6: description 字符数 1~1024，不含 < >
  local FM_DESC DESC_LEN
  FM_DESC=$(frontmatter_get "$SFILE" "description")
  DESC_LEN=$(printf "%s" "$FM_DESC" | wc -c | tr -d ' ')
  if [ -z "$FM_DESC" ]; then
    fail "L0-6 description 字段缺失"
    L0_FAIL=$((L0_FAIL+1))
  elif [ "$DESC_LEN" -lt 1 ] || [ "$DESC_LEN" -gt 1024 ]; then
    fail "L0-6 description 字符数 ${DESC_LEN} 非法（需 1~1024）"
    L0_FAIL=$((L0_FAIL+1))
  elif printf "%s" "$FM_DESC" | grep -qE '[<>]'; then
    fail "L0-6 description 含 XML 尖括号 < >，会破坏系统 prompt 结构"
    L0_FAIL=$((L0_FAIL+1))
  else
    ok "L0-6 description=${DESC_LEN} 字（≤1024），无 XML 尖括号"
    L0_PASS=$((L0_PASS+1)); passx
  fi

  # L0-7: description 双要素：What + When（Invoke when / Use when / 触发 / when / 何时 / 场景）
  local HAS_WHAT="n" HAS_WHEN="n"
  # When 命中：英文触发关键词 + 中文触发关键词（宽松兼容多种中文写法）
  if printf "%s" "$FM_DESC" | grep -Eiq '(Invoke when|Use when|Triggers on|when user asks|Invoke.*用于|Invoke.*场景|当.*要求|触发.*场景|当.*场景|何时.*使用|用于.*场景|user asks to create|user asks to start|Invoke.*时使用)'; then
    HAS_WHEN="y"
  fi
  # What：非空 且 不是只有 When（长度>30 通常已讲清 What，再加简单判断）
  if [ "$DESC_LEN" -ge 30 ]; then
    HAS_WHAT="y"
  fi
  if [ "$HAS_WHAT" = "y" ] && [ "$HAS_WHEN" = "y" ]; then
    ok "L0-7 description 双要素齐全：✅ What（≥30字）✅ When（触发词命中）"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-7 description 缺双要素（What=${HAS_WHAT}, When=${HAS_WHEN}）。套用黄金公式：<What>. Invoke when <当...>。"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-8: 正文 ≤ 500 行（推荐值，软上限；>500 仅 WARN 但仍 PASS，给解释空间）
  local TOTAL_LINES
  TOTAL_LINES=$(file_count_lines "$SFILE")
  if [ "$TOTAL_LINES" -le 500 ]; then
    ok "L0-8 正文=${TOTAL_LINES} 行（≤500，推荐上限）"
    L0_PASS=$((L0_PASS+1)); passx
  elif [ "$TOTAL_LINES" -le 1500 ]; then
    warn "L0-8 正文=${TOTAL_LINES} 行，超过 500 行建议把深度内容拆到 references/*.md，scripts 脚本化"
    WARN=$((WARN+1))
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-8 正文=${TOTAL_LINES} 行，超过 1500 行（硬上限），必须拆分"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-9: 禁止文件 README/CHANGELOG/INSTALL 等
  local BADS=("README.md" "README.txt" "CHANGELOG.md" "INSTALL.md" "INSTALLATION_GUIDE.md" "USAGE.md")
  local FOUND_BAD=""
  for b in "${BADS[@]}"; do
    if [ -f "${SDIR}/${b}" ]; then FOUND_BAD="${FOUND_BAD} ${b}"; fi
  done
  if [ -z "$FOUND_BAD" ]; then
    ok "L0-9 无 README.md/CHANGELOG.md 等禁止文件"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-9 发现禁止文件：${FOUND_BAD}（给人看的文档应放 references/ 或 doc/knowledge/）"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-10: 无硬编码密钥模式
  local LEAK_PATTERNS=('sk-[A-Za-z0-9]{20,}' \
    'password[[:space:]]*=[[:space:]]*"[^"]{4,}"' \
    'api[_-]?key[[:space:]]*=[[:space:]]*"[^"]{8,}"' \
    'AKIA[0-9A-Z]{16}' \
    'BEGIN RSA PRIVATE KEY' \
    'ghp_[A-Za-z0-9]{20,}')
  local FOUND_LEAK="" i=0
  for pat in "${LEAK_PATTERNS[@]}"; do
    if grep -Eq "$pat" "$SFILE" 2>/dev/null; then
      FOUND_LEAK="${FOUND_LEAK} pattern#${i}"; fi
    i=$((i+1))
  done
  # 同时扫 scripts/ references/ templates/
  for sub in scripts references templates assets; do
    if [ -d "${SDIR}/${sub}" ]; then
      if grep -RqE "$(IFS='|'; echo "${LEAK_PATTERNS[*]}")" "${SDIR}/${sub}" 2>/dev/null; then
        FOUND_LEAK="${FOUND_LEAK} (in ${sub}/)"; fi
    fi
  done
  if [ -z "$FOUND_LEAK" ]; then
    ok "L0-10 无硬编码密钥模式（sk- / password= / api_key= / AKIA... / ghp_ 等）"
    L0_PASS=$((L0_PASS+1)); passx
  else
    fail "L0-10 疑似硬编码密钥：${FOUND_LEAK}。必须用环境变量注入！"
    L0_FAIL=$((L0_FAIL+1))
  fi

  # L0-11: 真实目录在 doc/.agent/skills/（不是 .trae/skills/ 写真实文件）
  if [ -d "${SKILLS_LINK}/${SNAME}" ] && [ ! -L "${SKILLS_LINK}/${SNAME}" ]; then
    # 如果 .trae/skills/<name> 是真实目录而非软链接穿透，则违反本项目约定
    if [ -f "${PROJECT_ROOT}/.trae/skills/${SNAME}/SKILL.md" ] && \
       [ ! -L "${PROJECT_ROOT}/.trae/skills" ]; then
      fail "L0-11 本项目约束：.trae/skills/ 必须是软链接，真实 Skill 必须写在 doc/.agent/skills/。检测到 .trae/skills/ 不是软链接或存在真实散建文件"
      L0_FAIL=$((L0_FAIL+1))
    else
      ok "L0-11 本项目：真实文件在 doc/.agent/skills/${SNAME}/ ✅"
      L0_PASS=$((L0_PASS+1)); passx
    fi
  else
    ok "L0-11 本项目：真实文件在 doc/.agent/skills/${SNAME}/ ✅"
    L0_PASS=$((L0_PASS+1)); passx
  fi

  # L0-12: .trae/skills 软链接穿透可正常读取且 frontmatter name 一致
  if [ -L "${SKILLS_LINK}" ] && [ -f "${SKILLS_LINK}/${SNAME}/SKILL.md" ]; then
    local LINK_NAME
    LINK_NAME=$(frontmatter_get "${SKILLS_LINK}/${SNAME}/SKILL.md" "name")
    if [ "$LINK_NAME" = "$SNAME" ]; then
      ok "L0-12 .trae/skills 软链接穿透读取 OK，frontmatter.name=${LINK_NAME} 一致"
      L0_PASS=$((L0_PASS+1)); passx
    else
      fail "L0-12 穿透软链接后 frontmatter.name=${LINK_NAME}，与目录 ${SNAME} 不一致"
      L0_FAIL=$((L0_FAIL+1))
    fi
  elif [ -L "${SKILLS_LINK}" ]; then
    fail "L0-12 .trae/skills 软链接存在，但 ${SNAME}/SKILL.md 穿透读取失败"
    L0_FAIL=$((L0_FAIL+1))
  else
    warn "L0-12 未检测到 .trae/skills/ 软链接（本项目应提前建立）"
    WARN=$((WARN+1))
    L0_FAIL=$((L0_FAIL+1))
  fi

  # ---------- L1 语义启发式 ----------
  heading "L1 语义检查（6 项，启发式 + 部分需人工）"

  # L1-1: 触发时机表/列表存在（Markdown 表格含「触发/时机/场景/Invoke」或 heading 级标题）
  if grep -Eiq '(触发时机|何时.*触发|作用与触发|When.*Use|场景.*Invoke|Invoke.*场景|触发场景)' "$SFILE"; then
    ok "L1-1 含「触发时机表/列表」章节或关键词"
    L1_PASS=$((L1_PASS+1)); passx
  else
    warn "L1-1 未检测到「触发时机表」关键词（建议新增，给 Agent 明确 Invoke 边界）"
    L1_WARN=$((L1_WARN+1)); WARN=$((WARN+1))
  fi

  # L1-2: 前置检查清单（- [ ] 或 checklist 或 前置检查 heading）
  if grep -Eiq '(前置检查|检查清单|Prerequisite|Before you start|执行前)' "$SFILE" \
     || grep -Eq '^\- \[ \]' "$SFILE"; then
    ok "L1-2 含「前置检查清单」（checklist 或 heading）"
    L1_PASS=$((L1_PASS+1)); passx
  else
    warn "L1-2 未检测到前置检查（建议新增 1~3 条 Agent 执行前要做的事）"
    L1_WARN=$((L1_WARN+1)); WARN=$((WARN+1))
  fi

  # L1-3: 编号执行流程（1. 2. 3. 或 ### 3.1 3.2 这种编号章节）
  if grep -Eq '(^## [0-9]+\.|^### [0-9]+\.[0-9]+|^[[:space:]]*[0-9]+\. )' "$SFILE"; then
    ok "L1-3 含「编号执行流程」（## N.X / ### N.M / 有序列表）"
    L1_PASS=$((L1_PASS+1)); passx
  else
    fail "L1-3 未检测到编号执行流程。请用结构化编号（## 1. / ### 3.1 / 1. 2. 3.）让 Agent 按序执行"
    L1_FAIL=$((L1_FAIL+1))
  fi

  # L1-4: 关联代码/文档硬链接存在（file:/// 绝对路径 markdown 链接）
  if grep -Eq 'file:///' "$SFILE"; then
    ok "L1-4 含 file:/// 绝对路径硬链接（点击跳转代码/知识库）"
    L1_PASS=$((L1_PASS+1)); passx
  else
    warn "L1-4 未检测到 file:/// 绝对路径链接。建议给入口文件/关联知识库加可点击跳转链接（点击跳转）"
    L1_WARN=$((L1_WARN+1)); WARN=$((WARN+1))
  fi

  # L1-5: Elevator pitch（标题下 2~3 行介绍，一般在 # heading 后、--- 分隔前）
  if awk 'NR>1 && /^---$/{exit} NR>1 && NF>0{c++} END{exit (c>=2)?0:1}' "$SFILE"; then
    ok "L1-5 #标题下有 2+ 行 Elevator pitch 简介（2~3 句总价值讲清）"
    L1_PASS=$((L1_PASS+1)); passx
  else
    warn "L1-5 缺 Elevator pitch。在 #标题之后用 2~3 句话讲清：谁的什么痛点 + 和其他 Skill 边界"
    L1_WARN=$((L1_WARN+1)); WARN=$((WARN+1))
  fi

  # L1-6: 无「请选择下列选项」式菜单（检测反模式）
  if grep -Eiq '(请选择下列|请选择.*选项|choose one of the following|select one of the following)' "$SFILE"; then
    fail "L1-6 检测到「请选择下列选项」菜单（反模式）。替换为 If/Then 决策逻辑：If X → do A; else → do B"
    L1_FAIL=$((L1_FAIL+1))
  else
    ok "L1-6 无「请选择下列选项」菜单（使用 If/Then 决策逻辑 OK）"
    L1_PASS=$((L1_PASS+1)); passx
  fi

  # 可选提示：常见失败映射
  if grep -Eiq '(常见失败|错误处理|Gotchas|失败.*处理|现象.*原因)' "$SFILE"; then
    L1_WARN=$((L1_WARN+0)) # 正向
  else
    warn "💡 建议补充「常见失败 → 处理映射」表（可减少 50% 调试对话轮）"
    WARN=$((WARN+1))
  fi

  # ---------- 汇总 ----------
  L0_TOTAL=$((L0_PASS+L0_FAIL))
  L1_TOTAL=$((L1_PASS+L1_FAIL))
  L0_OK=$((L0_OK+L0_PASS))
  L0_TOTAL_GLOBAL=$((L0_TOTAL_GLOBAL+L0_TOTAL))
  L1_OK=$((L1_OK+L1_PASS))
  L1_TOTAL_GLOBAL=$((L1_TOTAL_GLOBAL+L1_TOTAL))

  if [ "$L0_FAIL" -eq 0 ] && [ "$L1_FAIL" -eq 0 ]; then
    GRADE="A+"
  elif [ "$L0_FAIL" -eq 0 ] && [ "$L1_FAIL" -le 1 ] && [ "$L1_WARN" -le 2 ]; then
    GRADE="A"
  elif [ "$L0_FAIL" -le 1 ]; then
    GRADE="B"
  elif [ "$L0_FAIL" -le 3 ]; then
    GRADE="C"
  else
    GRADE="D"
  fi

  if [ "$JSON_MODE" = 1 ]; then
    printf "\n${CYAN}📊 本 Skill 汇总:${NC}\n" >&2
    printf "   L0 静态: %s%d%s/%d（FAIL=%d）\n" "${GREEN}" "$L0_PASS" "${NC}" "$L0_TOTAL" "$L0_FAIL" >&2
    printf "   L1 语义: %s%d%s/%d（WARN=%d, FAIL=%d）\n" "${GREEN}" "$L1_PASS" "${NC}" "$((L1_TOTAL+L1_WARN))" "$L1_WARN" "$L1_FAIL" >&2
    printf "   综合评分: %s%s%s\n" "${YELLOW}" "$GRADE" "${NC}" >&2
    printf "\n💡 建议后续: L2 触发命中率评估（构造 10 TP + 10 TN 用户 query，命中率 >= 80% 即发布）\n" >&2
    local skill_json
    skill_json=$(printf '{"name":"%s","l0_pass":%d,"l0_total":%d,"l1_pass":%d,"l1_total":%d,"l1_warn":%d,"grade":"%s","checks":[%s],"exit_code":%d}' \
      "$SNAME" "$L0_PASS" "$L0_TOTAL" "$L1_PASS" "$((L1_TOTAL+L1_WARN))" "$L1_WARN" "$GRADE" "$CUR_CHECKS_BUF" "$L0_FAIL")
    if [ -n "$JSON_SKILLS_BUF" ]; then
      JSON_SKILLS_BUF="${JSON_SKILLS_BUF},"
    fi
    JSON_SKILLS_BUF="${JSON_SKILLS_BUF}${skill_json}"
  else
    echo ""
    printf "${CYAN}📊 本 Skill 汇总:${NC}\n"
    printf "   L0 静态: %s%d%s/%d（FAIL=%d）\n" "${GREEN}" "$L0_PASS" "${NC}" "$L0_TOTAL" "$L0_FAIL"
    printf "   L1 语义: %s%d%s/%d（WARN=%d, FAIL=%d）\n" "${GREEN}" "$L1_PASS" "${NC}" "$((L1_TOTAL+L1_WARN))" "$L1_WARN" "$L1_FAIL"
    printf "   综合评分: %s%s%s\n" "${YELLOW}" "$GRADE" "${NC}"
    echo ""
    echo "💡 建议后续: L2 触发命中率评估（构造 10 TP + 10 TN 用户 query，命中率 >= 80% 即发布）"
  fi
}

# ============ 入口 ============
TARGET=""
for arg in "$@"; do
  if [ "$arg" = "--json" ]; then
    JSON_MODE=1
  elif [ -z "$TARGET" ]; then
    TARGET="$arg"
  else
    echo "用法: $0 <skill-name | all> [--json]" >&2
    exit 2
  fi
done
if [ -z "$TARGET" ]; then
  echo "用法: $0 <skill-name | all> [--json]" >&2
  echo "例:   $0 local-deployer" >&2
  echo "例:   $0 all --json" >&2
  exit 2
fi

L0_TOTAL_GLOBAL=0; L1_TOTAL_GLOBAL=0
if [ "$TARGET" = "all" ]; then
  if [ ! -d "$SKILLS_SRC" ]; then
    echo "❌ 目录不存在: $SKILLS_SRC" >&2
    exit 1
  fi
  for d in "$SKILLS_SRC"/*/; do
    [ -d "$d" ] || continue
    SN=$(basename "$d")
    validate_skill "$SN"
  done
else
  validate_skill "$TARGET"
fi

if [ "$JSON_MODE" = 1 ]; then
  printf "\n" >&2
  sep
  printf "${CYAN}🏁 全局汇总${NC}: PASS=%d | FAIL=%d | WARN=%d\n" "$PASS" "$FAIL" "$WARN" >&2
  sep
  printf '{"skills":[%s]}\n' "$JSON_SKILLS_BUF"
else
  echo ""
  sep
  printf "${CYAN}🏁 全局汇总${NC}: PASS=%d | FAIL=%d | WARN=%d\n" "$PASS" "$FAIL" "$WARN"
  if [ "$L0_TOTAL_GLOBAL" -gt 0 ]; then
    printf "   L0 全局: %d/%d = %s%%\n" "$L0_OK" "$L0_TOTAL_GLOBAL" "$(( L0_OK*100 / L0_TOTAL_GLOBAL ))"
  fi
  if [ "$L1_TOTAL_GLOBAL" -gt 0 ]; then
    printf "   L1 全局: %d/%d = %s%%\n" "$L1_OK" "$L1_TOTAL_GLOBAL" "$(( L1_OK*100 / (L1_TOTAL_GLOBAL+1) ))"
  fi
  sep
fi
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
