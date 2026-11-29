import { useEffect, useState } from 'react'
import './PhotoViewer.css'

export default function PhotoViewer({
  urls,
  index,
  onIndex,
  onClose,
}: {
  urls: string[]
  index: number
  onIndex: (index: number) => void
  onClose: () => void
}) {
  const [zoom, setZoom] = useState(1)

  useEffect(() => {
    setZoom(1)
  }, [index])

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        e.stopPropagation()
        onClose()
      }
      if (e.key === 'ArrowLeft' && index > 0) onIndex(index - 1)
      if (e.key === 'ArrowRight' && index < urls.length - 1) onIndex(index + 1)
    }
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    window.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prev
      window.removeEventListener('keydown', onKey)
    }
  }, [index, urls.length, onClose, onIndex])

  return (
    <div className="tl-lightbox" role="dialog" aria-modal="true" aria-label="查看照片" onClick={onClose}>
      <button type="button" className="tl-lightbox-close" onClick={onClose}>关闭</button>
      <div className={`tl-lightbox-stage${zoom > 1 ? ' zoom' : ''}`} onClick={(e) => e.stopPropagation()}>
        <img
          src={urls[index]}
          alt=""
          style={zoom > 1 ? { width: '180vw', maxWidth: 'none', maxHeight: 'none' } : undefined}
          onClick={() => setZoom((z) => (z === 1 ? 2 : 1))}
        />
      </div>
      <div className="tl-lightbox-bar" onClick={(e) => e.stopPropagation()}>
        {urls.length > 1 && (
          <button type="button" disabled={index === 0} onClick={() => onIndex(index - 1)}>上一张</button>
        )}
        <span>{index + 1} / {urls.length}</span>
        {urls.length > 1 && (
          <button type="button" disabled={index === urls.length - 1} onClick={() => onIndex(index + 1)}>下一张</button>
        )}
        <button type="button" onClick={() => setZoom((z) => (z === 1 ? 2 : 1))}>{zoom === 1 ? '放大' : '还原'}</button>
      </div>
    </div>
  )
}
