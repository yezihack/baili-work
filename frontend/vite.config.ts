import { fileURLToPath, URL } from 'node:url'

import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

// https://vitejs.dev/config/
export default defineConfig({
  // 使用相对路径引用资源：Wails AssetServer 与本地直接打开 index.html 均可正常加载
  base: './',
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  build: {
    // 产物直接输出到 Go 侧 internal/web 包内，供 go:embed 内置
    // （go:embed 不支持 ../ 路径，因此把产物放到 internal/web/dist 下）
    outDir: '../internal/web/dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 1500,
    rollupOptions: {
      output: {
        // ECharts（含 zrender）单独成块，避免主包被图表库撑到近 2MB。
        // Wails 的 go:embed all:dist 会一并内置，相对路径引用不受影响。
        manualChunks: {
          echarts: ['echarts/core', 'echarts/charts', 'echarts/components', 'echarts/renderers'],
        },
      },
    },
  },
  server: {
    port: 34115,
    strictPort: false,
  },
})
