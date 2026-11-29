import Foundation
import CryptoKit

enum SnowAPIError: LocalizedError {
    case badURL
    case http(Int)
    case api(Int, String)
    case decode

    var errorDescription: String? {
        switch self {
        case .badURL: return "接口地址无效"
        case .http(let c): return "HTTP \(c)"
        case .api(_, let msg): return msg
        case .decode: return "数据解析失败"
        }
    }
}

@MainActor
final class SnowAPIClient {
    static let shared = SnowAPIClient()

    var baseURL: String {
        get {
            let v = UserDefaults.standard.string(forKey: "snow.api_base")?.trimmingCharacters(in: .whitespacesAndNewlines)
            if let v, !v.isEmpty { return v.trimmingCharacters(in: CharacterSet(charactersIn: "/")) }
            return "http://127.0.0.1:8882"
        }
        set { UserDefaults.standard.set(newValue, forKey: "snow.api_base") }
    }

    var token: String {
        get { UserDefaults.standard.string(forKey: "snow.token") ?? "" }
        set {
            if newValue.isEmpty { UserDefaults.standard.removeObject(forKey: "snow.token") }
            else { UserDefaults.standard.set(newValue, forKey: "snow.token") }
        }
    }

    var isLoggedIn: Bool { !token.isEmpty }

    private init() {}

    // MARK: - Account / Journal

