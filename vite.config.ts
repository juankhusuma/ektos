import { defineConfig } from 'vite'
import type { Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import { execSync } from 'child_process'

const goWasmPlugin = (): Plugin => {
  return {
    name: 'go-wasm-plugin',
    buildStart() {
      console.log('Compiling Go to WASM...')
      try {
        execSync('GOOS=js GOARCH=wasm go build -o public/engine.wasm ./src/engine/', {
          stdio: 'inherit',
        })
        console.log('Go WASM compilation successful.')
      } catch (err) {
        console.error('Go WASM compilation failed:', err)
      }
    },
    handleHotUpdate({ file, server }) {
      if (file.includes('/src/engine/')) {
        console.log('Go engine changed, recompiling WASM...')
        try {
          execSync('GOOS=js GOARCH=wasm go build -o public/engine.wasm ./src/engine/', {
            stdio: 'inherit',
          })
          server.ws.send({ type: 'full-reload' })
        } catch (err) {
          console.error('Go WASM recompilation failed:', err)
        }
      }
    }
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), goWasmPlugin()],
})
