import { Link, useParams } from 'react-router-dom'
import '../Gift/gift.css'

export default function PrivacyPage() {
  const babyId = useParams().babyId
  return (
    <div className="gift-page">
      <Link className="gift-back" to="/baby">← 返回宝宝手账</Link>
      <h1>端到端加密</h1>
      <div className="gift-card">
        <p>这一项单独做安全需求，这里只占位。</p>
        <p>现在上传的照片和视频仍是明文存在本机目录里，服务器看得到内容。不要把这一页理解成已经加密。</p>
        <p className="gift-muted">宝宝 {babyId}。真正的助记词和浏览器端加密还没有做。</p>
      </div>
    </div>
  )
}
