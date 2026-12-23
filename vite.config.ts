import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  server: {
    // `mygo dev` 时应用加载这个地址（devUrl 在 mygo.config.ts 里）。
    port: 5173,
    strictPort: true,
    // 开发用的应用和打包产物不属于页面，别让 vite 监视它们。
    watch: { ignored: ["**/.mygo/**", "**/build/**"] },
  },
});
