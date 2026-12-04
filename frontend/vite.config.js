import process from 'node:process'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Em desenvolvimento, o Vite repassa /api para o servidor Go (go run . -dev).
// 127.0.0.1 e não localhost: o Node pode resolver localhost para o IPv6 (::1), e o Go escuta só no IPv4.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: { '/api': `http://127.0.0.1:${process.env.PORTA || 8000}` },
  },
})
