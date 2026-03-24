import { create } from 'zustand';
import type { Language } from '@/types';

interface LanguageState {
  language: Language;
  setLanguage: (language: string) => void;
}

export const useLanguageStore = create<LanguageState>()(() => ({
  language: 'zh-CN' as Language,
  setLanguage: () => {},
}));
