#!/usr/bin/env python3
"""Backfill missing RD four-piece docs: tech-design / progress / test-cases + index links."""

from __future__ import annotations

import re
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
RD_ROOT = ROOT / "doc" / "rd"
TODAY = date.today().isoformat()


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8", errors="ignore") if path.exists() else ""


def parse_rd_meta(text: str, dirname: str) -> dict:
    m = re.match(r"^(RD\d{3})-(.+)$", dirname)
    rd_id = m.group(1) if m else dirname
    kebab = m.group(2) if m else dirname
    name = rd_id
    for pat in [
        r"\|\s*需求名称\s*\|\s*(.+?)\s*\|",
        r"^#\s+.+?\s+(.+?)\s*[-—]\s*",
        r"^#\s+(RD\d{3}\s+.+)$",
    ]:
        mm = re.search(pat, text, re.M)
        if mm:
            name = re.sub(r"^#\s*", "", mm.group(1)).strip()
            name = re.sub(r"\s*[-—].*$", "", name).strip()
            break
    # cleaner from first heading
    hm = re.search(r"^#\s+(.+)$", text, re.M)
    if hm:
        title = hm.group(1).strip()
        title = re.sub(r"\s*[-—].*(产品需求|PRD|需求).*$", "", title).strip()
        if title:
            name = title
    return {"rd_id": rd_id, "kebab": kebab, "name": name, "dirname": dirname}


def parse_features(text: str) -> list[tuple[str, str]]:
    """Return ordered unique (Fxx, name) from requirement tables."""
    features: list[tuple[str, str]] = []
    seen: set[str] = set()

    # Table rows: | F01 | name | or | F01 | ... | name |
    row_pats = [
        re.compile(
            r"^\|\s*(F\d{2,3})\s*\|\s*([^|]+?)\s*\|",
            re.M,
        ),
        re.compile(
            r"^\|\s*(F\d{2,3})\s*\|\s*[^|]*\|\s*[^|]*\|\s*([^|]+?)\s*\|",
            re.M,
        ),
        # | 编号 | 功能点 | -> | F01 | 4 列卡片 |
        re.compile(
            r"^\|\s*(F\d{2,3})\s*\|\s*([^|]+?)\s*\|\s*P\d",
            re.M,
        ),
    ]
    for pat in row_pats:
        for m in pat.finditer(text):
            fid, fname = m.group(1), m.group(2).strip()
            fname = re.sub(r"\*+", "", fname).strip()
            if fid in seen:
                continue
            if fname.lower() in {"功能", "功能名称", "功能点", "名称", "—", "-", ""}:
                continue
            seen.add(fid)
            features.append((fid, fname[:80]))

    # AC-style ids that imply modules: AC-U-01 keep as modules later if no F
    if not features:
        # Try lines like **F01 xxx** or - F01:
        for m in re.finditer(r"(?:^|\s)(F\d{2,3})\s*[：:、\s]+([^\n|]{2,60})", text):
            fid, fname = m.group(1), m.group(2).strip(" -—*")
            if fid not in seen:
                seen.add(fid)
                features.append((fid, fname[:80]))

    if not features:
        # Fall back to section modules for docs like RD011 (U/D/M/G)
        modules = []
        for m in re.finditer(
            r"^\|\s*((?:U|D|M|G|B|R)-\d{2}|AC-[A-Z]+-\d{2}|F[A-Z]?-?\d{2})\s*\|\s*([^|]+?)\s*\|",
            text,
            re.M,
        ):
            fid, fname = m.group(1), m.group(2).strip()
            if fid in seen:
                continue
            seen.add(fid)
            modules.append((fid, fname[:80]))
        features = modules

    if not features:
        features = [("F01", "核心能力（待按 PRD 细拆）")]

    return features


def parse_acs(text: str) -> list[tuple[str, str]]:
    acs: list[tuple[str, str]] = []
    seen: set[str] = set()
    for m in re.finditer(
        r"^\|\s*((?:AC[-_][\w-]+|AC-MVP-\d+|AC-[A-Z]+-\d{2}))\s*\|\s*([^|]+?)\s*\|",
        text,
        re.M,
    ):
        aid, desc = m.group(1), m.group(2).strip()
        if aid in seen:
            continue
        seen.add(aid)
        acs.append((aid, desc[:100]))
    return acs


