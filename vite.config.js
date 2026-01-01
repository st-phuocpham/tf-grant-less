import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { copyFileSync, mkdirSync, readdirSync, statSync } from 'fs'
import { join } from 'path'

// Plugin to copy assets folder to dist (excluding wallpaper.jpg since Vite handles it)
const copyAssetsPlugin = () => {
  return {
    name: 'copy-assets',
    writeBundle() {
      const copyRecursive = (src, dest) => {
        try {
          const stat = statSync(src)
          if (stat.isDirectory()) {
            mkdirSync(dest, { recursive: true })
            const files = readdirSync(src)
            files.forEach(file => {
              // Skip wallpaper.jpg since Vite processes it automatically
              if (file === 'wallpaper.jpg') {
                console.log('✓ Skipping wallpaper.jpg (handled by Vite)')
                return
              }
              copyRecursive(join(src, file), join(dest, file))
            })
          } else {
            copyFileSync(src, dest)
          }
        } catch (error) {
          console.warn(`Failed to copy ${src}:`, error.message)
        }
      }
      
      copyRecursive('./assets', './dist/assets')
      // Copy favicon folder into the distribution so favicons are available in production
      copyRecursive('./favicon_io', './dist/favicon_io')
      console.log('✓ Assets folder copied to dist/assets (excluding wallpaper)')
      console.log('✓ favicon_io copied to dist/favicon_io (if present)')
    }
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), copyAssetsPlugin()],
  server: {
    port: 3000,
    open: true
  },
  build: {
    outDir: 'dist',
    sourcemap: true
  }
})