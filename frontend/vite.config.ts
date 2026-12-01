import react, { reactCompilerPreset } from '@vitejs/plugin-react';
import babel from '@rolldown/plugin-babel';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

const edgeGoTarget = process.env.EDGE_GO_URL || 'http://localhost:8080';
const useEdgeGo = process.env.EDGE_GO_ENABLED === 'true';

// https://vite.dev/config/
export default defineConfig({
  plugins: [tailwindcss(), react(), babel({ presets: [reactCompilerPreset()] })],
  server: {
    port: 5173,
    proxy: {
      ...(useEdgeGo
        ? {
            '/api/v1/iot-gateway': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/telemetry': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/simulator': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/oee': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/analytics': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/andon': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/auth': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/users': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/iam': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/audit': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/plants': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/areas': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/machines': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/products': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/molds': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/toolings': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/production': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/quality': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/materials': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/packaging': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/maintenance': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/scheduling': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/traveler': { target: edgeGoTarget, changeOrigin: true },
            '/api/v1/integration': { target: edgeGoTarget, changeOrigin: true },
            '/ws/telemetry': { target: edgeGoTarget, ws: true, changeOrigin: true },
          }
        : {}),
      '/api': { target: useEdgeGo ? edgeGoTarget : 'http://localhost:3000', changeOrigin: true },
      '/socket.io': { target: 'http://localhost:3000', ws: true },
    },
  },
});
