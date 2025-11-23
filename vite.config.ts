import { resolve } from "@std/path";
import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import deno from "@deno/vite-plugin";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, Deno.cwd(), "");

  return {
    plugins: [
      deno(),
      react(),
      tailwindcss(),
    ],
    root: "./frontend",
    resolve: {
      alias: {
        "@": resolve(Deno.cwd(), "./frontend/app"),
      },
    },
    preview: {
      port: 4173,
      host: "0.0.0.0",
    },
    server: {
      proxy: {
        "/api": {
          target: env.VITE_API_URL || "http://localhost:9000",
          changeOrigin: true,
        },
      },
    },
  };
});