def write_if_missing(path: Path, content: str) -> bool:
    if path.exists():
        return False
    path.write_text(content, encoding="utf-8")
    return True


def gen_tech_design(meta: dict, features: list[tuple[str, str]], req_has_tech: bool) -> str:
    rows = "\n".join(
        f"| {fid} | {fname} | §3 / §4 | 见 requirement.md；落点待对齐代码 |"
        for fid, fname in features
    )
    note = (
        "本文件为历史补齐骨架：原 RD 将技术说明写在 requirement.md 中，此处按四件套规范拆出。"
        if req_has_tech
        else "本文件为历史补齐骨架：请在评审前补全架构图、接口协议与落点。"
    )
    return f"""# {meta['rd_id']} {meta['name']} - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**  
> **必须写清**：系统架构设计、技术方案说明、功能拆解、接口协议说明。  
> 前置阅读：[requirement.md](./requirement.md)。  
> 配套：[progress.md](./progress.md) · [test-cases.md](./test-cases.md)  
> 状态：`历史补齐 / {TODAY}`  
> {note}

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | {meta['rd_id']} |
| 设计文档名称 | {meta['name']} 技术设计 |
| 技术负责人 | 待定 |
| 创建/补齐日期 | {TODAY} |
| 版本号 | v0.1-backfill |
| 当前状态 | 历史补齐骨架 |

---

## 2. 需求映射（功能拆解）

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点 |
|------------|----------|--------------|------------|
{rows}

---

## 3. 系统架构设计

> 待补：组件图 / 调用链。可先对照仓库现有实现与 [architecture-modules.md](../../knowledge/main/architecture-modules.md)。

```text
[客户端 / 前端] → [HTTP API] → [handler → service → repo] → [存储]
```

---

## 4. 技术方案说明

- 范围以上游 PRD IN SCOPE 为上限。
- 复用本仓库既有分层：`back_end/projects/...`、`front_end/...`（若适用）。
- 关键实现细节若原先写在 requirement.md「技术方案」章节，以该处为准，后续迁移到本节。

---

## 5. 接口协议说明

| 方法 | 路径 | 说明 |
|------|------|------|
| （待补） | （待补） | 从 requirement / 现有 router 对齐后填写；若无新接口写「本 RD 无新增 HTTP 接口」 |

统一响应与错误码遵循项目既有约定（见 `doc/knowledge/base/http-api.md`）。

---

## 6. 任务拆解（对应 progress）

按 §2 每个 F 拆为可勾选任务，详见 [progress.md](./progress.md)。

---

## 7. 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| {TODAY} | v0.1-backfill | AI | 按四件套硬约束历史补齐骨架 |
"""


def gen_progress(meta: dict, features: list[tuple[str, str]]) -> str:
    total = 2 + len(features) * 2
    done = 1
    groups = []
    for i, (fid, fname) in enumerate(features, start=2):
        groups.append(
            f"""## {i}. {fname} {fid}（0/2）

- [ ] {fid}-A 按 tech-design / requirement 完成实现落点
- [ ] {fid}-B 对照 test-cases 中 TC-{fid}-01 自测通过
"""
        )
    body = "\n".join(groups)
    return f"""# {meta['rd_id']} {meta['name']} — 进度

对照 requirement.md / tech-design.md 拆成可单独验收的小需求。  
统计日：{TODAY}。完成标记只认仓库里已经落地的代码或已写完的文档，计划写了但没落地的不算完成。  
> 本文件为历史补齐骨架；若本 RD 此前用散文进度，请以本勾选清单为准继续跟踪（可把旧结论迁入「已完成明细」）。

## 总览

| 项 | 数量 |
|----|------|
| 小需求合计 | **{total}** |
| 已完成 | **{done}** |
| 未完成 | **{total - done}** |
| 完成率 | **{done * 100 // total}%**（{done}/{total}） |

标记：`[x]` 已完成，`[ ]` 未完成。

## 1. 文档四件套（1/2）

- [x] D1 补齐 requirement / tech-design / progress / test-cases / index
- [ ] D2 评审确认四件套内容与代码一致

{body}
## 已完成明细

| 编号 | 完成依据 |
|------|----------|
| D1 | {TODAY} 按四件套硬约束历史补齐 |

## 建议的下一步

按 F 逐项实现并自测；通过后勾选对应条目，并更新 test-cases.md 完成情况。

## 变更记录

| 日期 | 说明 |
|------|------|
| {TODAY} | 历史补齐：按 F 分组勾选骨架 |
"""


