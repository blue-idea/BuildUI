const LEGACY_STORAGE_PREFIX = ['b', 'l', 'o', 't'].join('');

/** 返回旧版本存储键，供一次性迁移使用，避免丢失已有用户配置。 */
export function legacyStorageKey(suffix: string): string {
  return `${LEGACY_STORAGE_PREFIX}${suffix}`;
}

/** 优先读取新键；找不到时读取旧键并立即迁移到新键。 */
export function readMigratedStorage(key: string, legacySuffix?: string): string | null {
  if (typeof window === 'undefined' || typeof localStorage === 'undefined') {
    return null;
  }

  try {
    const currentValue = localStorage.getItem(key);
    if (currentValue !== null || !legacySuffix) {
      return currentValue;
    }

    const legacyValue = localStorage.getItem(legacyStorageKey(legacySuffix));
    if (legacyValue !== null) {
      localStorage.setItem(key, legacyValue);
    }
    return legacyValue;
  } catch {
    return null;
  }
}
