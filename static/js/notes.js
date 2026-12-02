// ===== NOTES PAGE =====

async function loadNotes() {
  try {
    const notes = await api.get('/api/notes');
    state.notes = notes || [];
    renderNotesPage();
  } catch (e) {
    toast('Failed to load notes', 'error');
  }
}

function renderNotesPage() {
  const container = document.getElementById('notes-container');
  if (!container) return;

  if (state.currentNote !== null) {
    renderNoteEditor();
    return;
  }

  const allTags = [...new Set(state.notes.flatMap(n => (n.tags || '').split(',').map(t => t.trim()).filter(Boolean)))].sort();

  let notes = state.notes;
  if (state.notesFilter.tag) notes = notes.filter(n => (n.tags || '').split(',').map(t => t.trim()).includes(state.notesFilter.tag));
  if (state.notesSearch) {
    const q = state.notesSearch.toLowerCase();
    notes = notes.filter(n => n.title.toLowerCase().includes(q) || n.content.toLowerCase().includes(q));
  }

  let html = `
    <div class="section-header">
      <span class="section-title">Notes</span>
      <button class="btn btn-primary btn-sm" onclick="openNewNote()">${svgIcon('plus')} New Note</button>
    </div>
    <input type="text" class="form-input" id="notes-search" placeholder="Search notes..." value="${escHtml(state.notesSearch || '')}" oninput="onNotesSearch(this.value)" style="margin-bottom:12px">`;

  if (allTags.length) {
    html += `<div class="category-tabs" style="margin-bottom:16px">
      ${allTags.map(t => `<button class="category-tab${state.notesFilter.tag === t ? ' active' : ''}" onclick="filterNotesTag('${escHtml(t)}')">#${escHtml(t)}</button>`).join('')}
    </div>`;
  }

  if (!notes.length) {
    html += `<div class="empty-state">${svgIcon('clipboard')}<p>No notes yet. Create one!</p></div>`;
  } else {
    const tree = buildNoteTree(notes);
    html += `<div class="card"><div class="notes-tree">${renderNoteTreeNode(tree, 0)}</div></div>`;
  }

  container.innerHTML = html;
}

function onNotesSearch(val) {
  state.notesSearch = val;
  renderNotesPage();
}

function filterNotesTag(tag) {
  state.notesFilter.tag = state.notesFilter.tag === tag ? null : tag;
  renderNotesPage();
}

// folder is a "/"-separated path e.g. "Home/Recipes" — builds a nested tree
function buildNoteTree(notes) {
  const root = { folders: {}, notes: [] };
  notes.forEach(n => {
    const segments = (n.folder || '').split('/').map(s => s.trim()).filter(Boolean);
    let cursor = root;
    let accPath = '';
    segments.forEach(seg => {
      accPath = accPath ? `${accPath}/${seg}` : seg;
      if (!cursor.folders[seg]) cursor.folders[seg] = { folders: {}, notes: [], fullPath: accPath };
      cursor = cursor.folders[seg];
    });
    cursor.notes.push(n);
  });
  return root;
}

function renderNoteTreeNode(node, depth) {
  let html = '';
  const folderNames = Object.keys(node.folders).sort();

  folderNames.forEach(name => {
    const child = node.folders[name];
    const fullPath = child.fullPath;
    const expanded = state.expandedFolders?.[fullPath] !== false;
    html += `
      <button class="notes-tree-folder-header" style="padding-left:${16 + depth * 20}px" onclick="toggleFolderExpand('${escHtml(fullPath)}')">
        <span style="display:inline-block;transition:transform .15s;transform:rotate(${expanded ? '90' : '0'}deg)">▶</span>
        📁 ${escHtml(name)}
      </button>`;
    if (expanded) html += renderNoteTreeNode(child, depth + 1);
  });

  const sortedNotes = node.notes.slice().sort((a, b) => a.title.localeCompare(b.title));
  sortedNotes.forEach(n => {
    const tags = (n.tags || '').split(',').map(t => t.trim()).filter(Boolean);
    html += `
      <div class="notes-tree-item" style="padding-left:${16 + depth * 20 + 20}px" onclick="openNote(${n.id})">
        <span class="notes-tree-item-title">📄 ${escHtml(n.title)}</span>
        ${tags.length ? `<span style="display:flex;gap:4px">${tags.map(t => `<span class="shopping-item-cat">#${escHtml(t)}</span>`).join('')}</span>` : ''}
        <button class="shopping-item-del btn-ghost" title="Delete note" aria-label="Delete note" onclick="event.stopPropagation();confirmDelete(this, () => deleteNoteRow(${n.id}))">${svgIcon('trash')}</button>
      </div>`;
  });

  return html;
}

function toggleFolderExpand(path) {
  if (!state.expandedFolders) state.expandedFolders = {};
  state.expandedFolders[path] = state.expandedFolders[path] === false ? true : false;
  renderNotesPage();
}

async function deleteNoteRow(id) {
  try {
    await api.del(`/api/notes/${id}`);
    state.notes = state.notes.filter(n => n.id !== id);
    renderNotesPage();
  } catch (e) {
    toast('Failed to delete note', 'error');
  }
}

function openNewNote() {
  state.currentNote = { id: null, title: '', content: '', folder: '', tags: '' };
  state.notePreview = false;
  renderNotesPage();
}

function openNote(id) {
  const n = state.notes.find(x => x.id === id);
  if (!n) return;
  state.currentNote = { ...n };
  state.notePreview = true;
  renderNotesPage();
}

function closeNoteEditor() {
  state.currentNote = null;
  renderNotesPage();
}

function toggleNotePreview() {
  const ta = document.getElementById('note-content-input');
  if (ta) state.currentNote.content = ta.value;
  state.notePreview = !state.notePreview;
  renderNotesPage();
}

function renderNoteEditor() {
  const container = document.getElementById('notes-container');
  const n = state.currentNote;
  let html = `
    <div class="shopping-header">
      <button class="btn btn-secondary btn-sm" onclick="closeNoteEditor()">← Notes</button>
      <div style="flex:1"></div>
      <button class="btn btn-secondary btn-sm" onclick="toggleNotePreview()">${state.notePreview ? '✏️ Edit' : '👁 Preview'}</button>
      ${n.id ? `<button class="btn btn-ghost btn-icon" style="color:var(--danger)" title="Delete note" aria-label="Delete note" onclick="confirmDelete(this, () => deleteNoteFromEditor(${n.id}))">${svgIcon('trash')}</button>` : ''}
      <button class="btn btn-primary btn-sm" onclick="saveNote()">Save</button>
    </div>
    <input type="text" class="form-input" id="note-title-input" placeholder="Note title" value="${escHtml(n.title)}" style="font-size:1.1rem;font-weight:700;margin-bottom:10px">
    <div style="display:flex;gap:10px;margin-bottom:12px;flex-wrap:wrap">
      <input type="text" class="form-input" id="note-folder-input" placeholder="📁 Folder" value="${escHtml(n.folder)}" style="max-width:200px">
      <input type="text" class="form-input" id="note-tags-input" placeholder="#tags, comma separated" value="${escHtml(n.tags)}" style="flex:1;min-width:180px">
    </div>`;

  if (state.notePreview) {
    html += `<div class="card"><div class="card-body markdown-preview">${renderMarkdown(n.content)}</div></div>`;
  } else {
    html += `<textarea class="form-input" id="note-content-input" rows="16" style="font-family:monospace;resize:vertical;line-height:1.5" placeholder="Write in markdown...">${escHtml(n.content)}</textarea>`;
  }

  container.innerHTML = html;
}

async function saveNote() {
  const n = state.currentNote;
  const title = document.getElementById('note-title-input')?.value.trim() || 'Untitled';
  const folder = document.getElementById('note-folder-input')?.value.trim() || '';
  const tags = document.getElementById('note-tags-input')?.value.trim() || '';
  const contentEl = document.getElementById('note-content-input');
  const content = contentEl ? contentEl.value : n.content;

  const payload = { title, content, folder, tags };
  try {
    if (n.id) {
      await api.put(`/api/notes/${n.id}`, payload);
      toast('Note saved', 'success');
    } else {
      await api.post('/api/notes', payload);
      toast('Note created', 'success');
    }
    await loadNotes();
    state.currentNote = null;
    renderNotesPage();
  } catch (e) {
    toast(e.message || 'Save failed', 'error');
  }
}

async function deleteNoteFromEditor(id) {
  try {
    await api.del(`/api/notes/${id}`);
    toast('Note deleted', 'success');
    state.currentNote = null;
    await loadNotes();
  } catch (e) {
    toast('Delete failed', 'error');
  }
}

// ===== Minimal Markdown Renderer =====
function renderMarkdown(src) {
  if (!src) return '<p style="color:var(--text3)">Nothing here yet.</p>';
  let html = escHtml(src);
  html = html.replace(/```([\s\S]*?)```/g, (m, code) => `<pre><code>${code}</code></pre>`);
  html = html.replace(/`([^`]+)`/g, '<code>$1</code>');
  html = html.replace(/^###### (.*)$/gm, '<h6>$1</h6>');
  html = html.replace(/^##### (.*)$/gm, '<h5>$1</h5>');
  html = html.replace(/^#### (.*)$/gm, '<h4>$1</h4>');
  html = html.replace(/^### (.*)$/gm, '<h3>$1</h3>');
  html = html.replace(/^## (.*)$/gm, '<h2>$1</h2>');
  html = html.replace(/^# (.*)$/gm, '<h1>$1</h1>');
  html = html.replace(/^&gt; (.*)$/gm, '<blockquote>$1</blockquote>');
  html = html.replace(/\*\*\*(.+?)\*\*\*/g, '<strong><em>$1</em></strong>');
  html = html.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
  html = html.replace(/\*(.+?)\*/g, '<em>$1</em>');
  html = html.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank" rel="noopener">$1</a>');
  html = html.replace(/^- \[ \] (.*)$/gm, '<div class="md-check">☐ $1</div>');
  html = html.replace(/^- \[x\] (.*)$/gmi, '<div class="md-check done">☑ $1</div>');
  html = html.replace(/^- (.*)$/gm, '<li>$1</li>');
  html = html.replace(/(<li>.*<\/li>\n?)+/g, m => `<ul>${m}</ul>`);
  html = html.replace(/^---$/gm, '<hr>');
  html = html.split(/\n{2,}/).map(block => {
    if (/^<(h\d|ul|pre|blockquote|hr|div)/.test(block.trim())) return block;
    return `<p>${block.replace(/\n/g, '<br>')}</p>`;
  }).join('\n');
  return html;
}