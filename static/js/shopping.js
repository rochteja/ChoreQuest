// ===== SHOPPING PAGE =====

async function loadShoppingLists() {
  try {
    const lists = await api.get('/api/shopping/lists');
    state.shoppingLists = lists || [];
    renderShoppingPage();
  } catch (e) {
    toast('Failed to load shopping lists', 'error');
  }
}

async function loadShoppingItems(listId) {
  try {
    const data = await api.get(`/api/shopping/lists/${listId}/items`);
    state.shoppingItems = data.items || [];
    state.shoppingCategories = data.categories || [];
    state.currentList = state.shoppingLists.find(l => l.id === listId);
    renderShoppingItems();
  } catch (e) {
    toast('Failed to load items', 'error');
  }
}

function renderShoppingPage() {
  const container = document.getElementById('shopping-container');
  if (!container) return;

  if (state.shopMode) {
    renderShopMode();
    return;
  }

  if (!state.shoppingLists.length) {
    container.innerHTML = `<div class="empty-state">${svgIcon('cart')}<p>No shopping lists yet.<br>Ask an admin to create one.</p></div>`;
    return;
  }

  if (!state.currentList) {
    // Show list picker
    let html = `<div class="section-header"><span class="section-title">Shopping Lists</span></div><div class="kids-grid">`;
    state.shoppingLists.forEach(list => {
      html += `
        <div class="card" style="cursor:pointer;padding:20px;display:flex;align-items:center;gap:14px;" onclick="selectShoppingList(${list.id})">
          <div style="width:48px;height:48px;border-radius:12px;background:${list.color}22;display:flex;align-items:center;justify-content:center;font-size:1.6rem;flex-shrink:0">${list.icon}</div>
          <div style="font-size:1rem;font-weight:700;color:var(--text)">${escHtml(list.name)}</div>
          <div style="margin-left:auto;color:var(--text3)">${svgIcon('chevron-down')}</div>
        </div>`;
    });
    html += '</div>';
    container.innerHTML = html;
    return;
  }

  renderShoppingItems();
}

function renderShoppingItems() {
  const container = document.getElementById('shopping-container');
  if (!container) return;

  if (state.shopMode) {
    renderShopMode();
    return;
  }

  const list = state.currentList;
  const items = state.shoppingItems;
  const cats = state.shoppingCategories;

  let html = `
    <div class="shopping-header">
      <button class="btn btn-secondary btn-sm" onclick="deselectShoppingList()">← Lists</button>
      <div style="display:flex;align-items:center;gap:8px;flex:1">
        <span style="font-size:1.3rem">${list.icon}</span>
        <span style="font-size:1.1rem;font-weight:700">${escHtml(list.name)}</span>
      </div>
      <button class="btn btn-primary btn-sm" onclick="enterShopMode()" title="Shop Mode">
        🛒 Shop Mode
      </button>
    </div>`;

  // Add item bar
    html += `
      <div class="add-item-bar shopping-add-item-bar">
        <input type="text" class="form-input" id="new-item-input" placeholder="Add item..." onkeydown="if(event.key==='Enter')addShoppingItem()">
        <div class="qty-stepper">
          <button class="qty-btn" aria-label="Decrease quantity" onclick="stepQty(-1)">−</button>
          <input type="text" class="form-input qty-input" id="new-item-qty" value="1" aria-label="Quantity">
          <button class="qty-btn" aria-label="Increase quantity" onclick="stepQty(1)">+</button>
        </div>
        <select class="form-select" id="new-item-cat" style="max-width:140px">
          <option value="">No category</option>
          ${cats.map(c => `<option value="${escHtml(c.name)}">${escHtml(c.name)}</option>`).join('')}
        </select>
        <button class="btn btn-primary" onclick="addShoppingItem()">${svgIcon('plus')}</button>
      </div>`;

    // Category quick-add buttons
    if (cats.length) {
      html += `<div style="margin-bottom:8px;font-size:.8rem;font-weight:600;color:var(--text2)">Add to category:</div>
        <div class="category-tabs" id="cat-tabs">`;
      cats.forEach(cat => {
        html += `<button class="category-tab" style="border-color:${cat.color};color:${cat.color}" onclick="quickAddToCategory('${escHtml(cat.name)}')">${escHtml(cat.name)}</button>`;
      });
      html += '</div>';
    }

  // Items grouped by category
  const unchecked = items.filter(i => !i.checked);
  const checked = items.filter(i => i.checked);

  if (!items.length) {
    html += `<div class="empty-state">${svgIcon('cart')}<p>List is empty. Add some items!</p></div>`;
  } else {
    // Group unchecked by category
    const catGroups = {};
    unchecked.forEach(item => {
      const cat = item.category || '';
      if (!catGroups[cat]) catGroups[cat] = [];
      catGroups[cat].push(item);
    });

    html += `<div class="card" style="margin-bottom:12px"><div class="shopping-list-items">`;

    // No-category items first
    const noCat = catGroups[''] || [];
    noCat.forEach(item => {
      html += renderShoppingItemRow(item, cats);
    });

    // Category groups
    Object.entries(catGroups).forEach(([cat, catItems]) => {
      if (!cat) return;
      const catObj = cats.find(c => c.name === cat);
      html += `<div style="padding:8px 16px;background:${catObj?.color||'#6366f1'}18;border-top:1px solid var(--border);border-bottom:1px solid var(--border)">
        <span style="font-size:.75rem;font-weight:700;color:${catObj?.color||'var(--accent)'};text-transform:uppercase;letter-spacing:.05em">${escHtml(cat)}</span>
      </div>`;
      catItems.forEach(item => {
        html += renderShoppingItemRow(item, cats);
      });
    });

    html += '</div></div>';

    if (checked.length) {
      html += `<div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px">
        <span style="font-size:.85rem;color:var(--text3)">${checked.length} checked</span>
        <button class="btn btn-sm btn-secondary" onclick="confirmDelete(this, clearChecked)">Clear checked</button>
      </div>
      <div class="card"><div class="shopping-list-items">`;
      checked.forEach(item => { html += renderShoppingItemRow(item, cats); });
      html += '</div></div>';
    }
  }

  container.innerHTML = html;
}

