// Thêm tiếng Việt vào danh sách ngôn ngữ của Vben (bản dịch ở packages/locales/src/langs/vi-VN)
import '@vben-core/typings';

declare module '@vben-core/typings' {
  interface SupportedLanguages {
    'vi-VN': 'Tiếng Việt';
  }
}
