import { useEffect, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { portraitApi } from './api'
import type { Detail, Segment, Summary } from './api'
import './Portrait.css'

const nav = [
  ['/portrait', '用户'],
  ['/portrait/segments', '人群'],
]

const eventTypes = [
  ['open', '打开'],
  ['play', '播放'],
  ['pay_coin', '金币付费'],
  ['subscribe', '开通会员'],
  ['ad_unlock', '广告解锁'],
  ['follow', '追剧'],
]

const genres = ['甜宠', '逆袭', '悬疑', '战神', '古装']
const lives = ['', '新客', '活跃', '沉默', '流失']
const pays = ['', '未付费', '金币用户', '会员']

function needsGenre(type: string) {
  return type === 'play' || type === 'follow'
}

export default function PortraitPage() {
  const loc = useLocation()
  const [err, setErr] = useState('')
  return (
    <div className="pt-page">
      <h1>用户画像</h1>
      <nav className="pt-nav">
        {nav.map(([to, label]) => (
          <Link key={to} to={to} className={loc.pathname === to ? 'active' : ''}>
            {label}
          </Link>
        ))}
      </nav>
      {err && <p className="pt-error">{err}</p>}
      {loc.pathname === '/portrait' && <UserList onError={setErr} />}
      {loc.pathname.startsWith('/portrait/user/') && (
        <UserDetail userId={decodeURIComponent(loc.pathname.slice('/portrait/user/'.length))} onError={setErr} />
      )}
      {loc.pathname === '/portrait/segments' && <Segments onError={setErr} />}
    </div>
  )
}

function UserList({ onError }: { onError: (s: string) => void }) {
  const [q, setQ] = useState('')
  const [users, setUsers] = useState<Summary[] | null>(null)
  const load = (query: string) => {
    portraitApi.users(query).then((r) => {
      setUsers(r.users || [])
      onError('')
    }).catch((e) => onError(e.message))
  }
  useEffect(() => { load('') }, [])
  return (
    <>
      <div className="pt-actions">
        <input value={q} placeholder="搜索姓名或编号" onChange={(e) => setQ(e.target.value)} />
        <button type="button" onClick={() => load(q)}>搜索</button>
        <button
          type="button"
          onClick={() => {
            if (!window.confirm('恢复演示数据会清掉后来追加的行为和手工标签')) return
            portraitApi.reset().then(() => load(q)).catch((e) => onError(e.message))
          }}
        >
          恢复演示数据
        </button>
      </div>
      {users && users.length === 0 && <p className="pt-note">没有匹配的用户</p>}
      <table className="pt-table">
        <thead>
          <tr>
            <th>姓名</th><th>城市</th><th>语言</th><th>生命周期</th><th>付费身份</th><th>兴趣</th>
          </tr>
        </thead>
        <tbody>
          {(users || []).map((u) => (
            <tr key={u.id}>
              <td><Link to={`/portrait/user/${u.id}`}>{u.name}</Link></td>
              <td>{u.city}</td>
              <td>{u.language}</td>
              <td>{u.lifecycle}</td>
              <td>{u.pay_status}</td>
              <td>{u.interest}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </>
  )
}

function UserDetail({ userId, onError }: { userId: string; onError: (s: string) => void }) {
  const [detail, setDetail] = useState<Detail | null>(null)
  const [tag, setTag] = useState('')
  const [type, setType] = useState('play')
  const [genre, setGenre] = useState('甜宠')
  const load = () => {
    portraitApi.user(userId).then((r) => {
      setDetail(r.detail)
      onError('')
    }).catch((e) => onError(e.message))
  }
  useEffect(() => { load() }, [userId])
  if (!detail) return <p className="pt-note">正在读取</p>
  const u = detail.user
  const t = detail.tags
  return (
    <div>
      <div className="pt-card">
        <h2>{u.name}</h2>
        <p className="pt-meta">
          <span>{u.gender}</span>
          <span>{u.age_band}</span>
          <span>{u.city}</span>
          <span>{u.language}</span>
          <span>{u.device}</span>
          <span>{u.channel}</span>
        </p>
      </div>
      <div className="pt-card">
        <h2>规则标签</h2>
        <div className="pt-tags">
          <span>生命周期 {t.lifecycle}</span>
          <span>付费身份 {t.pay_status}</span>
          <span>兴趣 {t.interest}</span>
          <span>解锁习惯 {t.unlock_habit}</span>
          <span>活跃时段 {t.active_slot}</span>
        </div>
      </div>
      <div className="pt-card">
        <h2>手工标签</h2>
        <div className="pt-tags">
          {(detail.manual_tags || []).map((name) => (
            <span key={name}>
              {name}{' '}
              <button type="button" onClick={() => portraitApi.tag(u.id, name, 'remove').then((r) => setDetail(r.detail)).catch((e) => onError(e.message))}>
                取消
              </button>
            </span>
          ))}
          {(detail.manual_tags || []).length === 0 && <span>还没有手工标签</span>}
        </div>
        <div className="pt-row">
          <input value={tag} placeholder="1 到 12 个字" onChange={(e) => setTag(e.target.value)} />
          <button
            type="button"
            onClick={() => portraitApi.tag(u.id, tag, 'add').then((r) => {
              setDetail(r.detail)
              setTag('')
              onError('')
            }).catch((e) => onError(e.message))}
          >
            添加
          </button>
        </div>
      </div>
      <div className="pt-card">
        <h2>记一笔行为</h2>
        <div className="pt-row">
          <select value={type} onChange={(e) => setType(e.target.value)}>
            {eventTypes.map(([v, label]) => <option key={v} value={v}>{label}</option>)}
          </select>
          {needsGenre(type) && (
            <select value={genre} onChange={(e) => setGenre(e.target.value)}>
              {genres.map((g) => <option key={g} value={g}>{g}</option>)}
            </select>
          )}
          <button
            type="button"
            onClick={() => portraitApi.event(u.id, type, needsGenre(type) ? genre : '').then((r) => {
              setDetail(r.detail)
              onError('')
            }).catch((e) => onError(e.message))}
          >
            记录
          </button>
        </div>
      </div>
      <div className="pt-card">
        <h2>最近行为</h2>
        {(detail.events || []).length === 0 && <p className="pt-note">还没有行为</p>}
        <ul>
          {(detail.events || []).map((e, i) => <li key={`${e.at}-${i}`}>{e.text}</li>)}
        </ul>
      </div>
    </div>
  )
}

function Segments({ onError }: { onError: (s: string) => void }) {
  const nav = useNavigate()
  const [list, setList] = useState<Segment[]>([])
  const [openId, setOpenId] = useState('')
  const [members, setMembers] = useState<Summary[]>([])
  const [name, setName] = useState('')
  const [lifecycle, setLifecycle] = useState('')
  const [pay, setPay] = useState('')
  const [interest, setInterest] = useState('')
  const [missing, setMissing] = useState('')
  const load = () => portraitApi.segments().then((r) => setList(r.segments || [])).catch((e) => onError(e.message))
  useEffect(() => { load() }, [])
  const open = (id: string) => {
    portraitApi.segment(id).then((r) => {
      setOpenId(id)
      setMembers(r.members || [])
      setMissing('')
      onError('')
    }).catch((e) => {
      setOpenId('')
      setMembers([])
      setMissing(e.message)
    })
  }
  return (
    <>
      <form
        className="pt-form"
        onSubmit={(e) => {
          e.preventDefault()
          portraitApi.saveSegment({
            name, lifecycle, pay_status: pay, interest, language: '', city: '',
          }).then((r) => {
            setName('')
            setOpenId(r.segment.id)
            setMembers(r.members || [])
            load()
            onError('')
          }).catch((err) => onError(err.message))
        }}
      >
        <input value={name} placeholder="人群名称" onChange={(e) => setName(e.target.value)} />
        <div className="pt-row">
          <select value={lifecycle} onChange={(e) => setLifecycle(e.target.value)}>
            {lives.map((v) => <option key={v || 'any'} value={v}>{v || '生命周期不限'}</option>)}
          </select>
          <select value={pay} onChange={(e) => setPay(e.target.value)}>
            {pays.map((v) => <option key={v || 'any'} value={v}>{v || '付费不限'}</option>)}
          </select>
          <select value={interest} onChange={(e) => setInterest(e.target.value)}>
            <option value="">兴趣不限</option>
            <option value="未形成兴趣">未形成兴趣</option>
            {genres.map((g) => <option key={g} value={g}>{g}</option>)}
          </select>
          <button type="submit">保存人群</button>
        </div>
      </form>
      {list.map((s) => (
        <div className="pt-card" key={s.id}>
          <h2>{s.name}</h2>
          <p className="pt-meta">
            <span>{s.lifecycle || '生命周期不限'}</span>
            <span>{s.pay_status || '付费不限'}</span>
            <span>{s.interest || '兴趣不限'}</span>
            <span>{s.count} 人</span>
          </p>
          <div className="pt-actions">
            <button type="button" onClick={() => open(s.id)}>查看名单</button>
            <button
              type="button"
              onClick={() => portraitApi.deleteSegment(s.id).then(() => {
                if (openId === s.id) {
                  setOpenId('')
                  setMembers([])
                  setMissing('找不到这个人群')
                }
                load()
              }).catch((e) => onError(e.message))}
            >
              删除
            </button>
          </div>
        </div>
      ))}
      {missing && <p className="pt-note">{missing}</p>}
      {openId && (
        <table className="pt-table">
          <tbody>
            {members.map((m) => (
              <tr key={m.id}>
                <td><button type="button" onClick={() => nav(`/portrait/user/${m.id}`)}>{m.name}</button></td>
                <td>{m.lifecycle}</td>
                <td>{m.pay_status}</td>
                <td>{m.interest}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}
