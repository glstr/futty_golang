import PhotosUI
import SwiftUI

struct RecordComposerView: View {
    @EnvironmentObject private var session: SessionStore
    @Environment(\.dismiss) private var dismiss
    let baby: BabyProfile
    var onDone: () -> Void

    @State private var title = ""
    @State private var content = ""
    @State private var mood = ""
    @State private var weather = ""
    @State private var location = ""
    @State private var tagsText = ""
    @State private var pickerItem: PhotosPickerItem?
    @State private var imageData: Data?
    @State private var msg = ""
    @State private var busy = false

    var body: some View {
        NavigationStack {
            Form {
                TextField("标题（可选）", text: $title)
                TextField("正文", text: $content, axis: .vertical)
                    .lineLimit(4...10)
                TextField("心情", text: $mood)
                TextField("天气", text: $weather)
                TextField("地点", text: $location)
                TextField("标签，逗号分隔", text: $tagsText)
                PhotosPicker(selection: $pickerItem, matching: .images) {
                    Label(imageData == nil ? "添加图片" : "已选图片", systemImage: "photo")
                }
                .onChange(of: pickerItem) { _, item in
                    Task {
                        if let item, let data = try? await item.loadTransferable(type: Data.self) {
                            imageData = data
                        }
                    }
                }
                if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
            }
            .navigationTitle("发布记录")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("取消") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("发布") { Task { await publish() } }.disabled(busy)
                }
            }
        }
    }

    private func publish() async {
        busy = true
        msg = ""
        defer { busy = false }
        do {
            var media: [[String: Any]] = []
            var type = 8
            if let imageData {
                let up = try await SnowAPIClient.shared.uploadImage(data: imageData)
                media.append([
                    "media_type": 1,
                    "storage_key": up.storageKey,
                    "sha256": up.sha256,
                    "size_bytes": up.size,
                    "mime": "image/jpeg",
                    "sort_index": 0,
                ])
                type = 1
            }
            let tags = tagsText
                .split(separator: ",")
                .map { $0.trimmingCharacters(in: .whitespaces) }
                .filter { !$0.isEmpty }
            try await SnowAPIClient.shared.recordCreate(
                babyID: baby.id,
                publisherUserID: session.userID,
                type: type,
                content: content,
                title: title,
                mood: mood,
                weather: weather,
                location: location,
                tags: tags,
                media: media
            )
            onDone()
            dismiss()
        } catch {
            msg = error.localizedDescription
        }
    }
}
