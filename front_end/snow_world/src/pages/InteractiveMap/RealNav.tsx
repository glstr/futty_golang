import { useEffect, useRef, useState } from 'react'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { imapAPI } from '../../config/api'

type Pt = { lat: number; lng: number }

export default function RealNav() {
  const el = useRef<HTMLDivElement>(null)
  const mapRef = useRef<L.Map | null>(null)
  const layerRef = useRef<L.LayerGroup | null>(null)
  const [from, setFrom] = useState<Pt | null>(null)
  const [to, setTo] = useState<Pt | null>(null)
  const [mode, setMode] = useState<'foot' | 'car'>('foot')
  const [msg, setMsg] = useState('在地图上点选起点，再点终点')
  const [info, setInfo] = useState('')

  useEffect(() => {
    if (!el.current || mapRef.current) return
    const map = L.map(el.current).setView([39.9, 116.4], 12)
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; OpenStreetMap',
      maxZoom: 19,
    }).addTo(map)
    layerRef.current = L.layerGroup().addTo(map)
    map.on('click', (e) => {
      setFrom((prev) => {
        if (!prev) {
          setMsg('再点选终点')
          return { lat: e.latlng.lat, lng: e.latlng.lng }
        }
        setTo({ lat: e.latlng.lat, lng: e.latlng.lng })
        setMsg('已选起终点，点「规划路线」')
        return prev
      })
    })
    mapRef.current = map
    return () => {
      map.remove()
      mapRef.current = null
    }
  }, [])

  useEffect(() => {
    const layer = layerRef.current
    if (!layer) return
    layer.clearLayers()
    if (from) L.circleMarker([from.lat, from.lng], { radius: 8, color: '#a7e0c4' }).addTo(layer).bindPopup('起点')
    if (to) L.circleMarker([to.lat, to.lng], { radius: 8, color: '#e07a7a' }).addTo(layer).bindPopup('终点')
  }, [from, to])

  async function route() {
    if (!from || !to) {
      setMsg('请先选起点和终点')
      return
    }
    setMsg('规划中…')
    const r = await imapAPI.route(from.lng, from.lat, to.lng, to.lat, mode)
    if (r.error_code !== 0 || !r.points?.length) {
      setMsg(r.error_msg || '路线失败')
      return
    }
    const layer = layerRef.current
    const map = mapRef.current
    if (!layer || !map) return
    const latlngs = r.points.map((p) => [p.lat, p.lng] as [number, number])
    const line = L.polyline(latlngs, { color: '#7ab0e0', weight: 5 }).addTo(layer)
    map.fitBounds(line.getBounds().pad(0.15))
    setInfo(`距离 ${(r.distance_m! / 1000).toFixed(2)} km · 约 ${Math.round((r.duration_s || 0) / 60)} 分钟`)
    setMsg('路线已画出（不是游戏道路）')
  }

  function useMyLocation() {
    if (!navigator.geolocation) {
      setMsg('浏览器不支持定位，请手选起点')
      return
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        setFrom({ lat: pos.coords.latitude, lng: pos.coords.longitude })
        mapRef.current?.setView([pos.coords.latitude, pos.coords.longitude], 14)
        setMsg('已用当前位置作起点，请点选终点')
      },
      () => setMsg('未授权定位，请手选起点'),
    )
  }

  return (
    <div>
      <div className="imap-nav-tools">
        <button type="button" onClick={useMyLocation}>
          我的位置作起点
        </button>
        <button type="button" className="ghost" onClick={() => { setFrom(null); setTo(null); setInfo(''); setMsg('在地图上点选起点，再点终点'); layerRef.current?.clearLayers() }}>
          清空
        </button>
        <label>
          <input type="radio" checked={mode === 'foot'} onChange={() => setMode('foot')} /> 步行
        </label>
        <label>
          <input type="radio" checked={mode === 'car'} onChange={() => setMode('car')} /> 驾车
        </label>
        <button type="button" onClick={() => void route()}>
          规划路线
        </button>
        <span className="imap-msg">{msg}</span>
        <span className="imap-msg">{info}</span>
      </div>
      <div className="imap-nav-map" ref={el} />
    </div>
  )
}