    func register(username: String, identity: Int, password: String) async throws {
        let body: [String: Any] = ["username": username, "identity": identity, "password": password]
        let resp: AccountAuthResp = try await postJSON("/snow/account/register", json: body)
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "注册失败") }
    }

    func login(username: String, password: String) async throws {
        let body: [String: Any] = ["username": username, "password": password]
        let resp: AccountAuthResp = try await postJSON("/snow/account/login", json: body)
        guard resp.error_code == 0, let t = resp.token, !t.isEmpty else {
            throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "登录失败")
        }
        token = t
    }

    func logout() async {
        _ = try? await postJSON("/snow/account/logout", json: [:]) as APIErrorBody
        token = ""
    }

    func me() async throws -> AccountMeResp {
        let resp: AccountMeResp = try await get("/snow/account/me")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "加载失败") }
        return resp
    }

    func createJournal(name: String, maxBabyCount: Int, openingText: String) async throws {
        let body: [String: Any] = [
            "name": name,
            "max_baby_count": maxBabyCount,
            "opening_text": openingText,
        ]
        let resp: JournalCreateResp = try await postJSON("/snow/journal/create", json: body)
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "创建手账失败") }
    }

    // MARK: - Baby

    func babyList(ownerUserID: UInt64) async throws -> [BabyProfile] {
        let resp: BabyListResp = try await get("/snow/baby/list?owner_user_id=\(ownerUserID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "宝宝列表失败") }
        return resp.list ?? []
    }

    func babyCreate(ownerUserID: UInt64, name: String, nickname: String, gender: Int, birthDate: String) async throws -> UInt64 {
        let body: [String: Any] = [
            "owner_user_id": ownerUserID,
            "name": name,
            "nickname": nickname,
            "gender": gender,
            "birth_date": birthDate,
        ]
        let resp: BabyCreateResp = try await postJSON("/snow/baby/create", json: body)
        guard resp.error_code == 0, let id = resp.baby_id else {
            throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "创建宝宝失败")
        }
        return id
    }

    func babyUpdate(id: UInt64, ownerUserID: UInt64, name: String, nickname: String, gender: Int, birthDate: String, birthTime: String, birthPlace: String) async throws {
        let body: [String: Any] = [
            "id": id,
            "owner_user_id": ownerUserID,
            "name": name,
            "nickname": nickname,
            "gender": gender,
            "birth_date": birthDate,
            "birth_time": birthTime,
            "birth_place": birthPlace,
        ]
        let resp: OKResp = try await postJSON("/snow/baby/update", json: body)
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "更新失败") }
    }

    func babyDelete(id: UInt64, ownerUserID: UInt64) async throws {
        let resp: OKResp = try await postJSON("/snow/baby/delete", json: ["id": id, "owner_user_id": ownerUserID])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "删除失败") }
    }

    // MARK: - Record

    func recordList(babyID: UInt64, ownerUserID: UInt64, page: Int = 1, size: Int = 20, keyword: String? = nil) async throws -> RecordListResp {
        var q = "baby_id=\(babyID)&owner_user_id=\(ownerUserID)&page=\(page)&size=\(size)"
        if let keyword, !keyword.isEmpty {
            q += "&keyword=\(keyword.urlQueryEncoded)"
        }
        let resp: RecordListResp = try await get("/snow/record/list?\(q)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "时间轴失败") }
        return resp
    }

    func recordCreate(babyID: UInt64, publisherUserID: UInt64, type: Int, content: String, title: String, mood: String, weather: String, location: String, tags: [String], media: [[String: Any]]) async throws {
        var body: [String: Any] = [
            "baby_id": babyID,
            "publisher_user_id": publisherUserID,
            "type": type,
            "content": content,
            "title": title,
            "mood": mood,
            "weather": weather,
            "location": location,
            "tags": tags,
        ]
        if !media.isEmpty { body["media"] = media }
        let resp: RecordCreateResp = try await postJSON("/snow/record/create", json: body)
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "发布失败") }
    }

    func recordDelete(id: UInt64, ownerUserID: UInt64) async throws {
        let resp: OKResp = try await postJSON("/snow/record/delete", json: ["id": id, "owner_user_id": ownerUserID])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "删除失败") }
    }

    // MARK: - Family

    func familyMembers() async throws -> FamilyMembersResp {
        let resp: FamilyMembersResp = try await get("/snow/family/members")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "家人列表失败") }
        return resp
    }

    func familyInvite(role: Int) async throws -> FamilyInviteResp {
        let resp: FamilyInviteResp = try await postJSON("/snow/family/invite", json: ["role": role])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "邀请失败") }
        return resp
    }

    func familyJoin(token: String, verifyCode: String) async throws {
        let resp: OKResp = try await postJSON("/snow/family/join", json: ["token": token, "verify_code": verifyCode])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "加入失败") }
    }

    func familyUpdateMember(userID: UInt64, action: String, role: Int? = nil) async throws {
        var body: [String: Any] = ["user_id": userID, "action": action]
        if let role { body["role"] = role }
        let resp: OKResp = try await postJSON("/snow/family/update_member", json: body)
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "更新成员失败") }
    }

    // MARK: - Milestone / Growth

    func milestoneList(babyID: UInt64) async throws -> [MilestoneStage] {
        let resp: MilestoneListResp = try await get("/snow/milestone/list?baby_id=\(babyID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "里程碑失败") }
        return resp.stages ?? []
    }

    func milestoneMark(babyID: UInt64, milestoneID: UInt64) async throws {
        let resp: OKResp = try await postJSON("/snow/milestone/mark", json: ["baby_id": babyID, "milestone_id": milestoneID])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "标记失败") }
    }

    func growthAdd(babyID: UInt64, date: String, height: Double?, weight: Double?, head: Double?) async throws {
        var body: [String: Any] = ["baby_id": babyID, "record_date": date, "source": 1]
        if let height { body["height_cm"] = height }
        if let weight { body["weight_kg"] = weight }
        if let head { body["head_circumference_cm"] = head }
        let resp: OKResp = try await postJSON("/snow/growth/add", json: body)
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "录入失败") }
    }

    func growthCurve(babyID: UInt64, metric: String, ageRange: String) async throws -> GrowthCurveResp {
        let resp: GrowthCurveResp = try await get("/snow/growth/curve?baby_id=\(babyID)&metric=\(metric.urlQueryEncoded)&age_range=\(ageRange.urlQueryEncoded)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "曲线失败") }
        return resp
    }

    // MARK: - Gift

    func countdown(babyID: UInt64) async throws -> [CountdownItem] {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let items: [CountdownItem]? }
        let resp: R = try await get("/snow/gift/countdown?baby_id=\(babyID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "纪念日失败") }
        return resp.items ?? []
    }

    func saveGreeting(babyID: UInt64, code: String, message: String) async throws {
        let resp: OKResp = try await postJSON("/snow/gift/countdown/note", json: ["baby_id": babyID, "code": code, "message": message])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "保存寄语失败") }
    }

    func addCare(babyID: UInt64, kind: String, subtype: String, note: String) async throws {
        let now = UInt64(Date().timeIntervalSince1970 * 1000)
        let resp: OKResp = try await postJSON("/snow/gift/care/add", json: [
            "baby_id": babyID, "kind": kind, "subtype": subtype, "started_at": now, "note": note,
        ])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "添加失败") }
    }

    func listCare(babyID: UInt64, day: String) async throws -> [CareItem] {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let items: [CareItem]? }
        let resp: R = try await get("/snow/gift/care/list?baby_id=\(babyID)&day=\(day.urlQueryEncoded)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "照护列表失败") }
        return resp.items ?? []
    }

    func careReport(babyID: UInt64, day: String) async throws -> String {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let markdown: String? }
        let resp: R = try await get("/snow/gift/care/report?baby_id=\(babyID)&day=\(day.urlQueryEncoded)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "报告失败") }
        return resp.markdown ?? ""
    }

    func listCapsules(babyID: UInt64) async throws -> [CapsuleItem] {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let items: [CapsuleItem]? }
        let resp: R = try await get("/snow/gift/capsule/list?baby_id=\(babyID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "胶囊列表失败") }
        return resp.items ?? []
    }

    func saveCapsule(babyID: UInt64, title: String, body: String, unlockAt: String) async throws {
        let resp: OKResp = try await postJSON("/snow/gift/capsule/save", json: [
            "baby_id": babyID, "title": title, "body": body, "unlock_at": unlockAt,
        ])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "保存胶囊失败") }
    }

    func album(babyID: UInt64) async throws -> (groups: [AlbumGroup], weekly: [AlbumMedia]) {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let groups: [AlbumGroup]?; let weekly: [AlbumMedia]? }
        let resp: R = try await get("/snow/gift/album?baby_id=\(babyID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "相册失败") }
        return (resp.groups ?? [], resp.weekly ?? [])
    }

    func listComments(recordID: UInt64) async throws -> (likes: Int, liked: Bool, comments: [CommentItem]) {
        struct R: Decodable {
            let error_code: Int; let error_msg: String?
            let likes: Int?; let liked: Bool?; let comments: [CommentItem]?
        }
        let resp: R = try await get("/snow/gift/comment/list?record_id=\(recordID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "评论失败") }
        return (resp.likes ?? 0, resp.liked ?? false, resp.comments ?? [])
    }

    func addComment(recordID: UInt64, content: String) async throws {
        let resp: OKResp = try await postJSON("/snow/gift/comment", json: ["record_id": recordID, "content": content])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "评论失败") }
    }

    func like(recordID: UInt64) async throws -> (liked: Bool, likes: Int) {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let liked: Bool?; let likes: Int? }
        let resp: R = try await postJSON("/snow/gift/like", json: ["record_id": recordID])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "点赞失败") }
        return (resp.liked ?? false, resp.likes ?? 0)
    }

    func printbook(babyID: UInt64, start: String, end: String) async throws -> [(title: String, content: String, publishAt: UInt64)] {
        struct Rec: Decodable { let title: String?; let content: String?; let publish_at: UInt64? }
        struct R: Decodable { let error_code: Int; let error_msg: String?; let records: [Rec]? }
        let resp: R = try await get("/snow/gift/printbook?baby_id=\(babyID)&start=\(start.urlQueryEncoded)&end=\(end.urlQueryEncoded)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "纪念册失败") }
        return (resp.records ?? []).map { ($0.title ?? "", $0.content ?? "", $0.publish_at ?? 0) }
    }

    // MARK: - Backup / Explore

    func backupStart(babyID: UInt64) async throws -> UInt64 {
        let resp: BackupStartResp = try await postJSON("/snow/backup/export", json: ["baby_id": babyID, "with_media": true])
        guard resp.error_code == 0, let id = resp.task_id else {
            throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "备份失败")
        }
        return id
    }

    func backupStatus(taskID: UInt64) async throws -> BackupStatusResp {
        let resp: BackupStatusResp = try await get("/snow/backup/status?task_id=\(taskID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "备份状态失败") }
        return resp
    }

    func weekly(babyID: UInt64) async throws -> WeeklyResp {
        let resp: WeeklyResp = try await get("/snow/weekly?baby_id=\(babyID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "周记失败") }
        return resp
    }

    func generateWeekly(babyID: UInt64) async throws -> WeeklyResp {
        let resp: WeeklyResp = try await postJSON("/snow/weekly/generate", json: ["baby_id": babyID])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "生成周记失败") }
        return resp
    }

    func saveWeekly(babyID: UInt64, week: String, body: String) async throws {
        let resp: OKResp = try await postJSON("/snow/weekly/save", json: ["baby_id": babyID, "week_start": week, "body": body])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "保存周记失败") }
    }

    func tree(babyID: UInt64) async throws -> [TreeNode] {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let nodes: [TreeNode]? }
        let resp: R = try await get("/snow/family/tree?baby_id=\(babyID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "家族树失败") }
        return resp.nodes ?? []
    }

    func addTree(babyID: UInt64, name: String, relation: String, backText: String, parentID: UInt64 = 0) async throws {
        var body: [String: Any] = ["baby_id": babyID, "name": name, "relation": relation, "back_text": backText]
        if parentID > 0 { body["parent_id"] = parentID }
        let resp: OKResp = try await postJSON("/snow/family/tree", json: body)
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "添加节点失败") }
    }

    func physicalList(babyID: UInt64) async throws -> [PhysicalItem] {
        struct R: Decodable { let error_code: Int; let error_msg: String?; let items: [PhysicalItem]? }
        let resp: R = try await get("/snow/physical/list?baby_id=\(babyID)")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "实体物失败") }
        return resp.items ?? []
    }

    func addPhysical(babyID: UInt64, kind: String, title: String, note: String, storageKey: String) async throws {
        let resp: OKResp = try await postJSON("/snow/physical/add", json: [
            "baby_id": babyID, "kind": kind, "title": title, "note": note, "storage_key": storageKey,
        ])
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "添加实体物失败") }
    }

    // MARK: - Media

    func mediaURL(_ storageKey: String) -> URL? {
        guard let idx = storageKey.firstIndex(of: "/") else { return nil }
        let container = String(storageKey[..<idx])
        let key = String(storageKey[storageKey.index(after: idx)...])
        return URL(string: "\(baseURL)/snow/file/download?container=\(container.urlQueryEncoded)&key=\(key.urlQueryEncoded)")
    }

    func uploadImage(data: Data, filename: String = "photo.jpg") async throws -> (storageKey: String, sha256: String, size: Int) {
        let digest = SHA256.hash(data: data)
        let sha = digest.map { String(format: "%02x", $0) }.joined()
        let key = "records/\(sha.prefix(16))_\(filename)"
        let resp = try await uploadMultipart(container: "baby-growth", key: key, fileData: data, filename: filename, mime: "image/jpeg")
        guard resp.error_code == 0 else { throw SnowAPIError.api(resp.error_code, resp.error_msg ?? "上传失败") }
        let storageKey = "baby-growth/\(resp.key ?? key)"
        return (storageKey, resp.sha256 ?? sha, resp.size_bytes ?? data.count)
    }

    // MARK: - HTTP

    private func get<T: Decodable>(_ path: String) async throws -> T {
        try await request(path, method: "GET", bodyData: nil)
    }

    private func postJSON<T: Decodable>(_ path: String, json: [String: Any]) async throws -> T {
        let data = try JSONSerialization.data(withJSONObject: json)
        return try await request(path, method: "POST", bodyData: data)
    }

    private func request<T: Decodable>(_ path: String, method: String, bodyData: Data?) async throws -> T {
        guard let url = URL(string: baseURL + path) else { throw SnowAPIError.badURL }
        var req = URLRequest(url: url)
        req.httpMethod = method
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        if !token.isEmpty {
            req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        req.httpBody = bodyData
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, !(200...299).contains(http.statusCode) {
            throw SnowAPIError.http(http.statusCode)
        }
        do {
            return try JSONDecoder().decode(T.self, from: data)
        } catch {
            throw SnowAPIError.decode
        }
    }

    private func uploadMultipart(container: String, key: String, fileData: Data, filename: String, mime: String) async throws -> UploadResp {
        guard let url = URL(string: baseURL + "/snow/seaweedfs/upload") else { throw SnowAPIError.badURL }
        let boundary = "Boundary-\(UUID().uuidString)"
        var req = URLRequest(url: url)
        req.httpMethod = "POST"
        req.setValue("multipart/form-data; boundary=\(boundary)", forHTTPHeaderField: "Content-Type")
        if !token.isEmpty {
            req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        var body = Data()
        func appendField(_ name: String, _ value: String) {
            body.append("--\(boundary)\r\n".data(using: .utf8)!)
            body.append("Content-Disposition: form-data; name=\"\(name)\"\r\n\r\n".data(using: .utf8)!)
            body.append("\(value)\r\n".data(using: .utf8)!)
        }
        appendField("container", container)
        appendField("key", key)
        body.append("--\(boundary)\r\n".data(using: .utf8)!)
        body.append("Content-Disposition: form-data; name=\"file\"; filename=\"\(filename)\"\r\n".data(using: .utf8)!)
        body.append("Content-Type: \(mime)\r\n\r\n".data(using: .utf8)!)
        body.append(fileData)
        body.append("\r\n--\(boundary)--\r\n".data(using: .utf8)!)
        req.httpBody = body
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, !(200...299).contains(http.statusCode) {
            throw SnowAPIError.http(http.statusCode)
        }
        return try JSONDecoder().decode(UploadResp.self, from: data)
    }
}

private extension String {
    var urlQueryEncoded: String {
        addingPercentEncoding(withAllowedCharacters: .urlQueryAllowed) ?? self
    }
}