function renderShoppingItemRow(item, cats) {
  const catObj = cats.find(c => c.name === item.category);
  return `
    <div class="shopping-item shopping-list-item${item.checked?' checked':''}">
      <div class="shopping-item-check${item.checked?' checked':''}" onclick="toggleShoppingItem(${item.id},${!item.checked})">
        ${item.checked ? svgIcon('check') : ''}
      </div>
      <div class="shopping-item-details">
        <span class="shopping-item-name">${escHtml(item.name)}${renderItemCreator(item)}</span>
        ${item.category ? `<span class="shopping-item-cat" style="${catObj?`background:${catObj.color}22;color:${catObj.color}`:''}">${escHtml(item.category)}</span>` : ''}
      </div>
      <div class="shopping-item-actions">
        <div class="qty-stepper shopping-item-stepper">
          <button class="qty-btn" title="Decrease quantity" aria-label="Decrease quantity" onclick="adjustItemQty(${item.id},-1)">−</button>
          <span class="shopping-item-qty">${escHtml(item.quantity)}</span>
          <button class="qty-btn" title="Increase quantity" aria-label="Increase quantity" onclick="adjustItemQty(${item.id},1)">+</button>
        </div>
        <button class="shopping-item-edit btn-ghost" title="Edit item" aria-label="Edit item" onclick="openShoppingItemModal(${item.id})">${svgIcon('pencil')}</button>
        <button class="shopping-item-del btn-ghost" title="Delete item" aria-label="Delete item" onclick="confirmDelete(this, () => deleteShoppingItem(${item.id}))">${svgIcon('trash')}</button>
      </div>
    </div>`;
}

