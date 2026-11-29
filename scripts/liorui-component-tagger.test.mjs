import test from 'node:test';
import assert from 'node:assert/strict';

import lioruiComponentTagger, {
  transformLiorUIComponents,
} from '../internal/scaffold/template/vite-plugin-liorui-component-tagger.mjs';

test('标记器为 JSX 元素写入 LiorUI 源码定位属性', () => {
  const source = [
    "const html = '<button>not JSX</button>';",
    'export default function App() {',
    '  return (',
    '    <main>',
    '      <Button disabled />',
    '      <button className="primary">Save</button>',
    '    </main>',
    '  );',
    '}',
  ].join('\n');

  const transformed = transformLiorUIComponents(source, 'src/App.tsx', process.cwd());

  assert.match(transformed, /data-liorui-id="src\/App\.tsx:\d+:\d+"/g);
  assert.match(transformed, /data-liorui-name="main"/);
  assert.match(transformed, /data-liorui-name="Button"/);
  assert.match(transformed, /data-liorui-name="button"/);
  assert.match(transformed, /const html = '<button>not JSX<\/button>'/);
  assert.equal((transformed.match(/data-liorui-id=/g) ?? []).length, 3);
});

test('标记器不会覆盖已有的 LiorUI 定位属性', () => {
  const source = 'export const View = () => <div data-liorui-id="custom:1:1">Ready</div>;';
  const transformed = transformLiorUIComponents(source, 'src/View.tsx', process.cwd());

  assert.equal(transformed, source);
});

test('在 React 转换前执行，以便从 JSX AST 注入标记', () => {
  assert.equal(lioruiComponentTagger().enforce, 'pre');
});
