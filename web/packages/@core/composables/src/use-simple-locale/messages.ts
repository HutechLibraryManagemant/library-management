import type { SupportedLanguagesType } from '@vben-core/typings';

export type Locale = SupportedLanguagesType;

export const messages: Partial<Record<Locale, Record<string, string>>> = {
  'en-US': {
    cancel: 'Cancel',
    collapse: 'Collapse',
    confirm: 'Confirm',
    expand: 'Expand',
    prompt: 'Prompt',
    reset: 'Reset',
    submit: 'Submit',
    toggleSidebar: 'Toggle sidebar',
    confirmTitle: 'Please Confirm',
  },
  // Thư viện: tiếng Việt cho nút form, modal, sidebar
  'vi-VN': {
    cancel: 'Hủy',
    collapse: 'Thu gọn',
    confirm: 'Xác nhận',
    expand: 'Mở rộng',
    prompt: 'Thông báo',
    reset: 'Đặt lại',
    submit: 'Gửi',
    toggleSidebar: 'Ẩn/hiện menu',
    confirmTitle: 'Xác nhận',
  },
  'zh-CN': {
    cancel: '取消',
    collapse: '收起',
    confirm: '确认',
    expand: '展开',
    prompt: '提示',
    reset: '重置',
    submit: '提交',
    toggleSidebar: '切换侧边栏',
    confirmTitle: '请确认',
  },
};

export const getMessages = (locale: Locale) =>
  messages[locale] ?? messages['en-US'] ?? {};
