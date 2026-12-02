// ===== TODO PAGE =====

const TODO_PRIORITIES = [
  { value: 1, label: 'Highest', color: '#ef4444', icon: '🔴' },
  { value: 2, label: 'High', color: '#f59e0b', icon: '🟠' },
  { value: 3, label: 'Normal', color: '#6366f1', icon: '🔵' },
  { value: 4, label: 'Low', color: '#64748b', icon: '⚪' },
  { value: 5, label: 'Lowest', color: '#94a3b8', icon: '⚪' },
];

async function loadTodos() {
  try {
    const todos = await api.get('/api/todos');
    state.todos = todos || [];
    renderTodoPage();
  } catch (e) {
    toast('Failed to load to-do list', 'error');
  }
}

function renderTodoPage() {
  const container = document.getElementById('todo-container');
  if (!container) return;

  const items = state.todos.filter(isTodoVisibleToday);
  const unchecked = items.filter(i => !i.checked);
  const checked = items.filter(i => i.checked);

  let html = `
    <div class="section-header"><span class="section-title">Family To-Do List</span></div>
    <div class="add-item-bar" style="flex-wrap:wrap">
      <input type="text" class="form-input" id="new-todo-input" placeholder="Add something to do..." onkeydown="if(event.key==='Enter')addTodo()" style="flex:1 1 200px">
      <input type="date" class="form-input" id="new-todo-due" style="max-width:150px" title="Due date (optional)">
      <select class="form-select" id="new-todo-priority" style="max-width:130px">
        ${TODO_PRIORITIES.map(p => `<option value="${p.value}"${p.value === 3 ? ' selected' : ''}>${p.icon} ${p.value} - ${p.label}</option>`).join('')}
      </select>
      <button class="btn btn-primary" onclick="addTodo()">${svgIcon('plus')}</button>
    </div>`;

  if (!items.length) {
    html += `<div class="empty-state">${svgIcon('clipboard')}<p>Nothing on the list yet.</p></div>`;
  } else {
    if (unchecked.length) {
      html += `<div class="card" style="margin-bottom:12px"><div class="shopping-list-items">
        ${renderTodoGroups(unchecked)}
      </div></div>`;
    }

    if (checked.length) {
      html += `<div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px">
        <span style="font-size:.85rem;color:var(--text3)">${checked.length} done</span>
        <button class="btn btn-sm btn-secondary" onclick="confirmDelete(this, clearCheckedTodos, 'Click again to clear all completed to-dos, including hidden ones.')">Clear done</button>
      </div>
      <div class="card"><div class="shopping-list-items">
        ${renderTodoGroups(checked)}
      </div></div>`;
    }
  }

  function renderTodoGroups(items) {
    const groups = TODO_PRIORITIES.map(priority => ({
      label: `Priority ${priority.value} - ${priority.label}`,
      color: priority.color,
      items: items.filter(item => item.priority === priority.value),
    }));
    const otherItems = items.filter(item => !TODO_PRIORITIES.some(priority => priority.value === item.priority));
    if (otherItems.length) groups.push({ label: 'Other priority', color: 'var(--text3)', items: otherItems });
    return groups.filter(group => group.items.length).map(group => `
      <div class="todo-priority-header">
        <span class="todo-priority-dot" style="background:${group.color}" aria-hidden="true"></span>
        <span>${group.label}</span>
      </div>
      ${group.items.map(renderTodoRow).join('')}`).join('');
  }

  container.innerHTML = html;
}

function formatDueDate(dateStr) {
  if (!dateStr) return null;
  const d = new Date(dateStr + 'T00:00:00');
  const today = new Date(); today.setHours(0,0,0,0);
  const diffDays = Math.round((d - today) / 86400000);
  let label, cls;
  if (diffDays < 0) { label = 'Overdue'; cls = 'overdue'; }
  else if (diffDays === 0) { label = 'Today'; cls = 'today'; }
  else if (diffDays === 1) { label = 'Tomorrow'; cls = 'upcoming'; }
  else { label = d.toLocaleDateString(undefined,{month:'short',day:'numeric'}); cls = 'upcoming'; }
  return { label, cls };
}

function isTodoVisibleToday(item) {
  if (!item.due_date) return true;
  if (item.recurrence !== 'daily' && item.recurrence !== 'weekly') return true;
  const due = new Date(item.due_date + 'T00:00:00');
  const today = new Date(); today.setHours(0,0,0,0);
  return due <= today;
}

function renderTodoRow(item) {
  const due = formatDueDate(item.due_date);
  const recurLabel = item.recurrence === 'daily' ? ' · 🔄 Daily' : item.recurrence === 'weekly' ? ` · 🔄 ${DAY_NAMES[item.recur_day]||''}` : '';
  return `
    <div class="shopping-item todo-list-item${item.checked?' checked':''}">
      <div class="shopping-item-check${item.checked?' checked':''}" onclick="toggleTodo(${item.id},${!item.checked})">
        ${item.checked ? svgIcon('check') : ''}
      </div>
      <span class="shopping-item-name">${escHtml(item.text)}${renderItemCreator(item)}</span>
      <button class="todo-due-badge${due?' '+due.cls:''}" onclick="openTodoDueModal(${item.id})" title="Set due date / repeat">
        ${due ? due.label : '📅'}${recurLabel}
      </button>
      <button class="shopping-item-edit btn-ghost" title="Edit to-do" aria-label="Edit to-do" onclick="openTodoDueModal(${item.id}, true)">${svgIcon('pencil')}</button>
      <button class="shopping-item-del btn-ghost" title="Delete to-do" aria-label="Delete to-do" onclick="confirmDelete(this, () => deleteTodo(${item.id}))">${svgIcon('trash')}</button>
    </div>`;
}

