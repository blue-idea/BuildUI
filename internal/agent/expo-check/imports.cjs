const fs = require('node:fs');
const { createRequire } = require('node:module');
const path = require('node:path');

const fromProject = createRequire(path.resolve('package.json'));
const ts = fromProject('typescript');
const files = JSON.parse(fs.readFileSync(0, 'utf8'));
const imports = new Map();

for (const { file, source } of files) {
  const document = ts.createSourceFile(file, source, ts.ScriptTarget.Latest);

  // 只检查语法树里的模块引用，忽略注释、示例字符串和相对路径。
  function visit(node) {
    let specifier;
    if (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) {
      specifier = node.moduleSpecifier;
    } else if (ts.isExternalModuleReference(node)) {
      specifier = node.expression;
    } else if (ts.isCallExpression(node) && (
      node.expression.kind === ts.SyntaxKind.ImportKeyword ||
      (ts.isIdentifier(node.expression) && node.expression.text === 'require')
    )) {
      specifier = node.arguments[0];
    }
    if (specifier && ts.isStringLiteralLike(specifier)) {
      const name = specifier.text.split('/').slice(0, specifier.text.startsWith('@') ? 2 : 1).join('/');
      if (!imports.has(name)) {
        const { line } = document.getLineAndCharacterOfPosition(specifier.getStart(document));
        imports.set(name, { name, file, line: line + 1 });
      }
    }
    ts.forEachChild(node, visit);
  }

  visit(document);
}

process.stdout.write(JSON.stringify([...imports.values()]));
