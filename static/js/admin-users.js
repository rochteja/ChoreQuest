// ===== USER MANAGEMENT (ADMIN) =====

async function loadAdminUsers() {
  try {
    const users = await api.get('/api/users');
    state.users = users || [];
    renderAdminUsers();
  } catch (e) {
    toast('Failed to load users', 'error');
    console.error(e);
  }
}

function renderAdminUsers() {
  const el = document.getElementById('admin-page-users');
  if (!el) return;

  let html = `
    <div class="section-header">
      <span class="section-title">User Management</span>
      <button class="btn btn-primary btn-sm" onclick="openCreateUserModal()">
        ${svgIcon('plus')} Add User
      </button>
    </div>
    <div style="font-size:.85rem;color:var(--text2);margin-bottom:16px;line-height:1.4">
      <strong>Users</strong> can log in with their own PIN and are identified for push notifications and task assignments.
      Only the <strong>Admin PIN (1234)</strong> allows administrative access to this management page.
    </div>`;

  if (!state.users.length) {
    html += `<div class="empty-state">${svgIcon('users')}<p>No users yet. Create one to get started.</p></div>`;
  } else {
    html += `<div class="card"><div class="table-wrap"><table>
      <thead><tr><th>Name</th><th>PIN</th><th>Created</th><th>Actions</th></tr></thead>
      <tbody>`;
    
    state.users.forEach(user => {
      const created = user.created_at ? new Date(user.created_at).toLocaleDateString() : '—';
      html += `<tr>
        <td><div style="display:flex;align-items:center;gap:10px">
          <div style="width:32px;height:32px;border-radius:50%;background:${user.color}22;display:flex;align-items:center;justify-content:center;font-size:1.1rem">${user.icon || '👤'}</div>
          <span style="font-weight:600">${escHtml(user.name)}</span>
        </div></td>
        <td><code style="background:var(--bg2);padding:2px 6px;border-radius:4px;font-size:.85rem">${user.pin}</code></td>
        <td style="font-size:.85rem;color:var(--text2)">${created}</td>
        <td style="white-space:nowrap">
          <button class="btn btn-ghost btn-icon" onclick="openEditUserModal(${user.id})" title="Edit">${svgIcon('pencil')}</button>
          <button class="btn btn-ghost btn-icon" onclick="deleteUser(${user.id},'${escHtml(user.name)}')" title="Delete">${svgIcon('trash-2')}</button>
        </td>
      </tr>`;
    });
    
    html += '</tbody></table></div></div>';
  }

  el.innerHTML = html;
}

function openCreateUserModal() {
  const name = prompt('Enter user name:');
  if (!name) return;

  const pin = prompt('Enter 4-digit PIN:');
  if (!pin || pin.length !== 4 || !/^\d+$/.test(pin)) {
    toast('PIN must be 4 digits', 'error');
    return;
  }

  createUser(name, pin);
}

function openEditUserModal(userId) {
  const user = state.users.find(u => u.id === userId);
  if (!user) return;

  const newName = prompt('Edit user name:', user.name);
  if (!newName) return;

  const newPin = prompt('Edit 4-digit PIN:', user.pin);
  if (!newPin || newPin.length !== 4 || !/^\d+$/.test(newPin)) {
    toast('PIN must be 4 digits', 'error');
    return;
  }

  updateUser(userId, newName, newPin);
}

async function createUser(name, pin) {
  if (!name.trim() || !pin) {
    toast('Name and PIN are required', 'error');
    return;
  }

  try {
    const result = await api.post('/api/admin/users', {
      name: name.trim(),
      pin: pin,
      icon: '👤',
      color: '#' + Math.floor(Math.random()*16777215).toString(16)
    });
    
    if (result) {
      toast(`User "${name}" created successfully`, 'success');
      loadAdminUsers();
    }
  } catch (e) {
    toast('Failed to create user', 'error');
    console.error(e);
  }
}

async function updateUser(userId, name, pin) {
  if (!name.trim() || !pin) {
    toast('Name and PIN are required', 'error');
    return;
  }

  try {
    const result = await api.put(`/api/admin/users/${userId}`, {
      name: name.trim(),
      pin: pin
    });
    
    if (result) {
      toast(`User updated successfully`, 'success');
      loadAdminUsers();
    }
  } catch (e) {
    toast('Failed to update user', 'error');
    console.error(e);
  }
}

async function deleteUser(userId, userName) {
  if (!confirm(`Delete user "${userName}"? This cannot be undone.`)) return;

  try {
    await api.delete(`/api/admin/users/${userId}`);
    toast(`User "${userName}" deleted`, 'success');
    loadAdminUsers();
  } catch (e) {
    toast('Failed to delete user', 'error');
    console.error(e);
  }
}
