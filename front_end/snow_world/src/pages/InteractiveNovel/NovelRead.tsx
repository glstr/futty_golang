import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { novelAPI, type NovelDoc } from '../../config/api'
import NovelPlay from './NovelPlay'
import './InteractiveNovel.css'

export default function NovelRead() {
  const { id = '' } = useParams()
  const [doc, setDoc] = useState<NovelDoc | null>(null)
  const [msg, setMsg] = useState('')

  useEffect(() => {
    void novelAPI.detail(id).then((r) => {
      if (r.error_code !== 0 || !r.id) {
        setMsg(r.error_msg || '作品不存在')
        return
      }
      setDoc(r)
    })
  }, [id])

  const start = doc?.nodes?.find((n) => n.is_start)

  return (
    <div className="nv-root">
      <div className="nv-wrap">
        <Link to="/novels" className="nv-back">← 作品列表</Link>
        {!doc && <p className="nv-empty">{msg || '加载中…'}</p>}
        {doc && (
          <>
            <p className="nv-sub">{doc.summary}</p>
            {!start && (
              <p className="nv-empty">
                这部作品还没有起点，现在不能沿故事往下走。
                <Link to={`/novels/${doc.id}`}> 回到编写</Link>
              </p>
            )}
            {start && <NovelPlay key={doc.updated_at || doc.id} novel={doc} live />}
          </>
        )}
      </div>
    </div>
  )
}
