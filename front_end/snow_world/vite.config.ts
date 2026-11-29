import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const dataPetDir = path.resolve(__dirname, '../../data/pet')

function lanIPv4(): string {
  const nets = os.networkInterfaces()
  const preferred = ['en0', 'en1']
  for (const name of preferred) {
    for (const addr of nets[name] ?? []) {
      if (addr.family === 'IPv4' && !addr.internal) return addr.address
    }
  }
  for (const addrs of Object.values(nets)) {
    for (const addr of addrs ?? []) {
      if (addr.family === 'IPv4' && !addr.internal) return addr.address
    }
  }
  return '127.0.0.1'
}

function snowLanHostPlugin(apiHost: string): Plugin {
  const resolved = '\0virtual:snow-lan-api-host'
  return {
    name: 'snow-lan-api-host',
    resolveId(id) {
      if (id === 'virtual:snow-lan-api-host') return resolved
    },
    load(id) {
      if (id === resolved) return `export const lanApiHost = ${JSON.stringify(apiHost)}\n`
    },
  }
}

/** 开发 / 构建时提供仓库根目录 data/pet 下的 .riv */
function dataPetStaticPlugin(): Plugin {
  const mount = '/data/pet/'
  return {
    name: 'data-pet-static',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        if (!req.url?.startsWith(mount)) return next()
        const rel = decodeURIComponent(req.url.slice(mount.length).split('?')[0] || '')
        if (!rel || rel.includes('..') || path.isAbsolute(rel)) {
          res.statusCode = 403
          res.end('forbidden')
          return
        }
        const file = path.resolve(dataPetDir, rel)
        if (!file.startsWith(dataPetDir + path.sep) && file !== dataPetDir) {
          res.statusCode = 403
          res.end('forbidden')
          return
        }
        if (!fs.existsSync(file) || fs.statSync(file).isDirectory()) {
          res.statusCode = 404
          res.end('not found')
          return
        }
        res.setHeader('Content-Type', 'application/octet-stream')
        res.setHeader('Cache-Control', 'no-cache')
        fs.createReadStream(file).pipe(res)
      })
    },
    closeBundle() {
      const outDir = path.resolve(__dirname, 'dist/data/pet')
      if (!fs.existsSync(dataPetDir)) return
      fs.mkdirSync(outDir, { recursive: true })
      for (const name of fs.readdirSync(dataPetDir)) {
        const src = path.join(dataPetDir, name)
        const st = fs.lstatSync(src)
        if (st.isDirectory()) continue
        const real = st.isSymbolicLink() ? fs.realpathSync(src) : src
        fs.copyFileSync(real, path.join(outDir, name))
      }
    },
  }
}

const lanApiHost = `http://${lanIPv4()}:8882`

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), snowLanHostPlugin(lanApiHost), dataPetStaticPlugin()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    fs: {
      allow: [path.resolve(__dirname, '../..')],
    },
  },
})
