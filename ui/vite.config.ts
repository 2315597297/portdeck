import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5179,
    proxy: {
      '/api': 'http://127.0.0.1:19800',
      '/mcp': 'http://127.0.0.1:19800',
      '/covers': 'http://127.0.0.1:19800',
      '/icons': 'http://127.0.0.1:19800',
      '/join': 'http://127.0.0.1:19800',
      '/go': 'http://127.0.0.1:19800',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor-react': ['react', 'react-dom'],
          'vendor-motion': ['motion'],
          'vendor-utils': ['js-yaml', 'lucide-react'],
        },
      },
    },
  },
});
