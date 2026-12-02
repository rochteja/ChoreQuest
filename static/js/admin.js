// ===== ADMIN DASHBOARD =====

// ===== ADMIN DASHBOARD =====

const TAB_DEFS = [
  { id: 'chores', label: 'Chores' },
  { id: 'rewards', label: 'Rewards' },
  { id: 'shopping', label: 'Shopping' },
  { id: 'todo', label: 'To-Do' },
  { id: 'chance', label: 'Chance' },
  { id: 'notes', label: 'Notes' },
  { id: 'calendar', label: 'Calendar' },
];

async function loadAdminDashboard() {
  try {
    const data = await api.get('/api/admin/dashboard');
    renderAdminDashboard(data);
  } catch (e) {
    toast('Failed to load dashboard', 'error');
  }
}

function renderAdminDashboard(data) {
  const el = document.getElementById('admin-page-dashboard');
  if (!el) return;

  const kids = data.kids || [];
  const pendingClaims = data.pending_claims || 0;

  let html = `
    <div class="section-header"><span class="section-title">Dashboard</span></div>
    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon" style="background:#eef2ff;color:#6366f1">${svgIcon('users')}</div>
        <div class="stat-value">${kids.length}</div>
        <div class="stat-label">Kids</div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background:#d1fae5;color:#10b981">${svgIcon('clipboard')}</div>
        <div class="stat-value">${data.active_chores || 0}</div>
        <div class="stat-label">Active Chores</div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background:#fef3c7;color:#f59e0b">${svgIcon('gift')}</div>
        <div class="stat-value">${data.total_rewards || 0}</div>
        <div class="stat-label">Rewards</div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background:${pendingClaims>0?'#fee2e2':'#f1f5f9'};color:${pendingClaims>0?'#ef4444':'#94a3b8'}">${svgIcon('award')}</div>
        <div class="stat-value" style="color:${pendingClaims>0?'#ef4444':'inherit'}">${pendingClaims}</div>
        <div class="stat-label">Pending Claims</div>
      </div>
    </div>`;

  if (kids.length) {
    html += `<div class="section-header" style="margin-top:8px"><span class="section-title">Kids Overview</span></div>
      <div class="card"><div class="table-wrap"><table>
        <thead><tr><th>Kid</th><th>Points</th><th>Today</th><th>Pending</th><th>Actions</th></tr></thead>
        <tbody>`;
    kids.forEach(k => {
      html += `<tr>
        <td><div style="display:flex;align-items:center;gap:10px">
          <div style="width:32px;height:32px;border-radius:50%;background:${k.color}22;display:flex;align-items:center;justify-content:center;font-size:1.1rem">${k.icon}</div>
          <span style="font-weight:600">${escHtml(k.name)}</span>
        </div></td>
        <td><span class="points-pill">${svgIcon('star')} ${k.points}</span></td>
        <td><span style="color:var(--text2)">${k.today_completions} chores</span></td>
        <td>${k.pending_claims>0?`<span class="badge badge-pending">${k.pending_claims} pending</span>`:'—'}</td>
        <td>
          <button class="btn btn-secondary btn-sm" onclick="openPointsModal(${k.id},'${escHtml(k.name)}',${k.points})">Adjust Points</button>
        </td>
      </tr>`;
    });
    html += '</tbody></table></div></div>';
  }

  if (pendingClaims > 0) {
    html += `<div class="section-header" style="margin-top:20px"><span class="section-title">⚠️ Pending Approvals</span>
      <button class="btn btn-primary btn-sm" onclick="showAdminPage('claims')">Review All</button>
    </div>`;
  }

  el.innerHTML = html;
}

// ===== KIDS =====

async function loadAdminKids() {
  try {
    const kids = await api.get('/api/kids');
    state.kids = kids || [];
    renderAdminKids();
  } catch (e) {
    toast('Failed to load kids', 'error');
  }
}

function renderAdminKids() {
  const el = document.getElementById('admin-page-kids');
  if (!el) return;

  let html = `<div class="section-header">
    <span class="section-title">Kids</span>
    <button class="btn btn-primary btn-sm" onclick="openKidModal()">${svgIcon('plus')} Add Kid</button>
  </div>`;

  if (!state.kids.length) {
    html += `<div class="empty-state">${svgIcon('users')}<p>No kids yet. Add one!</p></div>`;
  } else {
    html += '<div class="kids-grid">';
    state.kids.forEach(k => {
      html += `
        <div class="card">
          <div class="card-header" style="background:${k.color}18">
            <div style="width:44px;height:44px;border-radius:50%;background:${k.color}28;display:flex;align-items:center;justify-content:center;font-size:1.4rem">${k.icon}</div>
            <div>
              <div class="card-title">${escHtml(k.name)}</div>
              <div class="card-subtitle">${k.points} points</div>
            </div>
            <div style="margin-left:auto;display:flex;gap:6px">
              <button class="btn btn-ghost btn-icon" onclick="openKidModal(${k.id})" title="Edit">${svgIcon('pencil')}</button>
              <button class="btn btn-ghost btn-icon" style="color:var(--danger)" title="Delete kid" aria-label="Delete kid" onclick="confirmDelete(this, () => deleteKid(${k.id}), 'Click again to delete this kid and all their data.')">${svgIcon('trash')}</button>
            </div>
          </div>
          <div class="card-body">
            <div style="display:flex;gap:8px;flex-wrap:wrap">
              <button class="btn btn-secondary btn-sm" onclick="openPointsModal(${k.id},'${escHtml(k.name)}',${k.points})">± Points</button>
              <button class="btn btn-secondary btn-sm" onclick="openTransactionsModal(${k.id},'${escHtml(k.name)}')">History</button>
            </div>
          </div>
        </div>`;
    });
    html += '</div>';
  }
  el.innerHTML = html;
}

