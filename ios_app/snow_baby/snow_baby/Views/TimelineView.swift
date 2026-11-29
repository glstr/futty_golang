import SwiftUI

struct TimelineView: View {
    @EnvironmentObject private var session: SessionStore
    let baby: BabyProfile

    @State private var records: [RecordEntry] = []
    @State private var mediaMap: [UInt64: [RecordMedia]] = [:]
    @State private var keyword = ""
    @State private var msg = ""
    @State private var showComposer = false
    @State private var selectedRecord: RecordEntry?

    var body: some View {
        List {
            if !msg.isEmpty {
                Text(msg).foregroundStyle(.red)
            }
            ForEach(records) { item in
                Button {
                    selectedRecord = item
                } label: {
                    VStack(alignment: .leading, spacing: 6) {
                        HStack {
                            Text(item.title?.isEmpty == false ? item.title! : typeLabel(item.type))
                                .font(.headline)
                                .foregroundStyle(BabyTheme.ink)
                            Spacer()
                            if let at = item.publish_at {
                                Text(formatMS(at)).font(.caption).foregroundStyle(BabyTheme.muted)
                            }
                        }
                        if let content = item.content, !content.isEmpty {
                            Text(content).lineLimit(3).foregroundStyle(BabyTheme.ink)
                        }
                        if let tags = item.tags, !tags.isEmpty {
                            Text(tags.joined(separator: " · ")).font(.caption).foregroundStyle(BabyTheme.muted)
                        }
                        if let pub = item.publisher {
                            Text("\(pub.identity_label) · \(pub.username)")
                                .font(.caption2)
                                .foregroundStyle(BabyTheme.muted)
                        }
                    }
                    .padding(.vertical, 4)
                }
                .swipeActions {
                    Button(role: .destructive) {
                        Task { await delete(item) }
                    } label: { Text("删除") }
                }
            }
        }
        .searchable(text: $keyword, prompt: "搜索记录")
        .onSubmit(of: .search) { Task { await load() } }
        .navigationTitle("时间轴 · \(baby.name)")
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button { showComposer = true } label: { Image(systemName: "square.and.pencil") }
            }
        }
        .sheet(isPresented: $showComposer) {
            RecordComposerView(baby: baby) {
                showComposer = false
                Task { await load() }
            }
        }
        .sheet(item: $selectedRecord) { item in
            RecordDetailSheet(record: item, media: mediaMap[item.id] ?? [])
        }
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        do {
            let resp = try await SnowAPIClient.shared.recordList(
                babyID: baby.id,
                ownerUserID: session.userID,
                keyword: keyword.isEmpty ? nil : keyword
            )
            records = resp.list ?? []
            var map: [UInt64: [RecordMedia]] = [:]
            if let media = resp.media {
                for (k, v) in media {
                    if let id = UInt64(k) { map[id] = v }
                }
            }
            mediaMap = map
            msg = ""
        } catch {
            msg = error.localizedDescription
        }
    }

    private func delete(_ item: RecordEntry) async {
        do {
            try await SnowAPIClient.shared.recordDelete(id: item.id, ownerUserID: session.userID)
            await load()
        } catch {
            msg = error.localizedDescription
        }
    }

    private func typeLabel(_ t: Int) -> String {
        switch t {
        case 1: return "图文"
        case 2: return "视频"
        case 3: return "音频"
        case 8: return "纯文"
        default: return "记录"
        }
    }

    private func formatMS(_ ms: UInt64) -> String {
        let d = Date(timeIntervalSince1970: TimeInterval(ms) / 1000)
        return DateFormatter.localizedString(from: d, dateStyle: .medium, timeStyle: .short)
    }
}

extension RecordEntry: Hashable {
    static func == (lhs: RecordEntry, rhs: RecordEntry) -> Bool { lhs.id == rhs.id }
    func hash(into hasher: inout Hasher) { hasher.combine(id) }
}

struct RecordDetailSheet: View {
    let record: RecordEntry
    let media: [RecordMedia]
    @State private var comments: [CommentItem] = []
    @State private var likes = 0
    @State private var liked = false
    @State private var draft = ""
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            List {
                Section {
                    Text(record.title ?? "记录").font(.title3.bold())
                    if let c = record.content { Text(c) }
                    if !media.isEmpty {
                        Text("媒体 \(media.count) 个").foregroundStyle(.secondary)
                    }
                }
                Section("互动") {
                    Button(liked ? "已赞 (\(likes))" : "点赞 (\(likes))") {
                        Task {
                            if let r = try? await SnowAPIClient.shared.like(recordID: record.id) {
                                liked = r.liked
                                likes = r.likes
                            }
                        }
                    }
                    ForEach(comments) { c in
                        VStack(alignment: .leading) {
                            Text(c.username).font(.caption).foregroundStyle(.secondary)
                            Text(c.content)
                        }
                    }
                    HStack {
                        TextField("写评论", text: $draft)
                        Button("发送") {
                            Task {
                                try? await SnowAPIClient.shared.addComment(recordID: record.id, content: draft)
                                draft = ""
                                await loadComments()
                            }
                        }
                        .disabled(draft.trimmingCharacters(in: .whitespaces).isEmpty)
                    }
                }
            }
            .navigationTitle("详情")
            .toolbar { ToolbarItem(placement: .cancellationAction) { Button("关闭") { dismiss() } } }
            .task { await loadComments() }
        }
    }

    private func loadComments() async {
        if let r = try? await SnowAPIClient.shared.listComments(recordID: record.id) {
            likes = r.likes
            liked = r.liked
            comments = r.comments
        }
    }
}
