const HOST =
  typeof window !== 'undefined' && import.meta.env.DEV
    ? window.location.origin
    : (import.meta.env.VITE_DRAMA_OPERATIONS_API as string | undefined)?.replace(/\/$/, '') || ''

export default {
  host: HOST,
  baseURL: HOST,
}
