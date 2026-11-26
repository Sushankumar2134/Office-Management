import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],

  server: {
    port: 3000,
    strictPort: true,

    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,

        rewrite: (path) => path.replace(/^\/api/, ''),

        configure: (proxy) => {
          proxy.on('proxyReq', (proxyReq, req) => {
            const path = req.url.split('?')[0]

            console.log(
              `[API REQUEST] ${req.method} ${path}`
            )
          })

          proxy.on('proxyRes', (proxyRes, req) => {
            const status = proxyRes.statusCode
            const path = req.url.split('?')[0]

            console.log(
              `[API RESPONSE] ${req.method} ${path} - ${status} ${proxyRes.statusMessage || ''}`
            )

            if (status === 401) {
              console.error(
                '[API ERROR] Unauthorized request'
              )
            } else if (status === 403) {
              console.error(
                '[API ERROR] Access denied'
              )
            } else if (status >= 500) {
              console.error(
                '[API ERROR] Backend server error'
              )
            } else if (status >= 400) {
              console.error(
                `[API ERROR] Request failed: ${status}`
              )
            }
          })

          proxy.on('error', (err) => {
            console.error(
              '[PROXY ERROR] Backend connection failed:',
              err.code || 'Unknown error'
            )
          })
        },
      },
    },
  },

  preview: {
    port: 4000,
  },

  resolve: {
    alias: [
      { find: '@api', replacement: '/src/api' },
      { find: '@context', replacement: '/src/context' },
    ],
  },

  css: {},

  optimizeDeps: {
    exclude: [],
  },

  test: {
    globals: true,
  },

  build: {
    outDir: 'dist',
    sourcemap: true,
  },
})