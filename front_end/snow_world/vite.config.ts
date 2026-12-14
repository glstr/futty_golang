import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'

const __dirname = path.dirname(fileURLToPath(import.meta.url))

function resolveDataDir(): string {
  let dir = __dirname
  for (let i = 0; i < 8; i++) {
    const confPath = path.join(dir, 'data.conf')
    if (fs.existsSync(confPath)) {
      try {
        const raw = JSON.parse(fs.readFileSync(confPath, 'utf8')) as { data_dir?: string }
        const dataDir = (raw.data_dir ?? '').trim()
        if (dataDir) {
          return path.isAbsolute(dataDir) ? dataDir : path.resolve(dir, dataDir)
        }
      } catch {
        // keep walking; a broken file must not hide a parent config
      }
    }
    const parent = path.dirname(dir)
    if (parent === dir) break
    dir = parent
  }
  return path.resolve(__dirname, '../../data')
}

const dataPetDir = path.join(resolveDataDir(), 'pet')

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

/** 开发 / 构建时提供 data.conf 指向的 data/pet 下的 .riv */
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
const walkerTarget = process.env.VITE_DRAMA_WALKER_API || 'http://127.0.0.1:8883'
const makerTarget = process.env.VITE_DRAMA_MAKER_API || 'http://127.0.0.1:8884'
const opsTarget = process.env.VITE_DRAMA_OPERATIONS_API || 'http://127.0.0.1:8886'
const snowTarget = process.env.VITE_SNOW_API || 'http://127.0.0.1:8882'

export default defineConfig({
  plugins: [react(), snowLanHostPlugin(lanApiHost), dataPetStaticPlugin()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    fs: {
      allow: [path.resolve(__dirname, '../..')],
    },
    proxy: {
      // drama_walker 用户端
      '/drama_walker': { target: walkerTarget, changeOrigin: true },
      // 遗留 /snow/{product,pay,ad,...} 改写到 operations /ops
      '/snow/product': {
        target: opsTarget,
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/snow/, '/ops'),
      },
      '/snow/pay': {
        target: opsTarget,
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/snow/, '/ops'),
      },
      '/snow/paywall': {
        target: opsTarget,
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/snow/, '/ops'),
      },
      '/snow/stripe': {
        target: opsTarget,
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/snow/, '/ops'),
      },
      '/snow/ad': {
        target: opsTarget,
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/snow/, '/ops'),
      },
      '/snow/recommend': {
        target: opsTarget,
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/snow/, '/ops'),
      },
      '/snow/portrait': {
        target: opsTarget,
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/snow/, '/ops'),
      },
      '/ops': { target: opsTarget, changeOrigin: true },
      // drama_maker
      '/snow/drama': { target: makerTarget, changeOrigin: true },
      '/snow/novel': { target: makerTarget, changeOrigin: true },
      '/snow/imap': { target: makerTarget, changeOrigin: true },
      '/snow/story_jokes': { target: makerTarget, changeOrigin: true },
      // 其余 /snow 仍走 snow_world
      '/snow': { target: snowTarget, changeOrigin: true },
    },
  },
})
