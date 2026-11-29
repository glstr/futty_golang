import { Link } from 'react-router-dom'
import './Profile.css'

const ENABLE_BABY = import.meta.env.VITE_ENABLE_BABY !== 'false'

function contentHubHomeURL(): string {
  const fromEnv = (import.meta.env.VITE_CONTENTHUB_URL as string | undefined)?.replace(/\/$/, '')
  if (fromEnv) return `${fromEnv}/`
  if (typeof window !== 'undefined' && window.location?.hostname) {
    const proto = window.location.protocol === 'https:' ? 'https:' : 'http:'
    return `${proto}//${window.location.hostname}:5174/`
  }
  return 'http://127.0.0.1:5174/'
}

function Profile() {
  return (
    <div className="profile-container">
      <div className="profile-header">
        <div className="profile-avatar">
          <div className="avatar-circle">
            <span className="avatar-text">我</span>
          </div>
        </div>
        <h1 className="profile-name">作品墙</h1>
        <p className="profile-bio">记录正在发生的作品</p>
      </div>

      <div className="profile-content">
        {ENABLE_BABY && (
          <section className="profile-section baby-entry-card">
            <div className="baby-entry-left">
              <div className="baby-entry-emoji">
                <span className="baby-emoji-main">👶</span>
                <span className="baby-emoji-deco a">🍼</span>
                <span className="baby-emoji-deco b">💕</span>
              </div>
              <div className="baby-entry-text">
                <h2 className="baby-entry-title">宝宝成长手账</h2>
                <p className="baby-entry-desc">记录每一个珍贵的小瞬间，用爱陪伴宝宝慢慢长大 ✨</p>
                <div className="baby-entry-tags">
                  <span className="baby-entry-tag zodiac">生肖·星座自动计算</span>
                  <span className="baby-entry-tag star">精确年龄天级展示</span>
                  <span className="baby-entry-tag">支持多宝宝切换</span>
                </div>
              </div>
            </div>
            <Link to="/baby" className="baby-entry-btn">
              立即开启 →
            </Link>
          </section>
        )}

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🏷️</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">商品与付费</h2>
              <p className="baby-entry-desc">管理单次商品和订阅商品，把要卖的放上付费墙</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">单次支付</span>
                <span className="baby-entry-tag star">订阅</span>
                <span className="baby-entry-tag">Stripe 托管结账</span>
              </div>
            </div>
          </div>
          <Link to="/pay" className="baby-entry-btn">
            去看看 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">⌘</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">AI Coding 工作台</h2>
              <p className="baby-entry-desc">
                七段门禁：需求→技术→执行方案→代码→CR→测试→部署就绪；含项目管理看板
              </p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">七阶段</span>
                <span className="baby-entry-tag star">当前步骤</span>
                <span className="baby-entry-tag">项目管理</span>
              </div>
            </div>
          </div>
          <Link to="/ai-coding" className="baby-entry-btn">
            打开工作台 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🛠️</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">Skill 管理</h2>
              <p className="baby-entry-desc">项目 Skill 列表、添加删除，以及 L0/L1 评分与优化建议</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">展示</span>
                <span className="baby-entry-tag star">增删</span>
                <span className="baby-entry-tag">评分优化</span>
              </div>
            </div>
          </div>
          <Link to="/skills" className="baby-entry-btn">
            打开面板 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🧭</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">代码分层</h2>
              <p className="baby-entry-desc">查看 Go 与 TypeScript 的包在哪一层、谁依赖谁、哪些边违规</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">分层</span>
                <span className="baby-entry-tag star">依赖</span>
                <span className="baby-entry-tag">违规</span>
              </div>
            </div>
          </div>
          <Link to="/code-layers" className="baby-entry-btn">
            打开分层 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">∑</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">公式墙</h2>
              <p className="baby-entry-desc">贴入公式，用图标看变量怎么互相影响，支持编辑与存储</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">贴入</span>
                <span className="baby-entry-tag star">关系图</span>
                <span className="baby-entry-tag">可编辑存储</span>
              </div>
            </div>
          </div>
          <Link to="/formulas" className="baby-entry-btn">
            打开公式墙 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🗺️</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">互动地图</h2>
              <p className="baby-entry-desc">探索河谷，或走一条大约 3 小时以上的森林冒险；也可画地图、做真实导航</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">探索</span>
                <span className="baby-entry-tag star">多人</span>
                <span className="baby-entry-tag">导航</span>
              </div>
            </div>
          </div>
          <Link to="/imap" className="baby-entry-btn">
            进入地图 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📖</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">互动小说</h2>
              <p className="baby-entry-desc">编写故事背景和分支故事线，不同选择走向不同结局</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">背景</span>
                <span className="baby-entry-tag star">选项</span>
                <span className="baby-entry-tag">多结局</span>
              </div>
            </div>
          </div>
          <Link to="/novels" className="baby-entry-btn">
            开始编写 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📊</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">数据收集</h2>
              <p className="baby-entry-desc">短剧经营与大盘、股票日线、指定类型的多平台价格，可立即收集或定时再收集</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">短剧</span>
                <span className="baby-entry-tag star">股票</span>
                <span className="baby-entry-tag">商品</span>
              </div>
            </div>
          </div>
          <Link to="/data-collect" className="baby-entry-btn">
            打开数据页 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">✎</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">个人博客</h2>
              <p className="baby-entry-desc">写文章、发布与阅读，沉淀长文作品；支持修订历史与阅读记录</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">草稿发布</span>
                <span className="baby-entry-tag star">修订历史</span>
                <span className="baby-entry-tag">阅读记录</span>
              </div>
            </div>
          </div>
          <Link to="/blog" className="baby-entry-btn">
            打开博客 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">◈</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">技术信息</h2>
              <p className="baby-entry-desc">
                计算 / 网络 / 存储 / AI 前沿最小集；应用场景、原理、指标、局限与原文链接
              </p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">学术</span>
                <span className="baby-entry-tag star">工业</span>
                <span className="baby-entry-tag">Agent 摘要</span>
              </div>
            </div>
          </div>
          <Link to="/tech-info" className="baby-entry-btn">
            打开雷达 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📖</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">短故事笑话抓取</h2>
              <p className="baby-entry-desc">
                公开 API / 公域源抓取短故事与笑话；可立即获取或定时再抓，查看进度、列表与统计
              </p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">短故事</span>
                <span className="baby-entry-tag star">笑话</span>
                <span className="baby-entry-tag">定时</span>
              </div>
            </div>
          </div>
          <Link to="/story-jokes" className="baby-entry-btn">
            打开抓取页 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📋</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">合同到期提醒</h2>
              <p className="baby-entry-desc">Micro-SaaS：合同 CRUD、到期提醒、CSV 导入导出，免费 20 条门禁</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">提醒</span>
                <span className="baby-entry-tag star">CSV</span>
                <span className="baby-entry-tag">Pro 门禁</span>
              </div>
            </div>
          </div>
          <Link to="/micro-saas" className="baby-entry-btn">
            打开提醒台 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📎</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">网页剪藏</h2>
              <p className="baby-entry-desc">粘贴 URL/标题/正文保存剪藏；免费 50 条；Pro 云同步 mock；含浏览器扩展</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">剪藏</span>
                <span className="baby-entry-tag star">MV3</span>
                <span className="baby-entry-tag">Pro</span>
              </div>
            </div>
          </div>
          <Link to="/web-clipper" className="baby-entry-btn">
            打开剪藏 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🛠️</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">文档转换 DevTool</h2>
              <p className="baby-entry-desc">Markdown → HTML；API Key + 日额度；控制台与 CLI</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">MD</span>
                <span className="baby-entry-tag star">HTML</span>
                <span className="baby-entry-tag">配额</span>
              </div>
            </div>
          </div>
          <Link to="/devtool" className="baby-entry-btn">
            打开 DevTool →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📦</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">效率模板商店</h2>
              <p className="baby-entry-desc">模板目录、模拟解锁、下载 Markdown；免费/完整包门禁</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">模板</span>
                <span className="baby-entry-tag star">解锁</span>
                <span className="baby-entry-tag">下载</span>
              </div>
            </div>
          </div>
          <Link to="/templates" className="baby-entry-btn">
            打开商店 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🧠</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">第二大脑</h2>
              <p className="baby-entry-desc">笔记 CRUD、标签搜索、只读分享；AI Q&A 占位与积分门禁</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">笔记</span>
                <span className="baby-entry-tag star">分享</span>
                <span className="baby-entry-tag">AI</span>
              </div>
            </div>
          </div>
          <Link to="/second-brain" className="baby-entry-btn">
            打开第二大脑 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📰</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">Newsletter</h2>
              <p className="baby-entry-desc">文章 CMS、RSS、邮箱订阅、付费摘要门禁</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">RSS</span>
                <span className="baby-entry-tag star">订阅</span>
                <span className="baby-entry-tag">Paywall</span>
              </div>
            </div>
          </div>
          <Link to="/newsletter" className="baby-entry-btn">
            打开 Newsletter →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🎨</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">UI Kit</h2>
              <p className="baby-entry-desc">按钮/输入/卡片展示、暗色模式、许可档位、静态包下载</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">组件</span>
                <span className="baby-entry-tag star">Dark</span>
                <span className="baby-entry-tag">License</span>
              </div>
            </div>
          </div>
          <Link to="/ui-kit" className="baby-entry-btn">
            打开 UI Kit →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🎮</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">超休闲小游戏</h2>
              <p className="baby-entry-desc">2048 合并、本地存档、假 IAP 去广告/皮肤、每日签到</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">2048</span>
                <span className="baby-entry-tag star">IAP</span>
                <span className="baby-entry-tag">签到</span>
              </div>
            </div>
          </div>
          <Link to="/casual-game" className="baby-entry-btn">
            开始游戏 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🖼️</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">创作者封面工具</h2>
              <p className="baby-entry-desc">模板/上传背景、安全区、Canvas 导出 PNG；Pro 去水印</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">Canvas</span>
                <span className="baby-entry-tag star">16:9</span>
                <span className="baby-entry-tag">水印</span>
              </div>
            </div>
          </div>
          <Link to="/creator-cover" className="baby-entry-btn">
            打开封面工具 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📄</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">AI 简历优化</h2>
              <p className="baby-entry-desc">经历表单结构化重写、历史列表、免费 5 积分；离线 mock</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">简历</span>
                <span className="baby-entry-tag star">积分</span>
                <span className="baby-entry-tag">Mock</span>
              </div>
            </div>
          </div>
          <Link to="/ai-resume" className="baby-entry-btn">
            打开简历优化 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📚</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">课程书柜</h2>
              <p className="baby-entry-desc">课程目录、Markdown 课时、进度勾选、早鸟价展示</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">课程</span>
                <span className="baby-entry-tag star">进度</span>
                <span className="baby-entry-tag">早鸟</span>
              </div>
            </div>
          </div>
          <Link to="/courses" className="baby-entry-btn">
            打开书柜 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">📡</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">关键词情报看板</h2>
              <p className="baby-entry-desc">关键词订阅、HN/种子拉取、今日免费 3 条门禁</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">情报</span>
                <span className="baby-entry-tag star">规则</span>
                <span className="baby-entry-tag">日限额</span>
              </div>
            </div>
          </div>
          <Link to="/intel-radar" className="baby-entry-btn">
            打开情报看板 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">🎬</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">短剧制作台</h2>
              <p className="baby-entry-desc">全流程看板：剧本→资产→分镜→渲染→合成→质检，管控三方工具队列</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">流水线</span>
                <span className="baby-entry-tag star">Mock</span>
                <span className="baby-entry-tag">队列管控</span>
              </div>
            </div>
          </div>
          <Link to="/drama" className="baby-entry-btn">
            打开制作台 →
          </Link>
        </section>

        <section className="profile-section baby-entry-card">
          <div className="baby-entry-left">
            <div className="baby-entry-emoji">
              <span className="baby-emoji-main">▷</span>
            </div>
            <div className="baby-entry-text">
              <h2 className="baby-entry-title">Content Hub</h2>
              <p className="baby-entry-desc">视频与小说分发：主页逛货架，播放页看片、读连载</p>
              <div className="baby-entry-tags">
                <span className="baby-entry-tag zodiac">视频</span>
                <span className="baby-entry-tag star">小说</span>
                <span className="baby-entry-tag">独立应用 :5174</span>
              </div>
            </div>
          </div>
          <a className="baby-entry-btn" href={contentHubHomeURL()} target="_blank" rel="noreferrer">
            打开 Content Hub →
          </a>
        </section>
      </div>
    </div>
  )
}

export default Profile

