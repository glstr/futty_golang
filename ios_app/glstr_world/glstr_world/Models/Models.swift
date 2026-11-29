import Foundation

struct APIErrorBody: Decodable {
    let error_code: Int
    let error_msg: String?
}

struct CatalogListResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let items: [CatalogItem]?
}

struct CatalogDetailResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let item: CatalogItem?
}

struct DeviceRegisterResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let device_id: String?
}

struct AuthLoginResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let token: String?
    let user_id: UInt64?
    let username: String?
}

struct AuthRegisterResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let user_id: UInt64?
    let username: String?
}

struct MeResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let user_id: UInt64?
    let username: String?
    let nickname: String?
    let coins: Int?
    let vip: Bool?
    let vip_expire_at: Int64?
    let device_id: String?
}

struct TicketResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let allowed: Bool?
    let play_url: String?
    let reason: String?
    let coin_price: Int?
    let access: String?
}

struct UnlockResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let balance: Int?
}

struct CatalogItem: Identifiable, Hashable, Decodable {
    let id: String
    let type: String
    let genre: String?
    let heat: Int?
    let title: String
    let cover_url: String
    let summary: String
    let duration_sec: Int?
    let play_url: String?
    let chapter_count: Int?
    let chapters: [Chapter]?
    let page_count: Int?
    let pages: [ComicPage]?
    let episodes: [Episode]?
    let episode_count: Int?
    let free_count: Int?
    let tags: [String]?
    let released_at: String?

    var genreLabel: String {
        switch genre {
        case "short_drama": return "短剧 · \(episode_count ?? 0) 集"
        case "short": return "短篇"
        case "long": return "长篇 · \(chapter_count ?? 0) 章"
        case "series": return "多集漫画 · \(episode_count ?? 0) 集"
        default: return type
        }
    }
}

struct Chapter: Identifiable, Hashable, Decodable {
    let id: String
    let title: String
    let content: String?
    let access: String?
    let coin_price: Int?
}

struct ComicPage: Identifiable, Hashable, Decodable {
    let id: String
    let title: String
    let image_url: String
    let access: String?
    let coin_price: Int?
}

struct HistoryItem: Decodable, Identifiable {
    var id: String { "\(content_type):\(content_id):\(unit_id)" }
    let content_type: String
    let content_id: String
    let unit_id: String
    let title: String
    let progress: Int?
    let updated_at: Int64?
}

struct HistoryListResponse: Decodable {
    let error_code: Int
    let error_msg: String?
    let items: [HistoryItem]?
}

struct RewardAck: Decodable {
    let error_code: Int
    let error_msg: String?
    let balance: Int?
    let reward: Int?
    let left: Int?
}

struct Episode: Identifiable, Hashable, Decodable {
    let id: String
    let title: String
    let play_url: String?
    let access: String?
    let coin_price: Int?
    let duration_sec: Int?
    let pages: [ComicPage]?
}
