/** 作品墙分类入口：与 doc/rd/<分类>/ 及 back_end/projects/<分类>/ 对齐 */

export type WallLink =
  | { kind: 'route'; to: string }
  | { kind: 'external'; href: string }

export type WallItem = {
  id: string
  title: string
  desc: string
  tags: string[]
  emoji: string
  link: WallLink
  /** 仅当 VITE_ENABLE_BABY !== 'false' 时展示 */
  requireBaby?: boolean
}

export type WallCategory = {
  slug: string
  title: string
  desc: string
  emoji: string
  tags: string[]
  items: WallItem[]
  /** 分类本身依赖宝宝开关 */
  requireBaby?: boolean
}

function siteURL(envKey: string, port: number): string {
  const fromEnv = (import.meta.env[envKey] as string | undefined)?.replace(/\/$/, '')
  if (fromEnv) return `${fromEnv}/`
  if (typeof window !== 'undefined' && window.location?.hostname) {
    const proto = window.location.protocol === 'https:' ? 'https:' : 'http:'
    return `${proto}//${window.location.hostname}:${port}/`
  }
  return `http://127.0.0.1:${port}/`
}

export function dramaWalkerHomeURL(): string {
  return siteURL('VITE_DRAMA_WALKER_URL', 5174)
}

export function dramaOperationsHomeURL(): string {
  return siteURL('VITE_DRAMA_OPERATIONS_URL', 5175)
}

