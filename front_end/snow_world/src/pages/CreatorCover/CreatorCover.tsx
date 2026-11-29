import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import './CreatorCover.css'

const STORAGE_KEY = 'creator-cover-v1'
type Ratio = '16:9' | '1:1'
type Template = 'solid' | 'gradient' | 'upload'

type Persisted = { isPro: boolean; title: string; ratio: Ratio; template: Template; solid: string }

function load(): Persisted {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) return { ...defaults(), ...JSON.parse(raw) }
  } catch {
    /* ignore */
  }
  return defaults()
}

function defaults(): Persisted {
  return { isPro: false, title: '我的频道封面', ratio: '16:9', template: 'gradient', solid: '#1f4e79' }
}

function sizeOf(ratio: Ratio): { w: number; h: number } {
  return ratio === '1:1' ? { w: 1080, h: 1080 } : { w: 1920, h: 1080 }
}

function loadImage(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = reject
    img.src = url
  })
}

async function paint(
  ctx: CanvasRenderingContext2D,
  w: number,
  h: number,
  st: Persisted,
  bgUrl: string | null,
) {
  if (st.template === 'solid') {
    ctx.fillStyle = st.solid
    ctx.fillRect(0, 0, w, h)
  } else if (st.template === 'upload' && bgUrl) {
    const img = await loadImage(bgUrl)
    const scale = Math.max(w / img.width, h / img.height)
    const iw = img.width * scale
    const ih = img.height * scale
    ctx.drawImage(img, (w - iw) / 2, (h - ih) / 2, iw, ih)
  } else {
    const g = ctx.createLinearGradient(0, 0, w, h)
    g.addColorStop(0, '#1f4e79')
    g.addColorStop(1, '#c45c26')
    ctx.fillStyle = g
    ctx.fillRect(0, 0, w, h)
  }

  const inset = Math.min(w, h) * 0.08
  ctx.strokeStyle = 'rgba(255,255,255,0.45)'
  ctx.setLineDash([8, 6])
  ctx.lineWidth = Math.max(2, w / 400)
  ctx.strokeRect(inset, inset, w - inset * 2, h - inset * 2)
  ctx.setLineDash([])

  ctx.fillStyle = '#fff'
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  const fontSize = Math.round(Math.min(w, h) * 0.08)
  ctx.font = `700 ${fontSize}px "Segoe UI", "PingFang SC", sans-serif`
  ctx.shadowColor = 'rgba(0,0,0,0.45)'
  ctx.shadowBlur = 12
  ctx.fillText(st.title || '标题', w / 2, h / 2, w - inset * 2)
  ctx.shadowBlur = 0

  if (!st.isPro) {
    ctx.font = `500 ${Math.round(fontSize * 0.35)}px sans-serif`
    ctx.fillStyle = 'rgba(255,255,255,0.75)'
    ctx.textAlign = 'right'
    ctx.textBaseline = 'bottom'
    ctx.fillText('CoverTool Free', w - inset, h - inset * 0.6)
  }
}

function CreatorCover() {
  const [st, setSt] = useState<Persisted>(() => load())
  const [bgUrl, setBgUrl] = useState<string | null>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const previewRef = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(st))
  }, [st])

  useEffect(() => {
    const canvas = previewRef.current
    if (!canvas) return
    const { w, h } = sizeOf(st.ratio)
    const scale = Math.min(720 / w, 405 / h)
    canvas.width = Math.round(w * scale)
    canvas.height = Math.round(h * scale)
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    void paint(ctx, canvas.width, canvas.height, st, bgUrl)
  }, [st, bgUrl])

  function onUpload(file: File | null) {
    if (!file) return
    const url = URL.createObjectURL(file)
    setBgUrl(url)
    setSt((p) => ({ ...p, template: 'upload' }))
  }

  async function exportPng() {
    const { w, h } = sizeOf(st.ratio)
    const c = canvasRef.current || document.createElement('canvas')
    c.width = w
    c.height = h
    const ctx = c.getContext('2d')
    if (!ctx) return
    await paint(ctx, w, h, st, bgUrl)
    const a = document.createElement('a')
    a.href = c.toDataURL('image/png')
    a.download = `cover-${st.ratio.replace(':', 'x')}.png`
    a.click()
  }

  const { w, h } = sizeOf(st.ratio)

  return (
    <div className="cc-root">
      <div className="cc-wrap">
        <Link to="/" className="cc-back">
          ← 作品墙
        </Link>
        <header className="cc-header">
          <div>
            <h1>创作者封面工具</h1>
            <p>上传背景或选模板 · 安全区引导 · Canvas 导出 PNG</p>
          </div>
          <label>
            <input
              type="checkbox"
              checked={st.isPro}
              onChange={(e) => setSt((p) => ({ ...p, isPro: e.target.checked }))}
            />{' '}
            Pro 去水印
          </label>
        </header>
        <div className="cc-layout">
          <section className="cc-controls">
            <label>
              标题
              <input value={st.title} onChange={(e) => setSt((p) => ({ ...p, title: e.target.value }))} />
            </label>
            <label>
              比例
              <select value={st.ratio} onChange={(e) => setSt((p) => ({ ...p, ratio: e.target.value as Ratio }))}>
                <option value="16:9">16:9</option>
                <option value="1:1">1:1</option>
              </select>
            </label>
            <label>
              模板
              <select
                value={st.template}
                onChange={(e) => setSt((p) => ({ ...p, template: e.target.value as Template }))}
              >
                <option value="gradient">渐变</option>
                <option value="solid">纯色</option>
                <option value="upload">上传图</option>
              </select>
            </label>
            {st.template === 'solid' && (
              <label>
                颜色
                <input type="color" value={st.solid} onChange={(e) => setSt((p) => ({ ...p, solid: e.target.value }))} />
              </label>
            )}
            <label>
              上传背景
              <input type="file" accept="image/*" onChange={(e) => onUpload(e.target.files?.[0] || null)} />
            </label>
            <button type="button" onClick={() => void exportPng()}>
              导出 PNG（{w}×{h}）
            </button>
            {!st.isPro && <p className="cc-hint">免费版右下角带水印；勾选 Pro 可去水印</p>}
          </section>
          <section className="cc-preview">
            <canvas ref={previewRef} className="cc-canvas" />
            <canvas ref={canvasRef} style={{ display: 'none' }} />
          </section>
        </div>
      </div>
    </div>
  )
}

export default CreatorCover
