import { defineConfig } from '@vben/vite-config';

export default defineConfig(async () => {
  return {
    application: {},
    vite: {
      resolve: {
        /**
         * Thư viện phải chỉ có một bản trong bundle. pnpm có thể cài hai bản vue-router giống hệt
         * nhau (khác peer tùy chọn rolldown); khi đó router tạo ở app và useRouter() trong layout
         * của Vben dùng hai khóa inject khác nhau → useRouter() trả undefined, khung /admin lỗi
         * "Cannot read properties of undefined (reading 'beforeEach')" (chỉ ở bản build).
         */
        dedupe: ['vue', 'vue-router', 'pinia'],
      },
      server: {
        proxy: {
          // API Go chạy ở :8080, giữ nguyên tiền tố /api/v1
          '/api': {
            changeOrigin: true,
            target: 'http://localhost:8080',
          },
        },
      },
    },
  };
});
