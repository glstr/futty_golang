import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { glstrAPI } from '../config/api'

const DEFAULT_AVATAR = '/images/default-avatar.svg'
const MAX_BYTES = 2 * 1024 * 1024
const ALLOWED = new Set(['image/jpeg', 'image/png', 'image/webp'])

function runeCount(s: string): number {
  return Array.from(s).length
}

export default function ProfileEdit() {
  const nav = useNavigate()
  const [nickname, setNickname] = useState('')
  const [originNick, setOriginNick] = useState('')
  const [avatarURL, setAvatarURL] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [preview, setPreview] = useState('')
  const [avatarErr, setAvatarErr] = useState('')
  const [nickErr, setNickErr] = useState('')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      try {
        await glstrAPI.ensureGuest()
        const r = await glstrAPI.me()
        if (cancelled) return
        if (r.error_code !== 0) throw new Error(r.error_msg || '加载失败')
        setNickname(r.nickname || '')
        setOriginNick(r.nickname || '')
        setAvatarURL(r.avatar_url || '')
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      } finally {
        if (!cancelled) setLoading(false)
      }
    })()
    return () => {
      cancelled = true
    }
  }, [])

  const trimmed = nickname.trim()
  const nickOK = runeCount(trimmed) >= 1 && runeCount(trimmed) <= 20
  const nickChanged = trimmed !== originNick.trim()
  const canSave = nickOK && !busy

  const shownAvatar = preview || avatarURL || DEFAULT_AVATAR

  const onPick = (picked: File | undefined) => {
    setAvatarErr('')
    if (!picked) return
    const typeOK = ALLOWED.has(picked.type) || /\.(jpe?g|png|webp)$/i.test(picked.name)
    if (!typeOK) {
      setAvatarErr('头像仅支持 JPG、PNG、WEBP')
      setFile(null)
      setPreview('')
      return
    }
    if (picked.size > MAX_BYTES) {
      setAvatarErr('头像不能超过 2MB')
      setFile(null)
      setPreview('')
      return
    }
    setFile(picked)
    setPreview(URL.createObjectURL(picked))
  }

  const save = async () => {
    setNickErr('')
    setErr('')
    if (!nickOK) {
      setNickErr('昵称须为 1～20 个字符')
      return
    }
    if (!nickChanged && !file) {
      nav('/me')
      return
    }
    setBusy(true)
    try {
      if (file) {
        const up = await glstrAPI.uploadAvatar(file)
        if (up.error_code !== 0) throw new Error(up.error_msg || '头像上传失败')
      }
      if (nickChanged) {
        const up = await glstrAPI.updateProfile(trimmed)
        if (up.error_code !== 0) throw new Error(up.error_msg || '保存失败')
      }
      nav('/me')
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const countLabel = useMemo(() => `${runeCount(trimmed)}/20`, [trimmed])

  return (
    <div className="app-shell narrow">
      <div className="page-head">
        <Link className="back" to="/me">
          &lt; 返回
        </Link>
        <h1>编辑资料</h1>
      </div>
      {loading && <p className="state">加载中…</p>}
      {!loading && (
        <>
          <section className="me-card avatar-edit">
            <img className="user-avatar lg" src={shownAvatar} alt="头像" />
            <label className="pick-btn">
              更换头像
              <input
                type="file"
                accept="image/jpeg,image/png,image/webp"
                onChange={(e) => onPick(e.target.files?.[0])}
              />
            </label>
            <p className="hint">支持 JPG / PNG / WEBP，不超过 2MB</p>
            {avatarErr && <p className="state error">{avatarErr}</p>}
          </section>
          <section className="me-card">
            <label className="nick-row">
              昵称
              <input
                value={nickname}
                onChange={(e) => {
                  setNickname(e.target.value)
                  setNickErr('')
                }}
              />
              <span className="nick-count">{countLabel}</span>
            </label>
            {!nickOK && <p className="state error">昵称须为 1～20 个字符</p>}
            {nickErr && <p className="state error">{nickErr}</p>}
          </section>
          {err && <p className="state error">{err}</p>}
          <button type="button" className="save-btn" disabled={!canSave} onClick={() => void save()}>
            保存
          </button>
        </>
      )}
    </div>
  )
}
