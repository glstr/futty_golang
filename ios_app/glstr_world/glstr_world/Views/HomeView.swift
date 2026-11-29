import SwiftUI

private let tropes = ["霸总", "复仇", "狼人", "重生", "契约"]
private let searchKey = "glstr.search"

struct HomeView: View {
    @AppStorage(GWCopy.langKey) private var lang = "zh"
    @State private var items: [CatalogItem] = []
    @State private var cont: HistoryItem?
    @State private var loading = true
    @State private var errorText = ""
    @State private var draft = ""
    @State private var query = ""
    @State private var history: [String] = []

    private var trend: [CatalogItem] { Array(items.prefix(9)) }
    private var feed: [CatalogItem] { Array(items.dropFirst(9)) }
    private var videos: [CatalogItem] {
        items.filter { $0.type == "video" }.sorted { ($0.heat ?? 0) > ($1.heat ?? 0) }
    }
    private var banner: CatalogItem? { videos.first }
    private var liked: [CatalogItem] { forYou(videos, cont) }
    private var newer: [CatalogItem] {
        Array(videos.sorted { ($0.released_at ?? "") > ($1.released_at ?? "") }.prefix(6))
    }
    private var results: [CatalogItem] {
        let word = query.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !word.isEmpty else { return [] }
        return items.filter {
            "\($0.title) \($0.summary) \(($0.tags ?? []).joined(separator: " "))".lowercased().contains(word)
        }
    }

