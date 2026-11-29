import SwiftUI

struct BabyHomeView: View {
    @EnvironmentObject private var session: SessionStore
    @State private var countdowns: [CountdownItem] = []
    @State private var showCreate = false
    @State private var msg = ""

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                header
                if !session.babies.isEmpty {
                    babySwitcher
                }
                if let baby = session.selectedBaby {
                    babyCard(baby)
                    countdownSection
                    featureMenu(baby)
                } else {
                    emptyBaby
                }
                if !msg.isEmpty {
                    Text(msg).foregroundStyle(.red).font(.footnote)
                }
            }
            .padding(16)
        }
        .background(BabyTheme.bg.ignoresSafeArea())
        .navigationTitle(session.me?.name ?? "宝宝手账")
        .navigationBarTitleDisplayMode(.large)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button { showCreate = true } label: { Image(systemName: "plus") }
            }
        }
        .sheet(isPresented: $showCreate) {
            BabyEditorSheet(mode: .create) {
                Task {
                    try? await session.refreshBabies()
                    showCreate = false
                }
            }
        }
        .task(id: session.selectedBabyID) {
            await loadCountdown()
        }
        .refreshable {
            try? await session.refreshBabies()
            await loadCountdown()
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let opening = session.me?.opening_text, !opening.isEmpty {
                Text(opening).foregroundStyle(BabyTheme.muted)
            }
            Text("宝宝 \(session.babies.count)/\(session.me?.max_baby_count ?? 0)")
                .font(.footnote)
                .foregroundStyle(BabyTheme.muted)
        }
    }

    private var babySwitcher: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack {
                ForEach(session.babies) { baby in
                    Button {
                        session.selectedBabyID = baby.id
                    } label: {
                        Text(baby.nickname?.isEmpty == false ? baby.nickname! : baby.name)
                            .padding(.horizontal, 14)
                            .padding(.vertical, 8)
                            .background(session.selectedBabyID == baby.id ? BabyTheme.accent : Color.white)
                            .foregroundStyle(session.selectedBabyID == baby.id ? .white : BabyTheme.ink)
                            .clipShape(Capsule())
                            .overlay(Capsule().stroke(BabyTheme.border, lineWidth: 1))
                    }
                }
            }
        }
    }

    private func babyCard(_ baby: BabyProfile) -> some View {
        BabyCard {
            VStack(alignment: .leading, spacing: 8) {
                HStack {
                    Text(baby.name)
                        .font(.title2.bold())
                        .foregroundStyle(BabyTheme.ink)
                    Spacer()
                    Text(genderLabel(baby.gender))
                        .font(.caption)
                        .padding(.horizontal, 8)
                        .padding(.vertical, 4)
                        .background(BabyTheme.accent.opacity(0.35))
                        .clipShape(Capsule())
                }
                Text("\(baby.birth_date) · \(ageText(days: baby.age_days))")
                    .foregroundStyle(BabyTheme.muted)
                HStack(spacing: 12) {
                    if let z = baby.zodiac_sign { Text("生肖 \(z)") }
                    if let c = baby.constellation { Text("星座 \(c)") }
                }
                .font(.footnote)
                .foregroundStyle(BabyTheme.muted)
            }
        }
    }

    private var countdownSection: some View {
        Group {
            if !countdowns.isEmpty {
                BabyCard {
                    VStack(alignment: .leading, spacing: 8) {
                        Text("纪念日").font(.headline)
                        ForEach(countdowns.prefix(4)) { item in
                            HStack {
                                Text(item.label)
                                Spacer()
                                Text(item.passed ? "已过 \(abs(item.days_left)) 天" : "还有 \(item.days_left) 天")
                                    .foregroundStyle(BabyTheme.muted)
                            }
                            .font(.subheadline)
                        }
                    }
                }
            }
        }
    }

    private func featureMenu(_ baby: BabyProfile) -> some View {
        let groups = Dictionary(grouping: BabyFeature.allCases.filter { $0 != .invite }, by: \.group)
        let order = ["日常", "成长", "纪念", "手账"]
        return VStack(alignment: .leading, spacing: 14) {
            ForEach(order, id: \.self) { group in
                if let items = groups[group] {
                    Text(group).font(.headline).foregroundStyle(BabyTheme.ink)
                    LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 10) {
                        ForEach(items) { feature in
                            NavigationLink {
                                FeatureRouterView(feature: feature, baby: baby)
                            } label: {
                                HStack {
                                    Image(systemName: feature.systemImage)
                                    Text(feature.title)
                                    Spacer()
                                }
                                .padding(12)
                                .background(Color.white)
                                .foregroundStyle(BabyTheme.ink)
                                .overlay(RoundedRectangle(cornerRadius: 12).stroke(BabyTheme.border, lineWidth: 1.5))
                                .clipShape(RoundedRectangle(cornerRadius: 12))
                            }
                        }
                    }
                }
            }
        }
    }

    private var emptyBaby: some View {
        BabyCard {
            VStack(alignment: .leading, spacing: 10) {
                Text("还没有宝宝档案").font(.headline)
                Text("创建第一个宝宝，开始记录成长瞬间。")
                    .foregroundStyle(BabyTheme.muted)
                Button("创建宝宝") { showCreate = true }
                    .buttonStyle(PrimaryButtonStyle())
            }
        }
    }

    private func loadCountdown() async {
        guard let id = session.selectedBabyID else {
            countdowns = []
            return
        }
        do {
            countdowns = try await SnowAPIClient.shared.countdown(babyID: id)
        } catch {
            countdowns = []
        }
    }
}

