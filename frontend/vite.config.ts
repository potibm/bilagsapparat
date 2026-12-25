/// <reference types="vitest/config" />
import { defineConfig, type Plugin } from "vite";
import { existsSync, readFileSync } from "node:fs";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import flowbiteReact from "flowbite-react/plugin/vite";
import path from "node:path";

const __dirname = path.resolve();

const frontendPort = process.env.E2E_PORT
  ? Number.parseInt(process.env.E2E_PORT)
  : 3600;
const backendTarget = process.env.E2E_API_TARGET || "http://127.0.0.1:3601";

// The neural receipt detector of scanic (model + ONNX runtime, about 3.6 MB) is served from our own origin
// under /scanic-ml/ instead of a CDN: no third party sees the users, and it works on the venue network. The
// version must match what the installed scanic expects (ML_ASSETS_VERSION in scanic's mlDetector.js).
const scanicMlDir = path.resolve(__dirname, "node_modules/scanic-ml/dist");
const scanicMlFiles: Record<string, string> = {
  "doccornernet_lean.ort": "application/octet-stream",
  "ort-wasm-simd-threaded.mjs": "text/javascript",
  "ort-wasm-simd-threaded.wasm": "application/wasm",
};

const scanicMlMissing =
  "scanic-ml is not installed (run `npm install` in frontend/); receipts are detected with the classical detector";

const scanicMlAssets = (): Plugin => ({
  name: "scanic-ml-assets",
  configureServer(server) {
    let warned = false;
    server.middlewares.use("/scanic-ml", (req, res, next) => {
      const name = (req.url ?? "").replace(/^\//, "").split("?")[0];
      const type = scanicMlFiles[name];
      if (!type) return next();
      const file = path.join(scanicMlDir, name);
      // Missing package: 404, so scanic falls back to the classical detector instead of breaking the page.
      if (!existsSync(file)) {
        if (!warned) server.config.logger.warn(scanicMlMissing);
        warned = true;
        res.statusCode = 404;
        res.end();
        return;
      }
      res.setHeader("Content-Type", type);
      res.end(readFileSync(file));
    });
  },
  generateBundle() {
    if (!existsSync(scanicMlDir)) {
      this.warn(scanicMlMissing);
      return;
    }
    for (const name of Object.keys(scanicMlFiles)) {
      this.emitFile({
        type: "asset",
        fileName: `scanic-ml/${name}`,
        source: readFileSync(path.join(scanicMlDir, name)),
      });
    }
  },
});

export default defineConfig({
  plugins: [react(), tailwindcss(), flowbiteReact(), scanicMlAssets()],
  server: {
    host: true,
    port: frontendPort,
    strictPort: true,
    // Tunnels for testing on a phone (camera access needs HTTPS): Cloudflare quick tunnels, Tailscale.
    allowedHosts: [
      "bilagsapparat.test",
      "localhost",
      ".trycloudflare.com",
      ".ts.net",
    ],
    proxy: {
      "/api": {
        target: backendTarget,
        changeOrigin: true,
        // X-Forwarded-Host keeps the browser's host, so the backend sees requests through any host (e.g. a
        // tunnel to a phone) as same-origin and needs no cors_allow_origins entry for it.
        xfwd: true,
        ws: true,
        secure: false,
        configure: (proxy, _options) => {
          proxy.on("error", (err, _req, _res) => {
            //eslint-disable-next-line no-console
            console.log("proxy error", err);
          });
          proxy.on("proxyReq", (proxyReq, req, _res) => {
            //eslint-disable-next-line no-console
            console.log(
              "Vite proxy forwards this request:",
              req.method,
              req.url,
            );
          });
        },
      },
    },
  },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: "./tests/setup.ts",
    teardownTimeout: 1000,
    pool: "threads",
    include: ["src/**/*.{test,spec}.{ts,mts,cts,jsx,tsx}"],
    coverage: {
      provider: "v8",
      reporter: ["text", "html", "lcov"],
    },
  },
  resolve: {
    alias: {
      "@core": path.resolve(__dirname, "./src/core"),
      "@admin": path.resolve(__dirname, "./src/apps/admin"),
    },
  },
});
