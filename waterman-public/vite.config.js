import { defineConfig } from 'vite';

export default defineConfig({
  server: {
    port: 5174,
    proxy: {
      '/api': 'http://localhost:5000',
      // The MGS serves files at /api/v1/media/:id; the frontend uses the
      // /media/ prefix (Nginx-compatible), so rewrite it in development.
      '/media': {
        target: 'http://localhost:5001',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/media/, ''),
      },
    },
  },
});
