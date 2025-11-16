import { dirname, fromFileUrl, resolve } from "@std/path";
import { defineConfig } from "vite";
import deno from "@deno/vite-plugin";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { reactRouter } from "@react-router/dev/vite";

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    deno(),
    react(),
    tailwindcss(),
    reactRouter(),
  ],
  resolve: {
    alias: {
      "@": resolve(
        // @ts-expect-error import.meta.url is correct here
        dirname(fromFileUrl(import.meta.url)),
        "./src",
      ),
    },
  },
});
