# RD015 胎动记录 - 技术设计

| 字段 | 内容 |
|------|------|
| 对应 RD | RD015 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 状态 | 与需求一起实现 |
| 一句话 | 本机 SwiftUI App，记录落在手机文件里，统计和图都读这份记录 |

## 2. 需求映射

| 功能 | 落点 |
|------|------|
| F01 | `ios_app/fetal_movement/fetal_movement/KickLog.swift` 的记录、删除和文件读写；`ContentView.swift` 的「记一次」和删除 |
| F02 | `KickLog.swift` 的 `countsByDay`；按天图使用这份结果 |
| F03 | `KickLog.swift` 的 `countsByHour`；按小时图使用这份结果 |
| F04 | `ios_app/fetal_movement/fetal_movement/ContentView.swift` 的柱状图和空状态 |

不建后端接口，不建数据库表。

## 3. 架构

App 只放在 `ios_app/fetal_movement/`。统计类型不引用 SwiftUI，方便用命令行检查次数是否正确。界面用系统 Charts 画柱状图。

日期和小时使用 `Calendar.current`，也就是手机本地时区。自测传入固定时区，避免机器时区影响结果。

## 4. 接口

无 HTTP 接口。

## 5. 数据

一条记录：`id`（UUID）、`at`（时间）。文件为 App 文档目录下的 `fetal-kicks.json`。

## 6. 文件

| 路径 | 作用 |
|------|------|
| `ios_app/fetal_movement/fetal_movement/KickLog.swift` | F01 存储，F02、F03 统计 |
| `ios_app/fetal_movement/fetal_movement/ContentView.swift` | F01 操作，F04 图 |
| `ios_app/fetal_movement/fetal_movement/fetal_movementApp.swift` | App 入口 |
| `ios_app/fetal_movement/selftest/main.swift` | 次数与存盘检查，不打进 App |
| `scripts/check_fetal_movement.sh` | 编译并运行上述检查 |
| `scripts/build_fetal_movement.sh` | 编译 iOS 模拟器包 |

## 7. 风险

统计若写进界面层，自测就只能靠肉眼看图。所以按天、按小时的次数计算放在 `KickLog.swift`。

## 8. 测试

`scripts/check_fetal_movement.sh` 覆盖：两天次数、同一天两个小时、删一条之后小时减少、24 个小时、写入再读出。

`scripts/build_fetal_movement.sh` 确认 SwiftUI 工程能编过。

## 9. 发布

本机用 Xcode 打开 `ios_app/fetal_movement/fetal_movement.xcodeproj` 运行。发布检查只编译模拟器，不上传商店。

## 10. 监控

无服务端监控。

## 11. 任务

先写需求，再写本设计，再写 App 和两条脚本，最后跑检查和编译。

## 12. 参考

需求文档：[requirement.md](./requirement.md)

## 变更记录

| 日期 | 说明 |
|------|------|
| 2026-10-18 | 按 F01–F04 写本机实现 |
