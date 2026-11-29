import { useCallback, useEffect, useMemo, useRef, useState, type ChangeEvent } from 'react'
import apiConfig from '../../../../config/api.config'
import { recordAPI } from '../../../../config/api'
import { whoamiText } from '../../../../utils/accountSession'
import type { MediaItem } from '../../../../config/api'
import {
  processOneImage,
  processOneVideo,
  processOneAudio,
  uploadAll,
  mergeExifSuggested,
  formatGpsPlace,
  isAllowedAudioFile,
  AUDIO_MAX_BYTES,
} from '../../../../utils/baby-growth/mediaUploader'
import { saveOfflineDraft } from '../../../../utils/offlineDraft'
import type { ProcessedImage, ProcessedVideo, ProcessedAudio, ExifSuggestion } from '../../../../utils/baby-growth/mediaUploader'
import TagPicker from '../TagPicker'
import PhotoViewer from '../PhotoViewer'
import { RECORD_TYPE_LABELS, RECORD_TYPE_HINTS, RECORD_TYPE_TABS } from './types'
import type { RecordType, RecordComposerProps, ToastState } from './types'
import './RecordComposer.css'

function looksLikeCoordPlace(v: string): boolean {
  return /^\s*-?\d+(\.\d+)?\s*,\s*-?\d+(\.\d+)?\s*$/.test(v.trim())
}

async function resolvePlaceName(lat: number, lng: number, current: string): Promise<string> {
  const cur = current.trim()
  if (cur && !looksLikeCoordPlace(cur)) return cur
  try {
    const r = await recordAPI.reverseGeocode(lat, lng)
    if (r.error_code === 0 && r.place?.trim()) return r.place.trim()
  } catch {
    /* ignore */
  }
  return cur || formatGpsPlace(lat, lng)
}

const MOODS = ['😄', '😆', '🙂', '😐', '😫', '🥹', '😡', '😴']
const WEATHERS = ['☀️', '⛅', '☁️', '🌧️', '❄️', '🌫️', '🌪️', '🌈', '🌩️']
const LOCATION_PRESETS = ['家里', '社区医院']

function asRecordType(t: number | undefined): RecordType {
  if (t === 1 || t === 2 || t === 3 || t === 8) return t
  return 1
}

