import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { copyFileSync, mkdirSync, readdirSync, statSync } from 'fs'
import { join } from 'path'
import { resolve } from 'path'

// Plugin to copy assets folder to dist (excluding files Vite handles)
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
              // Skip files that Vite processes automatically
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
      copyRecursive('./favicon_io', './dist/favicon_io')
      console.log('✓ Assets folder copied to dist/assets')
      console.log('✓ favicon_io copied to dist/favicon_io')
    }
  }
}

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const isDev = mode === 'development'
  const isProd = mode === 'production'

  return {
    plugins: [
      react({
        // Enable Fast Refresh in development
        fastRefresh: isDev,
      }),
      copyAssetsPlugin()
    ],
    
    server: {
      port: 2026,
      open: true,
      strictPort: false,
      host: true // Expose to network
    },
    
    preview: {
      port: 4173,
      strictPort: false,
      host: true
    },
    
    build: {
      outDir: 'dist',
      // Generate sourcemaps only in development
      sourcemap: isDev ? true : false,
      // Minify using terser for better compression
      minify: 'terser',
      terserOptions: isProd ? {
        compress: {
          drop_console: true, // Remove console.log in production
          drop_debugger: true,
          pure_funcs: ['console.log', 'console.info', 'console.debug']
        },
        format: {
          comments: false // Remove comments
        }
      } : {},
      // Optimize chunk splitting
      rollupOptions: {
        output: {
          manualChunks: {
            // Vendor chunk for React and React-DOM
            'react-vendor': ['react', 'react-dom'],
          },
          // Optimize chunk file names
          chunkFileNames: 'assets/js/[name]-[hash].js',
          entryFileNames: 'assets/js/[name]-[hash].js',
          assetFileNames: (assetInfo) => {
            const info = assetInfo.name.split('.')
            const ext = info[info.length - 1]
            if (/\.(png|jpe?g|svg|gif|tiff|bmp|ico|webp)$/i.test(assetInfo.name)) {
              return `assets/images/[name]-[hash].${ext}`
            }
            if (/\.(woff2?|eot|ttf|otf)$/i.test(assetInfo.name)) {
              return `assets/fonts/[name]-[hash].${ext}`
            }
            return `assets/[ext]/[name]-[hash].${ext}`
          }
        }
      },
      // Target modern browsers for smaller bundles
      target: 'es2015',
      // Chunk size warnings
      chunkSizeWarningLimit: 1000,
      // Asset inlining threshold
      assetsInlineLimit: 4096, // 4kb
      // Enable CSS code splitting
      cssCodeSplit: true,
      // Report compressed size
      reportCompressedSize: true,
      // Clean output dir before build
      emptyOutDir: true
    },
    
    resolve: {
      alias: {
        '@': resolve(__dirname, './src'),
        '@components': resolve(__dirname, './src/components'),
        '@utils': resolve(__dirname, './src/utils'),
        '@assets': resolve(__dirname, './assets')
      }
    },
    
    // Optimize dependencies
    optimizeDeps: {
      include: ['react', 'react-dom'],
      exclude: []
    },
    
    // Environment variables prefix
    envPrefix: 'VITE_',
    
    // Enable JSON imports
    json: {
      namedExports: true,
      stringify: false
    }
  }
})