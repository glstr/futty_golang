import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import './UIKit.css'

const PACK = `Snow UI Kit — starter pack
Buttons: primary / secondary / ghost
Inputs: text / textarea
Cards: simple surface
Dark mode: data-theme=dark
License tiers: Free / Pro / Team
`

function UIKit() {
  const [dark, setDark] = useState(false)
  const [tier, setTier] = useState<'free' | 'pro' | 'team'>('free')

  useEffect(() => {
    document.documentElement.setAttribute('data-uk-theme', dark ? 'dark' : 'light')
    return () => document.documentElement.removeAttribute('data-uk-theme')
  }, [dark])

  function downloadPack() {
    const blob = new Blob([PACK], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'ui-kit-pack.txt'
    a.click()
    URL.revokeObjectURL(url)
  }

  return (
    <div className={`uk-root ${dark ? 'uk-dark' : ''}`}>
      <div className="uk-wrap">
        <Link to="/" className="uk-back">← 作品墙</Link>
        <header className="uk-header">
          <div>
            <h1>UI Kit</h1>
            <p>按钮 / 输入 / 卡片展示 · 暗色切换 · 许可档位 · 静态包下载</p>
          </div>
          <label>
            <input type="checkbox" checked={dark} onChange={(e) => setDark(e.target.checked)} /> 暗色模式
          </label>
        </header>
        <section className="uk-section">
          <h2>Buttons</h2>
          <div className="uk-row">
            <button type="button" className="uk-btn uk-btn-primary">
              Primary
            </button>
            <button type="button" className="uk-btn uk-btn-secondary">
              Secondary
            </button>
            <button type="button" className="uk-btn uk-btn-ghost">
              Ghost
            </button>
          </div>
        </section>
        <section className="uk-section">
          <h2>Inputs</h2>
          <div className="uk-row uk-col">
            <input className="uk-input" placeholder="Text input" />
            <textarea className="uk-input" rows={3} placeholder="Textarea" />
          </div>
        </section>
        <section className="uk-section">
          <h2>Cards</h2>
          <div className="uk-card">
            <h3>Surface card</h3>
            <p>用于交互容器的轻量卡片示例。</p>
          </div>
        </section>
        <section className="uk-section">
          <h2>License tiers</h2>
          <div className="uk-row">
            {(['free', 'pro', 'team'] as const).map((t) => (
              <button
                key={t}
                type="button"
                className={`uk-btn ${tier === t ? 'uk-btn-primary' : 'uk-btn-secondary'}`}
                onClick={() => setTier(t)}
              >
                {t.toUpperCase()}
              </button>
            ))}
          </div>
          <p className="uk-tier-desc">
            当前：{tier === 'free' && '个人试用组件'}
            {tier === 'pro' && '商用组件 + 暗色主题'}
            {tier === 'team' && '团队共享 + 设计 token'}
          </p>
        </section>
        <button type="button" className="uk-btn uk-btn-primary" onClick={downloadPack}>
          下载 pack.txt
        </button>
      </div>
    </div>
  )
}

export default UIKit
