import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/upload': 'http://localhost:8080',
      '/d': {
        target: 'http://localhost:8080',
        bypass(req) {
          // Browser navigation: serve SPA so React router can show /d/:id page.
          // API fetches from the app (meta, file) do not accept text/html, so they get proxied.
          if (req.headers.accept?.includes('text/html')) return '/index.html'
        },
      },
    },
  },
})