function openKidModal(kidId) {
  const kid = kidId ? state.kids.find(k => k.id === kidId) : null;
  const title = kid ? 'Edit Kid' : 'Add Kid';
  let selectedIcon = kid?.icon || '👦';
  let selectedColor = kid?.color || '#6366f1';

  const body = `
    <div class="form-group">
      <label class="form-label">Name</label>
      <input class="form-input" id="kid-name" value="${escHtml(kid?.name||'')}" placeholder="Kid's name">
    </div>
    <div class="form-group">
      <label class="form-label">Icon</label>
      <div id="kid-icon-picker"></div>
    </div>
    <div class="form-group">
      <label class="form-label">Color</label>
      <div id="kid-color-picker"></div>
    </div>`;

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('kid-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveKid(${kidId||'null'})">Save</button>`;

  createModal('kid-modal', title, body, footer);

  requestAnimationFrame(() => {
    renderIconPicker('kid-icon-picker', selectedIcon, icon => { selectedIcon = icon; });
    renderColorPicker('kid-color-picker', selectedColor, color => { selectedColor = color; });

    document.getElementById('save-kid-icon') && (window._kidIcon = () => selectedIcon);
    window._kidData = () => ({ icon: selectedIcon, color: selectedColor });
  });
}

async function saveKid(kidId) {
  const name = document.getElementById('kid-name')?.value.trim();
  if (!name) { toast('Name is required', 'error'); return; }
  const { icon, color } = window._kidData();
  try {
    if (kidId) {
      await api.put(`/api/admin/kids/${kidId}`, { name, icon, color });
      toast('Kid updated', 'success');
    } else {
      await api.post('/api/admin/kids', { name, icon, color });
      toast('Kid added', 'success');
    }
    closeModal('kid-modal');
    await loadAdminKids();
  } catch (e) {
    toast(e.message || 'Save failed', 'error');
  }
}

async function deleteKid(id) {
  try {
    await api.del(`/api/admin/kids/${id}`);
    toast('Kid deleted', 'success');
    await loadAdminKids();
  } catch (e) {
    toast('Delete failed', 'error');
  }
}

function openPointsModal(kidId, kidName, currentPoints) {
  const body = `
    <div style="text-align:center;margin-bottom:8px">
      <div style="font-size:1.4rem;font-weight:800;color:var(--accent)">${currentPoints} pts</div>
      <div style="font-size:.85rem;color:var(--text2)">current balance</div>
    </div>
    <div class="form-group">
      <label class="form-label">Adjustment (use negative to deduct)</label>
      <input class="form-input" id="pts-delta" type="number" placeholder="e.g. 10 or -5">
    </div>
    <div class="form-group">
      <label class="form-label">Reason</label>
      <input class="form-input" id="pts-reason" placeholder="Why?">
    </div>`;

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('pts-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="savePoints(${kidId})">Save</button>`;

  createModal('pts-modal', `Adjust Points — ${kidName}`, body, footer);
}

async function savePoints(kidId) {
  const delta = parseInt(document.getElementById('pts-delta')?.value);
  const reason = document.getElementById('pts-reason')?.value.trim();
  if (isNaN(delta) || delta === 0) { toast('Enter a non-zero value', 'error'); return; }
  if (!reason) { toast('Reason is required', 'error'); return; }
  try {
    const res = await api.post(`/api/admin/kids/${kidId}/points`, { delta, reason });
    toast(`Points adjusted! New balance: ${res.points}`, 'success');
    closeModal('pts-modal');
    if (state.currentAdminPage === 'kids') await loadAdminKids();
    if (state.currentAdminPage === 'dashboard') await loadAdminDashboard();
  } catch (e) {
    toast(e.message || 'Failed', 'error');
  }
}

async function openTransactionsModal(kidId, kidName) {
  let txns = [];
  try {
    txns = await api.get(`/api/admin/kids/${kidId}/transactions`);
  } catch (e) {}

  let rows = txns.map(t => `
    <tr>
      <td>${new Date(t.created_at).toLocaleDateString()}</td>
      <td style="color:${t.delta>=0?'var(--success)':'var(--danger)'};font-weight:700">${t.delta>=0?'+':''}${t.delta}</td>
      <td>${escHtml(t.reason)}</td>
      <td><span class="badge" style="background:var(--bg2);color:var(--text2)">${t.source}</span></td>
    </tr>`).join('');

  const body = `
    <div class="table-wrap">
      <table>
        <thead><tr><th>Date</th><th>Points</th><th>Reason</th><th>Source</th></tr></thead>
        <tbody>${rows || '<tr><td colspan="4" style="text-align:center;color:var(--text3)">No transactions</td></tr>'}</tbody>
      </table>
    </div>`;

  createModal('txn-modal', `${kidName} — Point History`, body, '');
}

// ===== ADMIN CHORES =====

async function loadAdminChores() {
  try {
    const [chores, kids] = await Promise.all([api.get('/api/chores'), api.get('/api/kids')]);
    state.chores = chores || [];
    state.kids = kids || [];
    renderAdminChores();
  } catch (e) {
    toast('Failed to load chores', 'error');
  }
}

function renderAdminChores() {
  const el = document.getElementById('admin-page-chores');
  if (!el) return;

  let html = `<div class="section-header">
    <span class="section-title">Chores</span>
    <button class="btn btn-primary btn-sm" onclick="openChoreModal()">${svgIcon('plus')} Add Chore</button>
  </div>`;

  if (!state.chores.length) {
    html += `<div class="empty-state">${svgIcon('clipboard')}<p>No chores yet.</p></div>`;
  } else {
    html += `<div class="card"><div class="table-wrap"><table>
      <thead><tr><th>Chore</th><th>Points</th><th>Recurrence</th><th>Assignment</th><th>Status</th><th>Actions</th></tr></thead>
      <tbody>`;
    state.chores.forEach(c => {
      const kidName = c.assigned_kid ? (state.kids.find(k => k.id === c.assigned_kid)?.name || '?') : null;
      const assignLabel = {
        single: kidName ? `👤 ${kidName}` : '👤 Single',
        all_individual: '👥 All (individual)',
        all_first: '🏆 All (first wins)',
      }[c.assignment] || c.assignment;
      const recurrenceLabel = { daily: '🔄 Daily', weekly: `📅 Weekly (${DAY_NAMES[c.reset_day]||'?'})`, onetime: '⚡ One-time' }[c.recurrence] || c.recurrence;

      html += `<tr>
        <td><div style="display:flex;align-items:center;gap:10px">
          <div style="width:32px;height:32px;border-radius:8px;background:${c.color}22;display:flex;align-items:center;justify-content:center;font-size:1.1rem">${c.icon}</div>
          <div>
            <div style="font-weight:600">${escHtml(c.name)}</div>
            ${c.description ? `<div style="font-size:.75rem;color:var(--text3)">${escHtml(c.description)}</div>` : ''}
          </div>
        </div></td>
        <td><span class="points-pill" style="font-size:.8rem">+${c.points}</span></td>
        <td style="font-size:.85rem">${recurrenceLabel}</td>
        <td style="font-size:.85rem">${assignLabel}</td>
        <td>${c.active ? '<span class="badge badge-approved">Active</span>' : '<span class="badge badge-denied">Inactive</span>'}</td>
        <td><div style="display:flex;gap:4px">
          <button class="btn btn-ghost btn-icon" onclick="openChoreModal(${c.id})" title="Edit">${svgIcon('pencil')}</button>
          ${!c.active && c.recurrence==='onetime' ? `<button class="btn btn-ghost btn-icon" style="color:var(--success)" onclick="resetChore(${c.id})" title="Reactivate">${svgIcon('refresh-cw')}</button>` : ''}
          <button class="btn btn-ghost btn-icon" style="color:var(--danger)" title="Delete chore" aria-label="Delete chore" onclick="confirmDelete(this, () => deleteChore(${c.id}))">${svgIcon('trash')}</button>
        </div></td>
      </tr>`;
    });
    html += '</tbody></table></div></div>';
  }
  el.innerHTML = html;
}

function openChoreModal(choreId) {
  const chore = choreId ? state.chores.find(c => c.id === choreId) : null;
  const title = chore ? 'Edit Chore' : 'Add Chore';
  let selectedIcon = chore?.icon || '✅';
  let selectedColor = chore?.color || '#10b981';

  const kidsOptions = state.kids.map(k => `<option value="${k.id}"${chore?.assigned_kid===k.id?' selected':''}>${escHtml(k.name)}</option>`).join('');

  const body = `
    <div class="form-group">
      <label class="form-label">Name</label>
      <input class="form-input" id="chore-name" value="${escHtml(chore?.name||'')}" placeholder="Chore name">
    </div>
    <div class="form-group">
      <label class="form-label">Description (optional)</label>
      <input class="form-input" id="chore-desc" value="${escHtml(chore?.description||'')}" placeholder="Details...">
    </div>
    <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
      <div class="form-group">
        <label class="form-label">Points</label>
        <input class="form-input" id="chore-points" type="number" value="${chore?.points||10}" min="1">
      </div>
      <div class="form-group">
        <label class="form-label">Recurrence</label>
        <select class="form-select" id="chore-recurrence" onchange="toggleChoreFields()">
          <option value="daily"${chore?.recurrence==='daily'?' selected':''}>Daily</option>
          <option value="weekly"${chore?.recurrence==='weekly'?' selected':''}>Weekly</option>
          <option value="onetime"${chore?.recurrence==='onetime'?' selected':''}>One-time</option>
        </select>
      </div>
    </div>
    <div class="form-group" id="chore-day-group" style="display:${chore?.recurrence==='weekly'?'flex':'none'};flex-direction:column;gap:6px">
      <label class="form-label">Due Day</label>
      <select class="form-select" id="chore-reset-day">
        ${DAY_NAMES.map((d,i) => `<option value="${i}"${chore?.reset_day===i?' selected':''}>${d}</option>`).join('')}
      </select>
      <div style="font-size:.75rem;color:var(--text3)">This chore will only appear on the kids' list on this day each week.</div>
    </div>
    <div class="form-group" id="chore-time-group" style="display:${chore?.recurrence==='onetime'?'none':'flex'};flex-direction:column;gap:6px">
      <label class="form-label">Reset Time</label>
      <input class="form-input" type="time" id="chore-reset-time" value="${chore?.reset_time||'00:00'}">
    </div>
    <div class="form-group">
      <label class="form-label">Assignment</label>
      <select class="form-select" id="chore-assignment" onchange="toggleChoreFields()">
        <option value="all_individual"${chore?.assignment==='all_individual'?' selected':''}>All kids (each complete individually)</option>
        <option value="all_first"${chore?.assignment==='all_first'?' selected':''}>All kids (first to complete wins)</option>
        <option value="single"${chore?.assignment==='single'?' selected':''}>Single kid</option>
      </select>
    </div>
    <div class="form-group" id="chore-kid-group" style="display:${chore?.assignment==='single'?'flex':'none'};flex-direction:column;gap:6px">
      <label class="form-label">Assign To</label>
      <select class="form-select" id="chore-kid">${kidsOptions}</select>
    </div>
    <div class="form-group">
      <label class="form-label">Icon</label>
      <div id="chore-icon-picker"></div>
    </div>
    <div class="form-group">
      <label class="form-label">Color</label>
      <div id="chore-color-picker"></div>
    </div>`;

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('chore-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveChore(${choreId||'null'})">Save</button>`;

  createModal('chore-modal', title, body, footer);
  requestAnimationFrame(() => {
    renderIconPicker('chore-icon-picker', selectedIcon, icon => { selectedIcon = icon; });
    renderColorPicker('chore-color-picker', selectedColor, color => { selectedColor = color; });
    window._choreData = () => ({ icon: selectedIcon, color: selectedColor });
  });
}

function toggleChoreFields() {
  const rec = document.getElementById('chore-recurrence')?.value;
  const assign = document.getElementById('chore-assignment')?.value;
  const dayGroup = document.getElementById('chore-day-group');
  const kidGroup = document.getElementById('chore-kid-group');
  const timeGroup = document.getElementById('chore-time-group');
  if (dayGroup) dayGroup.style.display = rec === 'weekly' ? 'flex' : 'none';
  if (kidGroup) kidGroup.style.display = assign === 'single' ? 'flex' : 'none';
  if (timeGroup) timeGroup.style.display = rec === 'onetime' ? 'none' : 'flex';
}

async function saveChore(choreId) {
  const name = document.getElementById('chore-name')?.value.trim();
  if (!name) { toast('Name required', 'error'); return; }
  const { icon, color } = window._choreData();
  const recurrence = document.getElementById('chore-recurrence')?.value;
  const assignment = document.getElementById('chore-assignment')?.value;
  const resetDay = recurrence === 'weekly' ? parseInt(document.getElementById('chore-reset-day')?.value) : null;
  const resetTime = recurrence !== 'onetime' ? (document.getElementById('chore-reset-time')?.value || '00:00') : '00:00';
  const assignedKid = assignment === 'single' ? parseInt(document.getElementById('chore-kid')?.value) : null;

  const payload = {
    name,
    description: document.getElementById('chore-desc')?.value.trim() || '',
    icon, color,
    points: parseInt(document.getElementById('chore-points')?.value) || 10,
    recurrence, assignment,
    reset_day: resetDay,
    reset_time: resetTime,
    assigned_kid: assignedKid,
  };

  try {
    if (choreId) {
      await api.put(`/api/admin/chores/${choreId}`, payload);
      toast('Chore updated', 'success');
    } else {
      await api.post('/api/admin/chores', payload);
      toast('Chore added', 'success');
    }
    closeModal('chore-modal');
    await loadAdminChores();
    if (state.currentAdminPage === 'recurring') await loadAdminRecurring();
  } catch (e) {
    toast(e.message || 'Save failed', 'error');
  }
}

async function resetChore(id) {
  try {
    await api.post(`/api/admin/chores/${id}/reset`);
    toast('Chore reactivated', 'success');
    await loadAdminChores();
  } catch (e) {
    toast('Failed to reset', 'error');
  }
}

async function deleteChore(id) {
  try {
    await api.del(`/api/admin/chores/${id}`);
    toast('Chore deleted', 'success');
    await loadAdminChores();
  } catch (e) {
    toast('Delete failed', 'error');
  }
}

// ===== ADMIN REWARDS =====

async function loadAdminRewards() {
  try {
    const rewards = await api.get('/api/rewards');
    state.rewards = rewards || [];
    renderAdminRewards();
  } catch (e) {
    toast('Failed to load rewards', 'error');
  }
}

function renderAdminRewards() {
  const el = document.getElementById('admin-page-rewards');
  if (!el) return;

  let html = `<div class="section-header">
    <span class="section-title">Rewards</span>
    <button class="btn btn-primary btn-sm" onclick="openRewardModal()">${svgIcon('plus')} Add Reward</button>
  </div>`;

  if (!state.rewards.length) {
    html += `<div class="empty-state">${svgIcon('gift')}<p>No rewards yet.</p></div>`;
  } else {
    html += '<div class="rewards-grid">';
    state.rewards.forEach(rw => {
      html += `
        <div class="reward-card" style="cursor:default">
          <div class="reward-icon" style="background:${rw.color}22">${rw.icon}</div>
          <div class="reward-name">${escHtml(rw.name)}</div>
          ${rw.description ? `<div class="reward-desc">${escHtml(rw.description)}</div>` : ''}
          <div class="reward-cost">⭐ ${rw.cost}</div>
          <span class="${rw.active?'badge badge-approved':'badge badge-denied'}">${rw.active?'Active':'Inactive'}</span>
          <div style="display:flex;gap:8px;width:100%">
            <button class="btn btn-secondary btn-sm" style="flex:1" onclick="openRewardModal(${rw.id})">${svgIcon('pencil')} Edit</button>
            <button class="btn btn-ghost btn-icon" style="color:var(--danger)" title="Delete reward" aria-label="Delete reward" onclick="confirmDelete(this, () => deleteReward(${rw.id}), 'Click again to delete this reward and its claims.')">${svgIcon('trash')}</button>
          </div>
        </div>`;
    });
    html += '</div>';
  }
  el.innerHTML = html;
}

function openRewardModal(rewardId) {
  const rw = rewardId ? state.rewards.find(r => r.id === rewardId) : null;
  let selectedIcon = rw?.icon || '🎁';
  let selectedColor = rw?.color || '#f59e0b';

  const body = `
    <div class="form-group">
      <label class="form-label">Name</label>
      <input class="form-input" id="reward-name" value="${escHtml(rw?.name||'')}" placeholder="Reward name">
    </div>
    <div class="form-group">
      <label class="form-label">Description</label>
      <input class="form-input" id="reward-desc" value="${escHtml(rw?.description||'')}" placeholder="Optional description">
    </div>
    <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
      <div class="form-group">
        <label class="form-label">Cost (points)</label>
        <input class="form-input" id="reward-cost" type="number" value="${rw?.cost||50}" min="1">
      </div>
      <div class="form-group">
        <label class="form-label">Status</label>
        <select class="form-select" id="reward-active">
          <option value="1"${rw?.active!==false?' selected':''}>Active</option>
          <option value="0"${rw?.active===false?' selected':''}>Inactive</option>
        </select>
      </div>
    </div>
    <div class="form-group">
      <label class="form-label">Icon</label>
      <div id="reward-icon-picker"></div>
    </div>
    <div class="form-group">
      <label class="form-label">Color</label>
      <div id="reward-color-picker"></div>
    </div>`;

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('reward-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveReward(${rewardId||'null'})">Save</button>`;

  createModal('reward-modal', rewardId ? 'Edit Reward' : 'Add Reward', body, footer);
  requestAnimationFrame(() => {
    renderIconPicker('reward-icon-picker', selectedIcon, icon => { selectedIcon = icon; });
    renderColorPicker('reward-color-picker', selectedColor, color => { selectedColor = color; });
    window._rewardData = () => ({ icon: selectedIcon, color: selectedColor });
  });
}

async function saveReward(rewardId) {
  const name = document.getElementById('reward-name')?.value.trim();
  if (!name) { toast('Name required', 'error'); return; }
  const { icon, color } = window._rewardData();
  const payload = {
    name,
    description: document.getElementById('reward-desc')?.value.trim() || '',
    icon, color,
    cost: parseInt(document.getElementById('reward-cost')?.value) || 50,
    active: document.getElementById('reward-active')?.value === '1',
  };
  try {
    if (rewardId) {
      await api.put(`/api/admin/rewards/${rewardId}`, payload);
      toast('Reward updated', 'success');
    } else {
      await api.post('/api/admin/rewards', payload);
      toast('Reward added', 'success');
    }
    closeModal('reward-modal');
    await loadAdminRewards();
  } catch (e) {
    toast(e.message || 'Save failed', 'error');
  }
}

async function deleteReward(id) {
  try {
    await api.del(`/api/admin/rewards/${id}`);
    toast('Reward deleted', 'success');
    await loadAdminRewards();
  } catch (e) {
    toast('Delete failed', 'error');
  }
}

// ===== CLAIMS =====

async function loadAdminClaims() {
  try {
    const claims = await api.get('/api/admin/claims');
    renderAdminClaims(claims || []);
  } catch (e) {
    toast('Failed to load claims', 'error');
  }
}

function renderAdminClaims(claims) {
  const el = document.getElementById('admin-page-claims');
  if (!el) return;

  const pending = claims.filter(c => c.status === 'pending');
  const reviewed = claims.filter(c => c.status !== 'pending');

  let html = `<div class="section-header"><span class="section-title">Reward Claims</span>
    <span class="badge badge-pending">${pending.length} pending</span>
  </div>`;

  if (!pending.length && !reviewed.length) {
    html += `<div class="empty-state">${svgIcon('award')}<p>No claims yet.</p></div>`;
  } else {
    if (pending.length) {
      html += `<div style="font-size:.85rem;font-weight:700;color:var(--text2);margin-bottom:10px">PENDING APPROVAL</div>
        <div style="display:flex;flex-direction:column;gap:10px;margin-bottom:24px">`;
      pending.forEach(c => {
        html += `
          <div class="card">
            <div class="card-body" style="display:flex;align-items:center;gap:12px;flex-wrap:wrap">
              <div style="width:40px;height:40px;border-radius:10px;background:${c.reward_color}22;display:flex;align-items:center;justify-content:center;font-size:1.3rem;flex-shrink:0">${c.reward_icon}</div>
              <div style="flex:1;min-width:0">
                <div style="font-weight:700">${escHtml(c.reward_name)}</div>
                <div style="font-size:.8rem;color:var(--text2)">${escHtml(c.kid_name)} · ⭐ ${c.reward_cost} pts · ${new Date(c.claimed_at).toLocaleDateString()}</div>
              </div>
              <div style="display:flex;gap:8px">
                <button class="btn btn-success btn-sm" onclick="reviewClaim(${c.id},'approve')">✓ Approve</button>
                <button class="btn btn-danger btn-sm" onclick="reviewClaim(${c.id},'deny')">✗ Deny</button>
              </div>
            </div>
          </div>`;
      });
      html += '</div>';
    }

    if (reviewed.length) {
      html += `<div style="font-size:.85rem;font-weight:700;color:var(--text2);margin-bottom:10px">HISTORY</div>
        <div class="card"><div class="table-wrap"><table>
          <thead><tr><th>Kid</th><th>Reward</th><th>Cost</th><th>Status</th><th>Date</th></tr></thead>
          <tbody>`;
      reviewed.slice(0, 30).forEach(c => {
        html += `<tr>
          <td>${escHtml(c.kid_name)}</td>
          <td>${c.reward_icon} ${escHtml(c.reward_name)}</td>
          <td>⭐ ${c.reward_cost}</td>
          <td><span class="badge badge-${c.status}">${c.status}</span></td>
          <td style="font-size:.8rem;color:var(--text2)">${new Date(c.claimed_at).toLocaleDateString()}</td>
        </tr>`;
      });
      html += '</tbody></table></div></div>';
    }
  }
  el.innerHTML = html;
}

async function reviewClaim(claimId, action) {
  let note = '';
  if (action === 'deny') {
    note = prompt('Reason for denial (optional):') || '';
  }
  try {
    await api.post(`/api/admin/claims/${claimId}/review`, { action, note });
    toast(action === 'approve' ? 'Claim approved!' : 'Claim denied, points refunded', action === 'approve' ? 'success' : 'warning');
    await loadAdminClaims();
  } catch (e) {
    toast(e.message || 'Review failed', 'error');
  }
}

// ===== SETTINGS =====

async function loadAdminSettings() {
  const el = document.getElementById('admin-page-settings');
  if (!el) return;
  try {
    const settings = await api.get('/api/settings');
    const hiddenTabs = (settings.hidden_tabs || '').split(',').map(s => s.trim()).filter(Boolean);
    const defaultTheme = resolveTheme(settings.theme || 'light').id;
    el.innerHTML = `
      <div class="section-header"><span class="section-title">App Settings</span></div>
      <div class="card">
        <div class="card-body" style="display:flex;flex-direction:column;gap:16px;max-width:480px">
          <div class="form-group">
            <label class="form-label">App Name</label>
            <input class="form-input" id="setting-app-name" value="${escHtml(settings.app_name||'ChoreQuest')}">
          </div>
          <div class="form-group">
            <label class="form-label">Admin PIN</label>
            <input class="form-input" id="setting-pin" type="password" placeholder="New PIN (leave blank to keep current)">
          </div>
          <div class="form-group">
            <label class="form-label">Site Access PIN</label>
            <input class="form-input" id="setting-site-pin" type="password" placeholder="New PIN (leave blank to keep current)">
          </div>
          <div class="form-group">
            <label class="form-label" for="setting-theme">Default theme for new devices</label>
            <select class="form-select" id="setting-theme">
              ${THEME_OPTIONS.map(option => `<option value="${option.id}"${option.id === defaultTheme ? ' selected' : ''}>${option.label}</option>`).join('')}
            </select>
            <div style="font-size:.75rem;color:var(--text3)">Devices with a saved theme keep their own choice. Use the theme button in the header to change this device.</div>
          </div>
          <div class="divider"></div>
          <div class="form-group">
            <label class="form-label">Family Notification Message</label>
            <textarea class="form-input" id="setting-family-message" rows="3" placeholder="e.g. Grandma visits Saturday — no chores that day!">${escHtml(settings.family_message||'')}</textarea>
          </div>
          <div class="form-group">
            <label class="form-label">Show Until</label>
            <input class="form-input" id="setting-family-message-end" type="date" value="${settings.family_message_end_date||''}">
            <div style="font-size:.75rem;color:var(--text3)">Pops up as a toast each time the app is opened, until this date. Leave blank to show indefinitely, or clear the message above to turn it off.</div>
          </div>
          <div class="divider"></div>
          <div class="form-group">
            <label class="form-label">Visible Tabs</label>
            <div style="display:flex;flex-direction:column;gap:10px">
              ${TAB_DEFS.map(t => `
                <label style="display:flex;align-items:center;gap:10px;cursor:pointer">
                  <input type="checkbox" class="setting-tab-toggle" data-tab="${t.id}" ${hiddenTabs.includes(t.id)?'':'checked'} style="width:18px;height:18px">
                  <span>${t.label}</span>
                </label>`).join('')}
            </div>
            <div style="font-size:.75rem;color:var(--text3)">Unchecked tabs are hidden from the bottom navigation. At least one must stay visible.</div>
          </div>
          <div class="form-group">
            <label class="form-label">Landing Page</label>
            <select class="form-select" id="setting-landing-page">
              ${TAB_DEFS.map(t => `<option value="${t.id}"${(settings.landing_page||'chores')===t.id?' selected':''}>${t.label}</option>`).join('')}
            </select>
            <div style="font-size:.75rem;color:var(--text3)">Which tab opens first when the app loads. If it's hidden, the app falls back to the first visible tab.</div>
          </div>
          <button class="btn btn-primary" onclick="saveSettings()">Save Settings</button>
        </div>
      </div>`;
  } catch (e) {
    toast('Failed to load settings', 'error');
  }
}

async function saveSettings() {
  const appName = document.getElementById('setting-app-name')?.value.trim();
  const pin = document.getElementById('setting-pin')?.value.trim();
  const sitePin = document.getElementById('setting-site-pin')?.value.trim();
  const theme = document.getElementById('setting-theme')?.value;
  const familyMessage = document.getElementById('setting-family-message')?.value.trim();
  const familyMessageEnd = document.getElementById('setting-family-message-end')?.value || '';
  const payload = {};
  if (appName) payload.app_name = appName;
  payload.family_message = familyMessage || '';
  payload.family_message_end_date = familyMessageEnd;
  const tabCheckboxes = document.querySelectorAll('.setting-tab-toggle');
  if (tabCheckboxes.length) {
    const hiddenNow = Array.from(tabCheckboxes).filter(cb => !cb.checked).map(cb => cb.dataset.tab);
    if (hiddenNow.length === tabCheckboxes.length) {
      toast('At least one tab must stay visible', 'error');
      return;
    }
    payload.hidden_tabs = hiddenNow.join(',');
  }
  const landingPage = document.getElementById('setting-landing-page')?.value;
  if (landingPage) payload.landing_page = landingPage;
  if (pin) {
    if (pin.length < 4) { toast('PIN must be at least 4 digits', 'error'); return; }
    payload.admin_pin = pin;
  }
  if (sitePin) {
    if (sitePin.length < 4) { toast('Site PIN must be at least 4 digits', 'error'); return; }
    payload.site_pin = sitePin;
  }
  if (theme) payload.theme = theme;
  try {
    await api.post('/api/admin/settings', payload);
    if (payload.hidden_tabs !== undefined) {
      const hiddenTabs = applyTabVisibility(payload.hidden_tabs);
      if (hiddenTabs.includes(state.currentPage)) {
        state.currentPage = TAB_DEFS.find(t => !hiddenTabs.includes(t.id)).id;
      }
    }
    if (appName) {
      state.appName = appName;
      document.querySelector('.header-logo').textContent = appName;
      document.title = appName;
    }
    toast('Settings saved', 'success');
    if (pin) document.getElementById('setting-pin').value = '';
    if (sitePin) document.getElementById('setting-site-pin').value = '';
  } catch (e) {
    toast('Save failed', 'error');
  }
}

// ===== RECURRING TASKS (ADMIN) =====

async function loadAdminRecurring() {
  try {
    const [chores, todos] = await Promise.all([
      api.get('/api/chores'),
      api.get('/api/todos'),
    ]);
    state.chores = chores || [];
    state.todos = todos || [];
    renderAdminRecurring();
  } catch (e) {
    toast('Failed to load recurring tasks', 'error');
  }
}

function renderAdminRecurring() {
  const el = document.getElementById('admin-page-recurring');
  if (!el) return;

  const recurringChores = state.chores.filter(c => c.recurrence !== 'onetime');
  const recurringTodos = state.todos.filter(t => t.recurrence && t.recurrence !== 'none');

  let html = `<div class="section-header"><span class="section-title">Recurring Tasks</span></div>
    <div style="font-size:.85rem;color:var(--text2);margin-bottom:16px">
      Weekly items only appear on their due day. Manage what repeats and when here.
    </div>`;

  html += `<div class="section-header" style="margin-top:8px"><span class="section-title" style="font-size:1rem">Chores</span></div>`;
  if (!recurringChores.length) {
    html += `<div class="empty-state">${svgIcon('refresh-cw')}<p>No recurring chores.</p></div>`;
  } else {
    html += `<div class="card" style="margin-bottom:24px"><div class="table-wrap"><table>
      <thead><tr><th>Chore</th><th>Repeats</th><th>Due</th><th>Actions</th></tr></thead>
      <tbody>`;
    recurringChores.forEach(c => {
      const due = c.recurrence === 'weekly' ? `${DAY_NAMES[c.reset_day]||'?'} @ ${c.reset_time}` : `Daily @ ${c.reset_time}`;
      html += `<tr>
        <td><div style="display:flex;align-items:center;gap:10px">
          <div style="width:28px;height:28px;border-radius:8px;background:${c.color}22;display:flex;align-items:center;justify-content:center;font-size:1rem">${c.icon}</div>
          <span style="font-weight:600">${escHtml(c.name)}</span>
        </div></td>
        <td style="font-size:.85rem">${c.recurrence === 'weekly' ? '📅 Weekly' : '🔄 Daily'}</td>
        <td style="font-size:.85rem">${due}</td>
        <td><button class="btn btn-ghost btn-icon" onclick="openChoreModal(${c.id})" title="Edit">${svgIcon('pencil')}</button></td>
      </tr>`;
    });
    html += '</tbody></table></div></div>';
  }

  html += `<div class="section-header"><span class="section-title" style="font-size:1rem">To-Dos</span></div>`;
  if (!recurringTodos.length) {
    html += `<div class="empty-state">${svgIcon('refresh-cw')}<p>No recurring to-dos.</p></div>`;
  } else {
    html += `<div class="card"><div class="table-wrap"><table>
      <thead><tr><th>Item</th><th>Repeats</th><th>Due</th><th>Actions</th></tr></thead>
      <tbody>`;
    recurringTodos.forEach(t => {
      const due = t.recurrence === 'weekly' ? `${DAY_NAMES[t.recur_day]||'?'}` : 'Daily';
      html += `<tr>
        <td style="font-weight:600">${escHtml(t.text)}</td>
        <td style="font-size:.85rem">${t.recurrence === 'weekly' ? '📅 Weekly' : '🔄 Daily'}</td>
        <td style="font-size:.85rem">${due}</td>
        <td><button class="btn btn-ghost btn-icon" onclick="openTodoDueModal(${t.id})" title="Edit">${svgIcon('pencil')}</button></td>
      </tr>`;
    });
    html += '</tbody></table></div></div>';
  }

  el.innerHTML = html;
}

// ===== DATABASE (ADMIN) =====

function loadAdminDatabase() {
  const el = document.getElementById('admin-page-database');
  if (!el) return;
  try {
    el.innerHTML = `
      <div class="section-header"><span class="section-title">Backup & Restore</span></div>
      <div class="card" style="margin-bottom:24px">
        <div class="card-body" style="display:flex;flex-direction:column;gap:12px">
          <div style="font-size:.8rem;color:var(--text2)">
            Download a full SQL backup of every table (kids, chores, rewards, shopping, to-dos, settings).
            To restore on this or a new server, open the fresh app once so it creates empty tables,
            then paste the backup file's contents into the query box below and run it.
          </div>
          <button class="btn btn-primary" style="align-self:flex-start" onclick="downloadBackup()">
            ${svgIcon('refresh-cw')} Download Backup
          </button>
        </div>
      </div>
      <div class="section-header"><span class="section-title">Database Query</span></div>
      <div class="card">
        <div class="card-body" style="display:flex;flex-direction:column;gap:12px">
          <div style="font-size:.8rem;color:var(--text2)">
            Run raw SQL against the ChoreQuest database. SELECT/PRAGMA statements return results below.
            Any other statement (UPDATE, DELETE, INSERT, ALTER, etc.) will modify data directly and cannot be undone.
          </div>
          <textarea class="form-input" id="db-query-input" rows="5" style="font-family:monospace;resize:vertical" placeholder="SELECT * FROM kids;"></textarea>
          <div style="display:flex;gap:8px">
            <button class="btn btn-primary" onclick="runDbQuery()">Run Query</button>
            <button class="btn btn-secondary" onclick="document.getElementById('db-query-input').value=''">Clear</button>
          </div>
          <div id="db-query-result"></div>
        </div>
      </div>`;
  } catch (e) {
  toast('Failed to load database', 'error');
  }
}

async function runDbQuery() {
  const input = document.getElementById('db-query-input');
  const sql = input?.value.trim();
  if (!sql) { toast('Enter a query first', 'warning'); return; }

  const firstWord = sql.split(/\s+/)[0].toUpperCase();
  const isSelect = firstWord === 'SELECT' || firstWord === 'PRAGMA';
  if (!isSelect) {
    if (!confirm('This statement will modify the database directly and cannot be undone. Continue?')) return;
  }

  const resultEl = document.getElementById('db-query-result');
  resultEl.innerHTML = `<div class="spinner"></div>`;

  try {
    const res = await api.post('/api/admin/query', { sql });
    if (res.rows) {
      renderDbQueryResult(res.columns, res.rows);
    } else {
      resultEl.innerHTML = `<div style="color:var(--success);font-weight:600">Success — ${res.rows_affected} row(s) affected</div>`;
    }
  } catch (e) {
    resultEl.innerHTML = `<div style="color:var(--danger);font-weight:600">${escHtml(e.message || 'Query failed')}</div>`;
  }
}

function renderDbQueryResult(columns, rows) {
  const resultEl = document.getElementById('db-query-result');
  if (!rows.length) {
    resultEl.innerHTML = `<div style="color:var(--text3)">No rows returned</div>`;
    return;
  }
  let html = `<div style="font-size:.8rem;color:var(--text2);margin-bottom:8px">${rows.length} row(s)</div>
    <div class="table-wrap"><table>
      <thead><tr>${columns.map(c => `<th>${escHtml(c)}</th>`).join('')}</tr></thead>
      <tbody>`;
  rows.forEach(row => {
    html += '<tr>' + columns.map(c => `<td>${row[c] === null ? '<span style="color:var(--text3)">NULL</span>' : escHtml(String(row[c]))}</td>`).join('') + '</tr>';
  });
  html += '</tbody></table></div>';
  resultEl.innerHTML = html;
}

async function downloadBackup() {
  try {
    const res = await fetch('/api/admin/backup', {
      headers: state.adminToken ? { 'X-Admin-Token': state.adminToken } : {},
      credentials: 'same-origin',
    });
    if (!res.ok) throw new Error('Backup failed');
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const cd = res.headers.get('Content-Disposition') || '';
    const match = cd.match(/filename="?([^"]+)"?/);
    const a = document.createElement('a');
    a.href = url;
    a.download = match ? match[1] : `chorequest-backup-${new Date().toISOString().slice(0,10)}.sql`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    toast('Backup downloaded', 'success');
  } catch (e) {
    toast('Backup failed', 'error');
  }
}