import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

const API_TARGET = process.env.VITE_CONTENTHUB_API || 'http://127.0.0.1:8883'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5174,
    strictPort: true,
    host: '0.0.0.0',
    proxy: {
      // 同源代理，避开本机 http_proxy 对 :8883 POST 的拦截
      '/glstr': { target: API_TARGET, changeOrigin: true },
      '/content': { target: API_TARGET, changeOrigin: true },
    },
  },
})
