import type { Language } from '@/types';

export const isSupportedLanguage = (value: string): value is Language =>
  value === 'zh-CN';

export const getInitialLanguage = (): Language => 'zh-CN';
