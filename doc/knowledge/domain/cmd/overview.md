# cmd 子领域概览

## 1. 子领域名称

命令执行服务 (CmdService)

## 2. 功能说明

通过 HTTP 接口触发外部命令/脚本执行（默认 Python 脚本执行器）。

- **CmdService 接口**：`Exec(method string, args ...string) (string, error)`
- **PyCmdService**：默认实现，调用 `/usr/bin/python` 执行预配置路径的脚本
  - 预置 `test` → `/home/pi/pengbaojiang/code/pythonsrc/main.py`
  - method 不在 paths 中返回 `ErrNotFoundCmd`
- **cmd.Cmd 执行封装**：service/model/cmd/cmd.go 提供 Exec 底层实现

## 3. 外部边界

### 3.1 上游依赖

| 依赖项 | 提供方 | 说明 |
|-------|-------|------|
| Python 解释器 | /usr/bin/python | 运行 py 脚本 |
| 外部脚本 | 预置 paths map 中的路径 | 实际业务脚本 |

### 3.2 下游调用方

| 调用方 | 调用内容 | 说明 |
|-------|---------|------|
| handler.Cmd | POST /snow/cmdservice/cmd | 命令执行 HTTP 入口 |

## 4. 核心流程

1. Handler 解析参数 → method + args
2. GetCmdService() → PyCmdService
3. PyCmdService.Exec(method, args...)
   - 在 paths 查找 method 对应脚本路径
   - 组装 cmd.Cmd{Name="/usr/bin/python", Path=path}
   - cmd.Exec(args...) 执行并捕获输出
   - method 找不到返回 ErrNotFoundCmd
4. 输出字符串作为响应返回

## 5. 接口列表

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| Cmd | POST | /snow/cmdservice/cmd | 执行命令服务 |
