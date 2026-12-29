import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { novelAPI, type NovelDoc, type NovelEffect, type NovelNode } from '../../config/api'
import NovelPlay from './NovelPlay'
import NovelStoryMapView from './NovelStoryMap'
import './InteractiveNovel.css'

const tones = ['轻松', '悬疑', '恋爱', '奇幻', '其他']
type Tab = '背景' | '角色' | '章节' | '数值' | '节点' | '地图' | '总览' | '试玩'

const emptyNovel = (id: string): NovelDoc => ({
  id,
  title: '',
  summary: '',
  world: '',
  tone: '其他',
  characters: [],
  chapters: [],
  stats: [],
  nodes: [],
  story_map: null,
})

function normalizeDoc(r: NovelDoc): NovelDoc {
  return {
    ...emptyNovel(r.id),
    ...r,
    characters: r.characters || [],
    chapters: r.chapters || [],
    stats: r.stats || [],
    story_map: r.story_map || null,
    nodes: (r.nodes || []).map((n) => ({
      ...{
        speaker_id: '', far_url: '', fore_url: '', portrait_l: '', portrait_c: '', portrait_r: '',
        inherit_visual: false, effects: [], jump_id: '', call_id: '', end_call: false, force_save: false,
        return_title: false, note: '', bgm: '', stop_bgm: false,
        sfx: '', weather: 'none', pause_ms: 0, flash: false, flash_color: '', shake: false, shake_level: 3,
        unlock_cg: false, unlock_bgm: false,
      },
      ...n,
      effects: n.effects || [],
      choices: (n.choices || []).map((c) => ({ ...c, effects: c.effects || [] })),
    })),
  }
}

function refsTo(doc: NovelDoc, targetId: string): string[] {
  const names: string[] = []
  for (const n of doc.nodes) {
    for (const ch of n.choices) {
      if (ch.target_id === targetId) names.push(`「${n.title || '未命名'}」的选项「${ch.text || '图片选项'}」`)
    }
    if (n.jump_id === targetId) names.push(`「${n.title || '未命名'}」的跳转`)
    if (n.call_id === targetId) names.push(`「${n.title || '未命名'}」的呼叫子剧情`)
    if (n.branch?.then_id === targetId || n.branch?.else_id === targetId) {
      names.push(`「${n.title || '未命名'}」的条件分歧`)
    }
  }
  return names
}

function EffectsEditor({
  effects,
  stats,
  onChange,
}: {
  effects: NovelEffect[]
  stats: NovelDoc['stats']
  onChange: (next: NovelEffect[]) => void
}) {
  const list = effects.length ? effects : []
  return (
    <div className="nv-effects">
      {list.map((ef, i) => (
        <div key={i} className="nv-row">
          <select
            value={ef.stat_id}
            onChange={(e) => {
              const next = [...list]
              next[i] = { ...ef, stat_id: e.target.value }
              onChange(next.filter((x) => x.stat_id))
            }}
          >
            <option value="">选择数值</option>
            {stats.filter((s) => s.id).map((s) => (
              <option key={s.id} value={s.id}>{s.name}</option>
            ))}
          </select>
          <select
            value={ef.op}
            onChange={(e) => {
              const next = [...list]
              next[i] = { ...ef, op: e.target.value as 'add' | 'sub' | 'set' }
              onChange(next)
            }}
          >
            <option value="add">加</option>
            <option value="sub">减</option>
            <option value="set">设为</option>
          </select>
          <input
            type="number"
            value={ef.value}
            onChange={(e) => {
              const next = [...list]
              next[i] = { ...ef, value: Number(e.target.value) }
              onChange(next)
            }}
          />
          <button type="button" onClick={() => onChange(list.filter((_, j) => j !== i))}>删除</button>
        </div>
      ))}
      {list.length < 3 && (
        <button
          type="button"
          className="nv-btn ghost"
          onClick={() => onChange([...list, { stat_id: stats[0]?.id || '', op: 'add', value: 1 }])}
        >
          添加数值变化（最多 3 个）
        </button>
      )}
    </div>
  )
}

