import type { Locale } from 'ant-design-vue/es/locale';

import type { App } from 'vue';

import type { LocaleSetupOptions, SupportedLanguagesType } from '@vben/locales';

import { ref } from 'vue';

import { setSupportLanguages } from '@vben/constants';
import { $t, setupI18n as coreSetup } from '@vben/locales';
import { preferences } from '@vben/preferences';

import antdEnLocale from 'ant-design-vue/es/locale/en_US';
import antdViLocale from 'ant-design-vue/es/locale/vi_VN';
import dayjs from 'dayjs';

// Ứng dụng chỉ dùng tiếng Việt; chữ của trang nghiệp vụ viết thẳng trong component,
// chữ của khung Vben (menu, tab, đăng nhập…) lấy từ packages/locales/src/langs/vi-VN.
setSupportLanguages([{ label: 'Tiếng Việt', value: 'vi-VN' }]);

const antdLocale = ref<Locale>(antdViLocale);

async function loadThirdPartyMessage(lang: SupportedLanguagesType) {
  if (lang === 'vi-VN') {
    antdLocale.value = antdViLocale;
    dayjs.locale((await import('dayjs/locale/vi')).default);
  } else {
    antdLocale.value = antdEnLocale;
    dayjs.locale((await import('dayjs/locale/en')).default);
  }
}

async function setupI18n(app: App, options: LocaleSetupOptions = {}) {
  await coreSetup(app, {
    defaultLocale: preferences.app.locale,
    loadMessages: async (lang) => {
      await loadThirdPartyMessage(lang);
      return {};
    },
    // Tiêu đề route viết thẳng tiếng Việt nên không phải khóa dịch: tắt cảnh báo thiếu khóa
    missingWarn: false,
    ...options,
  });
}

export { $t, antdLocale, setupI18n };
