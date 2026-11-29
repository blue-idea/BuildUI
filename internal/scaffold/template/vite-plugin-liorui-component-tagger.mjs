import path from 'node:path';
import { createRequire } from 'node:module';

const require = createRequire(import.meta.url);

function loadTypeScript() {
  const roots = [process.cwd(), path.resolve(process.cwd(), 'frontend')];
  for (const root of roots) {
    try {
      return require(require.resolve('typescript', { paths: [root] }));
    } catch {
      // 尝试下一个可能的项目依赖目录。
    }
  }
  throw new Error('TypeScript is required by the LiorUI component tagger.');
}

const ts = loadTypeScript();

function escapeAttribute(value) {
  return value.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

function cleanModuleId(id) {
  return id.split('?')[0];
}

function relativeModulePath(id, root) {
  const cleanId = cleanModuleId(id);
  const absoluteId = path.isAbsolute(cleanId) ? cleanId : path.resolve(root, cleanId);
  const relativeId = path.relative(root, absoluteId) || path.basename(absoluteId);
  return relativeId.split(path.sep).join('/');
}

function hasLiorUIId(node, sourceFile) {
  return node.attributes.properties.some((property) => {
    if (!ts.isJsxAttribute(property)) return false;
    return property.name.getText(sourceFile) === 'data-liorui-id';
  });
}

function collectOpeningElements(sourceFile) {
  const elements = [];
  const visit = (node) => {
    if (ts.isJsxOpeningElement(node) || ts.isJsxSelfClosingElement(node)) {
      elements.push(node);
    }
    ts.forEachChild(node, visit);
  };
  visit(sourceFile);
  return elements;
}

/**
 * 为 JSX 元素写入源码定位信息，供 LiorUI 预览检查器执行局部编辑。
 */
export function transformLiorUIComponents(source, id, root = process.cwd()) {
  const sourceFile = ts.createSourceFile(id, source, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
  const insertions = [];
  const modulePath = relativeModulePath(id, root);

  for (const element of collectOpeningElements(sourceFile)) {
    if (hasLiorUIId(element, sourceFile)) continue;

    const start = element.getStart(sourceFile);
    const location = sourceFile.getLineAndCharacterOfPosition(start);
    const tagName = element.tagName.getText(sourceFile);
    const sourceId = `${modulePath}:${location.line + 1}:${location.character + 1}`;
    const insertionPoint = source[element.end - 2] === '/' ? element.end - 2 : element.end - 1;
    const attributes = ` data-liorui-id="${escapeAttribute(sourceId)}" data-liorui-name="${escapeAttribute(tagName)}"`;
    insertions.push({ insertionPoint, attributes });
  }

  if (insertions.length === 0) return source;

  return insertions
    .sort((left, right) => right.insertionPoint - left.insertionPoint)
    .reduce((result, insertion) => {
      return result.slice(0, insertion.insertionPoint) + insertion.attributes + result.slice(insertion.insertionPoint);
    }, source);
}

export default function lioruiComponentTagger() {
  let root = process.cwd();

  return {
    name: 'vite-plugin-liorui-component-tagger',
    // 必须在 React 插件把 JSX 转换为 JavaScript 之前注入标记。
    enforce: 'pre',
    configResolved(config) {
      root = config.root;
    },
    transform(code, id) {
      const moduleId = cleanModuleId(id);
      if (!/\.(jsx|tsx)$/i.test(moduleId) || moduleId.includes(`${path.sep}node_modules${path.sep}`)) {
        return null;
      }

      const transformed = transformLiorUIComponents(code, moduleId, root);
      return transformed === code ? null : { code: transformed, map: null };
    },
  };
}
