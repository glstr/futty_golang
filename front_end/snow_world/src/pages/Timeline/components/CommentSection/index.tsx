import { useEffect, useState } from 'react'
import { giftAPI } from '../../../../config/api'
import { currentUserId } from '../../../../utils/accountSession'
import '../../../Gift/gift.css'

const EMOJI = ['😍', '❤️', '🎉']

export default function CommentSection({ recordId }: { recordId: number }) {
  const [open, setOpen] = useState(false)
  const [text, setText] = useState('')
  const [likes, setLikes] = useState(0)
  const [liked, setLiked] = useState(false)
  const [canComment, setCanComment] = useState(true)
  const [canDelete, setCanDelete] = useState(false)
  const [comments, setComments] = useState<{ id: number; username: string; content: string; mine: boolean; user_id: number }[]>([])
  const [audits, setAudits] = useState<{ comment_id: number; username: string; created_at: number }[]>([])
  const [msg, setMsg] = useState('')
  const [showAudit, setShowAudit] = useState(false)

  async function load() {
    const res = await giftAPI.listComments(recordId)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '评论加载失败')
      return
    }
    setLikes(res.likes || 0)
    setLiked(!!res.liked)
    setCanComment(res.can_comment !== false)
    setCanDelete(!!res.can_delete_any)
    setComments(res.comments || [])
    setAudits(res.audits || [])
    setMsg('')
  }

  useEffect(() => {
    void load()
  }, [recordId])

  async function send(extra = '') {
    const content = (extra || text).trim()
    if (!content) return
    const res = await giftAPI.addComment(recordId, content)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '不能评论')
      return
    }
    setText('')
    await load()
  }

  async function like() {
    const res = await giftAPI.like(recordId)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '点赞失败')
      return
    }
    setLiked(!!res.liked)
    setLikes(res.likes || 0)
  }

  async function remove(id: number) {
    if (!window.confirm('删除这条评论？')) return
    const res = await giftAPI.deleteComment(id)
    if (res.error_code !== 0) {
      setMsg(res.error_msg || '删除失败')
      return
    }
    await load()
  }

  const me = currentUserId()

  return (
    <div className="cm-box">
      <div className="gift-row">
        <button className="gift-btn ghost" type="button" onClick={() => void like()}>{liked ? '已赞' : '点赞'} {likes}</button>
        <button className="gift-btn ghost" type="button" onClick={() => setOpen((v) => !v)}>{open ? '收起评论' : '评论'}</button>
      </div>
      {open && (
        <>
          {comments.map((c) => (
            <div key={c.id} className="cm-line">
              <span><strong>{c.username || '家人'}</strong> {c.content}</span>
              {(c.mine || c.user_id === me || canDelete) && (
                <button className="cm-del" type="button" onClick={() => void remove(c.id)}>删除</button>
              )}
            </div>
          ))}
          {canComment ? (
            <div className="gift-row">
              {EMOJI.map((e) => (
                <button key={e} className="gift-btn ghost" type="button" onClick={() => void send(e)}>{e}</button>
              ))}
              <input className="gift-input" value={text} placeholder="只给家人看" onChange={(e) => setText(e.target.value)} />
              <button className="gift-btn" type="button" onClick={() => void send()}>发送</button>
            </div>
          ) : (
            <p className="gift-muted">只读家人可以点赞，不能评论</p>
          )}
          {audits.length > 0 && (
            <button className="gift-btn ghost" type="button" onClick={() => setShowAudit((v) => !v)}>
              删除记录 {audits.length}
            </button>
          )}
          {showAudit && audits.map((a) => (
            <p key={`${a.comment_id}-${a.created_at}`} className="gift-muted">{a.username} 删除过评论</p>
          ))}
          {msg && <p className="gift-msg">{msg}</p>}
        </>
      )}
    </div>
  )
}
