import SwiftUI

struct PlayComicView: View {
    let contentID: String

    @State private var item: CatalogItem?
    @State private var epIndex = 0
    @State private var pageIndex = 0
    @State private var gate = ""
    @State private var errorText = ""

    private var episodes: [Episode] {
        if let eps = item?.episodes, !eps.isEmpty { return eps }
        if let pages = item?.pages {
            return [Episode(id: "e1", title: "第 1 集", play_url: nil, access: nil, coin_price: nil, duration_sec: nil, pages: pages)]
        }
        return []
    }

    private var episode: Episode? {
        guard !episodes.isEmpty else { return nil }
        return episodes[min(epIndex, episodes.count - 1)]
    }

    private var pages: [ComicPage] { episode?.pages ?? [] }
    private var page: ComicPage? {
        guard !pages.isEmpty else { return nil }
        return pages[min(pageIndex, pages.count - 1)]
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let item {
                    Text(item.title)
                        .font(.title2.bold())
                        .foregroundStyle(GWTheme.text)
                    Text("\(episode?.title ?? "") · \(pageIndex + 1)/\(max(pages.count, 1))")
                        .foregroundStyle(GWTheme.muted)

                    if episodes.count > 1 {
                        ScrollView(.horizontal, showsIndicators: false) {
                            HStack {
                                ForEach(Array(episodes.enumerated()), id: \.element.id) { i, ep in
                                    Button(ep.title) {
                                        epIndex = i
                                        pageIndex = 0
                                        Task { await checkTicket() }
                                    }
                                    .padding(.horizontal, 12)
                                    .padding(.vertical, 8)
                                    .background(i == epIndex ? GWTheme.accent.opacity(0.25) : GWTheme.bg1)
                                    .foregroundStyle(i == epIndex ? GWTheme.accent : GWTheme.text)
                                    .clipShape(Capsule())
                                }
                            }
                        }
                    }

                    if !gate.isEmpty {
                        gateBox
                    } else if let page {
                        AsyncImage(url: URL(string: page.image_url)) { phase in
                            switch phase {
                            case .success(let img):
                                img.resizable().scaledToFit()
                            default:
                                ProgressView().frame(height: 320)
                            }
                        }
                        .clipShape(RoundedRectangle(cornerRadius: 12))
                    }

                    HStack {
                        Button("上一页") {
                            pageIndex = max(0, pageIndex - 1)
                            Task { await checkTicket() }
                        }
                        .disabled(pageIndex <= 0)
                        Spacer()
                        Button("下一页") {
                            pageIndex = min(pages.count - 1, pageIndex + 1)
                            Task { await checkTicket() }
                        }
                        .disabled(pageIndex >= pages.count - 1)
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
            item = try await APIClient.shared.catalogDetail(type: "comic", id: contentID)
            await checkTicket()
        } catch {
            errorText = error.localizedDescription
        }
    }

    private func checkTicket() async {
        gate = ""
        guard let item, let page else { return }
        await APIClient.shared.historyUpsert(
            type: "comic", contentID: contentID, unitID: page.id,
            title: item.title, progress: epIndex + 1
        )
        do {
            let t = try await APIClient.shared.playTicket(type: "comic", contentID: contentID, unitID: page.id)
            if t.allowed != true {
                gate = t.error_msg ?? t.reason ?? "需要解锁后继续阅读"
            }
        } catch {
            gate = error.localizedDescription
        }
    }

    private func unlock() async {
        guard let page else { return }
        do {
            _ = try await APIClient.shared.unlockCoin(type: "comic", contentID: contentID, unitID: page.id)
            await checkTicket()
        } catch {
            gate = error.localizedDescription
        }
    }
}