function openShoppingItemModal(id) {
  const item = state.shoppingItems.find(i => i.id === id);
  if (!item) return;
  const categories = state.shoppingCategories;
  const missingCategory = item.category && !categories.some(c => c.name === item.category);
  const body = `
    <div class="form-group">
      <label class="form-label" for="edit-item-name">Item name</label>
      <input class="form-input" id="edit-item-name" value="${escHtml(item.name)}">
    </div>
    <div class="form-group">
      <label class="form-label" for="edit-item-qty">Quantity</label>
      <input class="form-input" id="edit-item-qty" value="${escHtml(item.quantity)}">
    </div>
    <div class="form-group">
      <label class="form-label" for="edit-item-cat">Category</label>
      <select class="form-select" id="edit-item-cat">
        <option value="">No category</option>
        ${missingCategory ? `<option value="${escHtml(item.category)}" selected>${escHtml(item.category)}</option>` : ''}
        ${categories.map(c => `<option value="${escHtml(c.name)}"${c.name === item.category ? ' selected' : ''}>${escHtml(c.name)}</option>`).join('')}
      </select>
    </div>`;
  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('edit-item-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveShoppingItem(${id})">Save</button>`;
  createModal('edit-item-modal', 'Edit Item', body, footer);
}

async function saveShoppingItem(id) {
  const item = state.shoppingItems.find(i => i.id === id);
  if (!item) {
    toast('Item no longer exists', 'error');
    return;
  }
  const name = document.getElementById('edit-item-name').value.trim();
  if (!name) {
    toast('Item name is required', 'error');
    return;
  }
  const quantity = document.getElementById('edit-item-qty').value.trim() || '1';
  const category = document.getElementById('edit-item-cat').value;
  try {
    await api.put(`/api/shopping/items/${id}`, { ...item, name, quantity, category });
    Object.assign(item, { name, quantity, category });
    closeModal('edit-item-modal');
    renderShoppingItems();
  } catch (e) {
    toast('Failed to update item', 'error');
  }
}

function selectShoppingList(id) {
  loadShoppingItems(id);
}

function deselectShoppingList() {
  state.currentList = null;
  state.shoppingItems = [];
  state.shoppingCategories = [];
  renderShoppingPage();
}

function stepQty(delta) {
  const el = document.getElementById('new-item-qty');
  if (!el) return;
  const num = parseFloat(el.value) || 1;
  el.value = Math.max(1, num + delta);
}

async function addShoppingItem() {
  const nameEl = document.getElementById('new-item-input');
  const qtyEl = document.getElementById('new-item-qty');
  const catEl = document.getElementById('new-item-cat');
  const name = nameEl?.value.trim();
  if (!name || !state.currentList) return;

  try {
    await api.post(`/api/shopping/lists/${state.currentList.id}/items`, {
      name,
      quantity: qtyEl?.value || '1',
      category: catEl?.value || '',
    });
    nameEl.value = '';
    if (qtyEl) qtyEl.value = '1';
    await loadShoppingItems(state.currentList.id);
  } catch (e) {
    toast('Failed to add item', 'error');
  }
}

async function quickAddToCategory(catName) {
  const nameEl = document.getElementById('new-item-input');
  const name = nameEl?.value.trim();
  if (!name) {
    toast('Enter an item name first', 'warning');
    nameEl?.focus();
    return;
  }
  try {
    await api.post(`/api/shopping/lists/${state.currentList.id}/items`, {
      name,
      quantity: document.getElementById('new-item-qty')?.value || '1',
      category: catName,
    });
    nameEl.value = '';
    await loadShoppingItems(state.currentList.id);
  } catch (e) {
    toast('Failed to add item', 'error');
  }
}

async function toggleShoppingItem(id, checked) {
  const item = state.shoppingItems.find(i => i.id === id);
  if (!item) return;
  try {
    await api.put(`/api/shopping/items/${id}`, { ...item, checked });
    item.checked = checked;
    if (state.shopMode) {
      renderShopMode();
    } else {
      renderShoppingItems();
    }
  } catch (e) {
    toast('Failed to update item', 'error');
  }
}

async function deleteShoppingItem(id) {
  try {
    await api.del(`/api/shopping/items/${id}`);
    state.shoppingItems = state.shoppingItems.filter(i => i.id !== id);
    renderShoppingItems();
  } catch (e) {
    toast('Failed to delete item', 'error');
  }
}

async function adjustItemQty(id, delta) {
  const item = state.shoppingItems.find(i => i.id === id);
  if (!item) return;
  const match = String(item.quantity).match(/^(\d+)(.*)$/);
  let num = match ? parseInt(match[1], 10) : 1;
  const suffix = match ? match[2] : '';
  num = Math.max(1, num + delta);
  const newQty = `${num}${suffix}`;
  try {
    await api.put(`/api/shopping/items/${id}`, { ...item, quantity: newQty });
    item.quantity = newQty;
    if (state.shopMode) {
      renderShopMode();
    } else {
      renderShoppingItems();
    }
  } catch (e) {
    toast('Failed to update quantity', 'error');
  }
}

async function clearChecked() {
  if (!state.currentList) return;
  try {
    await api.post(`/api/shopping/lists/${state.currentList.id}/clear-checked`);
    await loadShoppingItems(state.currentList.id);
  } catch (e) {
    toast('Failed to clear items', 'error');
  }
}

// ===== SHOP MODE =====

async function enterShopMode() {
  if (!state.currentList) return;
  state.shopMode = true;
  document.body.classList.add('shop-mode');
  await loadShoppingItems(state.currentList.id);
}

function exitShopMode() {
  state.shopMode = false;
  document.body.classList.remove('shop-mode');
  releaseWakeLock();
  renderShoppingItems();
}

function renderShopMode() {
  const container = document.getElementById('shopping-container');
  if (!container) return;

  const unchecked = state.shoppingItems.filter(i => !i.checked);
  const wakeLockActive = !!state.wakeLock;

  let html = `
    <div class="shop-mode-bar">
      <div style="font-size:1rem;font-weight:700">🛒 ${escHtml(state.currentList?.name||'Shopping')}</div>
      <div style="display:flex;gap:10px;align-items:center">
        <button class="btn btn-sm" onclick="toggleWakeLock()" title="Keep screen awake">
          ${wakeLockActive ? '🔆 Awake ON' : '💤 Keep Awake'}
        </button>
        <button class="btn btn-sm" onclick="exitShopMode()">✕ Exit</button>
      </div>
    </div>
    <div style="padding:0">`;

  if (!unchecked.length) {
    html += `<div class="empty-state" style="padding:60px 20px">
      <div style="font-size:3rem">🎉</div>
      <p style="font-size:1.1rem;font-weight:700;color:var(--text)">All done!</p>
      <p>Everything has been checked off.</p>
      <button class="btn btn-primary" style="margin-top:16px" onclick="exitShopMode()">Exit Shop Mode</button>
    </div>`;
  } else {
    // Group by category
    const catGroups = {};
    unchecked.forEach(item => {
      const cat = item.category || '';
      if (!catGroups[cat]) catGroups[cat] = [];
      catGroups[cat].push(item);
    });

    // No category first
    (catGroups[''] || []).forEach(item => {
      html += renderShopModeItem(item);
    });
    Object.entries(catGroups).forEach(([cat, items]) => {
      if (!cat) return;
      const catObj = state.shoppingCategories.find(c => c.name === cat);
      html += `<div style="padding:10px 20px;background:${catObj?.color||'#6366f1'}18;border-bottom:1px solid var(--border);border-top:1px solid var(--border)">
        <span style="font-size:.82rem;font-weight:800;color:${catObj?.color||'var(--accent)'};text-transform:uppercase;letter-spacing:.06em">${escHtml(cat)}</span>
      </div>`;
      items.forEach(item => { html += renderShopModeItem(item); });
    });
  }

  html += '</div>';
  container.innerHTML = html;
}

function renderShopModeItem(item) {
  return `
    <div class="shop-mode-item" onclick="toggleShoppingItem(${item.id}, true)">
      <div class="shop-mode-check">
        ${svgIcon('check')}
      </div>
      <span style="flex:1">${escHtml(item.name)}${renderItemCreator(item)}</span>
      ${item.quantity && item.quantity !== '1' ? `<span style="color:var(--text3);font-size:.9rem">${escHtml(item.quantity)}</span>` : ''}
    </div>`;
}

async function toggleWakeLock() {
  if (state.wakeLock) {
    releaseWakeLock();
  } else {
    await requestWakeLock();
  }
  renderShopMode();
}

async function requestWakeLock() {
  try {
    if ('wakeLock' in navigator) {
      state.wakeLock = await navigator.wakeLock.request('screen');
      state.wakeLock.addEventListener('release', () => { state.wakeLock = null; });
      toast('Screen will stay awake', 'success');
    } else {
      toast('Wake lock not supported on this device', 'warning');
    }
  } catch (e) {
    toast('Could not keep screen awake', 'warning');
  }
}

function releaseWakeLock() {
  if (state.wakeLock) {
    state.wakeLock.release();
    state.wakeLock = null;
  }
}
