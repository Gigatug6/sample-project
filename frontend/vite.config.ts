import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// In development, Vite proxies /api to the backend container, mirroring what
// nginx does in production. The browser therefore only ever talks to one origin.
export default defineConfig({
  plugins: [vue()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    // Polling is needed for file watching on bind mounts (WSL2, VirtualBox).
    watch: { usePolling: true, interval: 300 },
    proxy: {
      '/api': { target: process.env.API_PROXY_TARGET ?? 'http://backend:8080', changeOrigin: true },
    },
  },
})
