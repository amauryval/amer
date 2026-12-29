/// <reference types="vitest/config" />
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import path from 'node:path'

// https://vite.dev/config/
export default defineConfig(({ command }) => ({
    // Built once for every prefix: the server writes its own before each relative address of
    // index.html. The dev server has none.
    base: command === 'build' ? './' : '/_/',
    build: {
        // Vite empties outDir before bundling: a failed build would leave dist/ without the
        // committed .gitkeep the Go embed needs.
        emptyOutDir: false
    },
    server: {
        proxy: {
            '/api': {
                target: 'http://127.0.0.1:3000',
                changeOrigin: false
            }
        }
    },
    define: {
        __VUE_I18N_FULL_INSTALL__: false,
        __VUE_I18N_LEGACY_API__: false,
        __INTLIFY_PROD_DEVTOOLS__: false
    },
    plugins: [vue(), tailwindcss()],
    resolve: {
        alias: {
            '@': path.resolve(import.meta.dirname, './src')
        }
    },
    test: {
        environment: 'jsdom'
    }
}))
