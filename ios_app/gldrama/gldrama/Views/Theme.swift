import SwiftUI

enum GWCopy {
    static let langKey = "glstr.lang"

    static var isEN: Bool {
        UserDefaults.standard.string(forKey: langKey) == "en"
    }

    static func text(_ zh: String, _ en: String) -> String {
        isEN ? en : zh
    }
}

enum GWTheme {
    static let bg0 = Color(red: 0.06, green: 0.08, blue: 0.10)
    static let bg1 = Color(red: 0.10, green: 0.13, blue: 0.18)
    static let text = Color(red: 0.95, green: 0.94, blue: 0.91)
    static let muted = Color(red: 0.60, green: 0.64, blue: 0.68)
    static let accent = Color(red: 0.91, green: 0.65, blue: 0.29)
    static let line = Color.white.opacity(0.12)
}
