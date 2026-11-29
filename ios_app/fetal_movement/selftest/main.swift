import Foundation

func expect(_ condition: Bool, _ message: String) {
    if !condition {
        fputs("FAIL \(message)\n", stderr)
        exit(1)
    }
}

var calendar = Calendar(identifier: .gregorian)
calendar.timeZone = TimeZone(secondsFromGMT: 8 * 3600)!

func at(_ year: Int, _ month: Int, _ day: Int, _ hour: Int, _ minute: Int) -> Date {
    var parts = DateComponents()
    parts.calendar = calendar
    parts.timeZone = calendar.timeZone
    parts.year = year
    parts.month = month
    parts.day = day
    parts.hour = hour
    parts.minute = minute
    return parts.date!
}

let first = Kick(id: UUID(), at: at(2026, 10, 18, 9, 1))
let second = Kick(id: UUID(), at: at(2026, 10, 18, 9, 40))
let third = Kick(id: UUID(), at: at(2026, 10, 18, 21, 5))
let previousDay = Kick(id: UUID(), at: at(2026, 10, 17, 8, 0))
let kicks = [previousDay, first, second, third]

let days = KickStats.countsByDay(kicks, calendar: calendar)
expect(days.count == 2, "应按两天汇总，实际 \(days.count)")
expect(days[0].count == 1, "10 月 17 日应为 1 次")
expect(days[1].count == 3, "10 月 18 日应为 3 次")

let hours = KickStats.countsByHour(kicks, on: at(2026, 10, 18, 15, 0), calendar: calendar)
expect(hours.count == 24, "一天应有 24 个小时")
expect(hours[9].count == 2, "9 点应为 2 次")
expect(hours[21].count == 1, "21 点应为 1 次")
expect(hours[0].count == 0, "0 点应为 0 次")
expect(hours.reduce(0) { $0 + $1.count } == 3, "18 日小时合计应为 3")

let kept = KickStats.removing(kicks, id: first.id)
let hoursAfterDelete = KickStats.countsByHour(kept, on: at(2026, 10, 18, 12, 0), calendar: calendar)
expect(hoursAfterDelete[9].count == 1, "删掉一条后 9 点应为 1 次")

let empty = KickStats.countsByHour([], on: at(2026, 10, 18, 0, 0), calendar: calendar)
expect(empty.allSatisfy { $0.count == 0 }, "没有记录时每个小时都是 0")

let url = FileManager.default.temporaryDirectory.appendingPathComponent("fetal-kicks-\(UUID().uuidString).json")
try KickFile.save(kicks, to: url)
let loaded = try KickFile.load(from: url)
expect(loaded.count == 4, "写入后再读出应仍是 4 条")
try? FileManager.default.removeItem(at: url)

print("fetal-movement self-test passed")
