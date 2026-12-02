// ===== USER MANAGEMENT (ADMIN) =====

async function loadAdminUsers() {
  const el = document.getElementById('admin-page-users');
  el.textContent = 'Loading users…';
  try {
    const users = await api.get('/api/users');
    el.innerHTML = `
      <div class="section-header">
        <span class="section-title">User Management</span>
        <button class="btn btn-primary btn-sm" data-user-action="add">${svgIcon('plus')} Add User</button>
      </div>
      <p>Each user signs in with their own four-digit access PIN.</p>
      ${users.length ? `
        <div class="card"><div class="table-wrap"><table>
          <thead><tr><th>Name</th><th>Actions</th></tr></thead>
          <tbody>${users.map(user => `
            <tr>
              <td>${escHtml(user.name)}</td>
              <td style="white-space:nowrap">
                <button class="btn btn-ghost btn-icon" data-user-action="edit" data-user-id="${user.id}" title="Edit user" aria-label="Edit user">${svgIcon('pencil')}</button>
                <button class="btn btn-ghost btn-icon" data-user-action="delete" data-user-id="${user.id}" title="Delete user" aria-label="Delete user">${svgIcon('trash')}</button>
              </td>
            </tr>`).join('')}</tbody>
        </table></div></div>` : '<div class="empty-state"><p>No users yet.</p></div>'}`;
    el.onclick = event => {
      const button = event.target.closest('[data-user-action]');
      if (!button) return;
      const action = button.dataset.userAction;
      if (action === 'add') {
        openUserEditor();
      } else {
        const user = users.find(user => user.id === Number(button.dataset.userId));
        if (action === 'edit') openUserEditor(user);
        if (action === 'delete') removeAdminUser(user, button);
      }
    };
  } catch (e) {
    el.textContent = `Could not load users: ${e.message}`;
  }
}

function openUserEditor(user) {
  createModal('user-modal', user ? 'Edit User' : 'Add User', `
    <form id="user-editor">
      <div class="form-group">
        <label class="form-label" for="user-name">Name</label>
        <input class="form-input" id="user-name" name="name" value="${escHtml(user?.name ?? '')}" required>
      </div>
      <div class="form-group">
        <label class="form-label" for="user-pin">${user ? 'New access PIN (leave blank to keep current PIN)' : 'Access PIN'}</label>
        <input class="form-input" id="user-pin" name="pin" type="password" inputmode="numeric"
          autocomplete="new-password" pattern="[0-9]{4}" maxlength="4" ${user ? '' : 'required'}>
      </div>
      <p class="pin-error" role="alert"></p>
    </form>`, `
    <button class="btn btn-secondary" onclick="closeModal('user-modal')">Cancel</button>
    <button class="btn btn-primary" type="submit" form="user-editor">Save</button>`);

  const form = document.getElementById('user-editor');
  const saveButton = document.querySelector('[form="user-editor"]');
  form.addEventListener('submit', async event => {
    event.preventDefault();
    const error = form.querySelector('[role="alert"]');
    const data = new FormData(form);
    const name = data.get('name').trim();
    const pin = data.get('pin');
    if (!name) {
      error.textContent = 'Name is required';
      return;
    }

    error.textContent = '';
    saveButton.disabled = true;
    try {
      if (user) {
        await api.put(`/api/admin/users/${user.id}`, pin ? { name, pin } : { name });
      } else {
        await api.post('/api/admin/users', { name, pin });
      }
      closeModal('user-modal');
      toast(user ? 'User updated' : 'User added', 'success');
      await loadAdminUsers();
    } catch (e) {
      error.textContent = `Could not save user: ${e.message}`;
    } finally {
      saveButton.disabled = false;
    }
  });
}

async function removeAdminUser(user, button) {
  if (!confirm(`Delete "${user.name}"? This cannot be undone.`)) return;
  button.disabled = true;
  try {
    await api.del(`/api/admin/users/${user.id}`);
    toast('User deleted', 'success');
    await loadAdminUsers();
  } catch (e) {
    toast(`Could not delete user: ${escHtml(e.message)}`, 'error');
    button.disabled = false;
  }
}
