import { defineConfig } from 'vite'

import react from '@vitejs/plugin-react-swc'
import tailwindcss from '@tailwindcss/vite'
import svgr from 'vite-plugin-svgr';

const storeTitleFallbackPlugin = () => ({
  name: 'store-title-fallback',
  transformIndexHtml(html: string) {
    const storeName = process.env.VITE_STORE_NAME?.trim() || 'Online Ordering';
    return html.replace(/%VITE_STORE_NAME%/g, storeName);
  },
});

export default defineConfig({
  base: '/',
  plugins: [react(), tailwindcss(), svgr(), storeTitleFallbackPlugin()],
  build: {
    outDir: 'build'
  },
  server: {
    proxy: {
      '/api': {
        target: process.env.VITE_API_PROXY_TARGET || 'http://127.0.0.1:8080',
        changeOrigin: true
      },
      '/create-payment-intent': {
        target: 'http://localhost:4242',
        changeOrigin: true
      }
    }
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: './src/setupTests.ts'
  }
})
