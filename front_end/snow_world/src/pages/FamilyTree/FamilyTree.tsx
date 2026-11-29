import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { exploreAPI } from '../../config/api'
import '../Gift/gift.css'

type Node = { id: number; parent_id: number; name: string; relation: string; back_text: string }

export default function FamilyTreePage() {
  const babyId = Number(useParams().babyId)
  const [nodes, setNodes] = useState<Node[]>([])
  const [name, setName] = useState('')
  const [relation, setRelation] = useState('妈妈')
  const [parent, setParent] = useState(0)
  const [back, setBack] = useState('')
  const [msg, setMsg] = useState('')

  async function load() {
    const res = await exploreAPI.tree(babyId)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '只有手账主人可以看家族树')
      setNodes([])
      return
    }
    setMsg('')
    setNodes(res.nodes || [])
  }

  useEffect(() => {
    void load()
  }, [babyId])

  async function add() {
    const res = await exploreAPI.addTree({ baby_id: babyId, parent_id: parent, name, relation, back_text: back })
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '添加失败')
      return
    }
    setName('')
    setBack('')
    await load()
  }

  const children = (pid: number) => nodes.filter((n) => n.parent_id === pid)

  function Branch({ pid, depth }: { pid: number; depth: number }) {
    return (
      <ul style={{ marginLeft: depth ? 16 : 0 }}>
        {children(pid).map((n) => (
          <li key={n.id}>
            <strong>{n.name}</strong> <span className="gift-muted">{n.relation}</span>
            {n.back_text && <div className="gift-muted">背面：{n.back_text}</div>}
            <Branch pid={n.id} depth={depth + 1} />
          </li>
        ))}
      </ul>
    )
  }

  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>家族树</h1>
      <p className="gift-muted">只给手账主人看。老照片背面的字先手填，这里没有接识别引擎。</p>
      {msg && <p className="gift-msg">{msg}</p>}
      <Branch pid={0} depth={0} />
      <div className="gift-card">
        <input className="gift-input" placeholder="姓名" value={name} onChange={(e) => setName(e.target.value)} />
        <div className="gift-row" style={{ marginTop: 8 }}>
          {['爸爸', '妈妈', '爷爷', '奶奶', '姥姥', '姥爷', '宝宝'].map((r) => (
            <button key={r} className={`gift-btn${relation === r ? '' : ' ghost'}`} type="button" onClick={() => setRelation(r)}>{r}</button>
          ))}
        </div>
        <label className="gift-muted">挂在
          <select className="gift-select" value={parent} onChange={(e) => setParent(Number(e.target.value))}>
            <option value={0}>最上层</option>
            {nodes.map((n) => <option key={n.id} value={n.id}>{n.name}</option>)}
          </select>
        </label>
        <textarea className="gift-area" placeholder="照片背面的日期、地点、人物" value={back} onChange={(e) => setBack(e.target.value)} />
        <button className="gift-btn" type="button" onClick={() => void add()}>添加家人</button>
      </div>
    </div>
  )
}
