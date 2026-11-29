import SwiftUI

struct RootView: View {
    @EnvironmentObject private var session: SessionStore

    var body: some View {
        Group {
            if session.isBooting {
                ProgressView("加载中…")
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(BabyTheme.bg)
            } else if !session.isLoggedIn {
                AccountView()
            } else if !session.hasJournal {
                JournalCreateView()
            } else {
                TabView {
                    NavigationStack {
                        BabyHomeView()
                    }
                    .tabItem { Label("手账", systemImage: "book.closed") }

                    NavigationStack {
                        if let baby = session.selectedBaby {
                            TimelineView(baby: baby)
                        } else {
                            ContentUnavailableView("还没有宝宝", systemImage: "person.crop.circle.badge.plus", description: Text("先在手账页创建宝宝档案"))
                        }
                    }
                    .tabItem { Label("时间轴", systemImage: "clock") }

                    NavigationStack {
                        MeView()
                    }
                    .tabItem { Label("我的", systemImage: "person") }
                }
                .tint(BabyTheme.ink)
            }
        }
        .task { await session.boot() }
    }
}
