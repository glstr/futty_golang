import SwiftUI

struct AccountView: View {
    var onDone: () -> Void

    @State private var modeRegister = false
    @State private var username = ""
    @State private var password = ""
    @State private var nickname = ""
    @State private var busy = false
    @State private var errorText = ""
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    TextField("用户名", text: $username)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                    if modeRegister {
                        TextField("昵称（可选）", text: $nickname)
                    }
                    SecureField("密码", text: $password)
                }
                if !errorText.isEmpty {
                    Text(errorText).foregroundStyle(.red)
                }
                Button(busy ? "提交中…" : (modeRegister ? "注册并登录" : "登录")) {
                    Task { await submit() }
                }
                .disabled(busy || username.count < 2 || password.count < 6)
                Button(modeRegister ? "已有账号？去登录" : "没有账号？去注册") {
                    modeRegister.toggle()
                }
            }
            .navigationTitle(modeRegister ? "注册" : "登录")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("关闭") { dismiss() }
                }
            }
        }
    }

    private func submit() async {
        busy = true
        errorText = ""
        do {
            try await APIClient.shared.ensureDevice()
            if modeRegister {
                try await APIClient.shared.register(
                    username: username,
                    password: password,
                    nickname: nickname.isEmpty ? username : nickname
                )
            }
            try await APIClient.shared.login(username: username, password: password)
            onDone()
            dismiss()
        } catch {
            errorText = error.localizedDescription
        }
        busy = false
    }
}
