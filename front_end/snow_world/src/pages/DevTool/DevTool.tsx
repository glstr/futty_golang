import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { devtoolAPI, type DevtoolUsage } from '../../config/api'
import './DevTool.css'

function DevTool() {
  const [md, setMd] = useState('# Hello\n\n**bold** and `code`\n\n- item')
  const [html, setHtml] = useState('')
  const [usage, setUsage] = useState<DevtoolUsage | null>(null)
  const [msg, setMsg] = useState('')

  async function loadUsage() {
    const r = await devtoolAPI.usage()
    if (r.error_code === 0) setUsage(r)
  }

  useEffect(() => {
    void loadUsage()
  }, [])

  async function onConvert() {
    const r = await devtoolAPI.convert(md, usage?.api_key)
    if (r.error_code !== 0) {
      setMsg(r.error_msg || '转换失败')
      return
    }
    setHtml(r.html || '')
    if (r.usage) setUsage(r.usage)
    setMsg('')
  }

  return (
    <div className="dt-root">
      <div className="dt-wrap">
        <Link to="/" className="dt-back">← 作品墙</Link>
        <h1>文档转换 DevTool</h1>
        <p className="dt-sub">Markdown → HTML；API Key 自动生成；免费 100 次/日</p>
        {usage && (
          <div className="dt-usage">
            <div>Key: <code>{usage.api_key}</code></div>
            <div>
              今日 {usage.usage_count}/{usage.daily_quota}（剩余 {usage.remaining}）
            </div>
          </div>
        )}
        {msg && <div className="dt-msg">{msg}</div>}
        <div className="dt-grid">
          <textarea value={md} onChange={(e) => setMd(e.target.value)} rows={16} />
          <div className="dt-preview" dangerouslySetInnerHTML={{ __html: html || '<em>转换结果</em>' }} />
        </div>
        <button type="button" onClick={() => void onConvert()}>
          转换
        </button>
        <p className="dt-hint">CLI: <code>scripts/devtool_md2html.sh file.md</code></p>
      </div>
    </div>
  )
}

export default DevTool
