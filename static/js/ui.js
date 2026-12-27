let nearBottom = true;
window.nearBottom = nearBottom;

function isNearBottom() {
  return chatContainer.scrollTop + chatContainer.clientHeight >= chatContainer.scrollHeight - SCROLL_THRESHOLD;
}

function scrollToBottomForce() {
  nearBottom = true;
  window.nearBottom = nearBottom;
  chatContainer.scrollTop = chatContainer.scrollHeight;
}

chatContainer.addEventListener('wheel', () => {
  nearBottom = false;
  window.nearBottom = nearBottom;
});

chatContainer.addEventListener('scroll', () => {
  nearBottom = isNearBottom();
  window.nearBottom = nearBottom;
});

function addCodeCopyButtons(el) {
  el.querySelectorAll('pre').forEach(pre => {
    if (pre.parentElement.classList.contains('code-block-wrap')) return;
    const wrap = document.createElement('div');
    wrap.className = 'code-block-wrap';
    pre.parentNode.insertBefore(wrap, pre);
    wrap.appendChild(pre);
    const btn = document.createElement('button');
    btn.className = 'copy-code-btn';
    btn.textContent = 'Copy';
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      copyToClipboard(pre.textContent, btn);
    });
    wrap.appendChild(btn);
  });
}

function addMessageActions(el) {
  if (el.querySelector('.message-actions')) return;
  const actions = document.createElement('div');
  actions.className = 'message-actions';
  const copyBtn = document.createElement('button');
  const content = el.dataset.content || el.textContent;
  copyBtn.textContent = 'Copy';
  copyBtn.addEventListener('click', () => copyToClipboard(content, copyBtn));
  actions.appendChild(copyBtn);
  el.appendChild(actions);
}

let mathReady;

function loadScript(src) {
  return new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = src;
    script.onload = resolve;
    script.onerror = reject;
    document.head.appendChild(script);
  });
}

async function renderMath(el) {
  if (typeof renderMathInElement !== 'function') {
    if (!/\$|\\[([]/.test(el.textContent)) return;
    try {
      mathReady ??= loadScript('/katex/katex.min.js').then(() => loadScript('/katex/auto-render.min.js'));
      await mathReady;
    } catch {
      mathReady = null;
      return;
    }
  }
  try {
    renderMathInElement(el, {
      delimiters: [
        { left: '$$', right: '$$', display: true },
        { left: '\\[', right: '\\]', display: true },
        { left: '$', right: '$', display: false },
        { left: '\\(', right: '\\)', display: false },
      ],
      ignoredTags: ['pre', 'code'],
      maxSize: 20,
    });
  } catch (_) {}
}

function closeDropdown() {
  dropdownMenu.classList.remove('open');
  dropdownToggle.setAttribute('aria-expanded', 'false');
}

function setupDropdown() {
  dropdownToggle.addEventListener('click', (e) => {
    e.stopPropagation();
    const open = dropdownMenu.classList.toggle('open');
    dropdownToggle.setAttribute('aria-expanded', String(open));
    if (open) dropdownMenu.querySelector('button')?.focus();
  });
  dropdownMenu.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      closeDropdown();
      dropdownToggle.focus();
    }
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const items = [...dropdownMenu.querySelectorAll('button')];
      const step = e.key === 'ArrowDown' ? 1 : -1;
      items[(items.indexOf(e.target) + step + items.length) % items.length]?.focus();
    }
  });
  document.addEventListener('click', closeDropdown);
}

function toggleInput(disabled) {
  chatContainer.setAttribute('aria-busy', String(disabled));
  inputEl.disabled = disabled;
  dropdownToggle.disabled = disabled;
  sendBtn.disabled = !disabled && !currentModel;
  sendBtn.textContent = disabled ? 'Stop' : 'Send';
}
