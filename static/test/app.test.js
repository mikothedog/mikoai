import { test } from 'node:test';
import assert from 'node:assert/strict';
import { setImmediate as tick } from 'node:timers/promises';
import { createTestEnv, evalJS, setChatScroll } from './setup.js';

function setup(t, focused = true) {
  const { window, dom } = createTestEnv();
  t.after(() => window.close());
  const notifications = [];
  window.notifyChat = (...args) => notifications.push(args);
  window.document.hasFocus = () => focused;
  return { window, dom, notifications };
}

for (const focused of [true, false]) {
  for (const failed of [true, false]) {
    test(`completion focused=${focused} failed=${failed}`, async t => {
      const { window: w, notifications } = setup(t, focused);
      evalJS(w);
      await tick();
      let renders = 0;
      w.renderMathInElement = () => renders++;
      w.fetch = async () => new Response(failed
        ? '{"error":"private detail","done":true}\n'
        : '{"content":"**private"}\n{"content":" answer**","done":true}\n');
      await w.sendMessage('private prompt');
      assert.deepEqual(notifications, focused ? [] : [[failed]]);
      assert.equal(renders, failed ? 0 : 1);
      assert.equal(w.collectMessages().length, failed ? 0 : 2);
      assert.equal(w.sendBtn.textContent, 'Send');
      if (!failed) assert.equal(w.messagesEl.querySelector('strong').textContent, 'private answer');
    });
  }
}

test('waits for models before submitting a launch prompt, then honors typed modes', async t => {
  const { window: w, dom } = setup(t);
  dom.reconfigure({ url: 'http://localhost/#q=hello&model=coder' });
  w.mikoSession = 'test-session';
  const models = Promise.withResolvers();
  const calls = [];
  w.fetch = async (url, opts) => {
    assert.equal(opts.headers['X-MikoAI-Session'], 'test-session');
    if (url === '/api/models') return models.promise;
    calls.push(JSON.parse(opts.body));
    return new Response('{"content":"okay","done":true}');
  };
  evalJS(w);
  assert.equal(w.location.hash, '');
  assert.equal(w.inputEl.disabled, true);
  assert.equal(calls.length, 0);
  models.resolve({ ok: true, json: async () => [{ name: 'local' }, { name: 'coder' }] });
  await tick();
  assert.equal(calls[0].model, 'coder');
  assert.equal(calls[0].messages[0].content, 'hello');
  await w.sendMessage(':ask second');
  assert.equal(calls[1].model, 'local');
  assert.equal(calls[1].messages.at(-1).content, 'second');
  w.dropdownToggle.click();
  assert.equal(w.document.activeElement.textContent, 'local');
  w.document.activeElement.dispatchEvent(new w.KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }));
  assert.equal(w.document.activeElement.textContent, 'coder');
  w.document.activeElement.click();
  assert.equal(w.dropdownToggle.textContent, 'coder');
});

test('an interrupted stream reports one error, and Stop is silent', async t => {
  const { window: w, notifications } = setup(t, false);
  evalJS(w);
  await tick();
  w.fetch = async () => new Response('{"content":"part"}\n');
  await w.sendMessage('hello');
  assert.match(w.messagesEl.textContent, /Incomplete/);
  w.fetch = (_, opts) => new Promise((resolve, reject) => {
    opts.signal.addEventListener('abort', () => reject(opts.signal.reason));
  });
  const pending = w.sendMessage('cancel');
  w.sendBtn.click();
  await pending;
  assert.deepEqual(notifications, [[true]]);
  assert.equal(w.inputEl.disabled, false);
});

test('reports model discovery failure and preserves the prompt', async t => {
  const { window: w, notifications, dom } = setup(t, false);
  dom.reconfigure({ url: 'http://localhost/#q=hello' });
  w.fetch = async () => new Response('', { status: 502 });
  evalJS(w);
  await tick();
  assert.equal(w.inputEl.value, 'hello');
  assert.deepEqual(notifications, [[true]]);
});

test('history has a bounded number of messages and keeps the newest prompt', async t => {
  const { window: w } = setup(t);
  evalJS(w);
  await tick();
  for (let i = 0; i < 22; i++) {
    w.addMessage('user', 'question');
    w.addMessage('assistant', 'answer');
  }
  w.addMessage('user', 'latest');
  const history = w.collectMessages();
  assert.equal(history.length, 41);
  assert.equal(history.at(-1).content, 'latest');
});

