import { resolve } from "@std/path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import deno from "@deno/vite-plugin";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [
    deno(),
    react(),
    tailwindcss(),
  ],
  root: "./frontend",
  resolve: {
    alias: {
      "@": resolve(__dirname, "./frontend/app"),
    },
  },
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:9000",
        changeOrigin: true,
      },
    },
  },
});
