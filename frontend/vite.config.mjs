import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import eslint from 'vite-plugin-eslint2'

const here = path.dirname(fileURLToPath(import.meta.url))

// Serves docs/wiki/images/foursouls for the screenshot script (?screenshot=1).
function screenshotAssets() {
  const root = path.resolve(here, '../docs/wiki/images/foursouls')
  return {
    name: 'screenshot-assets',
    configureServer(server) {
      server.middlewares.use('/screenshot-assets', (req, res, next) => {
        const rel = decodeURIComponent((req.url || '/').split('?')[0]).replace(/^\/+/, '')
        const file = path.resolve(root, rel)
        if (!file.startsWith(root + path.sep) && file !== root) {
          next()
          return
        }
        if (!fs.existsSync(file) || !fs.statSync(file).isFile()) {
          next()
          return
        }
        res.setHeader('Content-Type', 'image/png')
        fs.createReadStream(file).pipe(res)
      })
    },
  }
}

export default defineConfig({
  // build: true, so `yarn build` (and CI) fails on a lint error, as it did before.
  plugins: [vue(), eslint({ build: true }), screenshotAssets()],
  server: {
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:5000/',
        changeOrigin: true,
        secure: false,
      },
    },
  },
  resolve: {
    alias: {
      '@': path.resolve(here, './src'),
    },
  },
  build: {
    outDir: 'dist',
    // One chunk is fine: the window loads it from the binary, not over a network.
    chunkSizeWarningLimit: 1000,
  },
})
