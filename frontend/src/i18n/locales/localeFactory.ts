import { I18nDictionary } from '../types';
import { en } from './en';

/**
 * 以英文完整字典作为结构基准合并目标语言覆盖，确保所有 locale 始终共享同一套键。
 * 协议名和技术品牌名保留行业惯用写法，其余用户可见文案由各语言文件提供覆盖。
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
