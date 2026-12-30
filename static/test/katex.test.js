import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { test } from 'node:test';
import { createTestEnv } from './setup.js';

const bundled = new URL('../katex/', import.meta.url);
const upstream = new URL('../../node_modules/katex/', import.meta.url);
const read = (base, path) => readFileSync(new URL(path, base), 'utf8');

test('embedded KaTeX matches the audited package with only WOFF2 fonts', () => {
  for (const file of ['katex.min.js', 'contrib/auto-render.min.js']) {
    assert.equal(read(bundled, file.split('/').at(-1)), read(upstream, 'dist/' + file));
  }
  assert.equal(read(bundled, 'LICENSE'), read(upstream, 'LICENSE'));
  const css = read(upstream, 'dist/katex.min.css')
    .replace(/,url\(fonts\/[^)]*\.(woff|ttf)\) format\("[^"]*"\)/g, '');
  assert.equal(read(bundled, 'katex.min.css'), css);
  const fonts = new URL('fonts/', bundled);
  const names = Array.from(css.matchAll(/url\(fonts\/([^)]+)\)/g), m => m[1]);
  assert.deepEqual(readdirSync(fonts).sort(), names.sort());
  for (const name of names) {
    assert.ok(readFileSync(new URL(name, fonts)).equals(readFileSync(new URL('dist/fonts/' + name, upstream))), name);
  }
});

test('bundled scripts render math and leave code untouched', t => {
  const { window, document } = createTestEnv();
  t.after(() => window.close());
  for (const file of ['katex.min.js', 'auto-render.min.js']) window.eval(read(bundled, file));
  const el = document.createElement('div');
  el.innerHTML = '$$x^2$$ <code>$$x$$</code>';
  window.renderMathInElement(el);
  assert.equal(el.querySelectorAll('.katex').length, 1);
  assert.equal(el.querySelector('code').textContent, '$$x$$');
});
