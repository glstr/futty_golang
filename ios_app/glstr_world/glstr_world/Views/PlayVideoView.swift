import AVKit
import SwiftUI
import UIKit

struct PlayVideoView: View {
    let contentID: String
    var initialUnitID: String = ""

    @AppStorage(GWCopy.langKey) private var lang = "zh"
    @State private var item: CatalogItem?
    @State private var epIndex = 0
    @State private var gate = ""
    @State private var errorText = ""
    @State private var hint = ""
    @State private var coinPrice = 0
    @State private var balance: Int?
    @State private var player: AVPlayer?
    @State private var pos = 0.0
    @State private var dur = 0.0
    @State private var paused = false
    @State private var splash = false
    @State private var timeToken: Any?

    private var episodes: [Episode] { item?.episodes ?? [] }
    private var episode: Episode? {
        guard !episodes.isEmpty else { return nil }
        return episodes[min(epIndex, episodes.count - 1)]
    }
    private var unitID: String { episode?.id ?? "main" }
    private var playURL: String { episode?.play_url ?? item?.play_url ?? "" }
    private var shortOfCoins: Bool {
        guard let balance, coinPrice > 0 else { return false }
        return balance < coinPrice
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let item {
                    Text(item.title)
                        .font(.title2.bold())
                        .foregroundStyle(GWTheme.text)
                    Text(subtitle(item))
                        .foregroundStyle(GWTheme.muted)

                    HStack {
                        Button(GWCopy.text("分享", "Share")) { Task { await share() } }
                        if player != nil {
                            Button(GWCopy.text("重播", "Replay")) { replay() }
                            Button(paused ? GWCopy.text("继续", "Play") : GWCopy.text("暂停", "Pause")) { togglePause() }
                        }
                    }
                    .foregroundStyle(GWTheme.accent)
                    if !hint.isEmpty {
                        Text(hint).font(.footnote).foregroundStyle(GWTheme.muted)
                    }

                    if episodes.count > 1 {
                        ScrollView(.horizontal, showsIndicators: false) {
                            HStack {
                                ForEach(Array(episodes.enumerated()), id: \.element.id) { i, ep in
                                    let locked = ep.access == "coin"
                                    Button(locked ? "\(ep.title) · 锁 \(ep.coin_price ?? 10)" : ep.title) {
                                        epIndex = i
                                        Task { await checkTicket() }
                                    }
                                    .padding(.horizontal, 12)
                                    .padding(.vertical, 8)
                                    .background(i == epIndex ? GWTheme.accent.opacity(0.25) : GWTheme.bg1)
                                    .foregroundStyle(i == epIndex ? GWTheme.accent : GWTheme.text)
                                    .clipShape(Capsule())
                                    .overlay(Capsule().stroke(GWTheme.line))
                                }
                            }
                        }
                    }

                    ZStack {
                        if !gate.isEmpty {
                            gateBox
                        } else if let player {
                            VStack(spacing: 8) {
                                VideoPlayer(player: player)
                                    .aspectRatio(9 / 16, contentMode: .fit)
                                    .frame(maxHeight: 520)
                                    .clipShape(RoundedRectangle(cornerRadius: 12))
                                if dur > 0 {
                                    Slider(value: sliderBinding, in: 0...dur)
                                        .tint(GWTheme.accent)
                                }
                            }
                        } else {
                            Text("缺少播放地址").foregroundStyle(.red)
                        }
                        if splash {
                            splashBox
                        }
                    }
                    .gesture(swipe)
                } else if errorText.isEmpty {
                    ProgressView("加载中…")
                }

                if !errorText.isEmpty {
                    Text(errorText).foregroundStyle(.red)
                }
            }
            .padding(16)
        }
        .background(GWTheme.bg0.ignoresSafeArea())
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
        .onDisappear { teardownPlayer() }
        .onReceive(NotificationCenter.default.publisher(for: .AVPlayerItemDidPlayToEndTime)) { note in
            guard let ended = note.object as? AVPlayerItem, ended == player?.currentItem else { return }
            shift(1)
        }
        .id(lang)
    }

    private var sliderBinding: Binding<Double> {
        Binding(
            get: { min(pos, dur) },
            set: { value in
                pos = value
                player?.seek(to: CMTime(seconds: value, preferredTimescale: 600))
            }
        )
    }

    private func subtitle(_ item: CatalogItem) -> String {
        var text = "短剧\(episode.map { " · \($0.title)" } ?? "") · \(epIndex + 1)/\(max(episodes.count, 1))"
        if let free = item.free_count, free > 0 {
            text += " · 前 \(free) 集免费"
        }
        return text
    }

    private var gateBox: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(gate).foregroundStyle(GWTheme.text)
            if let balance, coinPrice > 0 {
                Text("余额 \(balance) · 本集 \(coinPrice) 金币")
                    .foregroundStyle(GWTheme.muted)
            }
            if !APIClient.shared.isLoggedIn {
                Text(GWCopy.text("登录后解锁", "Log in to unlock"))
                    .foregroundStyle(GWTheme.muted)
            } else if shortOfCoins {
                Text(GWCopy.text("金币不足，请到网页充值", "Not enough coins. Top up on the web."))
                    .foregroundStyle(GWTheme.muted)
            } else if coinPrice > 0 {
                Button(GWCopy.text("解锁本集", "Unlock")) { Task { await unlock() } }
                    .buttonStyle(GWPrimaryButtonStyle())
            }
            if APIClient.shared.isLoggedIn, coinPrice > 0 {
                Button(GWCopy.text("模拟看完", "Finish ad")) { Task { await watchAd() } }
                    .buttonStyle(GWPrimaryButtonStyle())
            }
            Text("开通周卡、月卡或年卡后，有效期内可看未单独购买的短剧付费集。充值仍在网页。")
                .font(.footnote)
                .foregroundStyle(GWTheme.muted)
        }
        .padding()
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(GWTheme.accent.opacity(0.1))
        .overlay(RoundedRectangle(cornerRadius: 12).stroke(GWTheme.accent.opacity(0.45), style: StrokeStyle(lineWidth: 1, dash: [6])))
        .clipShape(RoundedRectangle(cornerRadius: 12))
    }

    private var splashBox: some View {
        VStack(spacing: 12) {
            Text(GWCopy.text("模拟插屏", "Sample interstitial"))
                .font(.headline)
                .foregroundStyle(GWTheme.text)
            Button(GWCopy.text("关闭", "Close")) {
                UserDefaults.standard.set("1", forKey: splashKey())
                splash = false
            }
            .buttonStyle(GWPrimaryButtonStyle())
        }
        .padding(24)
        .frame(maxWidth: .infinity)
        .background(GWTheme.bg0.opacity(0.92))
        .clipShape(RoundedRectangle(cornerRadius: 12))
    }

    private func load() async {
        do {
            try await APIClient.shared.ensureDevice()
            item = try await APIClient.shared.catalogDetail(type: "video", id: contentID)
            if !initialUnitID.isEmpty, let eps = item?.episodes,
               let idx = eps.firstIndex(where: { $0.id == initialUnitID }) {
                epIndex = idx
            }
            await maybeSplash()
            await checkTicket()
        } catch {
            errorText = error.localizedDescription
        }
    }

    private func maybeSplash() async {
        if UserDefaults.standard.string(forKey: splashKey()) != nil { return }
        if APIClient.shared.isLoggedIn, let me = try? await APIClient.shared.me(), me.vip == true {
            return
        }
        splash = true
    }

    private func splashKey() -> String {
        let f = DateFormatter()
        f.dateFormat = "yyyy-MM-dd"
        return "glstr.splash." + f.string(from: Date())
    }

    private func checkTicket() async {
        gate = ""
        teardownPlayer()
        guard let item else { return }
        await APIClient.shared.historyUpsert(
            type: "video", contentID: contentID, unitID: unitID,
            title: item.title, progress: epIndex + 1
        )
        do {
            if let me = try? await APIClient.shared.me() {
                balance = me.coins
            }
            let t = try await APIClient.shared.playTicket(type: "video", contentID: contentID, unitID: unitID)
            coinPrice = t.coin_price ?? episode?.coin_price ?? 0
            if t.allowed != true {
                gate = t.error_msg ?? t.reason ?? "需要解锁后继续播放"
                return
            }
            let urlStr = t.play_url?.isEmpty == false ? t.play_url! : playURL
            guard let url = URL(string: urlStr) else {
                gate = "缺少播放地址"
                return
            }
            let next = AVPlayer(url: url)
            attach(next)
            player = next
            paused = false
            next.play()
        } catch {
            gate = error.localizedDescription
        }
    }

    private func attach(_ next: AVPlayer) {
        let interval = CMTime(seconds: 0.25, preferredTimescale: 600)
        timeToken = next.addPeriodicTimeObserver(forInterval: interval, queue: .main) { time in
            pos = time.seconds.isFinite ? time.seconds : 0
            let raw = next.currentItem?.duration.seconds ?? 0
            dur = raw.isFinite ? raw : 0
        }
    }

    private func teardownPlayer() {
        if let timeToken, let player {
            player.removeTimeObserver(timeToken)
        }
        timeToken = nil
        player?.pause()
        player = nil
        pos = 0
        dur = 0
    }

    private func unlock() async {
        do {
            balance = try await APIClient.shared.unlockCoin(type: "video", contentID: contentID, unitID: unitID)
            await checkTicket()
        } catch {
            gate = error.localizedDescription
        }
    }

    private func watchAd() async {
        do {
            _ = try await APIClient.shared.rewardAdUnlock(type: "video", contentID: contentID, unitID: unitID)
            await checkTicket()
        } catch {
            gate = error.localizedDescription
        }
    }

    private func share() async {
        UIPasteboard.general.string = shareLink()
        guard APIClient.shared.isLoggedIn else {
            hint = "链接已复制"
            return
        }
        do {
            let reward = try await APIClient.shared.rewardShare()
            hint = "已复制 +\(reward)"
        } catch {
            hint = error.localizedDescription
        }
    }

    private func shareLink() -> String {
        let host = URL(string: APIClient.shared.baseURL)?.host ?? "127.0.0.1"
        let unit = unitID.addingPercentEncoding(withAllowedCharacters: .urlQueryAllowed) ?? unitID
        return "http://\(host):5174/play/video/\(contentID)?unit=\(unit)"
    }

    private func replay() {
        player?.seek(to: .zero)
        player?.play()
        paused = false
        pos = 0
    }

    private func togglePause() {
        guard let player else { return }
        if player.timeControlStatus == .paused {
            player.play()
            paused = false
        } else {
            player.pause()
            paused = true
        }
    }

    private var swipe: some Gesture {
        DragGesture(minimumDistance: 40)
            .onEnded { value in
                if value.translation.height < -40 {
                    shift(1)
                } else if value.translation.height > 40 {
                    shift(-1)
                }
            }
    }

    private func shift(_ dir: Int) {
        let next = epIndex + dir
        if next < 0 || next >= episodes.count { return }
        epIndex = next
        Task { await checkTicket() }
    }
}