struct FeatureRouterView: View {
    let feature: BabyFeature
    let baby: BabyProfile

    var body: some View {
        switch feature {
        case .timeline: TimelineView(baby: baby)
        case .care: CareView(baby: baby)
        case .gallery: GalleryView(baby: baby)
        case .milestone: MilestoneView(baby: baby)
        case .growth: GrowthView(baby: baby)
        case .weekly: WeeklyView(baby: baby)
        case .capsule: CapsuleView(baby: baby)
        case .printbook: PrintBookView(baby: baby)
        case .tree: FamilyTreeView(baby: baby)
        case .physical: PhysicalView(baby: baby)
        case .family: FamilyView()
        case .backup: BackupView(baby: baby)
        case .privacy: PrivacyView()
        case .invite: InviteJoinView()
        }
    }
}

enum BabyEditorMode {
    case create
    case edit(BabyProfile)
}

struct BabyEditorSheet: View {
    @EnvironmentObject private var session: SessionStore
    @Environment(\.dismiss) private var dismiss
    let mode: BabyEditorMode
    var onDone: () -> Void

    @State private var name = ""
    @State private var nickname = ""
    @State private var gender = 1
    @State private var birthDate = Date()
    @State private var msg = ""
    @State private var busy = false

    var body: some View {
        NavigationStack {
            Form {
                TextField("姓名", text: $name)
                TextField("昵称", text: $nickname)
                Picker("性别", selection: $gender) {
                    Text("男宝").tag(1)
                    Text("女宝").tag(2)
                    Text("保密").tag(3)
                }
                DatePicker("生日", selection: $birthDate, displayedComponents: .date)
                if !msg.isEmpty { Text(msg).foregroundStyle(.red) }
            }
            .navigationTitle(title)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("取消") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("保存") { Task { await save() } }.disabled(busy)
                }
            }
            .onAppear { preload() }
        }
    }

    private var title: String {
        switch mode {
        case .create: return "创建宝宝"
        case .edit: return "编辑宝宝"
        }
    }

    private func preload() {
        if case .edit(let baby) = mode {
            name = baby.name
            nickname = baby.nickname ?? ""
            gender = baby.gender
            if let d = DateFormatter.ymd.date(from: baby.birth_date) {
                birthDate = d
            }
        }
    }

    private func save() async {
        busy = true
        msg = ""
        defer { busy = false }
        let date = DateFormatter.ymd.string(from: birthDate)
        do {
            switch mode {
            case .create:
                let id = try await SnowAPIClient.shared.babyCreate(
                    ownerUserID: session.userID,
                    name: name,
                    nickname: nickname,
                    gender: gender,
                    birthDate: date
                )
                session.selectedBabyID = id
            case .edit(let baby):
                try await SnowAPIClient.shared.babyUpdate(
                    id: baby.id,
                    ownerUserID: session.userID,
                    name: name,
                    nickname: nickname,
                    gender: gender,
                    birthDate: date,
                    birthTime: baby.birth_time ?? "",
                    birthPlace: baby.birth_place ?? ""
                )
            }
            onDone()
            dismiss()
        } catch {
            msg = error.localizedDescription
        }
    }
}
