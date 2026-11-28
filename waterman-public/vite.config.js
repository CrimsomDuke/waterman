import { defineConfig } from 'vite';

export default defineConfig({
  server: {
    port: 5174,
    proxy: {
      '/api': 'http://localhost:5000',
      '/media': 'http://localhost:5001'
    }
  }
});