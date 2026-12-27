import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],

  // Forward API requests to the Go backend during development.
  server: {
    proxy: {
      '/api': 'http://localhost:8080'
    }
  },

  // Configure the browser-like environment for React tests.
  test: {
    environment: 'jsdom',
    setupFiles: './src/setupTests.ts'
  }
})