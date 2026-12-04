import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import { defineConfig } from 'vite'

// Static build embedded by the Go binary. Node is build-time only.
export default defineConfig({
  plugins: [
    vue(),
    AutoImport({
      imports: [
        'vue',
        'vue-router',
        {
          '~/shims/nuxt': [
            '$fetch',
            'useHead',
            'useFetch',
            'useState',
            'definePageMeta',
            'navigateTo',
          ],
        },
      ],
      dirs: ['src/composables'],
      dts: false,
      vueTemplate: true,
    }),
  ],
  resolve: {
    alias: {
      '~': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  define: {
    'process.client': 'true',
    'process.server': 'false',
  },
  build: {
    outDir: '../dist',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        main: fileURLToPath(new URL('./index.html', import.meta.url)),
        manage: fileURLToPath(new URL('./manage/index.html', import.meta.url)),
      },
    },
  },
})
