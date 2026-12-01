import react, { reactCompilerPreset } from '@vitejs/plugin-react';
import babel from '@rolldown/plugin-babel';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

const edgeGoTarget = process.env.EDGE_GO_URL || 'http://localhost:8080';

// https://vite.dev/config/
export default defineConfig({
  plugins: [tailwindcss(), react(), babel({ presets: [reactCompilerPreset()] })],
  server: {
    port: 5173,
    proxy: {
      '/api': { target: edgeGoTarget, changeOrigin: true },
      '/ws/telemetry': { target: edgeGoTarget, ws: true, changeOrigin: true },
    },
  },
});
