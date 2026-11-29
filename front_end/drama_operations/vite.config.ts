import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

const API_TARGET = process.env.VITE_DRAMA_OPERATIONS_API || 'http://127.0.0.1:8886'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5175,
    strictPort: true,
    host: '0.0.0.0',
    proxy: {
      '/ops': { target: API_TARGET, changeOrigin: true },
    },
  },
})