def gen_test_cases(meta: dict, features: list[tuple[str, str]], acs: list[tuple[str, str]]) -> str:
    n = len(features)
    sections = []
    summary_rows = []
    for fid, fname in features:
        tc = f"TC-{fid}-01"
        sections.append(
            f"""### {fname} {fid}

#### {tc} {fname} 主路径

| 项 | 内容 |
|----|------|
| 关联 | {fid} |
| **场景** | 用户在本 RD 范围内使用「{fname}」主路径 |
| **操作步骤** | 1. 打开相关页面/调用相关接口 2. 按 PRD 完成主操作 3. 观察结果 |
| **预期结果** | 行为符合 requirement.md 中 {fid} 的说明；无报错、无白屏 |
| **实际结果** | — |
| **完成情况** | [ ] 未测 |
| 测试人 / 日期 | — |
"""
        )
        summary_rows.append(f"| {tc} | {fid} | {fname} 主路径 | [ ] |")

    # map first few ACs as extra cases if present
    extra = []
    for i, (aid, desc) in enumerate(acs[: min(10, len(acs))], start=1):
        tc = f"TC-AC-{i:02d}"
        extra.append(
            f"""#### {tc} {aid}

| 项 | 内容 |
|----|------|
| 关联 | {aid} |
| **场景** | {desc} |
| **操作步骤** | 1. 按 PRD §7 中 {aid} 的操作步骤执行 |
| **预期结果** | 与 PRD 验收预期一致 |
| **实际结果** | — |
| **完成情况** | [ ] 未测 |
| 测试人 / 日期 | — |
"""
        )
        summary_rows.append(f"| {tc} | {aid} | {desc[:40]} | [ ] |")

    extra_block = ""
    if extra:
        extra_block = "## 3. 由 PRD 验收标准衍生的 Case\n\n" + "\n".join(extra)

    total = n + len(extra)
    return f"""# {meta['rd_id']} {meta['name']} — 测试 Case

> 文档类型：**测试 Case 清单** —— **场景 / 操作步骤 / 预期结果 / 测试完成情况**。  
> 配套：[requirement.md](./requirement.md) · [tech-design.md](./tech-design.md) · [progress.md](./progress.md)  
> 状态：`历史补齐 / {TODAY}`  

---

## 1. 测试卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| RD 编号 | {meta['rd_id']} |
| 需求名称 | {meta['name']} |
| 统计日 | {TODAY} |
| Case 合计 | **{total}** |
| 已通过 | **0** |
| 未测 / 失败 | **{total}** |
| 通过率 | **0%** |
| 当前状态 | `待测`（历史补齐骨架） |

标记：`[x]` 已测且通过，`[ ]` 未测或未通过。

---

## 2. Case 清单（按功能分组）

{chr(10).join(sections)}
{extra_block}

## 4. 汇总表

| TC 编号 | 关联 | 场景一句话 | 完成情况 |
|---------|------|------------|----------|
{chr(10).join(summary_rows)}

---

## 5. 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| {TODAY} | v0.1-backfill | AI | 按四件套硬约束历史补齐测试 Case 骨架 |
"""


