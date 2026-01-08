import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [sveltekit()],
  server: {
    port: 5188,
    proxy: {
      '/api': 'http://localhost:5088',
      '/ws': {
        target: 'ws://localhost:5088',
        ws: true
      }
    }
  }
});
