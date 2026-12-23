import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "rpgo",
  identifier: "com.example.rpgo",
  version: "0.1.0",
  // `mygo dev` 会运行 devCommand 并加载 devUrl；
  // `mygo build` 会运行 buildCommand 并把 frontendDist 嵌入应用。
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  // 手机端：`mygo dev -platform ios` / `-platform android` 会在模拟器、
  // 仿真器或真机上运行应用（`mygo devices` 列出设备，`mygo doctor` 提示缺什么）。
  // 上架设备与商店所需配置：
  // ios: { team: "ABCDE12345", infoPlist: { NSCameraUsageDescription: "扫描小票。" } },
  // android: { keystore: "upload.jks", keyAlias: "upload", permissions: ["CAMERA"] },
});
