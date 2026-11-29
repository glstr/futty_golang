import SwiftUI

struct ContentCard: View {
    let item: CatalogItem

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            AsyncImage(url: URL(string: item.cover_url)) { phase in
                switch phase {
                case .success(let img):
                    img.resizable().scaledToFill()
                case .failure:
                    Color.gray.opacity(0.3)
                        .overlay(Image(systemName: "photo").foregroundStyle(GWTheme.muted))
                default:
                    GWTheme.bg1.overlay(ProgressView())
                }
            }
            .frame(maxWidth: .infinity)
            .aspectRatio(3 / 4, contentMode: .fit)
            .clipped()
            .background(GWTheme.bg1)

            VStack(alignment: .leading, spacing: 4) {
                Text(item.title)
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundStyle(GWTheme.text)
                    .lineLimit(2)
                Text(item.genreLabel)
                    .font(.system(size: 11))
                    .foregroundStyle(GWTheme.accent)
            }
            .padding(.horizontal, 8)
            .padding(.bottom, 10)
        }
        .background(
            LinearGradient(
                colors: [Color.white.opacity(0.04), .clear],
                startPoint: .top,
                endPoint: .bottom
            )
        )
        .overlay(
            RoundedRectangle(cornerRadius: 12)
                .stroke(GWTheme.line, lineWidth: 1)
        )
        .clipShape(RoundedRectangle(cornerRadius: 12))
    }
}
