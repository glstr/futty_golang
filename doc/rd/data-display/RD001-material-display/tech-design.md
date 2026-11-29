# RD001 素材展示页面 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**  
> 前置阅读：[requirement.md](./requirement.md)  
> 配套：[progress.md](./progress.md) · [test-cases.md](./test-cases.md)  
> 状态：`历史补齐`（从 requirement「技术方案」迁出）

---

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD001 |
| 当前状态 | 已上线 / 文档历史补齐 |

---

## 2. 需求映射（功能拆解）

| PRD F | 功能 | 技术方案 | 落点 |
|-------|------|----------|------|
| F01 | 4 列卡片展示 | CSS Grid 响应式 | `front_end/.../Material.tsx` + `Material.css` |
| F02 | 卡片字段 | 卡片渲染图片/标题/描述/作者/日期 | 同上 |
| F03 | 顶部搜索栏 | useMemo 本地过滤 | Material.tsx |
| F04 | 后端接口 | `GET /snow/get_material_list` | handler/service material |
| F05 | 导航入口 | 工具栏下拉「素材展示」 | Navbar |

---

## 3. 系统架构

```text
Navbar「素材展示」→ Material 页 → GET /snow/get_material_list → material handler → service（Mock/列表）
```

---

## 4. 技术方案说明

### 前端
- Material.tsx + Material.css
- useEffect 请求 API，useMemo 缓存搜索过滤
- CSS Grid：桌面 4 列、平板 3 列、手机 2–1 列

### 后端
- material service（MaterialInfo + 列表数据）
- material handler：`GetMaterialList`
- router 注册 `/snow/get_material_list`

---

## 5. 接口协议

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/get_material_list` | 返回素材列表（CommonResponse） |

---

## 6. 变更记录

| 日期 | 说明 |
|------|------|
| 2026-11-14 | 历史补齐：从 requirement 技术方案迁出四件套 tech-design |