export const WALL_CATEGORIES: WallCategory[] = [
  {
    slug: 'baby-journal',
    title: '宝宝手账',
    desc: '家庭私密成长记录与陪伴工具',
    emoji: '👶',
    tags: ['手账', '家庭', '成长'],
    requireBaby: true,
    items: [
      {
        id: 'baby',
        title: '宝宝成长手账',
        desc: '记录每一个珍贵的小瞬间，用爱陪伴宝宝慢慢长大',
        tags: ['生肖·星座', '多宝宝', '时间线'],
        emoji: '👶',
        link: { kind: 'route', to: '/baby' },
        requireBaby: true,
      },
    ],
  },
  {
    slug: 'drama_walker',
    title: '内容分发 / 变现',
    desc: '用户端 drama_walker，配置收在 drama_operations',
    emoji: '▷',
    tags: ['分发', '变现'],
    items: [
      {
        id: 'drama_walker',
        title: 'drama_walker',
        desc: '用户端：货架、播放、付费与增长',
        tags: ['用户端', ':5174'],
        emoji: '▷',
        link: { kind: 'external', href: '' },
      },
      {
        id: 'drama_operations',
        title: 'drama_operations',
        desc: '商品与付费模板、广告、画像、推荐与页面展示',
        tags: ['配置', ':5175'],
        emoji: '🛠️',
        link: { kind: 'external', href: '' },
      },
    ],
  },
  {
    slug: 'drama_maker',
    title: '内容制作',
    desc: '短剧台、互动小说/地图、内容后台与抓取',
    emoji: '🎬',
    tags: ['制作', '编辑'],
    items: [
      {
        id: 'drama',
        title: '短剧制作台',
        desc: '剧本→资产→分镜→渲染→合成→质检全流程看板',
        tags: ['流水线', 'Mock', '队列'],
        emoji: '🎬',
        link: { kind: 'route', to: '/drama' },
      },
      {
        id: 'novels',
        title: '互动小说',
        desc: '编写背景与分支故事线，不同选择不同结局',
        tags: ['背景', '选项', '多结局'],
        emoji: '📖',
        link: { kind: 'route', to: '/novels' },
      },
      {
        id: 'imap',
        title: '互动地图',
        desc: '探索地图、多人同图、画地图与真实导航',
        tags: ['探索', '多人', '导航'],
        emoji: '🗺️',
        link: { kind: 'route', to: '/imap' },
      },
      {
        id: 'story-jokes',
        title: '短故事笑话抓取',
        desc: '公开源抓取短故事与笑话，看进度与统计',
        tags: ['短故事', '笑话', '定时'],
        emoji: '😄',
        link: { kind: 'route', to: '/story-jokes' },
      },
    ],
  },
  {
    slug: 'drama_seller',
    title: '分销',
    desc: '分销能力占位，暂无作品',
    emoji: '🛒',
    tags: ['分销', '占位'],
    items: [],
  },
  {
    slug: 'ai-workbench',
    title: 'AI 工作台',
    desc: 'Skill、AI 工作流与知识沉淀',
    emoji: '⌘',
    tags: ['Skill', '工作流', '知识库'],
    items: [
      {
        id: 'ai-coding',
        title: 'AI Coding 工作台',
        desc: '需求→技术→方案→代码→CR→测试→部署就绪门禁',
        tags: ['七阶段', '看板'],
        emoji: '⌘',
        link: { kind: 'route', to: '/ai-coding' },
      },
      {
        id: 'skills',
        title: 'Skill 管理',
        desc: 'Skill 列表、增删与 L0/L1 评分优化',
        tags: ['展示', '评分'],
        emoji: '🛠️',
        link: { kind: 'route', to: '/skills' },
      },
      {
        id: 'second-brain',
        title: '第二大脑',
        desc: '笔记 CRUD、标签搜索、分享与 AI Q&A 占位',
        tags: ['笔记', '分享', 'AI'],
        emoji: '🧠',
        link: { kind: 'route', to: '/second-brain' },
      },
    ],
  },
  {
    slug: 'data-display',
    title: '数据获取和展示',
    desc: '采集、存储、实验与分层可视化',
    emoji: '📊',
    tags: ['采集', '展示', '实验'],
    items: [
      {
        id: 'data-collect',
        title: '数据收集',
        desc: '短剧经营、股票日线、多平台价格，可定时再收集',
        tags: ['短剧', '股票', '商品'],
        emoji: '📊',
        link: { kind: 'route', to: '/data-collect' },
      },
      {
        id: 'code-layers',
        title: '代码分层',
        desc: 'Go / TS 包分层、依赖与违规边',
        tags: ['分层', '依赖', '违规'],
        emoji: '🧭',
        link: { kind: 'route', to: '/code-layers' },
      },
      {
        id: 'data-display',
        title: '文件数据展示',
        desc: '本地文件与结构化数据浏览',
        tags: ['文件', '展示'],
        emoji: '📁',
        link: { kind: 'route', to: '/data-display' },
      },
      {
        id: 'ab',
        title: 'A/B 实验平台',
        desc: '分层、实验、白名单与报表',
        tags: ['实验', '分流'],
        emoji: '⚗️',
        link: { kind: 'route', to: '/ab' },
      },
      {
        id: 'material',
        title: '素材展示',
        desc: '素材上传与展示',
        tags: ['素材'],
        emoji: '🖼️',
        link: { kind: 'route', to: '/tools/material' },
      },
      {
        id: 'es-storage',
        title: 'ES 存储',
        desc: 'Elasticsearch 存储与检索演示',
        tags: ['ES'],
        emoji: '🔎',
        link: { kind: 'route', to: '/tools/es-storage' },
      },
    ],
  },
  {
    slug: 'frontier-intel',
    title: '前沿信息获取',
    desc: '技术雷达与关键词情报',
    emoji: '📡',
    tags: ['雷达', '情报'],
    items: [
      {
        id: 'tech-info',
        title: '技术信息雷达',
        desc: '计算 / 网络 / 存储 / AI 前沿条目与五维摘要',
        tags: ['学术', '工业', 'Agent'],
        emoji: '◈',
        link: { kind: 'route', to: '/tech-info' },
      },
      {
        id: 'intel-radar',
        title: '关键词情报看板',
        desc: '关键词订阅、HN/种子拉取与日限额',
        tags: ['情报', '规则'],
        emoji: '📡',
        link: { kind: 'route', to: '/intel-radar' },
      },
    ],
  },
  {
    slug: 'wechat-minigame',
    title: '微信小游戏',
    desc: '超休闲玩法与变现演示',
    emoji: '🎮',
    tags: ['小游戏', 'IAP'],
    items: [
      {
        id: 'casual-game',
        title: '超休闲小游戏',
        desc: '2048 合并、本地存档、假 IAP 与每日签到',
        tags: ['2048', 'IAP', '签到'],
        emoji: '🎮',
        link: { kind: 'route', to: '/casual-game' },
      },
    ],
  }
]

export function getWallCategory(slug: string): WallCategory | undefined {
  return WALL_CATEGORIES.find((c) => c.slug === slug)
}

export function resolveItemLink(item: WallItem): WallLink {
  if (item.link.kind === 'external' && item.id === 'drama_walker') {
    return { kind: 'external', href: dramaWalkerHomeURL() }
  }
  if (item.link.kind === 'external' && item.id === 'drama_operations') {
    return { kind: 'external', href: dramaOperationsHomeURL() }
  }
  return item.link
}

export function visibleCategories(enableBaby: boolean): WallCategory[] {
  return WALL_CATEGORIES.filter((c) => enableBaby || !c.requireBaby).map((c) => ({
    ...c,
    items: c.items.filter((it) => enableBaby || !it.requireBaby),
  }))
}
