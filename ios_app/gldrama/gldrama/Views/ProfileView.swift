import SwiftUI

struct ProfileView: View {
    @State private var me: MeResponse?
    @State private var loading = false
    @State private var errorText = ""
    @State private var showLogin = false
    @AppStorage(GWCopy.langKey) private var lang = "zh"
    @State private var apiBaseDraft = ""
    @State private var note = ""

    private var loggedIn: Bool { APIClient.shared.isLoggedIn }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                Text("Profile")
                    .font(.system(size: 28, weight: .bold, design: .serif))
                    .foregroundStyle(GWTheme.text)

                if loading {
                    ProgressView("加载中…")
                } else if !loggedIn {
                    guestCard
                } else if let me {
                    loggedInCard(me)
                }

                if !errorText.isEmpty {
                    Text(errorText).foregroundStyle(.red)
                }

                VStack(alignment: .leading, spacing: 8) {
                    Text("API 地址")
                        .font(.subheadline)
                        .foregroundStyle(GWTheme.muted)
                    TextField("http://127.0.0.1:8883", text: $apiBaseDraft)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                        .padding(12)
                        .background(GWTheme.bg1)
                        .clipShape(RoundedRectangle(cornerRadius: 10))
                        .foregroundStyle(GWTheme.text)
                    Button("保存") {
                        APIClient.shared.baseURL = apiBaseDraft
                    }
                    .buttonStyle(GWPrimaryButtonStyle())
                    Text("模拟器用 127.0.0.1；真机改为电脑局域网 IP")
                        .font(.caption)
                        .foregroundStyle(GWTheme.muted)
                }
            }
            .padding(16)
        }
        .background(GWTheme.bg0.ignoresSafeArea())
        .navigationBarHidden(true)
        .sheet(isPresented: $showLogin) {
            AccountView {
                showLogin = false
                Task { await refresh() }
            }
        }
        .onAppear {
            if apiBaseDraft.isEmpty { apiBaseDraft = APIClient.shared.baseURL }
        }
        .task { await refresh() }
    }

    private var guestCard: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text("尚未登录").foregroundStyle(GWTheme.text)
            kv("金币", "—")
            kv("会员", "未开通")
            Button("登录 / 注册") { showLogin = true }
                .buttonStyle(GWPrimaryButtonStyle())
            langRow
        }
        .padding(16)
        .background(GWTheme.bg1)
        .clipShape(RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(GWTheme.line))
    }

    private func loggedInCard(_ me: MeResponse) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack(spacing: 4) {
                Text(me.nickname ?? me.username ?? "")
                    .font(.title3.bold())
                    .foregroundStyle(GWTheme.text)
                Text("@\(me.username ?? "")")
                    .foregroundStyle(GWTheme.muted)
            }
            kv("金币", "\(me.coins ?? 0)")
            kv("会员", vipText(me))
            langRow
            Button(GWCopy.text("模拟开启通知", "Enable notifications")) {
                Task { await enableNotify() }
            }
            .buttonStyle(GWPrimaryButtonStyle())
            if !note.isEmpty {
                Text(note).foregroundStyle(GWTheme.accent)
            }
            Button("退出登录") {
                Task {
                    await APIClient.shared.logout()
                    self.me = nil
                }
            }
            .foregroundStyle(.red)
        }
        .padding(16)
        .background(GWTheme.bg1)
        .clipShape(RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(GWTheme.line))
    }

    private var langRow: some View {
        HStack {
            Button("中文") { lang = "zh" }
                .foregroundStyle(lang == "zh" ? GWTheme.accent : GWTheme.muted)
            Button("English") { lang = "en" }
                .foregroundStyle(lang == "en" ? GWTheme.accent : GWTheme.muted)
        }
    }

    private func enableNotify() async {
        note = ""
        errorText = ""
        do {
            let reward = try await APIClient.shared.rewardPush()
            note = "+\(reward)"
            me = try await APIClient.shared.me()
        } catch {
            errorText = error.localizedDescription
        }
    }

    private func kv(_ k: String, _ v: String) -> some View {
        HStack {
            Text(k).foregroundStyle(GWTheme.muted)
            Spacer()
            Text(v).foregroundStyle(GWTheme.text)
        }
        .padding(.vertical, 6)
    }

    private func vipText(_ me: MeResponse) -> String {
        guard me.vip == true, let exp = me.vip_expire_at, exp > 0 else { return "未开通" }
        let date = Date(timeIntervalSince1970: TimeInterval(exp) / 1000)
        let f = DateFormatter()
        f.dateStyle = .medium
        return "VIP · 至 \(f.string(from: date))"
    }

    private func refresh() async {
        errorText = ""
        guard loggedIn else { return }
        loading = true
        do {
            try await APIClient.shared.ensureDevice()
            me = try await APIClient.shared.me()
        } catch {
            errorText = error.localizedDescription
        }
        loading = false
    }
}

struct GWPrimaryButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .frame(maxWidth: .infinity)
            .padding(.vertical, 12)
            .background(GWTheme.accent)
            .foregroundStyle(Color(red: 0.10, green: 0.08, blue: 0.03))
            .clipShape(Capsule())
            .opacity(configuration.isPressed ? 0.85 : 1)
    }
}
