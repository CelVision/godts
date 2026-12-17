import { resolve } from 'node:path';
import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  publicDir: false,
  server: {
    port: 5175,
    strictPort: true,
    proxy: {
      '/api': { target: 'http://127.0.0.1:9090', changeOrigin: true },
      '/img': { target: 'http://127.0.0.1:9090', changeOrigin: true },
    },
  },
  build: {
    outDir: 'dist-admin',
    emptyOutDir: true,
    sourcemap: false,
    rollupOptions: {
      input: resolve(__dirname, 'admin.html'),
    },
  },
});
