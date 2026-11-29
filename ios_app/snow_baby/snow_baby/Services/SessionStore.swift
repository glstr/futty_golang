import Foundation
import SwiftUI

@MainActor
final class SessionStore: ObservableObject {
    @Published var me: AccountMeResp?
    @Published var babies: [BabyProfile] = []
    @Published var selectedBabyID: UInt64?
    @Published var bootError: String?
    @Published var isBooting = true

    var isLoggedIn: Bool { SnowAPIClient.shared.isLoggedIn }
    var hasJournal: Bool { (me?.journal_id ?? 0) > 0 }
    var userID: UInt64 { me?.user_id ?? 0 }

    var selectedBaby: BabyProfile? {
        if let id = selectedBabyID {
            return babies.first(where: { $0.id == id }) ?? babies.first
        }
        return babies.first
    }

    func boot() async {
        isBooting = true
        bootError = nil
        defer { isBooting = false }
        guard isLoggedIn else {
            me = nil
            babies = []
            return
        }
        do {
            try await refreshMe()
            if hasJournal {
                try await refreshBabies()
            }
        } catch {
            bootError = error.localizedDescription
        }
    }

    func refreshMe() async throws {
        me = try await SnowAPIClient.shared.me()
        if selectedBabyID == nil, let owned = me?.owned_baby_id, owned > 0 {
            selectedBabyID = owned
        }
    }

    func refreshBabies() async throws {
        guard userID > 0 else { return }
        babies = try await SnowAPIClient.shared.babyList(ownerUserID: userID)
        if selectedBabyID == nil {
            selectedBabyID = babies.first?.id
        } else if let id = selectedBabyID, !babies.contains(where: { $0.id == id }) {
            selectedBabyID = babies.first?.id
        }
    }

    func logout() async {
        await SnowAPIClient.shared.logout()
        me = nil
        babies = []
        selectedBabyID = nil
    }
}
