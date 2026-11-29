import SwiftUI

struct JournalCreateView: View {
    @EnvironmentObject private var session: SessionStore
    @State private var name = ""
    @State private var maxCount = 2
    @State private var opening = ""
    @State private var msg = ""
    @State private var busy = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                Text("创建手账")
                    .font(.system(size: 30, weight: .bold))
                    .foregroundStyle(BabyTheme.ink)
                Text("先建一本手账，再添加宝宝档案")
                    .foregroundStyle(BabyTheme.muted)

                BabyCard {
                    VStack(alignment: .leading, spacing: 12) {
                        TextField("手账名称", text: $name)
                        Stepper("最多宝宝数：\(maxCount)", value: $maxCount, in: 1...5)
                        TextField("开篇语（可选）", text: $opening, axis: .vertical)
                            .lineLimit(3...6)
                        if !msg.isEmpty {
                            Text(msg).foregroundStyle(.red).font(.footnote)
                        }
                        Button("创建手账") {
                            Task { await create() }
                        }
                        .buttonStyle(PrimaryButtonStyle())
                        .disabled(busy || name.trimmingCharacters(in: .whitespaces).isEmpty)
                    }
                }
            }
            .padding(20)
        }
        .background(BabyTheme.bg.ignoresSafeArea())
    }

    private func create() async {
        busy = true
        msg = ""
        defer { busy = false }
        do {
            try await SnowAPIClient.shared.createJournal(
                name: name.trimmingCharacters(in: .whitespaces),
                maxBabyCount: maxCount,
                openingText: opening
            )
            await session.boot()
        } catch {
            msg = error.localizedDescription
        }
    }
}
