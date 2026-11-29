import Foundation

struct APIErrorBody: Decodable {
    let error_code: Int
    let error_msg: String?
}

struct AccountAuthResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let user_id: UInt64?
    let username: String?
    let identity: Int?
    let token: String?
    let expire_at: UInt64?
}

struct AccountMeResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let user_id: UInt64?
    let username: String?
    let identity: Int?
    let owned_baby_id: UInt64?
    let joined_baby_ids: [UInt64]?
    let journal_id: UInt64?
    let name: String?
    let max_baby_count: Int?
    let opening_text: String?
    let baby_count: Int?
    let joined_journal_ids: [UInt64]?
    let role: Int?
}

struct JournalCreateResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let journal_id: UInt64?
    let name: String?
    let max_baby_count: Int?
    let opening_text: String?
}

struct BabyProfile: Decodable, Identifiable, Hashable {
    let id: UInt64
    let owner_user_id: UInt64
    let name: String
    let nickname: String?
    let gender: Int
    let birth_date: String
    let birth_time: String?
    let avatar_media_id: UInt64?
    let zodiac_sign: String?
    let constellation: String?
    let birth_weight_g: Int?
    let birth_height_cm: Double?
    let birth_place: String?
    let age_days: Int?
    let status: Int?
}

struct BabyListResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let list: [BabyProfile]?
}

struct BabyCreateResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let baby_id: UInt64?
    let success: Bool?
}

struct OKResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let success: Bool?
}

struct RecordPublisher: Decodable {
    let user_id: UInt64
    let username: String
    let identity: Int
    let identity_label: String
}

struct RecordEntry: Decodable, Identifiable {
    let id: UInt64
    let baby_id: UInt64
    let publisher_user_id: UInt64
    let type: Int
    let title: String?
    let content: String?
    let publish_at: UInt64?
    let location: String?
    let mood: String?
    let weather: String?
    let tags: [String]?
    let publisher: RecordPublisher?
}

struct RecordMedia: Decodable, Identifiable {
    let id: UInt64?
    let record_id: UInt64?
    let media_type: Int
    let storage_key: String
    let sha256: String?
    let size_bytes: Int?
    let width_px: Int?
    let height_px: Int?
    let mime: String?
}

struct RecordListResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let list: [RecordEntry]?
    let total: Int?
    let media: [String: [RecordMedia]]?
}

struct RecordCreateResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let record_id: UInt64?
}

struct FamilyMember: Decodable, Identifiable {
    var id: UInt64 { user_id }
    let user_id: UInt64
    let nickname: String
    let role: Int
    let joined_at: UInt64
}

struct FamilyMembersResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let journal_id: UInt64?
    let role: Int?
    let list: [FamilyMember]?
}

struct FamilyInviteResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let invite_url: String?
    let token: String?
    let verify_code: String?
    let expire_at: UInt64?
    let journal_id: UInt64?
}

struct MilestoneItem: Decodable, Identifiable {
    let id: UInt64
    let code: String
    let title: String
    let icon: String
    let achieved: Bool
    let achieved_at: UInt64?
}

struct MilestoneStage: Decodable, Identifiable {
    var id: String { stage }
    let stage: String
    let label: String
    let items: [MilestoneItem]
}

struct MilestoneListResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let stages: [MilestoneStage]?
}

struct GrowthPoint: Decodable, Identifiable {
    var id: String { "\(date)-\(value)" }
    let date: String
    let month: Double
    let value: Double
    let bmi: Double?
    let source: Int
    let percentile: Double?
}

struct CurveLine: Decodable {
    let month: Double
    let value: Double
}

struct GrowthCurveResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let unit: String?
    let points: [GrowthPoint]?
    let p3: [CurveLine]?
    let p50: [CurveLine]?
    let p97: [CurveLine]?
    let disclaimer: String?
}

struct CountdownItem: Decodable, Identifiable {
    var id: String { code }
    let code: String
    let label: String
    let date: String
    let days_left: Int
    let passed: Bool
    let remind: Bool
    let message: String
}

