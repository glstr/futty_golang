import SwiftUI

struct VideoPlayTarget: Hashable {
    let contentID: String
    let unitID: String
}

struct PlayRouterView: View {
    let item: CatalogItem

    var body: some View {
        Group {
            switch item.type {
            case "video":
                PlayVideoView(contentID: item.id)
            case "novel":
                PlayNovelView(contentID: item.id)
            case "comic":
                PlayComicView(contentID: item.id)
            default:
                Text("不支持的类型：\(item.type)")
                    .foregroundStyle(.red)
            }
        }
        .background(GWTheme.bg0.ignoresSafeArea())
    }
}
