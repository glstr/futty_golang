import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { recommendApi } from './api'
import type { RecCard, RecItem, Weights } from './api'
import './Recommend.css'

const USER_KEY = 'recommend_user'

const nav = [
  ['/recommend', '首页'],
  ['/recommend/profile', '画像'],
  ['/recommend/activity', '行为'],
  ['/recommend/items', '物品'],
  ['/recommend/ops', '运营'],
  ['/recommend/metrics', '看板'],
  ['/recommend/replay', '回放'],
]

function useUser() {
  const [userId, setUserId] = useState(localStorage.getItem(USER_KEY) || 'u_newbie')
  const [users, setUsers] = useState<{ id: string; name: string }[]>([])
  useEffect(() => {
    recommendApi.users().then((r) => setUsers(r.users || [])).catch(() => setUsers([]))
  }, [])
  const choose = (id: string) => {
    localStorage.setItem(USER_KEY, id)
    setUserId(id)
  }
  return { userId, users, choose }
}

export default function RecommendPage() {
  const loc = useLocation()
  const { userId, users, choose } = useUser()
  const [err, setErr] = useState('')
  const name = users.find((u) => u.id === userId)?.name || userId

  return (
    <div className="rec-page">
      <h1>简易推荐</h1>
      <div className="rec-users">
        {users.map((u) => (
          <button key={u.id} className={u.id === userId ? 'active' : ''} onClick={() => choose(u.id)} type="button">
            {u.name}
          </button>
        ))}
        <button
          type="button"
          onClick={() => {
            recommendApi.reset(userId).then(() => window.location.reload()).catch((e) => setErr(e.message))
          }}
        >
          从零开始
        </button>
      </div>
      <nav className="rec-nav">
        {nav.map(([to, label]) => (
          <Link key={to} to={to} className={loc.pathname === to ? 'active' : ''}>
            {label}
          </Link>
        ))}
      </nav>
      <p className="rec-meta">当前用户：{name}</p>
      {err && <p className="rec-error">{err}</p>}
      {loc.pathname.startsWith('/recommend/item/') && <Detail userId={userId} onError={setErr} />}
      {loc.pathname.startsWith('/recommend/c/') && <Feed userId={userId} scene="category" onError={setErr} />}
      {loc.pathname === '/recommend' && <Feed userId={userId} scene="home" onError={setErr} />}
      {loc.pathname === '/recommend/profile' && <ProfileView userId={userId} onError={setErr} />}
      {loc.pathname === '/recommend/activity' && <ActivityView userId={userId} onError={setErr} />}
      {loc.pathname === '/recommend/items' && <ItemsView onError={setErr} />}
      {loc.pathname === '/recommend/ops' && <OpsView onError={setErr} />}
      {loc.pathname === '/recommend/metrics' && <MetricsView onError={setErr} />}
      {loc.pathname === '/recommend/replay' && <ReplayView userId={userId} onError={setErr} />}
    </div>
  )
}

const feedOnce = new Set<string>()

