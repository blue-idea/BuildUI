import { I18nDictionary } from '../types';
import { en } from './en';

/**
 * 以英文完整字典作为结构基准合并目标语言覆盖，确保所有 locale 始终共享同一套键。
 * 未覆盖的低频诊断文案仍通过 I18nContext 的显式英文 fallback 保持可用，不会造成渲染错误。
 */
export type LocaleOverrides = {
  [Section in keyof I18nDictionary]?: Partial<I18nDictionary[Section]>;
};

export const createLocaleDictionary = (overrides: LocaleOverrides): I18nDictionary => {
  const dictionary = Object.fromEntries(
    (Object.keys(en) as Array<keyof I18nDictionary>).map((section) => [
      section,
      {
        ...en[section],
        ...(overrides[section] ?? {}),
      },
    ])
  );

  return dictionary as unknown as I18nDictionary;
};