test('streams plain text, then formats once using focus at completion', async t => {
  const { window: w, notifications } = setup(t);
  evalJS(w);
  await tick();
  let controller;
  const stream = new ReadableStream({ start(c) { controller = c; } });
  w.fetch = async () => ({ ok: true, body: stream });
  const turn = w.sendMessage('hello');
  const data = new TextEncoder().encode('{"content":"**héllo**"}\n');
  controller.enqueue(data.slice(0, 16));
  controller.enqueue(data.slice(16));
  await tick();
  await new Promise(resolve => w.requestAnimationFrame(resolve));
  assert.equal(w.messagesEl.lastElementChild.textContent, '**héllo**');
  assert.equal(notifications.length, 0);
  w.document.hasFocus = () => false;
  controller.enqueue(new TextEncoder().encode('{"done":true}\n'));
  controller.close();
  await turn;
  assert.equal(w.messagesEl.querySelector('strong').textContent, 'héllo');
  assert.deepEqual(notifications, [[false]]);
});

for (const following of [true, false]) {
  test(`keeps the chat position when final formatting changes height (following=${following})`, async t => {
    const { window: w } = setup(t);
    evalJS(w);
    await tick();
    let controller;
    const body = new ReadableStream({ start(c) { controller = c; } });
    w.fetch = async () => ({ ok: true, body });
    const turn = w.sendMessage('hello');
    controller.enqueue(new TextEncoder().encode('{"content":"**answer** $x$"}\n'));
    await tick();
    await new Promise(resolve => w.requestAnimationFrame(resolve));

    const readingPosition = following ? 400 : 180;
    setChatScroll(w, readingPosition, 500, 100);
    w.renderMathInElement = () => setChatScroll(w, 250, 750, 100);
    controller.enqueue(new TextEncoder().encode('{"done":true}\n'));
    controller.close();
    await turn;

    assert.equal(w.chatContainer.scrollTop, following ? 750 : readingPosition);
    assert.equal(w.messagesEl.querySelector('strong').textContent, 'answer');
  });
}

test('delayed KaTeX uses the scroll position at the time it renders', async t => {
  const { window: w } = setup(t);
  evalJS(w);
  await tick();
  const scripts = [];
  w.document.head.appendChild = script => scripts.push(script);
  w.fetch = async () => new Response('{"content":"$x$","done":true}\n');
  setChatScroll(w, 400, 500, 100);
  await w.sendMessage('hello');
  assert.equal(scripts.length, 1);

  setChatScroll(w, 180, 500, 100);
  w.chatContainer.dispatchEvent(new w.Event('scroll'));
  scripts[0].onload();
  await tick();
  assert.equal(scripts.length, 2);
  w.renderMathInElement = () => setChatScroll(w, 250, 750, 100);
  scripts[1].onload();
  await tick();
  assert.equal(w.chatContainer.scrollTop, 180);
});

test('scrolling up one wheel step pauses following until the reader returns to the bottom', async t => {
  const { window: w } = setup(t);
  evalJS(w);
  await tick();
  let controller;
  const body = new ReadableStream({ start(c) { controller = c; } });
  w.fetch = async () => ({ ok: true, body });
  const turn = w.sendMessage('hello');
  const encoder = new TextEncoder();
  async function stream(text) {
    controller.enqueue(encoder.encode(JSON.stringify({ content: text }) + '\n'));
    await tick();
    await new Promise(resolve => w.requestAnimationFrame(resolve));
  }
  await stream('first');

  const chat = w.chatContainer;
  setChatScroll(w, 400, 500, 100);
  chat.dispatchEvent(new w.WheelEvent('wheel', { deltaY: -40 }));
  setChatScroll(w, 360, 500, 100);
  chat.dispatchEvent(new w.Event('scroll'));
  await stream(' more');
  assert.equal(chat.scrollTop, 360);

  setChatScroll(w, 400, 500, 100);
  chat.dispatchEvent(new w.Event('scroll'));
  await stream(' done');
  assert.equal(chat.scrollTop, 500);
  controller.enqueue(encoder.encode('{"done":true}\n'));
  controller.close();
  await turn;
});

