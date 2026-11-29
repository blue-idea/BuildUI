import { readFile, readdir } from 'node:fs/promises';
import { basename, dirname, extname, join, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import assert from 'node:assert/strict';

const projectRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const excludedDirectories = new Set([
  '.git',
  '.agents',
  '.codex',
  'coverage',
  'dist',
  'node_modules',
  'test-results',
  'vendor',
]);
const excludedFiles = new Set([
  'docs/spec/info.md',
]);

const forbiddenTokens = [
  ['d', 'y', 'a', 'd'].join(''),
  ['b', 'l', 'o', 't'].join(''),
  ['b', 'l', 'o', 't', '-', 'u', 'i'].join(''),
  ['d', 'y', 'a', 'd', '-', 's', 'h'].join(''),
  ['d', 'y', 'a', 'd', '.', 's', 'h'].join(''),
  ['b', 'u', 'i', 'l', 'd', 'u', 'i'].join(''),
];

const textExtensions = new Set([
  '',
  '.cjs',
  '.css',
  '.go',
  '.html',
  '.js',
  '.json',
  '.md',
  '.mjs',
  '.ts',
  '.tsx',
  '.txt',
  '.yaml',
  '.yml',
]);

async function collectTextFiles(directory) {
  const files = [];
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    if (entry.isDirectory() && excludedDirectories.has(entry.name)) continue;
    const entryPath = join(directory, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await collectTextFiles(entryPath)));
      continue;
    }
    if (textExtensions.has(extname(entry.name).toLowerCase()) || basename(entry.name).startsWith('.')) {
      const relativePath = relative(projectRoot, entryPath).split('\\').join('/');
      if (excludedFiles.has(relativePath)) continue;
      files.push(entryPath);
    }
  }
  return files;
}

test('项目发布内容不得包含旧品牌、旧命名空间或旧服务域名', async () => {
  const files = await collectTextFiles(projectRoot);
  const matches = [];

  for (const file of files) {
    let content;
    try {
      content = await readFile(file, 'utf8');
    } catch {
      continue;
    }
    const lowerContent = content.toLowerCase();
    for (const token of forbiddenTokens) {
      if (lowerContent.includes(token)) {
        matches.push(`${relative(projectRoot, file)} contains forbidden token`);
        break;
      }
    }
  }

  assert.deepEqual(matches, [], matches.join('\n'));
});
