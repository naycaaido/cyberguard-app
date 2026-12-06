import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Nanti saat backend Go siap, request /api diteruskan ke backend.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: { "/api": "http://localhost:8080" },
  },
});
