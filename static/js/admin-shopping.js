// ===== ADMIN SHOPPING =====

async function loadAdminShopping() {
  try {
    const lists = await api.get('/api/shopping/lists');
    state.shoppingLists = lists || [];
    renderAdminShopping();
  } catch (e) {
    toast('Failed to load shopping', 'error');
  }
}

function renderAdminShopping() {
  const el = document.getElementById('admin-page-shopping');
  if (!el) return;

  let html = `<div class="section-header">
    <span class="section-title">Shopping Lists</span>
    <button class="btn btn-primary btn-sm" onclick="openShoppingListModal()">${svgIcon('plus')} Add List</button>
  </div>`;

  if (!state.shoppingLists.length) {
    html += `<div class="empty-state">${svgIcon('cart')}<p>No shopping lists yet.</p></div>`;
  } else {
    html += '<div class="kids-grid">';
    state.shoppingLists.forEach(list => {
      html += `
        <div class="card">
          <div class="card-header" style="background:${list.color}18">
            <div style="width:44px;height:44px;border-radius:12px;background:${list.color}28;display:flex;align-items:center;justify-content:center;font-size:1.4rem">${list.icon}</div>
            <div class="card-title" style="flex:1">${escHtml(list.name)}</div>
            <div style="display:flex;gap:4px">
              <button class="btn btn-ghost btn-icon" onclick="openShoppingListModal(${list.id})">${svgIcon('pencil')}</button>
              <button class="btn btn-ghost btn-icon" style="color:var(--danger)" title="Delete list" aria-label="Delete list" onclick="confirmDelete(this, () => deleteShoppingList(${list.id}), 'Click again to delete this list and all its items.')">${svgIcon('trash')}</button>
            </div>
          </div>
          <div class="card-body">
            <div style="font-size:.85rem;font-weight:600;color:var(--text2);margin-bottom:8px">Categories</div>
            <div id="cats-${list.id}">Loading...</div>
            <button class="btn btn-secondary btn-sm" style="margin-top:10px;width:100%" onclick="openCategoryModal(${list.id})">
              ${svgIcon('plus')} Add Category
            </button>
          </div>
        </div>`;
    });
    html += '</div>';
  }

  el.innerHTML = html;

  // Load categories for each list
  state.shoppingLists.forEach(async list => {
    try {
      const data = await api.get(`/api/shopping/lists/${list.id}/items`);
      const cats = data.categories || [];
      const container = document.getElementById(`cats-${list.id}`);
      if (!container) return;
      if (!cats.length) {
        container.innerHTML = '<span style="color:var(--text3);font-size:.8rem">No categories</span>';
      } else {
        container.innerHTML = cats.map(c => `
          <div style="display:flex;align-items:center;gap:8px;margin-bottom:6px">
            <div style="width:10px;height:10px;border-radius:50%;background:${c.color}"></div>
            <span style="font-size:.85rem;flex:1">${escHtml(c.name)}</span>
            <button class="btn btn-ghost btn-icon" style="width:28px;height:28px;color:var(--danger)" title="Delete category" aria-label="Delete category" onclick="confirmDelete(this, () => deleteShoppingCategory(${c.id}), 'Click again to delete this category; its items will become uncategorized.')">${svgIcon('trash')}</button>
          </div>`).join('');
      }
    } catch (e) {}
  });
}

function openShoppingListModal(listId) {
  const list = listId ? state.shoppingLists.find(l => l.id === listId) : null;
  let selectedIcon = list?.icon || '🛒';
  let selectedColor = list?.color || '#3b82f6';

  const body = `
    <div class="form-group">
      <label class="form-label">List Name</label>
      <input class="form-input" id="list-name" value="${escHtml(list?.name||'')}" placeholder="e.g. Weekly Groceries">
    </div>
    <div class="form-group">
      <label class="form-label">Icon</label>
      <div id="list-icon-picker"></div>
    </div>
    <div class="form-group">
      <label class="form-label">Color</label>
      <div id="list-color-picker"></div>
    </div>`;

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('list-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveShoppingList(${listId||'null'})">Save</button>`;

  createModal('list-modal', listId ? 'Edit List' : 'Add Shopping List', body, footer);
  requestAnimationFrame(() => {
    renderIconPicker('list-icon-picker', selectedIcon, icon => { selectedIcon = icon; });
    renderColorPicker('list-color-picker', selectedColor, color => { selectedColor = color; });
    window._listData = () => ({ icon: selectedIcon, color: selectedColor });
  });
}

async function saveShoppingList(listId) {
  const name = document.getElementById('list-name')?.value.trim();
  if (!name) { toast('Name required', 'error'); return; }
  const { icon, color } = window._listData();
  try {
    if (listId) {
      await api.put(`/api/admin/shopping/lists/${listId}`, { name, icon, color });
      toast('List updated', 'success');
    } else {
      await api.post('/api/admin/shopping/lists', { name, icon, color });
      toast('List created', 'success');
    }
    closeModal('list-modal');
    await loadAdminShopping();
  } catch (e) {
    toast(e.message || 'Save failed', 'error');
  }
}

async function deleteShoppingList(id) {
  try {
    await api.del(`/api/admin/shopping/lists/${id}`);
    toast('List deleted', 'success');
    await loadAdminShopping();
  } catch (e) {
    toast('Delete failed', 'error');
  }
}

function openCategoryModal(listId) {
  let selectedColor = '#6366f1';

  const body = `
    <div class="form-group">
      <label class="form-label">Category Name</label>
      <input class="form-input" id="cat-name" placeholder="e.g. Produce, Dairy, Frozen">
    </div>
    <div class="form-group">
      <label class="form-label">Color</label>
      <div id="cat-color-picker"></div>
    </div>`;

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('cat-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveCategory(${listId})">Add</button>`;

  createModal('cat-modal', 'Add Category', body, footer);
  requestAnimationFrame(() => {
    renderColorPicker('cat-color-picker', selectedColor, color => { selectedColor = color; });
    window._catData = () => ({ color: selectedColor });
  });
}

async function saveCategory(listId) {
  const name = document.getElementById('cat-name')?.value.trim();
  if (!name) { toast('Name required', 'error'); return; }
  const { color } = window._catData();
  try {
    await api.post(`/api/admin/shopping/lists/${listId}/categories`, { name, color, sort: 0 });
    toast('Category added', 'success');
    closeModal('cat-modal');
    await loadAdminShopping();
  } catch (e) {
    toast('Save failed', 'error');
  }
}

async function deleteShoppingCategory(id) {
  try {
    await api.del(`/api/admin/shopping/categories/${id}`);
    toast('Category deleted', 'success');
    await loadAdminShopping();
  } catch (e) {
    toast('Delete failed', 'error');
  }
}
