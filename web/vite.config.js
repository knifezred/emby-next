import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// The Go binary embeds internal/webui/static and serves it under /static/*.
// Building with base "/static/" lets the hashed assets resolve from that prefix.
const apiTarget = process.env.EMBYNEXT_DEV_API || 'http://127.0.0.1:8097'

export default defineConfig({
  plugins: [vue()],
  base: '/static/',
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/emby': { target: apiTarget, changeOrigin: true, ws: true },
      '/Users': { target: apiTarget, changeOrigin: true },
      '/System': { target: apiTarget, changeOrigin: true },
      '/Items': { target: apiTarget, changeOrigin: true },
      '/Collections': { target: apiTarget, changeOrigin: true },
      '/EmbyNext': { target: apiTarget, changeOrigin: true },
      '/Search': { target: apiTarget, changeOrigin: true },
      '/Sessions': { target: apiTarget, changeOrigin: true },
      '/embywebsocket': { target: apiTarget, changeOrigin: true, ws: true },
    },
  },
  build: {
    outDir: fileURLToPath(new URL('../internal/webui/static', import.meta.url)),
    emptyOutDir: true,
    assetsDir: 'assets',
    sourcemap: false,
    target: 'es2020',
    chunkSizeWarningLimit: 900,
  },
  test: {
    environment: 'jsdom',
    globals: true,
    include: ['tests/**/*.test.js'],
  },
})
