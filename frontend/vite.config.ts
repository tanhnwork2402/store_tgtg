import path from 'node:path'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { '@': path.resolve(import.meta.dirname, './src') },
  },
  server: {
    port: 5173,
    // Khi chạy dev, chuyển các request /api sang backend Go (đổi địa chỉ bằng biến TGTG_API_URL nếu cần).
    proxy: { '/api': process.env.TGTG_API_URL ?? 'http://127.0.0.1:8080' },
  },
  build: {
    // Ứng dụng chạy nội bộ, tải từ localhost nên file JS lớn không ảnh hưởng tốc độ.
    chunkSizeWarningLimit: 1000,
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
  },
})