test('keyboard controls, typed prompts, and external links', async t => {
  const { window: w } = setup(t);
  evalJS(w);
  await tick();
  const key = k => w.document.dispatchEvent(new w.KeyboardEvent('keydown', { key: k, ctrlKey: true }));
  key('j');
  assert.equal(w.chatContainer.scrollTop, 200);
  key('k');
  assert.equal(w.chatContainer.scrollTop, 0);
  key('g');
  key('l');
  assert.equal(w.document.activeElement, w.inputEl);
  w.fetch = async () => new Response('{"content":"[page](https://example.org)","done":true}\n');
  w.inputEl.value = 'test';
  w.inputEl.dispatchEvent(new w.Event('input'));
  w.inputEl.dispatchEvent(new w.KeyboardEvent('keydown', { key: 'Enter' }));
  await tick();
  let opened;
  w.openURL = url => { opened = url; };
  w.messagesEl.querySelector('a').click();
  assert.equal(opened, 'https://example.org/');
});

test('loads math assets only when needed', async t => {
  const { window: w } = setup(t);
  evalJS(w);
  await tick();
  const scripts = [];
  w.document.head.appendChild = el => {
    scripts.push(el.src);
    if (scripts.length === 2) w.renderMathInElement = el => { el.dataset.rendered = 'yes'; };
    el.onload();
  };
  const el = w.document.createElement('div');
  el.textContent = 'no equations';
  await w.renderMath(el);
  assert.equal(scripts.length, 0);
  el.textContent = '$x$';
  await w.renderMath(el);
  assert.equal(scripts.length, 2);
  assert.equal(el.dataset.rendered, 'yes');
});

test('no local models leaves Send disabled and alerts only when away', async t => {
  const { window: w, notifications } = setup(t, false);
  w.fetch = async () => new Response('[]');
  evalJS(w);
  await tick();
  assert.equal(w.sendBtn.disabled, true);
  assert.match(w.dropdownMenu.textContent, /No models/);
  assert.deepEqual(notifications, [[true]]);
});

test('an unavailable explicit model keeps the prompt unsent', async t => {
  const { window: w, dom } = setup(t);
  dom.reconfigure({ url: 'http://localhost/#model=gpt-oss:120b-cloud&q=private' });
  const requests = [];
  w.fetch = async url => {
    requests.push(url);
    return new Response('[{"name":"local:latest"}]');
  };
  evalJS(w);
  await tick();
  assert.deepEqual(requests, ['/api/models']);
  assert.equal(w.sendBtn.disabled, true);
  assert.equal(w.inputEl.value, 'private');
  assert.equal(w.resolveModel([{ name: 'local:latest' }], null, 'local'), 'local:latest');
});

test('startup remembers a dropdown choice and falls back if it disappears', async t => {
  const { window: w } = setup(t);
  let models = [{ name: 'general' }, { name: 'coder' }];
  const saved = [];
  w.saveModelPreference = async name => { saved.push(name); };
  w.fetch = async () => new Response(JSON.stringify(models));
  evalJS(w);
  await tick();
  assert.equal(w.dropdownToggle.textContent, 'general');
  w.dropdownMenu.querySelectorAll('button')[1].click();
  assert.deepEqual(saved, ['coder']);
  assert.equal(w.localStorage.length, 0);
  await w.loadModels();
  assert.equal(w.dropdownToggle.textContent, 'coder');
  await w.loadModels('ask');
  assert.equal(w.dropdownToggle.textContent, 'general');
  await w.loadModels(null, 'general');
  assert.equal(w.dropdownToggle.textContent, 'general');
  await w.loadModels();
  assert.equal(w.dropdownToggle.textContent, 'coder');
  models = [{ name: 'replacement' }];
  await w.loadModels();
  assert.equal(w.dropdownToggle.textContent, 'replacement');
});

test('startup loads the model preference supplied by Go', async t => {
  const { window: w } = setup(t);
  w.mikoPreferredModel = 'saved';
  w.fetch = async () => new Response('[{"name":"general"},{"name":"saved"}]');
  evalJS(w);
  await tick();
  assert.equal(w.dropdownToggle.textContent, 'saved');
});