function toDatetimeLocal(ms?: number): string {
  if (!ms || ms <= 0) return ''
  const d = new Date(ms)
  if (!isFinite(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function mediaDownloadUrl(storageKey: string): string {
  const idx = storageKey.indexOf('/')
  if (idx === -1) return ''
  const container = storageKey.slice(0, idx)
  const key = storageKey.slice(idx + 1)
  return `${apiConfig.host}/snow/file/download?container=${encodeURIComponent(container)}&key=${encodeURIComponent(key)}`
}

function keptOfType(media: MediaItem[] | undefined, mediaType: 1 | 2 | 3): MediaItem[] {
  return (media ?? []).filter((m) => m.media_type === mediaType && m.storage_key && m.sha256)
}

function codePointLen(v: string): number {
  return Array.from(v).length
}

function RecordComposer({
  babyId,
  publisherUserId,
  onClose,
  onCreated,
  existingTags: composerExistingTags,
  editRecord,
  editMedia,
}: RecordComposerProps) {
  const isEdit = typeof editRecord?.id === 'number' && editRecord.id > 0
  const [recType, setRecType] = useState<RecordType>(() => asRecordType(editRecord?.type))
  const [content, setContent] = useState(() => editRecord?.content ?? '')
  const [publishAt, setPublishAt] = useState(() => toDatetimeLocal(editRecord?.publish_at))
  const [locationLat, setLocationLat] = useState(() =>
    typeof editRecord?.location_lat === 'number' && editRecord.location_lat !== 0 ? String(editRecord.location_lat) : '',
  )
  const [locationLng, setLocationLng] = useState(() =>
    typeof editRecord?.location_lng === 'number' && editRecord.location_lng !== 0 ? String(editRecord.location_lng) : '',
  )
  const [location, setLocation] = useState(() => editRecord?.location ?? '')
  const [mood, setMood] = useState(() => editRecord?.mood ?? '')
  const [weather, setWeather] = useState(() => editRecord?.weather ?? '')
  const [tags, setTags] = useState<string[]>(() => editRecord?.tags ?? [])

  const [images, setImages] = useState<File[]>([])
  const [video, setVideo] = useState<File | null>(null)
  const [audio, setAudio] = useState<File | null>(null)
  const [keptImages, setKeptImages] = useState<MediaItem[]>(() => keptOfType(editMedia, 1))
  const [keptVideo, setKeptVideo] = useState<MediaItem | null>(() => keptOfType(editMedia, 2)[0] ?? null)
  const [keptAudio, setKeptAudio] = useState<MediaItem | null>(() => keptOfType(editMedia, 3)[0] ?? null)
  const [preview, setPreview] = useState<number | null>(null)
  const previewUrls = useMemo(() => images.map((f) => URL.createObjectURL(f)), [images])
  const keptImageUrls = useMemo(() => keptImages.map((m) => mediaDownloadUrl(m.storage_key)), [keptImages])
  const allImageUrls = useMemo(() => [...keptImageUrls, ...previewUrls], [keptImageUrls, previewUrls])
  const audioUrl = useMemo(() => (audio ? URL.createObjectURL(audio) : ''), [audio])
  const keptAudioUrl = keptAudio ? mediaDownloadUrl(keptAudio.storage_key) : ''
  const keptVideoUrl = keptVideo ? mediaDownloadUrl(keptVideo.storage_key) : ''

  useEffect(() => {
    return () => {
      previewUrls.forEach((url) => URL.revokeObjectURL(url))
    }
  }, [previewUrls])

  useEffect(() => {
    return () => {
      if (audioUrl) URL.revokeObjectURL(audioUrl)
    }
  }, [audioUrl])

  const [dirtyPublishAt, setDirtyPublishAt] = useState(isEdit)
  const [dirtyLat, setDirtyLat] = useState(isEdit)
  const [dirtyLng, setDirtyLng] = useState(isEdit)
  const [dirtyLocation, setDirtyLocation] = useState(isEdit)

  const [saving, setSaving] = useState(false)
  const [toast, setToast] = useState<ToastState | null>(null)

  const cpCount = useMemo(() => codePointLen(content), [content])
  const contentOver = cpCount > 200

  const canSave = useMemo(() => {
    if (saving) return false
    if (contentOver) return false
    const hasContent = content.trim().length > 0
    if (recType === 8) return audio !== null || keptAudio !== null
    if (recType === 2) return video !== null || keptVideo !== null || hasContent
    const hasMedia = images.length > 0 || keptImages.length > 0 || video !== null || keptVideo !== null
    return hasContent || hasMedia
  }, [saving, contentOver, content, images.length, keptImages.length, video, keptVideo, audio, keptAudio, recType])

  useEffect(() => {
    if (!toast) return
    const t = setTimeout(() => setToast(null), 2500)
    return () => clearTimeout(t)
  }, [toast])

  /* --- media pick: 必须用页面内 <input>，iOS Safari 对动态 createElement+click 经常无响应 --- */
  function onImagesChosen(e: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(e.target.files ?? [])
    e.target.value = ''
    if (files.length === 0) return
    if (keptImages.length + images.length + files.length > 9) {
      const room = Math.max(0, 9 - keptImages.length - images.length)
      setToast({ type: 'err', msg: `最多9张图片，已忽略最后${files.length - room}张` })
      setImages([...images, ...files.slice(0, room)])
    } else {
      setImages([...images, ...files])
    }
    setVideo(null)
    setKeptVideo(null)
    setAudio(null)
    setKeptAudio(null)
  }

  function onVideoChosen(e: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(e.target.files ?? [])
    e.target.value = ''
    if (files.length === 0) return
    if (files.length > 1) {
      setToast({ type: 'err', msg: '一次只能发1个视频，已保留第一个' })
    }
    setVideo(files[0])
    setKeptVideo(null)
    setImages([])
    setKeptImages([])
    setAudio(null)
    setKeptAudio(null)
  }

  function onAudioChosen(e: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(e.target.files ?? [])
    e.target.value = ''
    if (files.length === 0) return
    const f = files[0]
    if (!isAllowedAudioFile(f)) {
      setToast({ type: 'err', msg: '请选择音频文件（mp3 / m4a / wav 等）' })
      return
    }
    if (f.size > AUDIO_MAX_BYTES) {
      setToast({ type: 'err', msg: '音频最大 50MB' })
      return
    }
    if (files.length > 1) {
      setToast({ type: 'err', msg: '一次只能发1段音频，已保留第一个' })
    }
    setAudio(f)
    setKeptAudio(null)
    setImages([])
    setKeptImages([])
    setVideo(null)
    setKeptVideo(null)
  }

  function removeImage(idx: number) {
    setImages((prev) => prev.filter((_, i) => i !== idx))
  }

  function removeKeptImage(idx: number) {
    setKeptImages((prev) => prev.filter((_, i) => i !== idx))
  }

  function removeVideo() {
    setVideo(null)
    setKeptVideo(null)
  }

  function removeAudio() {
    setAudio(null)
    setKeptAudio(null)
  }

  /* --- switch type resets media --- */
  function switchType(t: RecordType) {
    setRecType(t)
    if (t === 1) {
      setVideo(null)
      setKeptVideo(null)
      setAudio(null)
      setKeptAudio(null)
    }
    if (t === 2) {
      setImages([])
      setKeptImages([])
      setAudio(null)
      setKeptAudio(null)
    }
    if (t === 8) {
      setImages([])
      setKeptImages([])
      setVideo(null)
      setKeptVideo(null)
    }
    if (t === 3) {
      setImages([])
      setKeptImages([])
      setVideo(null)
      setKeptVideo(null)
      setAudio(null)
      setKeptAudio(null)
    }
    // reset dirty flags only on type switch
    setDirtyPublishAt(false)
    setDirtyLat(false)
    setDirtyLng(false)
    setDirtyLocation(false)
  }

  /* --- EXIF auto-fill from processed images --- */
  const exifFillTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const autoFillExif = useCallback(
    async (imgFiles: File[]) => {
      if (imgFiles.length === 0) return
      const results: { exif?: ExifSuggestion }[] = []
      for (const f of imgFiles) {
        try {
          const p = await processOneImage(f)
          results.push({ exif: p.exif })
        } catch {
          results.push({})
        }
      }
      const merged = mergeExifSuggested(results)
      if (!dirtyPublishAt && typeof merged.publishAtMs === 'number' && merged.publishAtMs > 0) {
        const d = new Date(merged.publishAtMs)
        setPublishAt(
          `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}T${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`,
        )
      }
      if (!dirtyLat && typeof merged.locationLat === 'number') {
        setLocationLat(String(merged.locationLat))
      }
      if (!dirtyLng && typeof merged.locationLng === 'number') {
        setLocationLng(String(merged.locationLng))
      }
      if (
        !dirtyLocation &&
        typeof merged.locationLat === 'number' &&
        typeof merged.locationLng === 'number'
      ) {
        const lat = merged.locationLat
        const lng = merged.locationLng
        void resolvePlaceName(lat, lng, '').then((place) => {
          setLocation((cur) => (cur.trim() && !looksLikeCoordPlace(cur) ? cur : place))
        })
      }
    },
    [dirtyPublishAt, dirtyLat, dirtyLng, dirtyLocation],
  )

  useEffect(() => {
    if (recType !== 1 || images.length === 0) return
    if (exifFillTimer.current) clearTimeout(exifFillTimer.current)
    exifFillTimer.current = setTimeout(() => {
      void autoFillExif(images)
    }, 300)
  }, [images, recType, autoFillExif])

  /* --- submit --- */
  async function onSubmit() {
    if (!canSave) return
    setSaving(true)
    try {
      // 1. process media
      const processed: Array<ProcessedImage | ProcessedVideo | ProcessedAudio> = []
      for (const f of images) {
        try {
          const p = await processOneImage(f)
          if (!p.sha256) {
            setToast({ type: 'err', msg: '图片处理失败，sha256为空' })
            setSaving(false)
            return
          }
          processed.push(p)
        } catch {
          setToast({ type: 'err', msg: `图片 ${f.name} 处理失败` })
          setSaving(false)
          return
        }
      }
      if (video) {
        try {
          const p = await processOneVideo(video)
          if (!p.sha256) {
            setToast({ type: 'err', msg: '视频处理失败，sha256为空' })
            setSaving(false)
            return
          }
          processed.push(p)
        } catch {
          setToast({ type: 'err', msg: `视频 ${video.name} 处理失败` })
          setSaving(false)
          return
        }
      }
      if (audio) {
        try {
          const p = await processOneAudio(audio)
          if (!p.sha256) {
            setToast({ type: 'err', msg: '音频处理失败，sha256为空' })
            setSaving(false)
            return
          }
          processed.push(p)
        } catch (e) {
          setToast({ type: 'err', msg: (e as Error).message || `音频 ${audio.name} 处理失败` })
          setSaving(false)
          return
        }
      }

      // 2. upload new files only
      let uploaded: MediaItem[] = []
      if (processed.length > 0) {
        const uploadURL = `${apiConfig.host}${apiConfig.seaweedfsUploadEndpoint}`
        const uploadResults = await uploadAll(processed, uploadURL)
        const failed = uploadResults.filter((r) => !r.ok)
        if (failed.length > 0) {
          setToast({ type: 'err', msg: `${failed[0].errorMsg ?? '上传失败'}（共${failed.length}个失败）` })
          setSaving(false)
          return
        }
        uploaded = uploadResults
          .filter((r) => r.uploaded)
          .map((r) => ({
            media_type: r.uploaded!.mediaType,
            storage_key: r.uploaded!.storageKey,
            sha256: r.uploaded!.sha256,
            size_bytes: r.uploaded!.sizeBytes,
            width_px: r.uploaded!.widthPx,
            height_px: r.uploaded!.heightPx,
            duration_seconds: r.uploaded!.durationSeconds,
            mime: r.uploaded!.mime,
            exif_json: r.uploaded!.exifJSON,
            sort_index: r.uploaded!.sortIndex,
          }))
      }

      let media: MediaItem[] = []
      if (recType === 1) {
        media = [...keptImages, ...uploaded]
      } else if (recType === 2) {
        media = video ? uploaded : keptVideo ? [keptVideo] : []
      } else if (recType === 8) {
        media = audio ? uploaded : keptAudio ? [keptAudio] : []
      }
      media = media.map((m, i) => ({ ...m, sort_index: i }))

      // 3. build request
      const merged = mergeExifSuggested(processed)
      let publishAtMs = publishAt ? new Date(publishAt).getTime() : 0
      if (!dirtyPublishAt && typeof merged.publishAtMs === 'number' && merged.publishAtMs > 0) {
        publishAtMs = merged.publishAtMs
      }
      let latNum = locationLat ? parseFloat(locationLat) : 0
      let lngNum = locationLng ? parseFloat(locationLng) : 0
      if (!dirtyLat && typeof merged.locationLat === 'number') latNum = merged.locationLat
      if (!dirtyLng && typeof merged.locationLng === 'number') lngNum = merged.locationLng
      let place = location.trim()
      if (isFinite(latNum) && isFinite(lngNum) && latNum !== 0 && lngNum !== 0) {
        if (!place || looksLikeCoordPlace(place)) {
          place = await resolvePlaceName(latNum, lngNum, place)
        }
      }

      if (isEdit && editRecord) {
        const r = await recordAPI.update({
          id: editRecord.id,
          owner_user_id: publisherUserId,
          publisher_user_id: publisherUserId,
          type: recType,
          content: content.trim(),
          publish_at: publishAtMs > 0 ? publishAtMs : 0,
          location: place,
          location_lat: isFinite(latNum) ? latNum : 0,
          location_lng: isFinite(lngNum) ? lngNum : 0,
          mood,
          weather,
          tags,
          replace_media: true,
          media,
        })
        if (r.error_code !== 0) {
          setToast({ type: 'err', msg: `${r.error_code}: ${r.error_msg ?? '保存失败'}` })
          setSaving(false)
          return
        }
        setToast({ type: 'ok', msg: '记录已更新' })
        onCreated()
        setTimeout(onClose, 600)
        return
      }

      const body: Parameters<typeof recordAPI.create>[0] = {
        baby_id: babyId,
        publisher_user_id: publisherUserId,
        type: recType,
        content: content.trim(),
        publish_at: publishAtMs > 0 ? publishAtMs : 0,
        location_lat: isFinite(latNum) ? latNum : 0,
        location_lng: isFinite(lngNum) ? lngNum : 0,
      }
      if (place) {
        body.location = place
      }
      if (mood) {
        body.mood = mood
      }
      if (weather) {
        body.weather = weather
      }
      if (tags.length > 0) {
        body.tags = tags
      }
      if (media.length > 0) {
        body.media = media
      }

      const r = await recordAPI.create(body)
      if (r.error_code !== 0) {
        setToast({ type: 'err', msg: `${r.error_code}: ${r.error_msg ?? '创建失败'}` })
        setSaving(false)
        return
      }
      setToast({ type: 'ok', msg: '记录发布成功！' })
      onCreated()
      // auto-close after short delay
      setTimeout(onClose, 600)
    } catch (e) {
      const message = (e as Error).message || ''
      if (!isEdit && (!navigator.onLine || /failed|network|load|fetch/i.test(message))) {
        await saveOfflineDraft({
          id: `${babyId}-${Date.now()}`,
          babyId,
          content: content.trim(),
          createdAt: Date.now(),
        })
        setToast({ type: 'ok', msg: '没有网络，这段文字已存在本机，联网后再发' })
      } else {
        setToast({ type: 'err', msg: `提交失败：${message}` })
      }
      setSaving(false)
    }
  }

  /* --- render --- */
  return (
    <div className="rec-composer-mask" onClick={onClose}>
      <div className="rec-composer" onClick={(e) => e.stopPropagation()}>
        <div className="rec-composer-header">
          <h2>{isEdit ? '✏️ 编辑记录' : '📝 发布记录'}</h2>
          <button className="rec-composer-close" onClick={onClose}>
            ×
          </button>
        </div>

        <div className="rec-composer-body">
          {/* type tabs */}
          <div className="rec-type-tabs">
            {RECORD_TYPE_TABS.map((t) => (
              <button
                key={t}
                className={`rec-type-tab ${t === recType ? 'on' : ''}`}
                onClick={() => switchType(t)}
              >
                {RECORD_TYPE_LABELS[t]}
              </button>
            ))}
          </div>
          <p className="rec-type-hint">{RECORD_TYPE_HINTS[recType]}</p>
          <p className="rec-publisher">将以 {whoamiText() || '当前账号'} {isEdit ? '保存' : '发布'}</p>

          {/* media zone */}
          {recType === 1 && (
            <div className="rec-media-zone">
              <input
                id="rec-pick-images"
                className="rec-file-input"
                type="file"
                accept="image/jpeg,image/png,image/webp,image/gif,image/heic,image/heif,image/*"
                multiple
                onChange={onImagesChosen}
              />
              {keptImages.length === 0 && images.length === 0 ? (
                <label className="rec-media-pick" htmlFor="rec-pick-images">
                  <span className="icon">🖼️</span>
                  点击选择图片（最多9张）
                </label>
              ) : (
                <div className="rec-media-grid">
                  {keptImages.map((m, i) => (
                    <div key={`kept-${m.storage_key}-${i}`} className="rec-media-cell">
                      <img
                        src={keptImageUrls[i]}
                        alt="已上传"
                        onClick={() => setPreview(i)}
                      />
                      <button className="rec-media-del" onClick={() => removeKeptImage(i)}>
                        ×
                      </button>
                    </div>
                  ))}
                  {images.map((f, i) => (
                    <div key={`${f.name}-${i}`} className="rec-media-cell">
                      <img
                        src={previewUrls[i]}
                        alt={f.name}
                        onClick={() => setPreview(keptImages.length + i)}
                      />
                      <button className="rec-media-del" onClick={() => removeImage(i)}>
                        ×
                      </button>
                    </div>
                  ))}
                  {keptImages.length + images.length < 9 && (
                    <label className="rec-media-cell rec-media-pick" htmlFor="rec-pick-images">
                      <span className="icon">＋</span>
                    </label>
                  )}
                </div>
              )}
            </div>
          )}

          {recType === 2 && (
            <div className="rec-media-zone">
              <input
                id="rec-pick-video"
                className="rec-file-input"
                type="file"
                accept="video/mp4,video/quicktime,video/*,.mov,.mp4,.m4v"
                onChange={onVideoChosen}
              />
              {!video && !keptVideo ? (
                <label className="rec-media-pick" htmlFor="rec-pick-video">
                  <span className="icon">🎬</span>
                  点击选择视频（限1个）
                </label>
              ) : (
                <div className="rec-video-preview">
                  <video src={video ? URL.createObjectURL(video) : keptVideoUrl} controls />
                  <button className="rec-media-del" onClick={removeVideo}>
                    ×
                  </button>
                </div>
              )}
            </div>
          )}

          {recType === 8 && (
            <div className="rec-media-zone">
              <input
                id="rec-pick-audio"
                className="rec-file-input"
                type="file"
                accept="audio/mpeg,audio/mp4,audio/wav,audio/aac,audio/ogg,audio/webm,audio/x-m4a,audio/amr,.mp3,.m4a,.aac,.wav,.ogg,.webm,.flac,.amr"
                onChange={onAudioChosen}
              />
              {!audio && !keptAudio ? (
                <label className="rec-media-pick" htmlFor="rec-pick-audio">
                  <span className="icon">🎧</span>
                  点击选择音频（限1段，最长10分钟）
                </label>
              ) : (
                <div className="rec-audio-preview">
                  <audio src={audioUrl || keptAudioUrl} controls preload="metadata" />
                  <p className="rec-audio-name">{audio?.name || '已上传音频'}</p>
                  <button className="rec-media-del" onClick={removeAudio}>
                    ×
                  </button>
                </div>
              )}
            </div>
          )}

          {/* content */}
          <div className="rec-field">
            <label>正文</label>
            <textarea
              className={contentOver ? 'err' : ''}
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder="记录此刻的心情、宝宝的小进步..."
              maxLength={250}
            />
            <span className={`rec-char-count ${contentOver ? 'warn' : ''}`}>
              {cpCount}/200
            </span>
          </div>

          {/* mood picker */}
          <div className="rec-meta-row">
            <label className="rec-meta-label">心情</label>
            <div className="rec-meta-emojis">
              {MOODS.map((e) => (
                <button
                  key={e}
                  className={`rec-meta-btn rec-mood-emoji ${mood === e ? 'on' : ''}`}
                  onClick={() => setMood(mood === e ? '' : e)}
                >
                  {e}
                </button>
              ))}
            </div>
          </div>

          {/* weather picker */}
          <div className="rec-meta-row">
            <label className="rec-meta-label">天气</label>
            <div className="rec-meta-emojis">
              {WEATHERS.map((e) => (
                <button
                  key={e}
                  className={`rec-meta-btn rec-weather-emoji ${weather === e ? 'on' : ''}`}
                  onClick={() => setWeather(weather === e ? '' : e)}
                >
                  {e}
                </button>
              ))}
            </div>
          </div>

          {/* location */}
          <div className="rec-meta-row">
            <label className="rec-meta-label">地点</label>
            <div className="rec-location-wrap">
              <input
                className="rec-location-input"
                value={location}
                onChange={(e) => {
                  setLocation(e.target.value)
                  setDirtyLocation(true)
                }}
                placeholder="记录地点（选填）"
                maxLength={256}
              />
              <div className="rec-location-presets">
                {LOCATION_PRESETS.map((p) => (
                  <button
                    key={p}
                    className={`rec-meta-btn rec-preset-btn ${location === p ? 'on' : ''}`}
                    onClick={() => {
                      setDirtyLocation(true)
                      setLocation(location === p ? '' : p)
                    }}
                  >
                    {p}
                  </button>
                ))}
              </div>
            </div>
          </div>

          {/* tags */}
          <div className="rec-meta-row">
            <label className="rec-meta-label">标签</label>
            <TagPicker tags={tags} onChange={setTags} existingTags={composerExistingTags} />
          </div>

          {/* EXIF fields */}
          <div className="rec-exif-row">
            <div className="rec-field">
              <label>
                发布时间
                {dirtyPublishAt && <span className="rec-exif-badge">已手动修改</span>}
              </label>
              <input
                type="datetime-local"
                value={publishAt}
                onChange={(e) => {
                  setPublishAt(e.target.value)
                  setDirtyPublishAt(true)
                }}
                className={publishAt ? '' : 'err'}
              />
            </div>
            <div />
          </div>

          <div className="rec-exif-row">
            <div className="rec-field">
              <label>
                纬度 {dirtyLat && <span className="rec-exif-badge">手动</span>}
              </label>
              <input
                type="text"
                inputMode="decimal"
                value={locationLat}
                placeholder="自动提取..."
                onChange={(e) => {
                  setLocationLat(e.target.value)
                  setDirtyLat(true)
                }}
              />
            </div>
            <div className="rec-field">
              <label>
                经度 {dirtyLng && <span className="rec-exif-badge">手动</span>}
              </label>
              <input
                type="text"
                inputMode="decimal"
                value={locationLng}
                placeholder="自动提取..."
                onChange={(e) => {
                  setLocationLng(e.target.value)
                  setDirtyLng(true)
                }}
              />
            </div>
          </div>

          {/* actions */}
          <div className="rec-composer-actions">
            <button className="rec-cancel-btn" onClick={onClose}>
              取消
            </button>
            <button className="rec-submit-btn" disabled={!canSave} onClick={() => void onSubmit()}>
              {saving ? (isEdit ? '保存中...' : '发布中...') : isEdit ? '保存' : '发布'}
            </button>
          </div>
        </div>
      </div>

      {preview !== null && allImageUrls[preview] && (
        <PhotoViewer
          urls={allImageUrls}
          index={preview}
          onIndex={setPreview}
          onClose={() => setPreview(null)}
        />
      )}

      {toast && <div className={`rec-toast ${toast.type}`}>{toast.msg}</div>}
    </div>
  )
}

export default RecordComposer