export default function NovelEditor() {
  const { id = '' } = useParams()
  const [tab, setTab] = useState<Tab>('背景')
  const [doc, setDoc] = useState<NovelDoc | null>(null)
  const [savedPlay, setSavedPlay] = useState<NovelDoc | null>(null)
  const [dirty, setDirty] = useState(false)
  const [nodeId, setNodeId] = useState('')
  const [msg, setMsg] = useState('')
  const [entryNodeId, setEntryNodeId] = useState<string | undefined>()
  const [findText, setFindText] = useState('')
  const [replaceText, setReplaceText] = useState('')

  useEffect(() => {
    void novelAPI.detail(id).then((r) => {
      if (r.error_code !== 0 || !r.id) {
        setMsg(r.error_msg || '作品不存在')
        return
      }
      const next = normalizeDoc(r)
      setDoc(next)
      setSavedPlay(next)
      setDirty(false)
      setNodeId(next.nodes.find((n) => n.is_start)?.id || next.nodes[0]?.id || '')
    })
  }, [id])

  useEffect(() => {
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (!dirty) return
      e.preventDefault()
      e.returnValue = ''
    }
    window.addEventListener('beforeunload', onBeforeUnload)
    return () => window.removeEventListener('beforeunload', onBeforeUnload)
  }, [dirty])

  if (!doc) {
    return <div className="nv-root"><p className="nv-empty">{msg || '加载中…'}</p></div>
  }

  const node = doc.nodes.find((n) => n.id === nodeId)

  function patch(partial: Partial<NovelDoc>) {
    setDoc({ ...doc!, ...partial })
    setDirty(true)
  }

  function patchNode(next: NovelNode) {
    patch({ nodes: doc!.nodes.map((n) => (n.id === next.id ? next : n)) })
  }

  async function save() {
    const r = await novelAPI.save(doc!)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '保存失败')
      return
    }
    setMsg('已保存')
    const next = normalizeDoc(r)
    setDoc(next)
    setSavedPlay(next)
    setDirty(false)
  }

  async function openPlayTab(fromNode?: string) {
    setTab('试玩')
    const r = await novelAPI.detail(id)
    if (r.error_code !== 0 || !r.id) {
      setMsg(r.error_msg || '无法加载已保存的稿')
      return
    }
    const next = normalizeDoc(r)
    setSavedPlay(next)
    if (fromNode) {
      if (!next.nodes.some((n) => n.id === fromNode)) {
        setMsg('请先保存包含该节点的稿，再分段试玩')
        setEntryNodeId(undefined)
        return
      }
      setEntryNodeId(fromNode)
      setMsg('分段试玩：只读已保存稿，数值从初始值开始')
    } else {
      setEntryNodeId(undefined)
    }
  }

  function switchTab(name: Tab) {
    if (name === '试玩') {
      void openPlayTab()
      return
    }
    setTab(name)
  }

  function replaceBodies() {
    if (!doc || !findText) {
      setMsg('请先填写要查找的文字')
      return
    }
    let count = 0
    const nodes = doc.nodes.map((n) => {
      if (!n.body.includes(findText)) return n
      const parts = n.body.split(findText)
      count += parts.length - 1
      return { ...n, body: parts.join(replaceText) }
    })
    if (count === 0) {
      setMsg('没有匹配的正文')
      return
    }
    patch({ nodes })
    setMsg(`已在正文中替换 ${count} 处（未保存）`)
  }

  function addNode() {
    const fresh: NovelNode = {
      id: `n${Date.now()}`,
      title: '新节点',
      body: '',
      note: '',
      is_start: doc!.nodes.length === 0,
      is_ending: false,
      ending_name: '',
      chapter_id: '',
      speaker_id: '',
      image_url: '',
      far_url: '',
      fore_url: '',
      portrait_l: '',
      portrait_c: '',
      portrait_r: '',
      inherit_visual: true,
      effects: [],
      jump_id: '',
      call_id: '',
      end_call: false,
      force_save: false,
      return_title: false,
      bgm: '',
      stop_bgm: false,
      sfx: '',
      weather: 'none',
      pause_ms: 0,
      flash: false,
      flash_color: '',
      shake: false,
      shake_level: 3,
      unlock_cg: false,
      unlock_bgm: false,
      choices: [],
    }
    patch({ nodes: [...doc!.nodes, fresh] })
    setNodeId(fresh.id)
    setTab('节点')
  }

  function makeStart(target: NovelNode) {
    patch({ nodes: doc!.nodes.map((n) => ({ ...n, is_start: n.id === target.id })) })
  }

  function removeNode(target: NovelNode) {
    const refs = refsTo(doc!, target.id)
    if (refs.length) {
      setMsg(`不能删除：仍有引用 —— ${refs.join('；')}`)
      return
    }
    if (!window.confirm(`删除节点「${target.title}」？`)) return
    const nodes = doc!.nodes.filter((n) => n.id !== target.id)
    patch({ nodes })
    setNodeId(nodes[0]?.id || '')
    setMsg('')
  }

  return (
    <div className="nv-root">
      <div className="nv-wrap nv-wide">
        <Link
          to="/novels"
          className="nv-back"
          onClick={(e) => {
            if (dirty && !window.confirm('有未保存的修改，确定离开？')) e.preventDefault()
          }}
        >
          ← 作品列表
        </Link>
        <div className="nv-bar">
          <h1>{doc.title || '未命名'}{dirty ? ' · 未保存' : ''}</h1>
          <button type="button" className="nv-btn" onClick={() => void save()}>保存</button>
        </div>
        {msg && <p className="nv-msg">{msg}</p>}
        <div className="nv-tabs">
          {(['背景', '角色', '章节', '数值', '节点', '地图', '总览', '试玩'] as Tab[]).map((name) => (
            <button key={name} type="button" className={tab === name ? 'on' : ''} onClick={() => switchTab(name)}>{name}</button>
          ))}
        </div>

        {tab === '背景' && (
          <div className="nv-form">
            <label>标题<input value={doc.title} onChange={(e) => patch({ title: e.target.value })} /></label>
            <label>简介<textarea value={doc.summary} onChange={(e) => patch({ summary: e.target.value })} /></label>
            <label>世界观<textarea value={doc.world} onChange={(e) => patch({ world: e.target.value })} /></label>
            <label>基调
              <select value={doc.tone} onChange={(e) => patch({ tone: e.target.value })}>
                {tones.map((t) => <option key={t}>{t}</option>)}
              </select>
            </label>
            <p className="nv-log"><Link to={`/novels/${doc.id}/play`}>打开游玩</Link>。试玩与游玩都只读最近一次保存。</p>
          </div>
        )}

        {tab === '角色' && (
          <div className="nv-form">
            {doc.characters.map((c, i) => (
              <div key={c.id || i} className="nv-row">
                <input value={c.name} placeholder="姓名" onChange={(e) => {
                  const characters = [...doc.characters]
                  characters[i] = { ...c, name: e.target.value }
                  patch({ characters })
                }} />
                <input value={c.role} placeholder="身份" onChange={(e) => {
                  const characters = [...doc.characters]
                  characters[i] = { ...c, role: e.target.value }
                  patch({ characters })
                }} />
                <input value={c.bio} placeholder="简介" onChange={(e) => {
                  const characters = [...doc.characters]
                  characters[i] = { ...c, bio: e.target.value }
                  patch({ characters })
                }} />
                <button type="button" onClick={() => patch({ characters: doc.characters.filter((_, j) => j !== i) })}>删除</button>
              </div>
            ))}
            <button type="button" className="nv-btn ghost" onClick={() => patch({ characters: [...doc.characters, { id: `c${Date.now()}`, name: '', role: '', bio: '' }] })}>添加角色</button>
          </div>
        )}

        {tab === '章节' && (
          <div className="nv-form">
            {doc.chapters.map((c, i) => (
              <div key={c.id || i} className="nv-row">
                <input value={c.title} placeholder="章节名" onChange={(e) => {
                  const chapters = [...doc.chapters]
                  chapters[i] = { ...c, title: e.target.value, order: i + 1 }
                  patch({ chapters })
                }} />
                <button type="button" onClick={() => patch({ chapters: doc.chapters.filter((_, j) => j !== i) })}>删除</button>
              </div>
            ))}
            <button type="button" className="nv-btn ghost" onClick={() => patch({ chapters: [...doc.chapters, { id: `h${Date.now()}`, title: '', order: doc.chapters.length + 1 }] })}>添加章节</button>
          </div>
        )}

        {tab === '数值' && (
          <div className="nv-form">
            {doc.stats.map((s, i) => (
              <div key={s.id || i} className="nv-row">
                <input value={s.name} placeholder="名称" onChange={(e) => {
                  const stats = [...doc.stats]
                  stats[i] = { ...s, name: e.target.value }
                  patch({ stats })
                }} />
                <input type="number" value={s.initial} onChange={(e) => {
                  const stats = [...doc.stats]
                  stats[i] = { ...s, initial: Number(e.target.value) }
                  patch({ stats })
                }} />
                <label className="nv-check">
                  <input type="checkbox" checked={!!s.new_game} onChange={(e) => {
                    const stats = [...doc.stats]
                    stats[i] = { ...s, new_game: e.target.checked }
                    patch({ stats })
                  }} />
                  二周目保留
                </label>
                <button type="button" onClick={() => patch({ stats: doc.stats.filter((_, j) => j !== i) })}>删除</button>
              </div>
            ))}
            <button type="button" className="nv-btn ghost" onClick={() => patch({ stats: [...doc.stats, { id: `s${Date.now()}`, name: '', initial: 0, new_game: false }] })}>添加数值</button>
          </div>
        )}

        {tab === '节点' && (
          <div className="nv-split">
            <div>
              {doc.nodes.length === 0 && <p className="nv-empty">先写起点。</p>}
              {doc.nodes.map((n, i) => (
                <button key={n.id || i} type="button" className={n.id === nodeId ? 'nv-card on' : 'nv-card'} onClick={() => setNodeId(n.id)}>
                  {n.is_start ? '起点 · ' : ''}{n.is_ending ? '结局 · ' : ''}{n.call_id ? '呼叫 · ' : ''}{n.title || '未命名'}
                </button>
              ))}
              <button type="button" className="nv-btn ghost" onClick={addNode}>添加节点</button>
              {node && (
                <button type="button" className="nv-btn ghost" onClick={() => void openPlayTab(node.id)}>从此处试玩</button>
              )}
              <div className="nv-replace">
                <input value={findText} placeholder="查找正文" onChange={(e) => setFindText(e.target.value)} />
                <input value={replaceText} placeholder="替换为" onChange={(e) => setReplaceText(e.target.value)} />
                <button type="button" className="nv-btn ghost" onClick={replaceBodies}>全部替换</button>
              </div>
            </div>
            {node && (
              <div className="nv-form">
                <section className="nv-section">
                  <h3>剧情文本</h3>
                  <label>标题<input value={node.title} onChange={(e) => patchNode({ ...node, title: e.target.value })} /></label>
                  <label>正文<textarea value={node.body} onChange={(e) => patchNode({ ...node, body: e.target.value })} /></label>
                  <label>注释（仅编写可见）<textarea value={node.note || ''} onChange={(e) => patchNode({ ...node, note: e.target.value })} /></label>
                  <label>说话人
                    <select value={node.speaker_id} onChange={(e) => patchNode({ ...node, speaker_id: e.target.value })}>
                      <option value="">旁白</option>
                      {doc.characters.map((c) => <option key={c.id} value={c.id}>{c.name || '未命名'}</option>)}
                    </select>
                  </label>
                  <label className="nv-check"><input type="checkbox" checked={node.is_start} onChange={() => makeStart(node)} /> 设为起点</label>
                  <label className="nv-check">
                    <input type="checkbox" checked={node.is_ending} onChange={(e) => patchNode({
                      ...node,
                      is_ending: e.target.checked,
                      jump_id: e.target.checked ? '' : node.jump_id,
                      call_id: e.target.checked ? '' : node.call_id,
                      return_title: e.target.checked ? false : node.return_title,
                      branch: e.target.checked ? null : node.branch,
                    })} /> 这是结局
                  </label>
                  {node.is_ending && (
                    <label>结局名<input value={node.ending_name} onChange={(e) => patchNode({ ...node, ending_name: e.target.value })} /></label>
                  )}
                  <h4>文字 / 图片选项</h4>
                  {node.choices.map((ch, i) => (
                    <div key={ch.id || i} className="nv-choice">
                      <input value={ch.image_url || ''} placeholder="选项图片地址" onChange={(e) => {
                        const choices = [...node.choices]
                        choices[i] = { ...ch, image_url: e.target.value }
                        patchNode({ ...node, choices })
                      }} />
                      <input value={ch.text} placeholder="选项文案" onChange={(e) => {
                        const choices = [...node.choices]
                        choices[i] = { ...ch, text: e.target.value }
                        patchNode({ ...node, choices })
                      }} />
                      <select value={ch.target_id} onChange={(e) => {
                        const choices = [...node.choices]
                        choices[i] = { ...ch, target_id: e.target.value }
                        patchNode({ ...node, choices })
                      }}>
                        <option value="">选择下一节点</option>
                        {doc.nodes.filter((n) => n.id).map((n) => <option key={n.id} value={n.id}>{n.title}</option>)}
                      </select>
                      <EffectsEditor
                        effects={ch.effects}
                        stats={doc.stats}
                        onChange={(effects) => {
                          const choices = [...node.choices]
                          choices[i] = { ...ch, effects }
                          patchNode({ ...node, choices })
                        }}
                      />
                      <select value={ch.condition?.stat_id || ''} onChange={(e) => {
                        const choices = [...node.choices]
                        const statId = e.target.value
                        choices[i] = {
                          ...ch,
                          condition: statId ? { stat_id: statId, op: ch.condition?.op || 'gte', value: ch.condition?.value || 1 } : null,
                        }
                        patchNode({ ...node, choices })
                      }}>
                        <option value="">无条件</option>
                        {doc.stats.filter((s) => s.id).map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
                      </select>
                      {ch.condition && (
                        <>
                          <select value={ch.condition.op} onChange={(e) => {
                            const choices = [...node.choices]
                            choices[i] = { ...ch, condition: { ...ch.condition!, op: e.target.value as 'gte' | 'lte' | 'eq' } }
                            patchNode({ ...node, choices })
                          }}>
                            <option value="gte">≥</option>
                            <option value="lte">≤</option>
                            <option value="eq">=</option>
                          </select>
                          <input type="number" value={ch.condition.value} onChange={(e) => {
                            const choices = [...node.choices]
                            choices[i] = { ...ch, condition: { ...ch.condition!, value: Number(e.target.value) } }
                            patchNode({ ...node, choices })
                          }} />
                        </>
                      )}
                      <button type="button" onClick={() => patchNode({ ...node, choices: node.choices.filter((_, j) => j !== i) })}>删除选项</button>
                    </div>
                  ))}
                  {!node.branch && !node.call_id && node.choices.length < 6 && (
                    <button type="button" className="nv-btn ghost" onClick={() => patchNode({ ...node, choices: [...node.choices, { id: `o${Date.now()}`, text: '', target_id: '', effects: [] }] })}>添加选项</button>
                  )}
                </section>

                <section className="nv-section">
                  <h3>图像音乐</h3>
                  <label>背景图<input value={node.image_url} onChange={(e) => patchNode({ ...node, image_url: e.target.value })} /></label>
                  <label>远景<input value={node.far_url} onChange={(e) => patchNode({ ...node, far_url: e.target.value })} /></label>
                  <label>前景<input value={node.fore_url} onChange={(e) => patchNode({ ...node, fore_url: e.target.value })} /></label>
                  <label>左立绘<input value={node.portrait_l} onChange={(e) => patchNode({ ...node, portrait_l: e.target.value })} /></label>
                  <label>中立绘<input value={node.portrait_c} onChange={(e) => patchNode({ ...node, portrait_c: e.target.value })} /></label>
                  <label>右立绘<input value={node.portrait_r} onChange={(e) => patchNode({ ...node, portrait_r: e.target.value })} /></label>
                  <label className="nv-check"><input type="checkbox" checked={node.inherit_visual} onChange={(e) => patchNode({ ...node, inherit_visual: e.target.checked })} /> 空的画面沿用来时节点</label>
                  <label>背景音乐<input value={node.bgm} onChange={(e) => patchNode({ ...node, bgm: e.target.value })} /></label>
                  <label className="nv-check"><input type="checkbox" checked={node.stop_bgm} onChange={(e) => patchNode({ ...node, stop_bgm: e.target.checked })} /> 停止音乐</label>
                  <label>音效<input value={node.sfx} onChange={(e) => patchNode({ ...node, sfx: e.target.value })} /></label>
                </section>

                <section className="nv-section">
                  <h3>画面效果</h3>
                  <label>天气
                    <select value={node.weather || 'none'} onChange={(e) => patchNode({ ...node, weather: e.target.value })}>
                      <option value="none">无</option>
                      <option value="wind">风</option>
                      <option value="rain">雨</option>
                      <option value="snow">雪</option>
                    </select>
                  </label>
                  <label>停顿毫秒<input type="number" value={node.pause_ms || 0} onChange={(e) => patchNode({ ...node, pause_ms: Number(e.target.value) })} /></label>
                  <label className="nv-check"><input type="checkbox" checked={node.flash} onChange={(e) => patchNode({ ...node, flash: e.target.checked })} /> 闪烁</label>
                  {node.flash && (
                    <label>闪烁颜色<input value={node.flash_color || ''} placeholder="#ffffff" onChange={(e) => patchNode({ ...node, flash_color: e.target.value })} /></label>
                  )}
                  <label className="nv-check"><input type="checkbox" checked={node.shake} onChange={(e) => patchNode({ ...node, shake: e.target.checked, shake_level: e.target.checked ? (node.shake_level || 3) : 0 })} /> 震动</label>
                  {node.shake && (
                    <label>震动强度 1～9
                      <input type="number" min={1} max={9} value={node.shake_level || 3} onChange={(e) => patchNode({ ...node, shake_level: Number(e.target.value) })} />
                    </label>
                  )}
                </section>

                <section className="nv-section">
                  <h3>作品流程</h3>
                  <label>章节
                    <select value={node.chapter_id} onChange={(e) => patchNode({ ...node, chapter_id: e.target.value })}>
                      <option value="">不归入章节</option>
                      {doc.chapters.map((c) => <option key={c.id} value={c.id}>{c.title}</option>)}
                    </select>
                  </label>
                  <p className="nv-log">进入本节点时改数值</p>
                  <EffectsEditor effects={node.effects} stats={doc.stats} onChange={(effects) => patchNode({ ...node, effects })} />
                  <label>跳转到
                    <select value={node.jump_id} onChange={(e) => patchNode({
                      ...node,
                      jump_id: e.target.value,
                      call_id: '',
                      branch: null,
                      return_title: false,
                      is_ending: e.target.value ? false : node.is_ending,
                    })}>
                      <option value="">不跳转</option>
                      {doc.nodes.filter((n) => n.id && n.id !== node.id).map((n) => <option key={n.id} value={n.id}>{n.title}</option>)}
                    </select>
                  </label>
                  <label>呼叫子剧情
                    <select value={node.call_id || ''} onChange={(e) => patchNode({
                      ...node,
                      call_id: e.target.value,
                      jump_id: '',
                      branch: null,
                      return_title: false,
                      is_ending: e.target.value ? false : node.is_ending,
                      choices: e.target.value ? [] : node.choices,
                    })}>
                      <option value="">不呼叫</option>
                      {doc.nodes.filter((n) => n.id && n.id !== node.id).map((n) => <option key={n.id} value={n.id}>{n.title}</option>)}
                    </select>
                  </label>
                  <label className="nv-check"><input type="checkbox" checked={!!node.end_call} onChange={(e) => patchNode({ ...node, end_call: e.target.checked })} /> 结束子剧情（栈非空时返回呼叫点）</label>
                  <label className="nv-check"><input type="checkbox" checked={!!node.force_save} onChange={(e) => patchNode({ ...node, force_save: e.target.checked })} /> 强制存档</label>
                  <label className="nv-check"><input type="checkbox" checked={node.return_title} onChange={(e) => patchNode({
                    ...node,
                    return_title: e.target.checked,
                    jump_id: '',
                    call_id: '',
                    branch: null,
                    is_ending: e.target.checked ? false : node.is_ending,
                  })} /> 返回标题</label>
                  <label className="nv-check"><input type="checkbox" checked={!!node.branch} onChange={(e) => patchNode({
                    ...node,
                    jump_id: '',
                    call_id: '',
                    return_title: false,
                    is_ending: e.target.checked ? false : node.is_ending,
                    choices: e.target.checked ? [] : node.choices,
                    branch: e.target.checked ? { condition: { stat_id: doc.stats[0]?.id || '', op: 'gte', value: 1 }, then_id: '', else_id: '' } : null,
                  })} /> 条件分歧</label>
                  {node.branch && (
                    <div className="nv-row">
                      <select value={node.branch.condition.stat_id} onChange={(e) => patchNode({ ...node, branch: { ...node.branch!, condition: { ...node.branch!.condition, stat_id: e.target.value } } })}>
                        <option value="">选择数值</option>
                        {doc.stats.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
                      </select>
                      <select value={node.branch.condition.op} onChange={(e) => patchNode({ ...node, branch: { ...node.branch!, condition: { ...node.branch!.condition, op: e.target.value as 'gte' | 'lte' | 'eq' } } })}>
                        <option value="gte">≥</option>
                        <option value="lte">≤</option>
                        <option value="eq">=</option>
                      </select>
                      <input type="number" value={node.branch.condition.value} onChange={(e) => patchNode({ ...node, branch: { ...node.branch!, condition: { ...node.branch!.condition, value: Number(e.target.value) } } })} />
                      <select value={node.branch.then_id} onChange={(e) => patchNode({ ...node, branch: { ...node.branch!, then_id: e.target.value } })}>
                        <option value="">满足时</option>
                        {doc.nodes.filter((n) => n.id !== node.id).map((n) => <option key={n.id} value={n.id}>{n.title}</option>)}
                      </select>
                      <select value={node.branch.else_id} onChange={(e) => patchNode({ ...node, branch: { ...node.branch!, else_id: e.target.value } })}>
                        <option value="">除此之外</option>
                        {doc.nodes.filter((n) => n.id !== node.id).map((n) => <option key={n.id} value={n.id}>{n.title}</option>)}
                      </select>
                    </div>
                  )}
                  <label className="nv-check"><input type="checkbox" checked={node.unlock_cg} onChange={(e) => patchNode({ ...node, unlock_cg: e.target.checked })} /> 经过后收入 CG</label>
                  <label className="nv-check"><input type="checkbox" checked={node.unlock_bgm} onChange={(e) => patchNode({ ...node, unlock_bgm: e.target.checked })} /> 经过后收入曲目</label>
                </section>

                <button type="button" className="nv-text" onClick={() => removeNode(node)}>删除此节点</button>
              </div>
            )}
          </div>
        )}

        {tab === '地图' && (
          <div>
            <p className="nv-log">地图草稿默认每 30 秒写入本机；点上方「保存」才写入服务端。游玩只读已保存稿。</p>
            <NovelStoryMapView
              key={id}
              novelId={id}
              value={doc.story_map}
              nodes={doc.nodes.filter((n) => n.id).map((n) => ({ id: n.id, title: n.title }))}
              onChange={(story_map) => patch({ story_map })}
            />
          </div>
        )}

        {tab === '总览' && (
          <div>
            <p className="nv-log">结构检查来自上次保存。</p>
            {(doc.issues || []).length === 0 ? <p>结构检查通过</p> : (
              <ul className="nv-issues">{(doc.issues || []).map((iss, i) => <li key={i}>{iss.message}</li>)}</ul>
            )}
            <ul className="nv-edges">
              {doc.nodes.map((n) => (
                <li key={n.id || n.title}>
                  <strong>{n.is_start ? '起点 ' : ''}{n.is_ending ? `结局 ${n.ending_name}` : n.title}</strong>
                  <ul>
                    {n.jump_id && <li>跳转 → {doc.nodes.find((x) => x.id === n.jump_id)?.title || '未指向'}</li>}
                    {n.call_id && <li>呼叫子剧情 → {doc.nodes.find((x) => x.id === n.call_id)?.title || '未指向'}</li>}
                    {n.end_call && <li>结束子剧情</li>}
                    {n.return_title && <li>返回标题</li>}
                    {n.branch && <li>满足 → {doc.nodes.find((x) => x.id === n.branch?.then_id)?.title || '未指向'}；除此之外 → {doc.nodes.find((x) => x.id === n.branch?.else_id)?.title || '未指向'}</li>}
                    {n.choices.map((ch) => {
                      const target = doc.nodes.find((x) => x.id === ch.target_id)
                      return <li key={ch.id || ch.text}>{ch.text || '图片选项'} → {target?.title || '未指向'}</li>
                    })}
                  </ul>
                </li>
              ))}
            </ul>
          </div>
        )}

        {tab === '试玩' && (
          <div>
            <p className="nv-log">
              试玩只读最近一次保存的稿。这边未保存的修改不会出现在下面。
              {entryNodeId ? ' 当前为分段试玩。' : ''}
            </p>
            {savedPlay
              ? (
                <NovelPlay
                  key={`${savedPlay.updated_at || savedPlay.id}-${entryNodeId || 'start'}`}
                  novel={savedPlay}
                  entryNodeId={entryNodeId}
                />
              )
              : <p className="nv-empty">加载已保存稿…</p>}
          </div>
        )}
      </div>
    </div>
  )
}
