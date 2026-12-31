let abortController = null;

function notifyIfAway(failed) {
  if ((document.hidden || !document.hasFocus()) && typeof notifyChat === 'function') {
    notifyChat(failed);
  }
}

function formatAnswer(el, content) {
  el.dataset.content = content;
  el.innerHTML = renderMarkdown(content);
  renderMath(el);
  addCodeCopyButtons(el);
  addMessageActions(el);
}

function addMessage(role, content, model = '') {
  const el = document.createElement('div');
  el.className = 'message ' + role;
  if (role === 'assistant') el.dataset.speaker = model || 'Assistant';
  if (role === 'assistant' && content) {
    formatAnswer(el, content);
  } else {
    el.dataset.content = content;
    el.textContent = content;
  }
  messagesEl.appendChild(el);
  if (role === 'user') scrollToBottomForce();
  return el;
}

// Keep older messages visible without resending the full transcript.
function collectMessages() {
  const messages = [];
  let remaining = 256 * 1024;
  for (let el = messagesEl.lastElementChild; el && messages.length < 41; el = el.previousElementSibling) {
    if (el.dataset.skip) continue;
    const content = el.dataset.content;
    remaining -= content.length;
    if (remaining < 0 && messages.length) break;
    messages.push({ role: el.classList.contains('user') ? 'user' : 'assistant', content });
  }
  if (messages.at(-1)?.role === 'assistant') messages.pop();
  return messages.reverse();
}

async function readStream(reader, onText) {
  const decoder = new TextDecoder();
  let buf = '';
  while (true) {
    const { done, value } = await reader.read();
    buf += decoder.decode(value, { stream: !done });
    const lines = buf.split('\n');
    buf = done ? '' : lines.pop();
    for (const line of lines) {
      if (!line.trim()) continue;
      const chunk = JSON.parse(line);
      if (chunk.error) throw new Error(chunk.error);
      if (chunk.content) onText(chunk.content);
      if (chunk.done) return;
    }
    if (done) throw new Error('Incomplete response');
  }
}

async function sendMessage(content) {
  if (abortController) return;
  const { query, mode } = parseModeFromQuery(content);
  if (!query.trim()) return;
  if (mode) setModel(selectModelForMode(mode, availableModels));
  const model = currentModel;
  if (!model) return;

  abortController = new AbortController();
  const user = addMessage('user', query);
  inputEl.value = '';
  inputEl.style.height = 'auto';
  toggleInput(true);
  let answer;
  let frame;
  let pending = '';
  const paint = () => {
    frame = null;
    answer.firstChild.appendData(pending);
    pending = '';
    if (followingReply) scrollToBottomForce();
  };

  try {
    const res = await fetch('/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...sessionHeaders },
      body: JSON.stringify({ model, messages: collectMessages() }),
      signal: abortController.signal,
    });
    if (!res.ok) throw new Error((await res.text()).trim() || 'Request failed');
    await readStream(res.body.getReader(), text => {
      if (!answer) {
        answer = addMessage('assistant', '', model);
        answer.appendChild(document.createTextNode(''));
      }
      pending += text;
      if (!frame) frame = requestAnimationFrame(paint);
    });
    if (!answer) throw new Error('Empty response');
    preserveChatScroll(() => formatAnswer(answer, answer.textContent + pending));
    notifyIfAway(false);
  } catch (err) {
    user.dataset.skip = 'true';
    if (answer) {
      answer.dataset.skip = 'true';
      answer.textContent += pending;
    }
    if (err.name !== 'AbortError') {
      const error = addMessage('error', 'Error: ' + err.message);
      error.dataset.skip = 'true';
      notifyIfAway(true);
    }
    if (followingReply) scrollToBottomForce();
  } finally {
    if (frame) cancelAnimationFrame(frame);
    abortController = null;
    toggleInput(false);
    inputEl.focus({ preventScroll: true });
  }
}

inputEl.addEventListener('input', () => {
  inputEl.style.height = 'auto';
  inputEl.style.height = Math.min(inputEl.scrollHeight, INPUT_MAX_HEIGHT) + 'px';
});

inputEl.addEventListener('keydown', (e) => {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault();
    sendMessage(inputEl.value);
  }
});

sendBtn.addEventListener('click', () => {
  if (abortController) return abortController.abort();
  sendMessage(inputEl.value);
});

document.addEventListener('keydown', (e) => {
  if ((e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey) {
    switch (e.key) {
      case 'l':
        e.preventDefault();
        e.stopPropagation();
        inputEl.focus();
        break;
      case 'j':
        e.preventDefault();
        e.stopPropagation();
        chatContainer.scrollTop += SCROLL_STEP;
        break;
      case 'g':
        e.preventDefault();
        e.stopPropagation();
        scrollToBottomForce();
        break;
      case 'k':
        e.preventDefault();
        e.stopPropagation();
        chatContainer.scrollTop -= SCROLL_STEP;
        followingReply = false;
        break;
    }
  }
});

document.addEventListener('click', (e) => {
  const link = e.target.closest('a.external-link');
  if (link && link.href) {
    e.preventDefault();
    if (typeof openURL === 'function') {
      openURL(link.href);
    } else {
      window.open(link.href, '_blank', 'noopener,noreferrer');
    }
  }
});

const sessionHeaders = { 'X-MikoAI-Session': window.mikoSession };
const params = new URLSearchParams(window.location.hash.slice(1));
const rawQuery = params.get('q') || '';
const preferredModel = params.get('model') || '';
const { query: initialQuery, mode: initialMode } = parseModeFromQuery(rawQuery);

setupDropdown();
if (window.location.hash) history.replaceState(null, '', '/');
inputEl.disabled = true;
loadModels(initialMode, preferredModel).then(() => {
  inputEl.disabled = false;
  sendBtn.disabled = !currentModel;
  if (currentModel && initialQuery) return sendMessage(initialQuery);
  if (initialQuery) inputEl.value = initialQuery;
  inputEl.focus();
});