    private let trendCols = [GridItem(.flexible(), spacing: 8), GridItem(.flexible(), spacing: 8), GridItem(.flexible(), spacing: 8)]
    private let feedCols = [GridItem(.flexible(), spacing: 10), GridItem(.flexible(), spacing: 10)]

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 24) {
                VStack(alignment: .leading, spacing: 4) {
                    (Text("Glstr ") + Text("World").foregroundStyle(GWTheme.accent))
                        .font(.system(size: 28, weight: .bold, design: .serif))
                        .foregroundStyle(GWTheme.text)
                    Text("短剧 · 网文 · 漫画")
                        .font(.subheadline)
                        .foregroundStyle(GWTheme.muted)
                }
                .padding(.horizontal, 4)

                if loading {
                    ProgressView("加载中…")
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 40)
                } else if !errorText.isEmpty {
                    Text(errorText)
                        .foregroundStyle(.red)
                        .padding()
                } else {
                    searchBar
                    if !query.isEmpty {
                        section(title: GWCopy.text("搜索结果", "Results")) {
                            if results.isEmpty {
                                Text("暂无").foregroundStyle(GWTheme.muted)
                            } else {
                                LazyVGrid(columns: feedCols, spacing: 12) {
                                    ForEach(results) { item in cardLink(item) }
                                }
                            }
                        }
                    }
                    if let banner {
                        section(title: GWCopy.text("本周主推", "Featured")) { cardLink(banner) }
                    }
                    if let cont {
                        section(title: GWCopy.text("继续观看", "Continue")) {
                            NavigationLink(value: VideoPlayTarget(contentID: cont.content_id, unitID: cont.unit_id)) {
                                HStack {
                                    Text(cont.title).font(.headline).foregroundStyle(GWTheme.text)
                                    Spacer()
                                    Text("第 \(cont.progress ?? 1) 集").foregroundStyle(GWTheme.muted)
                                }
                                .padding(14)
                                .background(GWTheme.bg1)
                                .clipShape(RoundedRectangle(cornerRadius: 12))
                                .overlay(RoundedRectangle(cornerRadius: 12).stroke(GWTheme.line))
                            }
                            .buttonStyle(.plain)
                        }
                    }
                    section(title: "For You") { shelf(liked) }
                    ForEach(tropes, id: \.self) { tag in
                        let row = videos.filter { ($0.tags ?? []).contains(tag) }
                        if !row.isEmpty {
                            section(title: tag) { shelf(row) }
                        }
                    }
                    section(title: GWCopy.text("新品", "New")) { shelf(newer) }
                    section(title: "Trend") {
                        LazyVGrid(columns: trendCols, spacing: 10) {
                            ForEach(trend) { item in cardLink(item) }
                        }
                    }
                    section(title: "Feed") {
                        if feed.isEmpty {
                            Text("暂无更多").foregroundStyle(GWTheme.muted)
                        } else {
                            LazyVGrid(columns: feedCols, spacing: 12) {
                                ForEach(feed) { item in cardLink(item) }
                            }
                        }
                    }
                }
            }
            .padding(16)
        }
        .background(GWTheme.bg0.ignoresSafeArea())
        .navigationBarHidden(true)
        .navigationDestination(for: CatalogItem.self) { item in
            PlayRouterView(item: item)
        }
        .navigationDestination(for: VideoPlayTarget.self) { target in
            PlayVideoView(contentID: target.contentID, initialUnitID: target.unitID)
        }
        .task { await load() }
        .refreshable { await load() }
        .onAppear { history = loadHistory() }
        .id(lang)
    }

    private var searchBar: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                TextField(GWCopy.text("搜索剧名或标签", "Search title or tag"), text: $draft)
                    .textInputAutocapitalization(.never)
                    .padding(10)
                    .background(GWTheme.bg1)
                    .clipShape(Capsule())
                    .foregroundStyle(GWTheme.text)
                Button(GWCopy.text("搜索", "Search")) { runSearch(draft) }
                    .foregroundStyle(GWTheme.accent)
            }
            ScrollView(.horizontal, showsIndicators: false) {
                HStack {
                    ForEach(tropes, id: \.self) { tag in
                        chip(tag) { runSearch(tag) }
                    }
                    ForEach(history, id: \.self) { word in
                        chip(word) { runSearch(word) }
                    }
                }
            }
        }
    }

    private func chip(_ title: String, action: @escaping () -> Void) -> some View {
        Button(title, action: action)
            .font(.caption)
            .padding(.horizontal, 10)
            .padding(.vertical, 6)
            .background(GWTheme.bg1)
            .foregroundStyle(GWTheme.text)
            .clipShape(Capsule())
    }

    private func cardLink(_ item: CatalogItem) -> some View {
        NavigationLink(value: item) {
            ContentCard(item: item)
        }
        .buttonStyle(.plain)
    }

    private func shelf(_ row: [CatalogItem]) -> some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 10) {
                ForEach(row) { item in
                    cardLink(item).frame(width: 148)
                }
            }
        }
    }

    @ViewBuilder
    private func section(title: String, @ViewBuilder content: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(title)
                .font(.headline)
                .foregroundStyle(GWTheme.text)
            content()
        }
    }

    private func load() async {
        loading = items.isEmpty
        errorText = ""
        do {
            try await APIClient.shared.ensureDevice()
            items = try await APIClient.shared.catalogList()
            let hist = (try? await APIClient.shared.historyList()) ?? []
            cont = hist
                .filter { $0.content_type == "video" }
                .sorted { ($0.updated_at ?? 0) > ($1.updated_at ?? 0) }
                .first
        } catch {
            errorText = error.localizedDescription + "（请确认已启动 ./bin/snow contenthub）"
        }
        loading = false
    }

    private func runSearch(_ word: String) {
        let text = word.trimmingCharacters(in: .whitespacesAndNewlines)
        draft = text
        query = text
        guard !text.isEmpty else { return }
        var next = [text] + history.filter { $0 != text }
        if next.count > 8 { next = Array(next.prefix(8)) }
        history = next
        if let data = try? JSONEncoder().encode(next) {
            UserDefaults.standard.set(data, forKey: searchKey)
        }
    }

    private func loadHistory() -> [String] {
        guard let data = UserDefaults.standard.data(forKey: searchKey),
              let list = try? JSONDecoder().decode([String].self, from: data) else { return [] }
        return Array(list.prefix(8))
    }
}

private func tropeTags(_ item: CatalogItem?) -> [String] {
    (item?.tags ?? []).filter { $0 != "短剧" }
}

private func forYou(_ videos: [CatalogItem], _ cont: HistoryItem?) -> [CatalogItem] {
    guard let cont else { return Array(videos.prefix(6)) }
    let src = videos.first { $0.id == cont.content_id }
    let tags = Set(tropeTags(src))
    return Array(
        videos
            .filter { $0.id != cont.content_id }
            .sorted { a, b in
                let sa = tropeTags(a).filter { tags.contains($0) }.count
                let sb = tropeTags(b).filter { tags.contains($0) }.count
                if sa != sb { return sa > sb }
                return (a.heat ?? 0) > (b.heat ?? 0)
            }
            .prefix(6)
    )
}
