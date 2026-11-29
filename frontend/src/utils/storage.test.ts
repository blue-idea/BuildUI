import { beforeEach, describe, expect, it } from 'vitest';
import { legacyStorageKey, readMigratedStorage } from './storage';

describe('LiorUI storage migration', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('优先读取新的 LiorUI 存储键', () => {
    localStorage.setItem('liorui_locale', 'en');
    localStorage.setItem(legacyStorageKey('_locale'), 'zh');

    expect(readMigratedStorage('liorui_locale', '_locale')).toBe('en');
  });

  it('从旧存储键读取并迁移到新的 LiorUI 存储键', () => {
    localStorage.setItem(legacyStorageKey('_locale'), 'zh');

    expect(readMigratedStorage('liorui_locale', '_locale')).toBe('zh');
    expect(localStorage.getItem('liorui_locale')).toBe('zh');
  });
});
