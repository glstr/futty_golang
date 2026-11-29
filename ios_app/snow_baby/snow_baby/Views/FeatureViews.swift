import SwiftUI

// MARK: - Milestone

struct MilestoneView: View {
    let baby: BabyProfile
    @State private var stages: [MilestoneStage] = []
    @State private var msg = ""

    var body: some View {
        List {
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
            ForEach(stages) { stage in
                Section(stage.label) {
                    ForEach(stage.items) { item in
                        HStack {
                            Text(item.icon.isEmpty ? "🏅" : item.icon)
                            Text(item.title)
                            Spacer()
                            if item.achieved {
                                Image(systemName: "checkmark.circle.fill").foregroundStyle(BabyTheme.accent)
                            } else {
                                Button("达成") {
                                    Task {
                                        try? await SnowAPIClient.shared.milestoneMark(babyID: baby.id, milestoneID: item.id)
                                        await load()
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
        .navigationTitle("里程碑")
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        do {
            stages = try await SnowAPIClient.shared.milestoneList(babyID: baby.id)
            msg = ""
        } catch {
            msg = error.localizedDescription
        }
    }
}

// MARK: - Growth

struct GrowthView: View {
    let baby: BabyProfile
    @State private var metric = "height"
    @State private var curve: GrowthCurveResp?
    @State private var date = Date()
    @State private var height = ""
    @State private var weight = ""
    @State private var head = ""
    @State private var msg = ""

    var body: some View {
        List {
            Section("录入") {
                DatePicker("日期", selection: $date, displayedComponents: .date)
                TextField("身高 cm", text: $height).keyboardType(.decimalPad)
                TextField("体重 kg", text: $weight).keyboardType(.decimalPad)
                TextField("头围 cm", text: $head).keyboardType(.decimalPad)
                Button("保存") { Task { await save() } }
                if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
            }
            Section("曲线") {
                Picker("指标", selection: $metric) {
                    Text("身高").tag("height")
                    Text("体重").tag("weight")
                    Text("头围").tag("head")
                }
                .onChange(of: metric) { _, _ in Task { await loadCurve() } }
                if let points = curve?.points, !points.isEmpty {
                    ForEach(points.suffix(12)) { p in
                        HStack {
                            Text(p.date)
                            Spacer()
                            Text(String(format: "%.1f", p.value))
                            if let pct = p.percentile {
                                Text("P\(Int(pct))").foregroundStyle(.secondary)
                            }
                        }
                    }
                } else {
                    Text("暂无数据").foregroundStyle(.secondary)
                }
                if let tip = curve?.disclaimer {
                    Text(tip).font(.footnote).foregroundStyle(.secondary)
                }
            }
        }
        .navigationTitle("成长曲线")
        .task { await loadCurve() }
    }

    private func save() async {
        do {
            try await SnowAPIClient.shared.growthAdd(
                babyID: baby.id,
                date: DateFormatter.ymd.string(from: date),
                height: Double(height),
                weight: Double(weight),
                head: Double(head)
            )
            msg = "已保存"
            await loadCurve()
        } catch {
            msg = error.localizedDescription
        }
    }

    private func loadCurve() async {
        curve = try? await SnowAPIClient.shared.growthCurve(babyID: baby.id, metric: metric, ageRange: "0-24m")
    }
}

// MARK: - Family

struct FamilyView: View {
    @State private var members: [FamilyMember] = []
    @State private var invite: FamilyInviteResp?
    @State private var msg = ""

    var body: some View {
        List {
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
            Section("成员") {
                ForEach(members) { m in
                    HStack {
                        Text(m.nickname.isEmpty ? "用户 \(m.user_id)" : m.nickname)
                        Spacer()
                        Text(roleLabel(m.role)).foregroundStyle(.secondary)
                    }
                    .swipeActions {
                        Button("只读") {
                            Task {
                                try? await SnowAPIClient.shared.familyUpdateMember(userID: m.user_id, action: "role", role: 3)
                                await load()
                            }
                        }
                        Button("可写") {
                            Task {
                                try? await SnowAPIClient.shared.familyUpdateMember(userID: m.user_id, action: "role", role: 2)
                                await load()
                            }
                        }
                        Button("移除", role: .destructive) {
                            Task {
                                try? await SnowAPIClient.shared.familyUpdateMember(userID: m.user_id, action: "remove")
                                await load()
                            }
                        }
                    }
                }
            }
            Section("邀请") {
                Button("生成可写邀请") {
                    Task {
                        do {
                            invite = try await SnowAPIClient.shared.familyInvite(role: 2)
                        } catch {
                            msg = error.localizedDescription
                        }
                    }
                }
                if let invite {
                    Text("验证码：\(invite.verify_code ?? "—")")
                    Text("Token：\(invite.token ?? "—")").font(.caption2).textSelection(.enabled)
                    if let url = invite.invite_url {
                        Text(url).font(.caption).textSelection(.enabled)
                    }
                }
            }
        }
        .navigationTitle("家人协同")
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        do {
            let resp = try await SnowAPIClient.shared.familyMembers()
            members = resp.list ?? []
            msg = ""
        } catch {
            msg = error.localizedDescription
        }
    }
}

struct InviteJoinView: View {
    @EnvironmentObject private var session: SessionStore
    @State private var token = ""
    @State private var code = ""
    @State private var msg = ""

    var body: some View {
        Form {
            TextField("邀请 Token", text: $token)
            TextField("6 位验证码", text: $code)
                .keyboardType(.numberPad)
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
            Button("加入手账") {
                Task {
                    do {
                        try await SnowAPIClient.shared.familyJoin(token: token, verifyCode: code)
                        msg = "加入成功"
                        await session.boot()
                    } catch {
                        msg = error.localizedDescription
                    }
                }
            }
        }
        .navigationTitle("加入邀请")
    }
}

// MARK: - Care

struct CareView: View {
    let baby: BabyProfile
    @State private var kind = "feed"
    @State private var subtype = "breast"
    @State private var note = ""
    @State private var items: [CareItem] = []
    @State private var report = ""
    @State private var msg = ""

    private var today: String { DateFormatter.ymd.string(from: Date()) }

    var body: some View {
        List {
            Section("速记") {
                Picker("类型", selection: $kind) {
                    Text("喂养").tag("feed")
                    Text("睡眠").tag("sleep")
                    Text("尿布").tag("diaper")
                }
                .onChange(of: kind) { _, k in
                    subtype = k == "feed" ? "breast" : (k == "sleep" ? "nap" : "wet")
                }
                TextField("子类型", text: $subtype)
                TextField("备注", text: $note)
                Button("添加") {
                    Task {
                        do {
                            try await SnowAPIClient.shared.addCare(babyID: baby.id, kind: kind, subtype: subtype, note: note)
                            note = ""
                            await load()
                        } catch { msg = error.localizedDescription }
                    }
                }
            }
            Section("今日") {
                ForEach(items) { item in
                    VStack(alignment: .leading) {
                        Text("\(item.kind) · \(item.subtype)")
                        if !item.note.isEmpty { Text(item.note).foregroundStyle(.secondary) }
                    }
                }
            }
            Section("今日儿保") {
                Text(report.isEmpty ? "暂无" : report)
                    .font(.footnote)
            }
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
        }
        .navigationTitle("照护速记")
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        items = (try? await SnowAPIClient.shared.listCare(babyID: baby.id, day: today)) ?? []
        report = (try? await SnowAPIClient.shared.careReport(babyID: baby.id, day: today)) ?? ""
    }
}

// MARK: - Capsule

struct CapsuleView: View {
    let baby: BabyProfile
    @State private var items: [CapsuleItem] = []
    @State private var title = ""
    @State private var bodyText = ""
    @State private var unlock = Calendar.current.date(byAdding: .year, value: 1, to: Date()) ?? Date()
    @State private var msg = ""

    var body: some View {
        List {
            Section("新建") {
                TextField("标题", text: $title)
                TextField("正文", text: $bodyText, axis: .vertical)
                DatePicker("解锁日", selection: $unlock, displayedComponents: .date)
                Button("封存") {
                    Task {
                        do {
                            try await SnowAPIClient.shared.saveCapsule(
                                babyID: baby.id,
                                title: title,
                                body: bodyText,
                                unlockAt: DateFormatter.ymd.string(from: unlock)
                            )
                            title = ""; bodyText = ""
                            await load()
                        } catch { msg = error.localizedDescription }
                    }
                }
            }
            Section("列表") {
                ForEach(items) { item in
                    VStack(alignment: .leading) {
                        Text(item.title).font(.headline)
                        Text(item.locked ? "锁定至 \(item.unlock_at)" : (item.body ?? ""))
                            .foregroundStyle(.secondary)
                    }
                }
            }
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
        }
        .navigationTitle("时光胶囊")
        .task { await load() }
    }

    private func load() async {
        items = (try? await SnowAPIClient.shared.listCapsules(babyID: baby.id)) ?? []
    }
}

// MARK: - Gallery

struct GalleryView: View {
    let baby: BabyProfile
    @State private var groups: [AlbumGroup] = []
    @State private var weekly: [AlbumMedia] = []
    @State private var msg = ""

    var body: some View {
        List {
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
            Section("周精选") {
                if weekly.isEmpty {
                    Text("暂无").foregroundStyle(.secondary)
                } else {
                    ForEach(weekly) { m in
                        Text(m.storage_key).font(.caption)
                    }
                }
            }
            Section("相似分组") {
                ForEach(Array(groups.enumerated()), id: \.offset) { _, g in
                    Text("保留 1 张 · 组内 \(g.count) 张 · \(g.keep.storage_key)")
                        .font(.caption)
                }
            }
        }
        .navigationTitle("智能相册")
        .task {
            do {
                let r = try await SnowAPIClient.shared.album(babyID: baby.id)
                groups = r.groups
                weekly = r.weekly
            } catch {
                msg = error.localizedDescription
            }
        }
    }
}

// MARK: - PrintBook

struct PrintBookView: View {
    let baby: BabyProfile
    @State private var start = Calendar.current.date(byAdding: .month, value: -1, to: Date()) ?? Date()
    @State private var end = Date()
    @State private var records: [(title: String, content: String, publishAt: UInt64)] = []
    @State private var msg = ""

    var body: some View {
        List {
            Section("时段") {
                DatePicker("开始", selection: $start, displayedComponents: .date)
                DatePicker("结束", selection: $end, displayedComponents: .date)
                Button("生成预览") {
                    Task {
                        do {
                            records = try await SnowAPIClient.shared.printbook(
                                babyID: baby.id,
                                start: DateFormatter.ymd.string(from: start),
                                end: DateFormatter.ymd.string(from: end)
                            )
                            msg = ""
                        } catch { msg = error.localizedDescription }
                    }
                }
            }
            Section("预览（\(records.count)）") {
                ForEach(Array(records.enumerated()), id: \.offset) { _, r in
                    VStack(alignment: .leading) {
                        Text(r.title.isEmpty ? "记录" : r.title).font(.headline)
                        Text(r.content).lineLimit(4)
                    }
                }
            }
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
        }
        .navigationTitle("纪念册")
    }
}

// MARK: - Weekly

struct WeeklyView: View {
    let baby: BabyProfile
    @State private var week = ""
    @State private var bodyText = ""
    @State private var source = ""
    @State private var msg = ""

    var body: some View {
        Form {
            if !week.isEmpty {
                LabeledContent("周起始", value: week)
            }
            if !source.isEmpty {
                LabeledContent("来源", value: source)
            }
            TextEditor(text: $bodyText)
                .frame(minHeight: 220)
            Button("生成周记") {
                Task {
                    do {
                        let r = try await SnowAPIClient.shared.generateWeekly(babyID: baby.id)
                        week = r.week_start ?? ""
                        bodyText = r.body ?? ""
                        source = r.source ?? ""
                    } catch { msg = error.localizedDescription }
                }
            }
            Button("保存") {
                Task {
                    do {
                        try await SnowAPIClient.shared.saveWeekly(babyID: baby.id, week: week, body: bodyText)
                        msg = "已保存"
                    } catch { msg = error.localizedDescription }
                }
            }
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
        }
        .navigationTitle("周记")
        .task {
            if let r = try? await SnowAPIClient.shared.weekly(babyID: baby.id) {
                week = r.week_start ?? ""
                bodyText = r.body ?? ""
                source = r.source ?? ""
            }
        }
    }
}

// MARK: - Family Tree

struct FamilyTreeView: View {
    let baby: BabyProfile
    @State private var nodes: [TreeNode] = []
    @State private var name = ""
    @State private var relation = "妈妈"
    @State private var back = ""
    @State private var msg = ""

    var body: some View {
        List {
            Section("添加") {
                TextField("姓名", text: $name)
                TextField("关系", text: $relation)
                TextField("背面文字", text: $back)
                Button("添加节点") {
                    Task {
                        do {
                            try await SnowAPIClient.shared.addTree(babyID: baby.id, name: name, relation: relation, backText: back)
                            name = ""; back = ""
                            await load()
                        } catch { msg = error.localizedDescription }
                    }
                }
            }
            Section("节点") {
                ForEach(nodes) { n in
                    VStack(alignment: .leading) {
                        Text("\(n.name) · \(n.relation)").font(.headline)
                        if !n.back_text.isEmpty { Text(n.back_text).foregroundStyle(.secondary) }
                    }
                }
            }
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
        }
        .navigationTitle("家族树")
        .task { await load() }
    }

    private func load() async {
        nodes = (try? await SnowAPIClient.shared.tree(babyID: baby.id)) ?? []
    }
}

// MARK: - Physical

struct PhysicalView: View {
    let baby: BabyProfile
    @State private var items: [PhysicalItem] = []
    @State private var kind = "footprint"
    @State private var title = ""
    @State private var note = ""
    @State private var msg = ""

    var body: some View {
        List {
            Section("添加") {
                Picker("类型", selection: $kind) {
                    Text("脚印").tag("footprint")
                    Text("胎毛").tag("hair")
                    Text("其他").tag("other")
                }
                TextField("标题", text: $title)
                TextField("备注", text: $note)
                Button("添加（无图）") {
                    Task {
                        do {
                            try await SnowAPIClient.shared.addPhysical(
                                babyID: baby.id, kind: kind, title: title, note: note, storageKey: ""
                            )
                            title = ""; note = ""
                            await load()
                        } catch { msg = error.localizedDescription }
                    }
                }
            }
            Section("列表") {
                ForEach(items) { item in
                    VStack(alignment: .leading) {
                        Text("\(item.title) · \(item.kind)").font(.headline)
                        if !item.note.isEmpty { Text(item.note).foregroundStyle(.secondary) }
                    }
                }
            }
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
        }
        .navigationTitle("实体物")
        .task { await load() }
    }

    private func load() async {
        items = (try? await SnowAPIClient.shared.physicalList(babyID: baby.id)) ?? []
    }
}

// MARK: - Backup

struct BackupView: View {
    let baby: BabyProfile
    @State private var taskID: UInt64?
    @State private var status = ""
    @State private var progress = 0
    @State private var sha = ""
    @State private var msg = ""

    var body: some View {
        Form {
            Text("导出当前宝宝的数据与媒体为 zip（需主人权限）")
                .foregroundStyle(.secondary)
            Button("开始导出") {
                Task {
                    do {
                        taskID = try await SnowAPIClient.shared.backupStart(babyID: baby.id)
                        await poll()
                    } catch { msg = error.localizedDescription }
                }
            }
            if let taskID {
                LabeledContent("任务", value: "\(taskID)")
                LabeledContent("状态", value: status)
                ProgressView(value: Double(progress), total: 100)
                if !sha.isEmpty { Text("sha256: \(sha)").font(.caption2).textSelection(.enabled) }
            }
            if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
        }
        .navigationTitle("备份")
    }

    private func poll() async {
        guard let taskID else { return }
        for _ in 0..<40 {
            guard let s = try? await SnowAPIClient.shared.backupStatus(taskID: taskID) else { return }
            status = s.status ?? ""
            progress = s.progress_pct ?? 0
            sha = s.sha256 ?? ""
            if status == "done" || status == "failed" {
                if status == "failed" { msg = s.fail_reason ?? "失败" }
                return
            }
            try? await Task.sleep(nanoseconds: 1_500_000_000)
        }
    }
}

// MARK: - Privacy

struct PrivacyView: View {
    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 12) {
                Text("加密与隐私").font(.title2.bold())
                Text("当前版本手账数据通过登录会话保护，媒体存放在对象存储中。端到端加密（E2EE）尚未启用；请勿在公共设备上保持登录。")
                    .foregroundStyle(BabyTheme.muted)
                Text("备份导出包含媒体原文，请妥善保管 zip 与校验哈希。")
                    .foregroundStyle(BabyTheme.muted)
            }
            .padding(20)
        }
        .background(BabyTheme.bg.ignoresSafeArea())
        .navigationTitle("加密说明")
    }
}
