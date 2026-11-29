import SwiftUI

struct MeView: View {
    @EnvironmentObject private var session: SessionStore
    @State private var apiBase = SnowAPIClient.shared.baseURL
    @State private var msg = ""

    var body: some View {
        List {
            Section("账号") {
                LabeledContent("用户名", value: session.me?.username ?? "—")
                LabeledContent("身份", value: IdentityOption(rawValue: session.me?.identity ?? 0)?.label ?? "—")
                LabeledContent("手账", value: session.me?.name ?? "—")
                LabeledContent("角色", value: roleLabel(session.me?.role ?? 1))
            }
            Section("功能") {
                NavigationLink("家人协同") { FamilyView() }
                NavigationLink("加入邀请") { InviteJoinView() }
                if let baby = session.selectedBaby {
                    NavigationLink("备份 \(baby.name)") { BackupView(baby: baby) }
                    NavigationLink("加密说明") { PrivacyView() }
                }
            }
            Section("API") {
                TextField("Base URL", text: $apiBase)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                Button("保存并刷新") {
                    SnowAPIClient.shared.baseURL = apiBase.trimmingCharacters(in: .whitespacesAndNewlines)
                    Task { await session.boot() }
                    msg = "已保存"
                }
                Text("模拟器默认 127.0.0.1:8882；真机请填电脑局域网 IP")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }
            if !msg.isEmpty {
                Text(msg).foregroundStyle(.secondary)
            }
            Section {
                Button("退出登录", role: .destructive) {
                    Task { await session.logout() }
                }
            }
        }
        .navigationTitle("我的")
        .onAppear { apiBase = SnowAPIClient.shared.baseURL }
    }
}
