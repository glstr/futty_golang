import SwiftUI

enum BabyTheme {
    static let bg = Color(red: 1.0, green: 0.984, blue: 0.969) // #FFFBF7
    static let ink = Color(red: 0.353, green: 0.294, blue: 0.263) // #5A4B43
    static let muted = Color(red: 0.663, green: 0.592, blue: 0.545) // #A9978B
    static let card = Color.white
    static let border = Color(red: 0.949, green: 0.902, blue: 0.835) // #F2E6D5
    static let accent = Color(red: 0.655, green: 0.878, blue: 0.769) // #A7E0C4
}

struct BabyCard<Content: View>: View {
    @ViewBuilder var content: Content
    var body: some View {
        content
            .padding(16)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(BabyTheme.card)
            .overlay(RoundedRectangle(cornerRadius: 16).stroke(BabyTheme.border, lineWidth: 2))
            .clipShape(RoundedRectangle(cornerRadius: 16))
    }
}

struct PrimaryButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.system(size: 16, weight: .semibold))
            .foregroundStyle(.white)
            .frame(maxWidth: .infinity)
            .padding(.vertical, 12)
            .background(BabyTheme.accent.opacity(configuration.isPressed ? 0.7 : 1))
            .clipShape(Capsule())
    }
}

extension DateFormatter {
    static let ymd: DateFormatter = {
        let f = DateFormatter()
        f.calendar = Calendar(identifier: .gregorian)
        f.locale = Locale(identifier: "en_US_POSIX")
        f.dateFormat = "yyyy-MM-dd"
        return f
    }()
}

func ageText(days: Int?) -> String {
    guard let days, days >= 0 else { return "" }
    if days < 30 { return "\(days) 天" }
    let months = days / 30
    let rem = days % 30
    if months < 24 { return rem == 0 ? "\(months) 个月" : "\(months) 个月 \(rem) 天" }
    let years = months / 12
    let m = months % 12
    return m == 0 ? "\(years) 岁" : "\(years) 岁 \(m) 个月"
}

func genderLabel(_ g: Int) -> String {
    switch g {
    case 1: return "男宝"
    case 2: return "女宝"
    default: return "保密"
    }
}

func roleLabel(_ role: Int) -> String {
    switch role {
    case 1: return "主人"
    case 2: return "可写"
    case 3: return "只读"
    default: return "成员"
    }
}
