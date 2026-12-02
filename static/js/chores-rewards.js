// ===== CHORES PAGE =====

async function loadChores() {
  try {
    const [chores, status, kids] = await Promise.all([
      api.get('/api/chores'),
      api.get('/api/chores/status'),
      api.get('/api/kids'),
    ]);
    state.chores = chores || [];
    state.choreStatus = status || [];
    state.kids = kids || [];
    renderChoresPage();
  } catch (e) {
    toast('Failed to load chores', 'error');
  }
}

function renderChoresPage() {
  const container = document.getElementById('chores-container');
  if (!container) return;

  const kids = state.kids;
  if (!kids.length) {
    container.innerHTML = `<div class="empty-state">${svgIcon('users')}<p>No kids added yet.<br>Ask an admin to add kids first.</p></div>`;
    return;
  }

  // Build completion map: chore_id -> [kid_ids]
  const completionMap = {};
  state.choreStatus.forEach(c => {
    if (!completionMap[c.chore_id]) completionMap[c.chore_id] = new Set();
    completionMap[c.chore_id].add(c.kid_id);
  });

  let html = '<div class="kids-grid">';
  kids.forEach(kid => {
    const kidChores = getChoresForKid(kid.id);
    const completedCount = kidChores.filter(c => isChoreCompletedByKid(c, kid.id, completionMap)).length;

    html += `
      <div class="kid-card fade-in">
        <div class="kid-card-header" style="background:${kid.color}18">
          <div class="kid-avatar" style="background:${kid.color}28;color:${kid.color}">${kid.icon}</div>
          <div>
            <div class="kid-name">${escHtml(kid.name)}</div>
            <div style="font-size:.75rem;color:var(--text2)">${completedCount}/${kidChores.length} done</div>
          </div>
          <div class="kid-points-display">
            <div class="kid-pts-num" style="color:${kid.color}">${kid.points}</div>
            <div class="kid-pts-label">pts</div>
          </div>
        </div>
        <div class="chore-list">`;

    if (!kidChores.length) {
      html += `<div style="padding:16px 20px;color:var(--text3);font-size:.85rem;">No chores assigned 🎉</div>`;
    } else {
      kidChores.forEach(chore => {
        const done = isChoreCompletedByKid(chore, kid.id, completionMap);
        const firstDone = chore.assignment === 'all_first' && (completionMap[chore.id]?.size || 0) > 0 && !completionMap[chore.id]?.has(kid.id);
        const disabled = done || firstDone || !chore.active;
        const timeLabel = chore.reset_time && chore.reset_time !== '00:00' ? ` (${chore.recurrence === 'weekly' ? 'due by' : 'resets'} ${chore.reset_time})` : '';
        const recurrenceLabel = chore.recurrence === 'daily' ? `🔄 Daily${timeLabel}` : chore.recurrence === 'weekly' ? `📅 ${DAY_NAMES[chore.reset_day]}${timeLabel}` : '⚡ One-time';

        html += `
          <div class="chore-item${done ? ' completed' : ''}">
            <div class="chore-icon-wrap" style="background:${chore.color}22;color:${chore.color}">${chore.icon}</div>
            <div class="chore-info">
              <div class="chore-name">${escHtml(chore.name)}</div>
              <div class="chore-pts">+${chore.points} pts · ${recurrenceLabel}${firstDone?' · Taken!':''}</div>
            </div>
            ${!disabled ? `
            <button class="chore-complete-btn${done?' done':''}" onclick="completeChore(${chore.id},${kid.id})" ${disabled?'disabled':''} title="Mark complete">
              ${svgIcon('check')}
            </button>` : `
            <div class="chore-complete-btn done" title="${done?'Done':'Unavailable'}">
              ${svgIcon('check')}
            </div>`}
          </div>`;
      });
    }

    html += `</div></div>`;
  });
  html += '</div>';
  container.innerHTML = html;
}

function getChoresForKid(kidId) {
  return state.chores.filter(c => {
    if (!c.active && c.recurrence !== 'onetime') return false;
    if (c.assignment === 'single') return c.assigned_kid === kidId;
    return true;
  });
}

function isChoreCompletedByKid(chore, kidId, completionMap) {
  return completionMap[chore.id]?.has(kidId) || false;
}

async function completeChore(choreId, kidId) {
  try {
    const res = await api.post(`/api/chores/${choreId}/complete`, { kid_id: kidId });
    toast(`+${res.points_earned} points earned! 🌟`, 'success');
    await loadChores();
  } catch (e) {
    toast(e.message || 'Could not complete chore', 'error');
  }
}

// ===== REWARDS PAGE =====

async function loadRewards() {
  try {
    const [rewards, kids] = await Promise.all([
      api.get('/api/rewards'),
      api.get('/api/kids'),
    ]);
    state.rewards = rewards || [];
    state.kids = kids || [];
    renderRewardsPage();
  } catch (e) {
    toast('Failed to load rewards', 'error');
  }
}

