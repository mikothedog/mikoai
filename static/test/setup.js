import { JSDOM } from 'jsdom';
import vm from 'node:vm';
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const jsDir = path.join(__dirname, '..', 'js');

const contexts = new WeakMap();

export function createTestEnv() {
  const dom = new JSDOM(fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), {
    url: 'http://localhost',
    pretendToBeVisual: true,
    runScripts: 'outside-only',
  });

  const window = dom.window;
  contexts.set(window, dom.getInternalVMContext());
  window.fetch = async () => ({ ok: true, json: async () => [{ name: 'local' }] });
  window.TextDecoder = TextDecoder;
  window.saveModelPreference = async () => {};
  const document = window.document;

  const { navigator } = window;
  navigator.clipboard = { writeText: async () => {} };

  return { dom, window, document };
}

export function evalJS(window) {
  const jsFiles = ['constants.js', 'dom.js', 'clipboard.js', 'markdown.js', 'ui.js', 'models.js', 'app.js'];
  for (const file of jsFiles) {
    const filename = path.join(jsDir, file);
    vm.runInContext(fs.readFileSync(filename, 'utf8'), contexts.get(window), { filename });
  }
}

export function setChatScroll(window, scrollTop, scrollHeight, clientHeight) {
  window.chatContainer.scrollTop = scrollTop;
  Object.defineProperty(window.chatContainer, 'scrollHeight', { value: scrollHeight, configurable: true });
  Object.defineProperty(window.chatContainer, 'clientHeight', { value: clientHeight, configurable: true });
}