function openTodoDueModal(id, editDetails = false) {
  const item = state.todos.find(i => i.id === id);
  if (!item) {
    toast('Item no longer exists', 'error');
    return;
  }
  const recurrence = item.recurrence || 'none';
  const otherRecurrence = !['none', 'daily', 'weekly'].includes(recurrence);

  const body = `
    ${editDetails ? `
    <div class="form-group">
      <label class="form-label" for="edit-todo-text">To-do</label>
      <input class="form-input" id="edit-todo-text" value="${escHtml(item.text)}">
    </div>
    <div class="form-group">
      <label class="form-label" for="edit-todo-priority">Priority</label>
      <select class="form-select" id="edit-todo-priority">
        ${![1,2,3,4,5].includes(item.priority) ? `<option value="${escHtml(item.priority)}" selected>Priority ${escHtml(item.priority)}</option>` : ''}
        ${TODO_PRIORITIES.map(p => `<option value="${p.value}"${p.value === item.priority ? ' selected' : ''}>${p.value} - ${p.label}</option>`).join('')}
      </select>
    </div>` : ''}
    <div class="form-group">
      <label class="form-label" for="todo-due-date">Due Date</label>
      <input class="form-input" type="date" id="todo-due-date" value="${escHtml(item.due_date || '')}">
    </div>
    <div class="form-group">
      <label class="form-label" for="todo-recurrence">Repeats</label>
      <select class="form-select" id="todo-recurrence" onchange="toggleTodoRecurDay()">
        <option value="none"${recurrence==='none'?' selected':''}>Does not repeat</option>
        <option value="daily"${recurrence==='daily'?' selected':''}>Daily</option>
        <option value="weekly"${recurrence==='weekly'?' selected':''}>Weekly</option>
        ${otherRecurrence ? `<option value="${escHtml(recurrence)}" selected>${escHtml(recurrence)}</option>` : ''}
      </select>
    </div>
    <div class="form-group" id="todo-recur-day-group" style="display:${recurrence==='weekly'?'flex':'none'};flex-direction:column;gap:6px">
      <label class="form-label" for="todo-recur-day">Day of Week</label>
      <select class="form-select" id="todo-recur-day">
        ${item.recur_day == null && recurrence === 'weekly' ? '<option value="" selected>Not set</option>' : ''}
        ${DAY_NAMES.map((d,i) => `<option value="${i}"${item.recur_day===i?' selected':''}>${d}</option>`).join('')}
      </select>
    </div>`;

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('todo-due-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveTodoDue(${id}, ${editDetails})">Save</button>`;

  createModal('todo-due-modal', editDetails ? 'Edit To-Do' : 'Due Date & Repeat', body, footer);
}

function toggleTodoRecurDay() {
  const rec = document.getElementById('todo-recurrence')?.value;
  const group = document.getElementById('todo-recur-day-group');
  if (group) group.style.display = rec === 'weekly' ? 'flex' : 'none';
}

async function saveTodoDue(id, editDetails = false) {
  const item = state.todos.find(i => i.id === id);
  if (!item) {
    toast('Item no longer exists', 'error');
    return;
  }
  const text = editDetails ? document.getElementById('edit-todo-text').value.trim() : item.text;
  if (editDetails && !text) {
    toast('To-do is required', 'error');
    return;
  }
  const priority = editDetails ? Number(document.getElementById('edit-todo-priority').value) : item.priority;
  const dueDate = document.getElementById('todo-due-date')?.value || null;
  const recurrence = document.getElementById('todo-recurrence')?.value || 'none';
  const dayValue = document.getElementById('todo-recur-day').value;
  const recurDay = recurrence === 'weekly' ? (dayValue === '' ? null : Number(dayValue))
    : recurrence === item.recurrence ? item.recur_day : null;
  try {
    await api.put(`/api/todos/${id}`, {
      text, priority, checked: item.checked,
      due_date: dueDate, recurrence, recur_day: recurDay,
    });
    closeModal('todo-due-modal');
    await loadTodos();
    if (state.currentAdminPage === 'recurring') await loadAdminRecurring();
  } catch (e) {
    toast(editDetails ? 'Failed to update to-do' : 'Failed to update due date', 'error');
  }
}

async function addTodo() {
  const input = document.getElementById('new-todo-input');
  const priorityEl = document.getElementById('new-todo-priority');
  const dueEl = document.getElementById('new-todo-due');
  const text = input?.value.trim();
  if (!text) return;
  try {
    await api.post('/api/todos', { text, priority: parseInt(priorityEl?.value) || 3, due_date: dueEl?.value || null });
    input.value = '';
    if (dueEl) dueEl.value = '';
    await loadTodos();
  } catch (e) {
    toast('Failed to add item', 'error');
  }
}

async function toggleTodo(id, checked) {
  const item = state.todos.find(i => i.id === id);
  if (!item) return;
  try {
    await api.put(`/api/todos/${id}`, {
      text: item.text, priority: item.priority, checked,
      due_date: item.due_date || null, recurrence: item.recurrence || 'none', recur_day: item.recur_day,
    });
    item.checked = checked;
    renderTodoPage();
  } catch (e) {
    toast('Failed to update item', 'error');
  }
}

async function deleteTodo(id) {
  try {
    await api.del(`/api/todos/${id}`);
    state.todos = state.todos.filter(i => i.id !== id);
    renderTodoPage();
  } catch (e) {
    toast('Failed to delete item', 'error');
  }
}

async function clearCheckedTodos() {
  try {
    await api.post('/api/todos/clear-checked');
    await loadTodos();
  } catch (e) {
    toast('Failed to clear items', 'error');
  }
}