function Feed({ userId, scene, onError }: { userId: string; scene: 'home' | 'category'; onError: (s: string) => void }) {
  const loc = useLocation()
  const category = scene === 'category' ? decodeURIComponent(loc.pathname.split('/').pop() || '') : ''
  const [cards, setCards] = useState<RecCard[]>([])
  const [trace, setTrace] = useState<RecCard[]>([])
  const [notice, setNotice] = useState('')
  const [open, setOpen] = useState(false)
  const [exclude, setExclude] = useState<string[]>([])
  const [tick, setTick] = useState(0)

  const load = useCallback(() => {
    const onceKey = `${userId}|${scene}|${category}|${exclude.join(',')}|${tick}`
    if (feedOnce.has(onceKey)) return
    feedOnce.add(onceKey)
    recommendApi
      .feed({ user_id: userId, scene, category, exclude })
      .then((r) => {
        setCards(r.cards || [])
        setTrace(r.trace || [])
        setNotice(r.notice || '')
        onError('')
        ;(r.cards || []).forEach((c, i) => {
          recommendApi.event({
            user_id: userId,
            item_id: c.item.id,
            type: 'expose',
            scene,
            position: i + 1,
            channel: c.main,
          }).catch(() => undefined)
        })
      })
      .catch((e) => {
        feedOnce.delete(onceKey)
        onError(e.message)
      })
  }, [userId, scene, category, exclude, tick, onError])

  useEffect(() => {
    load()
  }, [load, tick])

  return (
    <section>
      <div className="rec-actions">
        <button
          type="button"
          onClick={() => setExclude((cards || []).map((c) => c.item.id))}
        >
          换一批
        </button>
        <button type="button" onClick={() => { setExclude([]); setTick((n) => n + 1) }}>
          刷新
        </button>
        <button type="button" onClick={() => setOpen((v) => !v)}>
          推荐明细
        </button>
      </div>
      {notice && <p className="rec-note">{notice}</p>}
      {cards.map((c) => (
        <Card
          key={c.item.id}
          card={c}
          onDislike={() => {
            recommendApi
              .event({ user_id: userId, item_id: c.item.id, type: 'dislike', scene, channel: c.main })
              .then(() => setCards((list) => list.filter((x) => x.item.id !== c.item.id)))
              .catch((e) => onError(e.message))
          }}
        />
      ))}
      {open && <Trace rows={trace} />}
    </section>
  )
}

function Card({ card, onDislike }: { card: RecCard; onDislike?: () => void }) {
  return (
    <article className="rec-card">
      <h2>
        <Link to={`/recommend/item/${card.item.id}`}>{card.item.title}</Link>
      </h2>
      <div className="rec-meta">
        <Link to={`/recommend/c/${encodeURIComponent(card.item.category)}`}>{card.item.category}</Link>
        <span>{(card.item.tags || []).join(' / ')}</span>
        <span>最终分 {card.final.toFixed(2)}</span>
      </div>
      <div className="rec-reason">{card.reason}</div>
      {onDislike && (
        <div className="rec-actions">
          <button type="button" onClick={onDislike}>不感兴趣</button>
        </div>
      )}
    </article>
  )
}

