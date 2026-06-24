/* ── NITE Frontend ───────────────────────────────────────────── */

const $ = id => document.getElementById(id);

const state = {
  loading: false,
  lastResult: null,
};

// ── Init ───────────────────────────────────────────────────────
document.addEventListener('DOMContentLoaded', () => {
  $('classifyBtn').addEventListener('click', handleClassify);
  $('urlInput').addEventListener('keydown', e => {
    if (e.key === 'Enter') handleClassify();
  });
  $('copyBtn').addEventListener('click', handleCopy);
});

// ── Classify Handler ───────────────────────────────────────────
async function handleClassify() {
  if (state.loading) return;

  const url = $('urlInput').value.trim();
  if (!url) {
    showError('Please enter a URL.');
    return;
  }

  if (!url.startsWith('http://') && !url.startsWith('https://')) {
    showError('URL must start with http:// or https://');
    return;
  }

  clearError();
  setLoading(true);
  hideResults();

  try {
    // Animate loading steps
    await animateSteps();

    const res = await fetch('/api/classify', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url }),
    });

    const data = await res.json();

    if (!data.success) {
      throw new Error(data.error || 'Classification failed.');
    }

    state.lastResult = data.classification;
    renderResults(data.classification, url);

  } catch (err) {
    showError(err.message || 'An unexpected error occurred.');
  } finally {
    setLoading(false);
  }
}

// ── Loading Steps Animation ────────────────────────────────────
function animateSteps() {
  return new Promise(resolve => {
    const steps = ['step1', 'step2', 'step3'];
    let i = 0;

    function next() {
      if (i > 0) {
        const prev = $(steps[i - 1]);
        prev.classList.remove('active');
        prev.classList.add('done');
        prev.textContent = '✓ ' + prev.textContent.replace(/^[①②③] /, '').replace(/^✓ /, '');
      }
      if (i < steps.length) {
        $(steps[i]).classList.add('active');
        i++;
        // Last step takes longer (LLM call)
        const delay = i === steps.length ? 100 : 800;
        setTimeout(next, delay);
      } else {
        resolve();
      }
    }

    next();
  });
}

// ── Render Results ─────────────────────────────────────────────
function renderResults(c, url) {
  // Source URL
  try {
    const parsed = new URL(url);
    $('resultSource').textContent = parsed.hostname;
  } catch {
    $('resultSource').textContent = 'Article';
  }

  // Title & Summary
  $('resultTitle').textContent = c.title || 'Untitled';
  $('resultSummary').textContent = c.summary || '';

  // Confidence bar
  const pct = Math.round((c.confidence || 0) * 100);
  $('confidenceBar').style.width = '0%';
  $('confidenceValue').textContent = pct + '%';
  setTimeout(() => {
    $('confidenceBar').style.width = pct + '%';
  }, 100);

  // Themes
  renderTags('themeTags', c.themes || [], 'tag-theme');

  // Genre
  renderTags('genreTag', c.genre ? [c.genre] : [], 'tag-genre');

  // Event Type
  renderTags('eventTypeTag', c.event_type ? [c.event_type] : [], 'tag-event');

  // Outcomes
  $('outcomeTags').innerHTML = '';
  (c.outcomes || []).forEach(o => {
    const cls = outcomeClass(o);
    const el = document.createElement('span');
    el.className = `tag ${cls}`;
    el.textContent = o;
    $('outcomeTags').appendChild(el);
  });

  // Stakeholders
  const stakeholders = c.stakeholders || [];
  if (stakeholders.length) {
    $('stakeholdersCard').classList.remove('hidden');
    const grid = $('stakeholdersList');
    grid.innerHTML = '';
    stakeholders.forEach(s => {
      const div = document.createElement('div');
      div.className = 'stakeholder-item';
      div.innerHTML = `
        <div class="stakeholder-name">${esc(s.name)}</div>
        <div class="stakeholder-meta">
          <span class="stakeholder-type">${esc(s.type)}</span>
          <span class="stakeholder-role">${esc(s.role)}</span>
        </div>
      `;
      grid.appendChild(div);
    });
  } else {
    $('stakeholdersCard').classList.add('hidden');
  }

  // Geography
  const geos = c.geography || [];
  $('geographyTags').innerHTML = '';
  geos.forEach(g => {
    const parts = [g.city, g.region, g.country].filter(Boolean);
    if (parts.length) {
      const el = document.createElement('span');
      el.className = 'tag tag-geo';
      el.textContent = parts.join(', ');
      $('geographyTags').appendChild(el);
    }
  });
  if (geos.length) {
    $('geographyCard').classList.remove('hidden');
  } else {
    $('geographyCard').classList.add('hidden');
  }

  // Raw JSON
  $('rawJson').textContent = JSON.stringify(c, null, 2);

  // Show results with animation
  const resultsEl = $('results');
  resultsEl.classList.remove('hidden');
  resultsEl.classList.add('fade-in');

  // Scroll to results
  setTimeout(() => {
    resultsEl.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }, 100);
}

// ── Helpers ────────────────────────────────────────────────────
function renderTags(containerId, items, className) {
  const container = $(containerId);
  container.innerHTML = '';
  (items || []).forEach(item => {
    const el = document.createElement('span');
    el.className = `tag ${className}`;
    el.textContent = item;
    container.appendChild(el);
  });
}

function outcomeClass(outcome) {
  const map = {
    'Positive':  'tag-outcome-positive',
    'Negative':  'tag-outcome-negative',
    'Neutral':   'tag-outcome-neutral',
    'Mixed':     'tag-outcome-mixed',
    'Uncertain': 'tag-outcome-uncertain',
  };
  return map[outcome] || 'tag-outcome-neutral';
}

function esc(str) {
  return String(str || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function showError(msg) {
  const el = $('errorBanner');
  el.textContent = msg;
  el.classList.remove('hidden');
}

function clearError() {
  $('errorBanner').classList.add('hidden');
}

function hideResults() {
  $('results').classList.add('hidden');
}

function setLoading(on) {
  state.loading = on;
  $('classifyBtn').disabled = on;
  $('urlInput').disabled = on;
  $('loadingState').classList.toggle('hidden', !on);

  if (on) {
    // Reset step labels
    ['step1', 'step2', 'step3'].forEach((id, i) => {
      const el = $(id);
      const labels = ['Fetching article...', 'Extracting content...', 'Running taxonomy classification...'];
      el.textContent = `${['①','②','③'][i]} ${labels[i]}`;
      el.classList.remove('active', 'done');
    });
  }
}

async function handleCopy() {
  if (!state.lastResult) return;
  try {
    await navigator.clipboard.writeText(JSON.stringify(state.lastResult, null, 2));
    $('copyBtn').textContent = '✓ Copied';
    $('copyBtn').classList.add('copied');
    setTimeout(() => {
      $('copyBtn').textContent = 'Copy';
      $('copyBtn').classList.remove('copied');
    }, 2000);
  } catch {
    $('copyBtn').textContent = 'Error';
    setTimeout(() => { $('copyBtn').textContent = 'Copy'; }, 2000);
  }
}
