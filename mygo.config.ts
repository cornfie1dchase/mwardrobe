import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "MWardrobe",
  slug: "mwardrobe",
  identifier: "com.mwardrobe.app",
  version: "0.1.0",
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  macos: {
    infoPlist: {
      NSPhotoLibraryUsageDescription: "用于选择服装、鞋履和个人参考照导入私人衣橱。",
    },
  },
  ios: {
    orientations: ["portrait"],
    infoPlist: {
      NSCameraUsageDescription: "用于拍摄衣服、鞋子和全身搭配参考照片。",
      NSPhotoLibraryUsageDescription: "用于从相册导入服装、鞋履与白模参考图。",
    },
  },
  android: {
    permissions: ["CAMERA"],
  },
});
