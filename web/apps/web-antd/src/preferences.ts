import { defineOverridesPreferences } from '@vben/preferences';

/**
 * Cấu hình riêng của dự án, đè lên mặc định của Vben.
 * Đổi cấu hình xong phải xóa dữ liệu trang (localStorage) thì mới thấy hiệu lực.
 */
export const overridesPreferences = defineOverridesPreferences({
  app: {
    // Menu lọc theo meta.authority của route; "vai trò" truyền vào là mã quyền (xem router/guard.ts)
    accessMode: 'frontend',
    authPageLayout: 'panel-right',
    defaultAvatar: '/avatar.svg',
    defaultHomePath: '/admin/dashboard',
    enableCheckUpdates: false,
    enablePreferences: false,
    locale: 'vi-VN',
    name: import.meta.env.VITE_APP_TITLE,
    timezone: 'Asia/Ho_Chi_Minh',
  },
  copyright: {
    enable: false,
  },
  logo: {
    source: '/logo.svg',
  },
  theme: {
    // Theme "Bìa vải": xanh bìa vải là màu chính, đỏ son cho quá hạn / tiền nợ
    builtinType: 'custom',
    colorDestructive: 'hsl(3 59% 40%)',
    colorPrimary: 'hsl(158 51% 24%)',
    colorSuccess: 'hsl(152 45% 38%)',
    colorWarning: 'hsl(37 63% 44%)',
    mode: 'light',
    radius: '0.5',
  },
  widget: {
    globalSearch: true,
    languageToggle: false,
    lockScreen: false,
    // Đăng xuất nằm trong menu tài khoản, dùng chung cho khu quản trị và khu độc giả
    logoutButtonPosition: 'user-dropdown',
    notification: false,
    timezone: false,
  },
});