function Trace({ rows }: { rows: RecCard[] }) {
  return (
    <table className="rec-table">
      <thead>
        <tr>
          <th>#</th><th>标题</th><th>热门</th><th>最新</th><th>内容</th><th>协同</th><th>最终分</th><th>主路</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((r, i) => (
          <tr key={r.item.id}>
            <td>{i + 1}</td>
            <td>{r.item.title}</td>
            <td>{r.scores.hot_hit ? r.scores.hot.toFixed(2) : '—'}</td>
            <td>{r.scores.latest_hit ? r.scores.latest.toFixed(2) : '—'}</td>
            <td>{r.scores.content_hit ? r.scores.content.toFixed(2) : '—'}</td>
            <td>{r.scores.cf_hit ? r.scores.cf.toFixed(2) : '—'}</td>
            <td>{r.final.toFixed(2)}</td>
            <td>{r.reason}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

function Detail({ userId, onError }: { userId: string; onError: (s: string) => void }) {
  const loc = useLocation()
  const id = loc.pathname.split('/').pop() || ''
  const [item, setItem] = useState<RecItem | null>(null)
  const [cards, setCards] = useState<RecCard[]>([])
  useEffect(() => {
    if (!id) return
    recommendApi.event({ user_id: userId, item_id: id, type: 'click', scene: 'home' }).catch(() => undefined)
    recommendApi.items().then((r) => setItem((r.items || []).find((it) => it.id === id) || null)).catch((e) => onError(e.message))
    recommendApi.feed({ user_id: userId, scene: 'similar', anchor_id: id }).then((r) => {
      setCards(r.cards || [])
      onError('')
    }).catch((e) => onError(e.message))
  }, [id, userId, onError])

  return (
    <section>
      {item && (
        <article className="rec-card">
          <h2>{item.title}</h2>
          <div className="rec-meta">
            <span>{item.category}</span>
            <span>{(item.tags || []).join(' / ')}</span>
            <span>{item.online ? '在架' : '下架'}</span>
          </div>
          <div className="rec-actions">
            <button
              type="button"
              onClick={() => recommendApi.event({ user_id: userId, item_id: id, type: 'like', scene: 'similar' }).catch((e) => onError(e.message))}
            >
              喜欢
            </button>
          </div>
        </article>
      )}
      <h2>看了又看</h2>
      {cards.map((c) => (
        <div key={c.item.id}>
          <Card card={c} />
          <Explain card={c} />
        </div>
      ))}
    </section>
  )
}

function Explain({ card }: { card: RecCard }) {
  const s = card.scores
  return (
    <p className="rec-meta">
      解释：热门 {s.hot_hit ? s.hot.toFixed(2) : '未召回'}，最新 {s.latest_hit ? s.latest.toFixed(2) : '未召回'}，
      内容 {s.content_hit ? s.content.toFixed(2) : '未召回'}，协同 {s.cf_hit ? s.cf.toFixed(2) : '未召回'}，
      最终分 {card.final.toFixed(2)}，主路 {card.reason}
    </p>
  )
}

function ProfileView({ userId, onError }: { userId: string; onError: (s: string) => void }) {
  const [text, setText] = useState('加载中')
  useEffect(() => {
    recommendApi.profile(userId).then((r) => {
      const p = r.profile
      if (!p || p.empty) {
        setText('还没有兴趣')
        return
      }
      const pos = [...(p.categories || []), ...(p.tags || [])].map((x) => `${x.name} ${x.weight}`).join('，')
      const neg = [...(p.neg_categories || []), ...(p.neg_tags || [])].join('，')
      setText(`正向：${pos || '无'}。负向：${neg || '无'}`)
    }).catch((e) => onError(e.message))
  }, [userId, onError])
  return <p>{text}</p>
}

function ActivityView({ userId, onError }: { userId: string; onError: (s: string) => void }) {
  const [rows, setRows] = useState<{ id: number; type: string; title: string; scene: string; at: number }[]>([])
  useEffect(() => {
    recommendApi.activity(userId).then((r) => setRows(r.list || [])).catch((e) => onError(e.message))
  }, [userId, onError])
  return (
    <table className="rec-table">
      <thead><tr><th>时间</th><th>行为</th><th>物品</th><th>场景</th></tr></thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.id}>
            <td>{new Date(r.at).toLocaleString()}</td>
            <td>{r.type}</td>
            <td>{r.title}</td>
            <td>{r.scene}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

function ItemsView({ onError }: { onError: (s: string) => void }) {
  const [items, setItems] = useState<RecItem[]>([])
  const [title, setTitle] = useState('')
  const [category, setCategory] = useState('科幻')
  const [tags, setTags] = useState('科幻')
  const load = () => recommendApi.items().then((r) => setItems(r.items || [])).catch((e) => onError(e.message))
  useEffect(() => { load() }, [])
  return (
    <section>
      <form
        className="rec-form"
        onSubmit={(e) => {
          e.preventDefault()
          recommendApi.saveItem({ title, category, tags: tags.split(/[,，\s]+/).filter(Boolean), online: true })
            .then(() => { setTitle(''); load() })
            .catch((err) => onError(err.message))
        }}
      >
        <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="标题" />
        <input value={category} onChange={(e) => setCategory(e.target.value)} placeholder="类目" />
        <input value={tags} onChange={(e) => setTags(e.target.value)} placeholder="标签，用空格分开" />
        <button type="submit">上架新物品</button>
      </form>
      {items.map((it) => (
        <article key={it.id} className="rec-card">
          <h2>{it.title}</h2>
          <div className="rec-meta"><span>{it.category}</span><span>{it.online ? '在架' : '下架'}</span></div>
          <div className="rec-actions">
            <button type="button" onClick={() => recommendApi.setStatus(it.id, !it.online).then(load).catch((e) => onError(e.message))}>
              {it.online ? '下架' : '上架'}
            </button>
          </div>
        </article>
      ))}
    </section>
  )
}

function OpsView({ onError }: { onError: (s: string) => void }) {
  const [w, setW] = useState<Weights>({ hot: 0.35, latest: 0.15, content: 0.3, cf: 0.2 })
  const [items, setItems] = useState<RecItem[]>([])
  const [itemId, setItemId] = useState('')
  const [pos, setPos] = useState(1)
  useEffect(() => {
    recommendApi.weights().then((r) => setW(r.weights)).catch((e) => onError(e.message))
    recommendApi.items().then((r) => setItems(r.items || [])).catch((e) => onError(e.message))
  }, [onError])
  const fields: (keyof Weights)[] = ['hot', 'latest', 'content', 'cf']
  const label: Record<keyof Weights, string> = { hot: '热门', latest: '最新', content: '内容', cf: '协同' }
  return (
    <section>
      <form
        className="rec-form"
        onSubmit={(e) => {
          e.preventDefault()
          recommendApi.setWeights(w).catch((err) => onError(err.message))
        }}
      >
        {fields.map((k) => (
          <label key={k}>
            {label[k]}
            <input type="number" min={0} max={1} step={0.05} value={w[k]} onChange={(e) => setW({ ...w, [k]: Number(e.target.value) })} />
          </label>
        ))}
        <button type="submit">保存权重</button>
      </form>
      <form
        className="rec-form"
        onSubmit={(e) => {
          e.preventDefault()
          recommendApi.setPin(itemId, pos).catch((err) => onError(err.message))
        }}
      >
        <select value={itemId} onChange={(e) => setItemId(e.target.value)}>
          <option value="">选择物品</option>
          {items.filter((it) => it.online).map((it) => <option key={it.id} value={it.id}>{it.title}</option>)}
        </select>
        <input type="number" min={1} max={10} value={pos} onChange={(e) => setPos(Number(e.target.value))} />
        <button type="submit">置顶到该位置</button>
        <button type="button" onClick={() => itemId && recommendApi.setBlack(itemId, true).catch((err) => onError(err.message))}>拉黑</button>
        <button type="button" onClick={() => itemId && recommendApi.setBlack(itemId, false).catch((err) => onError(err.message))}>取消拉黑</button>
      </form>
    </section>
  )
}

function MetricsView({ onError }: { onError: (s: string) => void }) {
  const [text, setText] = useState('')
  useEffect(() => {
    recommendApi.metrics().then((r) => {
      const m = r.metrics
      const ctr = m.ctr == null ? '—' : `${Math.round(m.ctr * 1000) / 10}%`
      const ch = (m.by_channel || []).map((c) => `${c.channel} ${c.expose}`).join('，')
      setText(`日期 ${m.day}，曝光 ${m.expose}，点击 ${m.click}，点击率 ${ctr}，覆盖率 ${m.coverage}。分路：${ch || '无'}`)
    }).catch((e) => onError(e.message))
  }, [onError])
  return <p>{text}</p>
}

function ReplayView({ userId, onError }: { userId: string; onError: (s: string) => void }) {
  const nav = useNavigate()
  const [text, setText] = useState('')
  const run = useMemo(() => () => {
    recommendApi.replay(userId).then((r) => {
      setText(`留出「${r.held_title}」。前 10：${(r.titles || []).join('、') || '无'}。${r.hit ? '命中' : '未命中'}`)
      onError('')
    }).catch((e) => onError(e.message))
  }, [userId, onError])
  return (
    <section>
      <button type="button" onClick={run}>回放当前用户</button>
      <p>{text}</p>
      <button type="button" onClick={() => nav('/recommend')}>返回首页</button>
    </section>
  )
}