function renderRewardsPage() {
  const container = document.getElementById('rewards-container');
  if (!container) return;

  const kids = state.kids;
  const rewards = state.rewards.filter(r => r.active);

  // Kid selector
  let html = '';
  if (kids.length) {
    html += `<div class="section-header"><span class="section-title">Who's claiming?</span></div>
      <div class="kid-selector-row" id="reward-kid-selector">`;
    kids.forEach(k => {
      const selected = state.selectedKidForReward === k.id;
      html += `<button class="kid-chip${selected?' selected':''}" style="${selected?`background:${k.color};border-color:${k.color};`:`border-color:${k.color};color:${k.color};`}" onclick="selectKidForReward(${k.id})">
        <span class="kid-chip-avatar">${k.icon}</span>
        <span>${escHtml(k.name)}</span>
        <span style="font-weight:800">${k.points}pts</span>
      </button>`;
    });
    html += '</div>';
  }

  if (!rewards.length) {
    html += `<div class="empty-state">${svgIcon('gift')}<p>No rewards available yet.</p></div>`;
  } else {
    html += `<div class="section-header" style="margin-top:16px"><span class="section-title">Available Rewards</span></div>
      <div class="rewards-grid">`;
    rewards.forEach(rw => {
      const selectedKid = kids.find(k => k.id === state.selectedKidForReward);
      const canAfford = selectedKid && selectedKid.points >= rw.cost;
      html += `
        <div class="reward-card" onclick="claimReward(${rw.id})" style="opacity:${selectedKid && !canAfford?'0.5':'1'}">
          <div class="reward-icon" style="background:${rw.color}22">${rw.icon}</div>
          <div class="reward-name">${escHtml(rw.name)}</div>
          ${rw.description ? `<div class="reward-desc">${escHtml(rw.description)}</div>` : ''}
          <div class="reward-cost">⭐ ${rw.cost}</div>
          ${selectedKid ? `<div style="font-size:.75rem;color:${canAfford?'var(--success)':'var(--danger)'}">${canAfford?'✓ Can afford':'Not enough pts'}</div>` : ''}
        </div>`;
    });
    html += '</div>';
  }

  container.innerHTML = html;
}

function selectKidForReward(kidId) {
  state.selectedKidForReward = state.selectedKidForReward === kidId ? null : kidId;
  renderRewardsPage();
}

async function claimReward(rewardId) {
  if (!state.selectedKidForReward) {
    toast('Select a kid first!', 'warning');
    return;
  }
  const kid = state.kids.find(k => k.id === state.selectedKidForReward);
  const reward = state.rewards.find(r => r.id === rewardId);
  if (!kid || !reward) return;

  if (kid.points < reward.cost) {
    toast(`Not enough points! Need ${reward.cost}, have ${kid.points}`, 'error');
    return;
  }

  createModal('claim-confirm-modal',
    'Claim Reward?',
    `<div style="text-align:center;display:flex;flex-direction:column;align-items:center;gap:16px">
      <div style="width:72px;height:72px;border-radius:var(--radius);background:${reward.color}22;display:flex;align-items:center;justify-content:center;font-size:2.2rem">${reward.icon}</div>
      <div>
        <div style="font-size:1.15rem;font-weight:800;color:var(--text)">${escHtml(reward.name)}</div>
        ${reward.description ? `<div style="font-size:.85rem;color:var(--text2);margin-top:4px">${escHtml(reward.description)}</div>` : ''}
      </div>
      <div style="background:var(--bg2);border-radius:var(--radius);padding:14px 24px;display:flex;flex-direction:column;gap:6px;width:100%">
        <div style="display:flex;justify-content:space-between;font-size:.875rem">
          <span style="color:var(--text2)">Who's claiming</span>
          <span style="font-weight:700">${kid.icon} ${escHtml(kid.name)}</span>
        </div>
        <div style="display:flex;justify-content:space-between;font-size:.875rem">
          <span style="color:var(--text2)">Cost</span>
          <span style="font-weight:700;color:var(--warning)">⭐ ${reward.cost} pts</span>
        </div>
        <div style="display:flex;justify-content:space-between;font-size:.875rem">
          <span style="color:var(--text2)">Balance after</span>
          <span style="font-weight:700;color:var(--accent)">${kid.points - reward.cost} pts</span>
        </div>
      </div>
      <div style="font-size:.8rem;color:var(--text3)">An admin will need to approve this claim.</div>
    </div>`,
    `<button class="btn btn-secondary" onclick="closeModal('claim-confirm-modal')">Cancel</button>
     <button class="btn btn-primary" onclick="submitClaimReward(${rewardId})">Claim It! 🎉</button>`
  );
}

async function submitClaimReward(rewardId) {
  closeModal('claim-confirm-modal');
  const kid = state.kids.find(k => k.id === state.selectedKidForReward);
  const reward = state.rewards.find(r => r.id === rewardId);
  if (!kid || !reward) return;
  try {
    const res = await api.post(`/api/rewards/${rewardId}/claim`, { kid_id: state.selectedKidForReward });
    toast(`${reward.icon} Claimed! Waiting for approval. New balance: ${res.points}pts`, 'success', 4000);
    await loadRewards();
  } catch (e) {
    toast(e.message || 'Claim failed', 'error');
  }
}