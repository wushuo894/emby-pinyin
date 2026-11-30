import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'
import {fileURLToPath} from 'node:url'
import vuetify from 'vite-plugin-vuetify'

const srcDir = fileURLToPath(new URL('./src', import.meta.url))

// https://vitejs.dev/config/
export default defineConfig({
    base: './',
    server: {
        proxy: {
            '/api': {
                target: 'http://127.0.0.1:9198',
                changeOrigin: true,
            }
        }
    },
    plugins: [
        vue(),
        vuetify({autoImport: true}),
    ],
    resolve: {
        alias: {
            '@': srcDir
        }
    },
})
