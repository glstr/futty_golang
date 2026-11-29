import SwiftUI

struct PlayNovelView: View {
    let contentID: String

    @State private var item: CatalogItem?
    @State private var idx = 0
    @State private var gate = ""
    @State private var errorText = ""

    private var chapters: [Chapter] { item?.chapters ?? [] }
    private var chapter: Chapter? {
        guard !chapters.isEmpty else { return nil }
        return chapters[min(idx, chapters.count - 1)]
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let item {
                    Text(item.title)
                        .font(.title2.bold())
                        .foregroundStyle(GWTheme.text)
                    Text("\(item.genre == "long" ? "长篇" : "短篇") · \(chapter?.title ?? "") · \(idx + 1)/\(chapters.count)")
                        .foregroundStyle(GWTheme.muted)

                    if !gate.isEmpty {
                        gateBox
                    } else if let chapter {
                        Text(chapter.content ?? "")
                            .font(.system(size: 17))
                            .foregroundStyle(GWTheme.text)
                            .lineSpacing(8)
                            .padding()
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(Color.white.opacity(0.03))
                            .overlay(RoundedRectangle(cornerRadius: 12).stroke(GWTheme.line))
                            .clipShape(RoundedRectangle(cornerRadius: 12))
                    }

                    HStack {
                        Button("上一章") {
                            idx = max(0, idx - 1)
                            Task { await checkTicket() }
                        }
                        .disabled(idx <= 0)
                        Spacer()
                        Button("下一章") {
                            idx = min(chapters.count - 1, idx + 1)
                            Task { await checkTicket() }
                        }
                        .disabled(idx >= chapters.count - 1)
                    }
                    .buttonStyle(GWPrimaryButtonStyle())
                } else if errorText.isEmpty {
                    ProgressView("加载中…")
                }
                if !errorText.isEmpty { Text(errorText).foregroundStyle(.red) }
            }
            .padding(16)
        }
        .background(GWTheme.bg0.ignoresSafeArea())
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private var gateBox: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(gate).foregroundStyle(GWTheme.text)
            Button("金币解锁") { Task { await unlock() } }
                .buttonStyle(GWPrimaryButtonStyle())
        }
        .padding()
        .background(GWTheme.accent.opacity(0.1))
        .overlay(RoundedRectangle(cornerRadius: 12).stroke(GWTheme.accent.opacity(0.45), style: StrokeStyle(lineWidth: 1, dash: [6])))
        .clipShape(RoundedRectangle(cornerRadius: 12))
    }

    private func load() async {
        do {
            try await APIClient.shared.ensureDevice()
            item = try await APIClient.shared.catalogDetail(type: "novel", id: contentID)
            await checkTicket()
        } catch {
            errorText = error.localizedDescription
        }
    }

    private func checkTicket() async {
        gate = ""
        guard let item, let chapter else { return }
        await APIClient.shared.historyUpsert(
            type: "novel", contentID: contentID, unitID: chapter.id,
            title: item.title, progress: idx + 1
        )
        do {
            let t = try await APIClient.shared.playTicket(type: "novel", contentID: contentID, unitID: chapter.id)
            if t.allowed != true {
                gate = t.error_msg ?? t.reason ?? "需要解锁后继续阅读"
            }
        } catch {
            gate = error.localizedDescription
        }
    }

    private func unlock() async {
        guard let chapter else { return }
        do {
            _ = try await APIClient.shared.unlockCoin(type: "novel", contentID: contentID, unitID: chapter.id)
            await checkTicket()
        } catch {
            gate = error.localizedDescription
        }
    }
}
