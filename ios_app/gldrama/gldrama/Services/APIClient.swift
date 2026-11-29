import Foundation

enum APIClientError: LocalizedError {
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
final class APIClient {
    static let shared = APIClient()

    /// 模拟器用 127.0.0.1；真机请在设置页改成电脑局域网 IP
    var baseURL: String {
        get {
            let v = UserDefaults.standard.string(forKey: "gldrama.api_base")?.trimmingCharacters(in: .whitespacesAndNewlines)
            if let v, !v.isEmpty { return v.trimmingCharacters(in: CharacterSet(charactersIn: "/")) }
            return "http://127.0.0.1:8883"
        }
        set { UserDefaults.standard.set(newValue, forKey: "gldrama.api_base") }
    }

    var deviceID: String {
        get { UserDefaults.standard.string(forKey: "gldrama.device_id") ?? "" }
        set { UserDefaults.standard.set(newValue, forKey: "gldrama.device_id") }
    }

    var token: String {
        get { UserDefaults.standard.string(forKey: "gldrama.token") ?? "" }
        set {
            if newValue.isEmpty { UserDefaults.standard.removeObject(forKey: "gldrama.token") }
            else { UserDefaults.standard.set(newValue, forKey: "gldrama.token") }
        }
    }

    var isLoggedIn: Bool { !token.isEmpty }

    private init() {}

    func ensureDevice() async throws {
        if !deviceID.isEmpty { return }
        let fp = "ios-\(UUID().uuidString)"
        let body: [String: String] = [
            "platform": "ios",
            "app_ver": "1.0.0",
            "fingerprint": fp,
        ]
        let resp: DeviceRegisterResponse = try await post("/gldrama/device/register", body: body)
        guard resp.error_code == 0, let id = resp.device_id, !id.isEmpty else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "设备注册失败")
        }
        deviceID = id
    }

    func catalogList() async throws -> [CatalogItem] {
        let resp: CatalogListResponse = try await get("/gldrama/catalog/list")
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "列表失败")
        }
        return (resp.items ?? []).sorted { ($0.heat ?? 0) > ($1.heat ?? 0) }
    }

    func catalogDetail(type: String, id: String) async throws -> CatalogItem {
        let path = "/gldrama/catalog/detail?type=\(type.urlQueryEncoded)&id=\(id.urlQueryEncoded)"
        let resp: CatalogDetailResponse = try await get(path)
        guard resp.error_code == 0, let item = resp.item else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "详情失败")
        }
        return item
    }

    func register(username: String, password: String, nickname: String) async throws {
        let body = ["username": username, "password": password, "nickname": nickname]
        let resp: AuthRegisterResponse = try await post("/gldrama/auth/register", body: body)
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "注册失败")
        }
    }

    func login(username: String, password: String) async throws {
        let body = ["username": username, "password": password]
        let resp: AuthLoginResponse = try await post("/gldrama/auth/login", body: body)
        guard resp.error_code == 0, let t = resp.token, !t.isEmpty else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "登录失败")
        }
        token = t
    }

    func logout() async {
        _ = try? await postEmpty("/gldrama/auth/logout")
        token = ""
    }

    func me() async throws -> MeResponse {
        let resp: MeResponse = try await get("/gldrama/me")
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "加载失败")
        }
        return resp
    }

    func playTicket(type: String, contentID: String, unitID: String) async throws -> TicketResponse {
        let body: [String: String] = [
            "type": type,
            "content_id": contentID,
            "unit_id": unitID,
        ]
        return try await post("/gldrama/play/ticket", body: body)
    }

    func unlockCoin(type: String, contentID: String, unitID: String) async throws -> Int {
        let body: [String: String] = [
            "content_type": type,
            "content_id": contentID,
            "unit_id": unitID,
        ]
        let resp: UnlockResponse = try await post("/gldrama/unlock/coin", body: body)
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "解锁失败")
        }
        return resp.balance ?? 0
    }

    func historyList() async throws -> [HistoryItem] {
        let resp: HistoryListResponse = try await get("/gldrama/history/list")
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "历史失败")
        }
        return resp.items ?? []
    }

    func rewardAdUnlock(type: String, contentID: String, unitID: String) async throws -> Int {
        let body = ["content_type": type, "content_id": contentID, "unit_id": unitID]
        let resp: RewardAck = try await post("/gldrama/reward/ad/unlock", body: body)
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "今日次数已用完")
        }
        return resp.left ?? 0
    }

    func rewardShare() async throws -> Int {
        let resp: RewardAck = try await post("/gldrama/reward/share", body: [String: String]())
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "今日已分享")
        }
        return resp.reward ?? 0
    }

    func rewardPush() async throws -> Int {
        let resp: RewardAck = try await post("/gldrama/reward/push", body: [String: String]())
        guard resp.error_code == 0 else {
            throw APIClientError.api(resp.error_code, resp.error_msg ?? "已领取")
        }
        return resp.reward ?? 0
    }

    func historyUpsert(type: String, contentID: String, unitID: String, title: String, progress: Int) async {
        let body: [String: Any] = [
            "content_type": type,
            "content_id": contentID,
            "unit_id": unitID,
            "title": title,
            "progress": progress,
        ]
        _ = try? await postJSON("/gldrama/history/upsert", jsonObject: body) as APIErrorBody
    }

    // MARK: - HTTP

    private func get<T: Decodable>(_ path: String) async throws -> T {
        try await request(path, method: "GET", bodyData: nil)
    }

    private func post<T: Decodable, B: Encodable>(_ path: String, body: B) async throws -> T {
        let data = try JSONEncoder().encode(body)
        return try await request(path, method: "POST", bodyData: data)
    }

    private func postEmpty(_ path: String) async throws {
        let _: APIErrorBody = try await request(path, method: "POST", bodyData: Data("{}".utf8))
    }

    private func postJSON<T: Decodable>(_ path: String, jsonObject: [String: Any]) async throws -> T {
        let data = try JSONSerialization.data(withJSONObject: jsonObject)
        return try await request(path, method: "POST", bodyData: data)
    }

    private func request<T: Decodable>(_ path: String, method: String, bodyData: Data?) async throws -> T {
        guard let url = URL(string: baseURL + path) else { throw APIClientError.badURL }
        var req = URLRequest(url: url)
        req.httpMethod = method
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        if !deviceID.isEmpty {
            req.setValue(deviceID, forHTTPHeaderField: "X-Device-Id")
        }
        if !token.isEmpty {
            req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        req.httpBody = bodyData
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, !(200...299).contains(http.statusCode) {
            throw APIClientError.http(http.statusCode)
        }
        do {
            return try JSONDecoder().decode(T.self, from: data)
        } catch {
            throw APIClientError.decode
        }
    }
}

private extension String {
    var urlQueryEncoded: String {
        addingPercentEncoding(withAllowedCharacters: .urlQueryAllowed) ?? self
    }
}
