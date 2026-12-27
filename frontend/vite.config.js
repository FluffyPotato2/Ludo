import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";
import ui from '@nuxt/ui/vite'
import tailwindcss from '@tailwindcss/vite'

// https://vitejs.dev/config/
export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: [
    vue(), 
    wails("./bindings"),
    tailwindcss(),
    ui({
      ui: {
        colors: {
          primary: 'cobalt',
          secondary: 'cobalt-gray',
          success: 'green',
          info: 'cyan',
          warning: 'amber',
          error: 'red',
          neutral: 'cobalt-gray'
        }
      }
    })

  ],
});
