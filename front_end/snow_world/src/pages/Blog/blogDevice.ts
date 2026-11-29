const KEY = 'snow_blog_device_key'

export function blogDeviceKey(): string {
  try {
    let v = localStorage.getItem(KEY)
    if (v && v.length >= 8) return v
    v = `d_${Math.random().toString(36).slice(2)}_${Date.now().toString(36)}`
    localStorage.setItem(KEY, v)
    return v
  } catch {
    return `tmp_${Date.now()}`
  }
}
