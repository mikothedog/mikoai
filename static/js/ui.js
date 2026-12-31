let followingReply = true;

function isAtBottom() {
  // scrollTop can be fractional while scrollHeight and clientHeight are rounded.
  return chatContainer.scrollTop + chatContainer.clientHeight >= chatContainer.scrollHeight - 1;
}

function scrollToBottomForce() {
  followingReply = true;
  chatContainer.scrollTop = chatContainer.scrollHeight;
}

function preserveChatScroll(update) {
  const scrollTop = chatContainer.scrollTop;
  const follow = followingReply && isAtBottom();
  update();
  if (follow) {
    scrollToBottomForce();
  } else {
    chatContainer.scrollTop = scrollTop;
  }
}

chatContainer.addEventListener('wheel', (event) => {
  if (event.deltaY < 0) followingReply = false;
}, { passive: true });

chatContainer.addEventListener('scroll', () => {
  followingReply = isAtBottom();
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
  const needsMathScripts = typeof renderMathInElement !== 'function';
  if (needsMathScripts) {
    if (!/\$|\\[([]/.test(el.textContent)) return;
    try {
      mathReady ??= loadScript('/katex/katex.min.js').then(() => loadScript('/katex/auto-render.min.js'));
      await mathReady;
    } catch {
      mathReady = null;
      return;
    }
  }
  const render = () => {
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
  };
  // The reader may have scrolled while the math scripts were loading.
  if (needsMathScripts && messagesEl.contains(el)) preserveChatScroll(render);
  else render();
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
