import { useState } from 'react'
import GameView from './GameView'
import Editor from './Editor'
import RealNav from './RealNav'
import { PLAY_MAP_KEY } from './data/demoMap'
import './InteractiveMap.css'

type Tab = 'game' | 'editor' | 'nav'

export default function InteractiveMap() {
  const [tab, setTab] = useState<Tab>('game')
  const [trial, setTrial] = useState(0)

  function playDemo() {
    sessionStorage.removeItem(PLAY_MAP_KEY)
    setTrial((n) => n + 1)
    setTab('game')
  }

  function playCustom() {
    setTrial((n) => n + 1)
    setTab('game')
  }

  return (
    <div className="imap-root">
      <div className="imap-tabs">
        <button type="button" className={tab === 'game' ? 'active' : ''} onClick={() => setTab('game')}>
          试玩测试地图
        </button>
        <button type="button" className={tab === 'editor' ? 'active' : ''} onClick={() => setTab('editor')}>
          地图编辑器
        </button>
        <button type="button" className={tab === 'nav' ? 'active' : ''} onClick={() => setTab('nav')}>
          真实导航
        </button>
      </div>
      {tab === 'game' && <GameView resetSignal={trial} />}
      {tab === 'editor' && <Editor onPlayCustom={playCustom} onPlayDemo={playDemo} />}
      {tab === 'nav' && <RealNav />}
    </div>
  )
}
