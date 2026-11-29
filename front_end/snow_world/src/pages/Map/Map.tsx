import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { recordAPI, type MapPoint } from '../../config/api'
import './Map.css'

const DEFAULT_CENTER: L.LatLngExpression = [35.8617, 104.1954]
const DEFAULT_ZOOM = 4

/** Stamen Watercolor（Cooper Hewitt 托管，无 Key）：水彩卡通底图。 */
const WATERCOLOR_URL =
  'https://watercolormaps.collection.cooperhewitt.org/tile/watercolor/{z}/{x}/{y}.jpg'
const WATERCOLOR_ATTR =
  'Map tiles by <a href="http://stamen.com">Stamen Design</a>, <a href="http://creativecommons.org/licenses/by/3.0">CC BY 3.0</a> — Map data © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'

function formatTime(ms?: number): string {
  if (!ms) return ''
  const d = new Date(ms)
  if (!isFinite(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export default function MapPage() {
  const babyId = Number(useParams().babyId)
  const mapEl = useRef<HTMLDivElement>(null)
  const mapRef = useRef<L.Map | null>(null)
  const [points, setPoints] = useState<MapPoint[]>([])
  const [msg, setMsg] = useState('')
  const [loading, setLoading] = useState(true)
  const [mapReady, setMapReady] = useState(false)

  useEffect(() => {
    if (!babyId) {
      setMsg('缺少宝宝 ID')
      setLoading(false)
      return
    }
    let cancelled = false
    setLoading(true)
    void recordAPI.mapPoints(babyId).then((res) => {
      if (cancelled) return
      if (res.error_code !== 0) {
        setMsg(res.error_msg || '加载地图点失败')
        setPoints([])
        setLoading(false)
        return
      }
      setPoints(res.list || [])
      setMsg('')
      setLoading(false)
    })
    return () => {
      cancelled = true
    }
  }, [babyId])

  useEffect(() => {
    if (!mapEl.current || mapRef.current) return
    const map = L.map(mapEl.current, {
      zoomControl: true,
      attributionControl: true,
    }).setView(DEFAULT_CENTER, DEFAULT_ZOOM)

    L.tileLayer(WATERCOLOR_URL, {
      attribution: WATERCOLOR_ATTR,
      maxZoom: 16,
      minZoom: 2,
      errorTileUrl:
        'data:image/svg+xml,' +
        encodeURIComponent(
          '<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256"><rect fill="#fff6ee" width="256" height="256"/></svg>',
        ),
    }).addTo(map)

    mapRef.current = map
    setMapReady(true)

    const resize = () => map.invalidateSize()
    requestAnimationFrame(resize)
    const t = window.setTimeout(resize, 200)
    window.addEventListener('resize', resize)

    return () => {
      window.clearTimeout(t)
      window.removeEventListener('resize', resize)
      map.remove()
      mapRef.current = null
      setMapReady(false)
    }
  }, [])

  useEffect(() => {
    const map = mapRef.current
    if (!map || !mapReady) return

    map.eachLayer((layer) => {
      if (layer instanceof L.Marker) map.removeLayer(layer)
    })

    if (!points.length) {
      map.setView(DEFAULT_CENTER, DEFAULT_ZOOM)
      map.invalidateSize()
      return
    }

    const latlngs: L.LatLngExpression[] = []
    const icon = L.divIcon({
      className: 'baby-map-pin',
      html: '<span class="baby-map-pin-bubble" aria-hidden="true"><span>♡</span></span>',
      iconSize: [36, 36],
      iconAnchor: [18, 32],
      popupAnchor: [0, -28],
    })

    for (const p of points) {
      const latlng: L.LatLngExpression = [p.location_lat, p.location_lng]
      latlngs.push(latlng)
      const title = (p.location && p.location.trim()) || '未命名地点'
      const body = (p.content || p.title || '').trim()
      const when = formatTime(p.publish_at)
      const popup = `
        <div class="baby-map-popup">
          <strong>${escapeHtml(title)}</strong>
          ${when ? `<div class="baby-map-popup-meta">${escapeHtml(when)}</div>` : ''}
          ${body ? `<div class="baby-map-popup-body">${escapeHtml(body)}</div>` : ''}
          <a class="baby-map-popup-link" href="/baby/timeline/${babyId}">查看时间轴</a>
        </div>
      `
      L.marker(latlng, { icon }).addTo(map).bindPopup(popup)
    }
    map.fitBounds(L.latLngBounds(latlngs).pad(0.2), { maxZoom: 14 })
    map.invalidateSize()
  }, [points, babyId, mapReady])

  return (
    <div className="baby-map-page">
      <div className="baby-map-toolbar">
        <Link className="baby-map-back" to="/baby">
          ← 返回宝宝手账
        </Link>
        <h1>成长足迹</h1>
        <p className="baby-map-sub">水彩卡通地图 · 有经纬度的发布记录会打点</p>
        {loading && <p className="baby-map-hint">加载中…</p>}
        {!loading && msg && <p className="baby-map-err">{msg}</p>}
        {!loading && !msg && points.length === 0 && (
          <p className="baby-map-hint">还没有带位置的记录，发布时带上照片 GPS 或手动填经纬度</p>
        )}
        {!loading && points.length > 0 && (
          <p className="baby-map-hint">共 {points.length} 个地点</p>
        )}
      </div>
      <div className="baby-map-canvas" ref={mapEl} />
    </div>
  )
}

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}
