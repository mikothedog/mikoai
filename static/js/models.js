let availableModels = [];
let currentModel = '';

function classifyModel(name) {
  const n = name.toLowerCase();
  if (n.includes('deepseek') || n.includes('r1') || n.includes('reason')) return 'think';
  if (n.includes('coder') || n.includes('code') || n.includes('instruct')) return 'code';
  return 'ask';
}

function selectModelForMode(mode, models) {
  if (models.length === 0) return '';
  const targetMode = mode || 'ask';
  for (const m of models) {
    if (classifyModel(m.name) === targetMode) return m.name;
  }
  return models[0].name;
}

function parseModeFromQuery(query) {
  const match = query.match(/^:(think|ask|code)\s+/);
  if (!match) return { query, mode: null };
  return { query: query.slice(match[0].length), mode: match[1] };
}

function setModel(name) {
  currentModel = name;
  dropdownToggle.textContent = name || 'Select model...';
  dropdownMenu.querySelectorAll('li').forEach(li => {
    li.classList.toggle('active', li.dataset.model === name);
  });
  closeDropdown();
  sendBtn.disabled = !name || inputEl.disabled;
}

const modelPreferenceKey = 'zen-ai.preferredModel';

function resolveModel(models, preferredMode, preferredModel) {
  if (!preferredModel) {
    if (!preferredMode) {
      try {
        const saved = localStorage.getItem(modelPreferenceKey);
        if (models.some(m => m.name === saved)) return saved;
      } catch {
        // Storage may be disabled in the webview.
      }
    }
    return selectModelForMode(preferredMode, models);
  }
  if (models.some(m => m.name === preferredModel)) return preferredModel;
  const latest = preferredModel + ':latest';
  return models.some(m => m.name === latest) ? latest : '';
}

async function loadModels(preferredMode, preferredModel) {
  try {
    const res = await fetch('/api/models', { headers: sessionHeaders });
    if (!res.ok) throw new Error('Failed to fetch models');
    const models = await res.json();
    availableModels = models;
    dropdownMenu.innerHTML = '';
    if (models.length === 0) {
      const li = document.createElement('li');
      li.textContent = 'No models installed (run ollama pull ...)';
      li.dataset.model = '';
      dropdownMenu.appendChild(li);
      setModel('');
      notifyIfAway(true);
      return;
    }
    models.forEach(m => {
      const li = document.createElement('li');
      const button = document.createElement('button');
      button.textContent = m.name;
      button.addEventListener('click', () => {
        setModel(m.name);
        try {
          localStorage.setItem(modelPreferenceKey, m.name);
        } catch {
          // The selection still applies to this window.
        }
        inputEl.focus();
      });
      li.appendChild(button);
      li.dataset.model = m.name;
      dropdownMenu.appendChild(li);
    });
    setModel(resolveModel(models, preferredMode, preferredModel));
    if (!currentModel) {
      dropdownToggle.textContent = 'Choose a local model';
      notifyIfAway(true);
    }
  } catch (e) {
    notifyIfAway(true);
    const li = document.createElement('li');
    li.textContent = 'Error loading models';
    li.dataset.model = '';
    dropdownMenu.appendChild(li);
    setModel('');
  }
}
