type Props = {
  skinLabel: string
  scale: number
  error: string
  onClose: () => void
  onScale: (n: number) => void
  onImport: (file: File) => void | Promise<void>
  onReset: () => void | Promise<void>
}

export default function DesktopPetStyle({
  skinLabel,
  scale,
  error,
  onClose,
  onScale,
  onImport,
  onReset,
}: Props) {
  return (
    <div className="desktop-pet-style" role="dialog" aria-label="宠物外观">
      <div className="desktop-pet-style__card">
        <header className="desktop-pet-style__head">
          <h2>宠物外观</h2>
          <button type="button" className="desktop-pet__btn" onClick={onClose}>
            关闭
          </button>
        </header>
        <p className="desktop-pet-style__meta">当前：{skinLabel}</p>
        <label className="desktop-pet-style__row">
          <span>缩放 {scale.toFixed(2)}</span>
          <input
            type="range"
            min={0.6}
            max={1.6}
            step={0.05}
            value={scale}
            onChange={(e) => onScale(Number(e.target.value))}
          />
        </label>
        <label className="desktop-pet-style__row desktop-pet-style__file">
          <span>导入动画包（.riv 或 .zip）</span>
          <input
            type="file"
            accept=".riv,.zip,application/zip"
            onChange={(e) => {
              const f = e.target.files?.[0]
              if (f) void onImport(f)
              e.target.value = ''
            }}
          />
        </label>
        <p className="desktop-pet-style__hint">
          在 Rive / AE 做好动画后导出再导入。ZIP 需包含 pet.pack.json。不支持 Live2D
          .moc3。
        </p>
        <div className="desktop-pet-style__actions">
          <button
            type="button"
            className="desktop-pet__btn desktop-pet__btn--primary"
            onClick={() => void onReset()}
          >
            恢复默认小狗
          </button>
        </div>
        {error ? <p className="desktop-pet-style__err">{error}</p> : null}
      </div>
    </div>
  )
}
