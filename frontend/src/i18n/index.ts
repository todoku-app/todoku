import { createI18n } from 'vue-i18n';
import type { SupportedLocale } from './types';

// Import translation messages
import en from './locales/en';
import zh from './locales/zh';
import ja from './locales/ja';

const i18n = createI18n({
  legacy: false, // Use Composition API mode
  locale: 'ja-JP', // todoku: 日本語を標準に（設定で上書き）
  fallbackLocale: 'en-US' as SupportedLocale,
  messages: {
    'en-US': en,
    'zh-CN': zh,
    'ja-JP': ja,
  },
});

export default i18n;

// Export the i18n instance for direct access
export const { locale } = i18n.global;
