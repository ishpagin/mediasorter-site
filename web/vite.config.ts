import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// One script and one stylesheet with fixed names: the Go page links them with ?v=<hash>
export default defineConfig({
  plugins: [vue()],
  base: '/static/',
  build: {
    rollupOptions: {
      input: 'src/main.ts',
      output: { entryFileNames: 'app.js', assetFileNames: 'app[extname]' },
    },
  },
})
