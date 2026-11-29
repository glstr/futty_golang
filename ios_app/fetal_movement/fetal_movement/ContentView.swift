import Charts
import SwiftUI

struct ContentView: View {
    @StateObject private var store = KickStore(url: KickStore.defaultURL())
    @State private var mode: ChartMode = .day
    @State private var selectedDay = Calendar.current.startOfDay(for: Date())

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 20) {
                    todayCard
                    recordButton
                    chartCard
                    todayList
                }
                .padding()
            }
            .background(Color(uiColor: .systemGroupedBackground))
            .navigationTitle("胎动")
        }
    }

    private var todayCard: some View {
        let count = store.countsByHour(on: Date()).reduce(0) { $0 + $1.count }
        return VStack(alignment: .leading, spacing: 6) {
            Text("今天")
                .font(.subheadline)
                .foregroundStyle(.secondary)
            Text("\(count) 次")
                .font(.system(size: 44, weight: .semibold, design: .rounded))
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var recordButton: some View {
        Button {
            store.record()
        } label: {
            Text("记一次")
                .font(.title2.weight(.semibold))
                .frame(maxWidth: .infinity)
                .padding(.vertical, 22)
        }
        .buttonStyle(.borderedProminent)
        .tint(Color(red: 0.91, green: 0.45, blue: 0.55))
    }

    private var chartCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            Picker("统计", selection: $mode) {
                ForEach(ChartMode.allCases) { item in
                    Text(item.title).tag(item)
                }
            }
            .pickerStyle(.segmented)

            if mode == .hour {
                DatePicker("日期", selection: $selectedDay, displayedComponents: .date)
            }

            if store.kicks.isEmpty {
                Text("还没有胎动。点「记一次」之后，这里会画出次数。")
                    .foregroundStyle(.secondary)
                    .frame(maxWidth: .infinity, minHeight: 160, alignment: .leading)
            } else if mode == .day {
                dayChart
            } else {
                hourChart
            }
        }
        .padding()
        .background(.background, in: RoundedRectangle(cornerRadius: 16))
    }

    private var dayChart: some View {
        let rows = store.countsByDay()
        return Chart(rows, id: \.day) { row in
            BarMark(
                x: .value("日期", row.day, unit: .day),
                y: .value("次数", row.count)
            )
            .foregroundStyle(Color(red: 0.91, green: 0.45, blue: 0.55))
        }
        .chartYAxisLabel("次数")
        .frame(height: 220)
    }

    private var hourChart: some View {
        let rows = store.countsByHour(on: selectedDay)
        return Chart(rows, id: \.hour) { row in
            BarMark(
                x: .value("小时", row.hour),
                y: .value("次数", row.count)
            )
            .foregroundStyle(Color(red: 0.55, green: 0.45, blue: 0.82))
        }
        .chartXScale(domain: 0...23)
        .chartYAxisLabel("次数")
        .frame(height: 220)
    }

    private var todayList: some View {
        let calendar = Calendar.current
        let start = calendar.startOfDay(for: Date())
        let rows = store.kicks.filter { calendar.startOfDay(for: $0.at) == start }.reversed()
        return VStack(alignment: .leading, spacing: 8) {
            Text("今天的记录")
                .font(.headline)
            if rows.isEmpty {
                Text("今天还没有记录")
                    .foregroundStyle(.secondary)
            } else {
                ForEach(rows) { kick in
                    HStack {
                        Text(kick.at.formatted(date: .omitted, time: .shortened))
                        Spacer()
                        Button("删除") { store.delete(id: kick.id) }
                            .font(.subheadline)
                    }
                    .padding(.vertical, 6)
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

enum ChartMode: String, CaseIterable, Identifiable {
    case day
    case hour

    var id: String { rawValue }
    var title: String { self == .day ? "按天" : "按小时" }
}