def upsert_index(dirpath: Path, meta: dict) -> None:
    idx_name = f"rd-{meta['dirname']}-index.md"
    idx_path = dirpath / idx_name
    table = f"""# {meta['rd_id']} 需求文档索引 — {meta['name']}

> 四件套硬约束：requirement / tech-design / progress / test-cases 缺一不可。

| 文档 | 说明 | 链接 |
|------|------|------|
| 需求文档 | 背景 / 场景 / 功能 / 交互 | [requirement.md](./requirement.md) |
| 技术设计 | 架构 / 方案 / 功能拆解 / 接口协议 | [tech-design.md](./tech-design.md) |
| 进度 | 任务拆分 + 完成状态 | [progress.md](./progress.md) |
| 测试 Case | 场景 / 步骤 / 预期 / 完成情况 | [test-cases.md](./test-cases.md) |
| 本索引 | — | [./{idx_name}](./{idx_name}) |

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| {TODAY} | — | AI | 历史补齐：登记四件套链接 |
"""
    if not idx_path.exists():
        idx_path.write_text(table, encoding="utf-8")
        return

    text = read(idx_path)
    # ensure test-cases / progress / tech-design links present
    changed = False
    additions = []
    if "test-cases.md" not in text:
        additions.append("| 测试 Case | 场景 / 步骤 / 预期 / 完成情况 | [test-cases.md](./test-cases.md) |")
    if "progress.md" not in text and (dirpath / "progress.md").exists():
        additions.append("| 进度 | 任务拆分 + 完成状态 | [progress.md](./progress.md) |")
    if "tech-design.md" not in text and (dirpath / "tech-design.md").exists():
        additions.append("| 技术设计 | 架构 / 方案 / 拆解 / 接口 | [tech-design.md](./tech-design.md) |")
    if additions:
        # append before 变更记录 or at end
        block = "\n".join(additions) + "\n"
        if "## 变更记录" in text:
            text = text.replace("## 变更记录", block + "\n## 变更记录", 1)
        elif "| 文档 |" in text:
            # insert after first table roughly: append note
            text = text.rstrip() + "\n\n### 四件套补齐链接\n\n| 文档 | 说明 | 链接 |\n|------|------|------|\n" + block + f"\n| {TODAY} | 历史补齐四件套链接 |\n"
        else:
            text = text.rstrip() + "\n\n" + block
        changed = True
    note = f"\n\n> {TODAY} 已按四件套硬约束核对/补齐链接（requirement / tech-design / progress / test-cases）。\n"
    if "四件套硬约束核对" not in text:
        text = text.rstrip() + note
        changed = True
    if changed:
        idx_path.write_text(text, encoding="utf-8")


def iter_rd_dirs() -> list[Path]:
    """Yield RD dirs under doc/rd/<category>/RD* (and legacy flat doc/rd/RD*)."""
    out: list[Path] = []
    for p in sorted(RD_ROOT.iterdir()):
        if not p.is_dir():
            continue
        if re.match(r"^RD\d{3}-", p.name):
            out.append(p)
            continue
        for child in sorted(p.glob("RD*")):
            if child.is_dir() and re.match(r"^RD\d{3}-", child.name):
                out.append(child)
    return out


def main() -> None:
    created = []
    for dirpath in iter_rd_dirs():
        req_path = dirpath / "requirement.md"
        if not req_path.exists():
            print(f"SKIP {dirpath.name}: no requirement.md")
            continue
        text = read(req_path)
        meta = parse_rd_meta(text, dirpath.name)
        features = parse_features(text)
        # also try tech-design for more F if req sparse
        td_text = read(dirpath / "tech-design.md")
        if len(features) <= 1 and td_text:
            more = parse_features(td_text)
            if len(more) > len(features):
                features = more
        acs = parse_acs(text)
        req_has_tech = bool(re.search(r"技术方案|接口设计|架构", text))

        actions = []
        if write_if_missing(
            dirpath / "tech-design.md",
            gen_tech_design(meta, features, req_has_tech),
        ):
            actions.append("tech-design.md")
        if write_if_missing(dirpath / "progress.md", gen_progress(meta, features)):
            actions.append("progress.md")
        if write_if_missing(
            dirpath / "test-cases.md",
            gen_test_cases(meta, features, acs),
        ):
            actions.append("test-cases.md")
        upsert_index(dirpath, meta)
        actions.append("index")
        created.append((dirpath.name, actions, len(features), len(acs)))
        print(f"OK {dirpath.name}: +{actions} features={len(features)} acs={len(acs)}")

    print(f"\nDone: {len(created)} RD dirs processed.")


if __name__ == "__main__":
    main()
