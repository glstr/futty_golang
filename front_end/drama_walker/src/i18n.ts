export type Lang = 'zh' | 'en'

const KEY = 'glstr:lang'

const dict = {
  zh: {
    continue: '继续观看',
    forYou: 'For You',
    trending: 'Trend',
    feed: 'Feed',
    newer: '新品',
    banner: '本周主推',
    searchPh: '搜索剧名或标签',
    search: '搜索',
    results: '搜索结果',
    unlock: '解锁本集',
    unlockPack: '解锁剩余付费集',
    speed: '倍速',
    recharge: '去充值',
    vip: '开通 VIP',
    watchAd: '模拟看完',
    share: '分享',
    replay: '重播',
    episodes: '选集',
    login: '登录后解锁',
    splash: '模拟插屏',
    close: '关闭',
    legalRenew: '演示环境不会自动扣款。正式环境在到期前续订。',
    legalRefund: '虚拟商品不退款。',
    notify: '模拟开启通知',
    coins: '金币',
    member: '会员',
  },
  en: {
    continue: 'Continue',
    forYou: 'For You',
    trending: 'Trend',
    feed: 'Feed',
    newer: 'New',
    banner: 'Featured',
    searchPh: 'Search title or tag',
    search: 'Search',
    results: 'Results',
    unlock: 'Unlock',
    unlockPack: 'Unlock remaining',
    speed: 'Speed',
    recharge: 'Top up',
    vip: 'Get VIP',
    watchAd: 'Finish ad',
    share: 'Share',
    replay: 'Replay',
    episodes: 'Episodes',
    login: 'Log in to unlock',
    splash: 'Sample interstitial',
    close: 'Close',
    legalRenew: 'This demo does not auto-charge. A live subscription renews before it ends.',
    legalRefund: 'Virtual goods are not refundable.',
    notify: 'Enable notifications',
    coins: 'Coins',
    member: 'VIP',
  },
} as const

export type CopyKey = keyof typeof dict.zh

export function getLang(): Lang {
  return localStorage.getItem(KEY) === 'en' ? 'en' : 'zh'
}

export function setLang(lang: Lang) {
  localStorage.setItem(KEY, lang)
}

export function t(key: CopyKey): string {
  return dict[getLang()][key]
}
