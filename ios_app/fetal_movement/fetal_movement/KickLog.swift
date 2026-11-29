import Combine
import Foundation

struct Kick: Codable, Equatable, Identifiable {
    var id: UUID
    var at: Date
}

struct DayCount: Equatable {
    var day: Date
    var count: Int
}

struct HourCount: Equatable {
    var hour: Int
    var count: Int
}

enum KickStats {
    static func countsByDay(_ kicks: [Kick], calendar: Calendar) -> [DayCount] {
        var map: [Date: Int] = [:]
        for kick in kicks {
            let day = calendar.startOfDay(for: kick.at)
            map[day, default: 0] += 1
        }
        return map.keys.sorted().map { DayCount(day: $0, count: map[$0] ?? 0) }
    }

    static func countsByHour(_ kicks: [Kick], on day: Date, calendar: Calendar) -> [HourCount] {
        let start = calendar.startOfDay(for: day)
        guard let end = calendar.date(byAdding: .day, value: 1, to: start) else {
            return (0..<24).map { HourCount(hour: $0, count: 0) }
        }
        var counts = Array(repeating: 0, count: 24)
        for kick in kicks where kick.at >= start && kick.at < end {
            let hour = calendar.component(.hour, from: kick.at)
            if counts.indices.contains(hour) {
                counts[hour] += 1
            }
        }
        return counts.enumerated().map { HourCount(hour: $0.offset, count: $0.element) }
    }

    static func removing(_ kicks: [Kick], id: UUID) -> [Kick] {
        kicks.filter { $0.id != id }
    }
}

enum KickFile {
    static func save(_ kicks: [Kick], to url: URL) throws {
        let data = try JSONEncoder().encode(kicks)
        try data.write(to: url, options: .atomic)
    }

    static func load(from url: URL) throws -> [Kick] {
        guard FileManager.default.fileExists(atPath: url.path) else { return [] }
        let data = try Data(contentsOf: url)
        if data.isEmpty { return [] }
        return try JSONDecoder().decode([Kick].self, from: data)
    }
}

@MainActor
final class KickStore: ObservableObject {
    @Published private(set) var kicks: [Kick] = []
    private let url: URL

    init(url: URL) {
        self.url = url
        kicks = (try? KickFile.load(from: url)) ?? []
    }

    func record(at date: Date = Date()) {
        kicks.append(Kick(id: UUID(), at: date))
        kicks.sort { $0.at < $1.at }
        persist()
    }

    func delete(id: UUID) {
        kicks = KickStats.removing(kicks, id: id)
        persist()
    }

    func countsByDay(calendar: Calendar = .current) -> [DayCount] {
        KickStats.countsByDay(kicks, calendar: calendar)
    }

    func countsByHour(on day: Date, calendar: Calendar = .current) -> [HourCount] {
        KickStats.countsByHour(kicks, on: day, calendar: calendar)
    }

    private func persist() {
        try? KickFile.save(kicks, to: url)
    }

    static func defaultURL() -> URL {
        let base = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
        return base.appendingPathComponent("fetal-kicks.json")
    }
}