struct CareItem: Decodable, Identifiable {
    let id: UInt64
    let kind: String
    let subtype: String
    let started_at: UInt64
    let ended_at: UInt64
    let minutes: Int
    let note: String
}

struct CapsuleItem: Decodable, Identifiable {
    let id: UInt64
    let title: String
    let body: String?
    let media_key: String?
    let unlock_at: String
    let locked: Bool
    let mine: Bool
}

struct AlbumMedia: Decodable, Identifiable {
    let id: UInt64
    let storage_key: String
    let size_bytes: Int?
    let width_px: Int?
    let height_px: Int?
}

struct AlbumGroup: Decodable {
    let count: Int
    let keep: AlbumMedia
}

struct CommentItem: Decodable, Identifiable {
    let id: UInt64
    let user_id: UInt64
    let username: String
    let content: String
    let created_at: UInt64
    let mine: Bool
}

struct TreeNode: Decodable, Identifiable {
    let id: UInt64
    let parent_id: UInt64
    let name: String
    let relation: String
    let photo_key: String
    let back_text: String
}

struct PhysicalItem: Decodable, Identifiable {
    let id: UInt64
    let kind: String
    let title: String
    let note: String
    let storage_key: String
    let sha256: String
}

struct BackupStartResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let task_id: UInt64?
    let status: String?
}

struct BackupStatusResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let status: String?
    let progress_pct: Int?
    let sha256: String?
    let fail_reason: String?
}

struct WeeklyResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let week_start: String?
    let body: String?
    let source: String?
}

struct UploadResp: Decodable {
    let error_code: Int
    let error_msg: String?
    let key: String?
    let container: String?
    let sha256: String?
    let size_bytes: Int?
}

enum IdentityOption: Int, CaseIterable, Identifiable {
    case dad = 1, mom = 2, grandpa = 3, grandma = 4, maternalGrandma = 5, maternalGrandpa = 6, pet = 7
    var id: Int { rawValue }
    var label: String {
        switch self {
        case .dad: return "爸爸"
        case .mom: return "妈妈"
        case .grandpa: return "爷爷"
        case .grandma: return "奶奶"
        case .maternalGrandma: return "姥姥"
        case .maternalGrandpa: return "姥爷"
        case .pet: return "宠物"
        }
    }
}

enum BabyFeature: String, CaseIterable, Identifiable {
    case timeline, care, gallery, milestone, growth, weekly
    case capsule, printbook, tree, physical, family, backup, privacy, invite

    var id: String { rawValue }

    var title: String {
        switch self {
        case .timeline: return "时间轴"
        case .care: return "照护速记"
        case .gallery: return "智能相册"
        case .milestone: return "里程碑"
        case .growth: return "成长曲线"
        case .weekly: return "周记"
        case .capsule: return "时光胶囊"
        case .printbook: return "纪念册"
        case .tree: return "家族树"
        case .physical: return "实体物"
        case .family: return "家人协同"
        case .backup: return "备份"
        case .privacy: return "加密说明"
        case .invite: return "加入邀请"
        }
    }

    var systemImage: String {
        switch self {
        case .timeline: return "clock"
        case .care: return "heart.text.square"
        case .gallery: return "photo.on.rectangle"
        case .milestone: return "medal"
        case .growth: return "chart.line.uptrend.xyaxis"
        case .weekly: return "text.book.closed"
        case .capsule: return "lock.rectangle"
        case .printbook: return "book"
        case .tree: return "person.3"
        case .physical: return "archivebox"
        case .family: return "person.2"
        case .backup: return "externaldrive"
        case .privacy: return "hand.raised"
        case .invite: return "envelope.open"
        }
    }

    var group: String {
        switch self {
        case .timeline, .care, .gallery: return "日常"
        case .milestone, .growth, .weekly: return "成长"
        case .capsule, .printbook, .tree, .physical: return "纪念"
        case .family, .backup, .privacy, .invite: return "手账"
        }
    }
}
