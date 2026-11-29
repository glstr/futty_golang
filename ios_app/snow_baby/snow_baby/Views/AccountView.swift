import SwiftUI

struct AccountView: View {
    @EnvironmentObject private var session: SessionStore
    @State private var modeRegister = false
    @State private var username = ""
    @State private var password = ""
    @State private var identity = IdentityOption.dad
    @State private var msg = ""
    @State private var busy = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                Text("宝宝手账")
                    .font(.system(size: 34, weight: .bold))
                    .foregroundStyle(BabyTheme.ink)
                Text(modeRegister ? "创建账号后即可开通手账" : "登录后进入成长手账")
                    .foregroundStyle(BabyTheme.muted)

                BabyCard {
                    VStack(alignment: .leading, spacing: 12) {
                        TextField("用户名", text: $username)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                        SecureField("密码", text: $password)
                        if modeRegister {
                            Picker("身份", selection: $identity) {
                                ForEach(IdentityOption.allCases) { opt in
                                    Text(opt.label).tag(opt)
                                }
                            }
                        }
                        if !msg.isEmpty {
                            Text(msg).foregroundStyle(.red).font(.footnote)
                        }
                        Button(modeRegister ? "创建账号" : "登录") {
                            Task { await submit() }
                        }
                        .buttonStyle(PrimaryButtonStyle())
                        .disabled(busy)
                        Button(modeRegister ? "已有账号？去登录" : "没有账号？去注册") {
                            modeRegister.toggle()
                            msg = ""
                        }
                        .foregroundStyle(BabyTheme.muted)
                    }
                }
            }
            .padding(20)
        }
        .background(BabyTheme.bg.ignoresSafeArea())
    }

    private func submit() async {
        busy = true
        msg = ""
        defer { busy = false }
        do {
            if modeRegister {
                try await SnowAPIClient.shared.register(username: username, identity: identity.rawValue, password: password)
                try await SnowAPIClient.shared.login(username: username, password: password)
            } else {
                try await SnowAPIClient.shared.login(username: username, password: password)
            }
            await session.boot()
        } catch {
            msg = error.localizedDescription
        }
    }
}
