// ===== CHANCE WHEEL =====

const WHEEL_COLORS = ['#ef4444','#f97316','#f59e0b','#eab308','#84cc16','#22c55e','#10b981','#14b8a6','#06b6d4','#3b82f6','#6366f1','#8b5cf6','#a855f7','#ec4899','#f43f5e'];

async function loadChance() {
  try {
    const profiles = await api.get('/api/wheel/profiles');
    state.wheelProfiles = profiles || [];
    if (!state.wheelProfiles.length) {
      const created = await api.post('/api/wheel/profiles', {
        name: 'My Wheel',
        options: ['Option 1', 'Option 2', 'Option 3'],
        colors: [WHEEL_COLORS[0], WHEEL_COLORS[1], WHEEL_COLORS[2]],
      });
      state.wheelProfiles = [created];
    }
    const savedId = parseInt(localStorage.getItem('cq-wheel-profile'));
    const profile = state.wheelProfiles.find(p => p.id === savedId) || state.wheelProfiles[0];
    loadWheelProfileIntoState(profile);
    renderChancePage();
  } catch (e) {
    toast('Failed to load chance wheel', 'error');
  }
}

function loadWheelProfileIntoState(profile) {
  state.currentWheelProfileId = profile.id;
  state.wheelOptions = [...(profile.options || [])];
  state.wheelColors = state.wheelOptions.map((_, i) => (profile.colors && profile.colors[i]) || WHEEL_COLORS[i % WHEEL_COLORS.length]);
  state.wheelCurrentRotation = 0;
}

function renderChancePage() {
  const container = document.getElementById('chance-container');
  if (!container) return;

  const profileOptions = state.wheelProfiles.map(p =>
    `<option value="${p.id}"${p.id===state.currentWheelProfileId?' selected':''}>${escHtml(p.name)}</option>`
  ).join('');

  container.innerHTML = `
    <div class="section-header">
      <span class="section-title">🎡 Chance Wheel</span>
    </div>
    <div class="wheel-profile-bar">
      <select class="form-select" id="wheel-profile-select" onchange="switchWheelProfile(this.value)">${profileOptions}</select>
      <button class="btn btn-secondary btn-sm" onclick="newWheelProfile()">${svgIcon('plus')} New</button>
      <button class="btn btn-secondary btn-sm" onclick="renameWheelProfile()">${svgIcon('pencil')}</button>
      <button class="btn btn-ghost btn-icon" id="delete-wheel-profile" style="color:var(--danger)" title="Delete wheel profile" aria-label="Delete wheel profile" onclick="confirmDelete(this, deleteWheelProfile)">${svgIcon('trash')}</button>
    </div>

    <div class="wheel-stage">
      <div class="wheel-pointer"></div>
      <canvas id="wheel-canvas" width="300" height="300"></canvas>
    </div>
    <div style="text-align:center;margin:16px 0">
      <button class="btn btn-primary btn-lg" id="wheel-spin-btn" onclick="spinWheel()">🎡 Spin!</button>
    </div>

    <div class="section-header" style="margin-top:8px">
      <span class="section-title" style="font-size:1rem">Options</span>
      <button class="btn btn-secondary btn-sm" onclick="addWheelOption()">${svgIcon('plus')} Add Option</button>
    </div>
    <div id="wheel-options-list" class="card"></div>
    <div style="text-align:right;margin-top:12px">
      <button class="btn btn-primary btn-sm" onclick="saveWheelProfile()">Save Changes</button>
    </div>`;

  renderWheelOptionsList();
  // A canvas freshly inserted via innerHTML can report a context that hasn't
  // painted yet on first load — wait two frames before drawing so the wheel
  // doesn't come up blank.
  requestAnimationFrame(() => requestAnimationFrame(drawWheel));
}

function renderWheelOptionsList() {
  const el = document.getElementById('wheel-options-list');
  if (!el) return;
  if (!state.wheelOptions.length) {
    el.innerHTML = `<div class="empty-state" style="padding:24px">${svgIcon('refresh-cw')}<p>No options yet. Add some!</p></div>`;
    return;
  }
  el.innerHTML = state.wheelOptions.map((opt, i) => `
    <div class="wheel-option-row">
      <input type="color" class="wheel-color-input" value="${state.wheelColors[i] || WHEEL_COLORS[i % WHEEL_COLORS.length]}" onchange="updateWheelOptionColor(${i}, this.value)" title="Slice color">
      <input class="form-input" value="${escHtml(opt)}" oninput="updateWheelOption(${i}, this.value)" placeholder="Option text">
      <button class="btn btn-ghost btn-icon" style="color:var(--danger)" title="Remove wheel option" aria-label="Remove wheel option" onclick="confirmDelete(this, () => removeWheelOption(${i}))">${svgIcon('trash')}</button>
    </div>`).join('');
}

function addWheelOption() {
  state.wheelOptions.push('');
  state.wheelColors.push(WHEEL_COLORS[state.wheelOptions.length % WHEEL_COLORS.length]);
  renderWheelOptionsList();
  drawWheel();
  const inputs = document.querySelectorAll('#wheel-options-list .form-input');
  inputs[inputs.length - 1]?.focus();
}

function updateWheelOption(idx, value) {
  state.wheelOptions[idx] = value;
  drawWheel();
}

function updateWheelOptionColor(idx, color) {
  state.wheelColors[idx] = color;
  drawWheel();
}

function removeWheelOption(idx) {
  state.wheelOptions.splice(idx, 1);
  state.wheelColors.splice(idx, 1);
  renderWheelOptionsList();
  drawWheel();
}

function drawWheel() {
  const canvas = document.getElementById('wheel-canvas');
  if (!canvas) return;
  const ctx = canvas.getContext('2d');
  const size = canvas.width;
  const radius = size / 2;

  const entries = state.wheelOptions
    .map((opt, i) => ({ opt, color: state.wheelColors[i] || WHEEL_COLORS[i % WHEEL_COLORS.length] }))
    .filter(e => e.opt.trim());

  ctx.clearRect(0, 0, size, size);

  if (!entries.length) {
    ctx.beginPath();
    ctx.arc(radius, radius, radius - 4, 0, Math.PI * 2);
    ctx.fillStyle = '#e2e8f0';
    ctx.fill();
    return;
  }

  const segAngle = (Math.PI * 2) / entries.length;
  entries.forEach((entry, i) => {
    const start = -Math.PI / 2 + i * segAngle;
    const end = start + segAngle;
    ctx.beginPath();
    ctx.moveTo(radius, radius);
    ctx.arc(radius, radius, radius - 4, start, end);
    ctx.closePath();
    ctx.fillStyle = entry.color;
    ctx.fill();

    ctx.save();
    ctx.translate(radius, radius);
    ctx.rotate(start + segAngle / 2);
    ctx.textAlign = 'right';
    ctx.fillStyle = '#ffffff';
    ctx.font = 'bold 14px Inter, sans-serif';
    const label = entry.opt.length > 16 ? entry.opt.slice(0, 15) + '…' : entry.opt;
    ctx.fillText(label, radius - 16, 5);
    ctx.restore();
  });
}

function spinWheel() {
  if (state.spinning) return;
  const options = state.wheelOptions.filter(o => o.trim());
  if (options.length < 2) { toast('Add at least 2 options first', 'warning'); return; }

  state.spinning = true;
  const canvas = document.getElementById('wheel-canvas');
  const spinBtn = document.getElementById('wheel-spin-btn');
  spinBtn.disabled = true;

  const segAngle = 360 / options.length;
  const extraSpins = 5 + Math.floor(Math.random() * 3);
  const randomOffset = Math.random() * 360;
  const totalRotation = (state.wheelCurrentRotation || 0) + extraSpins * 360 + randomOffset;
  state.wheelCurrentRotation = totalRotation;

  canvas.style.transition = 'transform 4.2s cubic-bezier(0.17, 0.67, 0.2, 1)';
  canvas.style.transform = `rotate(${totalRotation}deg)`;

  setTimeout(() => {
    const finalAngle = totalRotation % 360;
    const pointerAngle = (360 - finalAngle) % 360;
    const winnerIndex = Math.floor(pointerAngle / segAngle) % options.length;
    const winner = options[winnerIndex];
    state.spinning = false;
    spinBtn.disabled = false;
    showWheelResult(winner);
  }, 4300);
}

function showWheelResult(winner) {
  createModal('wheel-result-modal', '🎉 The Wheel Says...',
    `<div style="text-align:center;padding:20px 0">
      <div style="font-size:2rem;font-weight:800;color:var(--accent)">${escHtml(winner)}</div>
    </div>`,
    `<button class="btn btn-primary" style="width:100%" onclick="closeModal('wheel-result-modal')">Nice!</button>`
  );
}

// ===== PROFILE MANAGEMENT =====

function switchWheelProfile(idStr) {
  const id = parseInt(idStr);
  const profile = state.wheelProfiles.find(p => p.id === id);
  if (!profile) return;
  const deleteButton = document.getElementById('delete-wheel-profile');
  if (deleteButton) resetDeleteConfirmation(deleteButton);
  loadWheelProfileIntoState(profile);
  localStorage.setItem('cq-wheel-profile', id);
  renderWheelOptionsList();
  const canvas = document.getElementById('wheel-canvas');
  if (canvas) {
    canvas.style.transition = 'none';
    canvas.style.transform = 'rotate(0deg)';
  }
  requestAnimationFrame(() => requestAnimationFrame(drawWheel));
}

async function newWheelProfile() {
  const name = prompt('Name this wheel profile:');
  if (!name || !name.trim()) return;
  try {
    const created = await api.post('/api/wheel/profiles', {
      name: name.trim(),
      options: ['Option 1', 'Option 2'],
      colors: [WHEEL_COLORS[0], WHEEL_COLORS[1]],
    });
    state.wheelProfiles.push(created);
    loadWheelProfileIntoState(created);
    localStorage.setItem('cq-wheel-profile', created.id);
    renderChancePage();
    toast('Profile created', 'success');
  } catch (e) {
    toast('Failed to create profile', 'error');
  }
}

async function renameWheelProfile() {
  const profile = state.wheelProfiles.find(p => p.id === state.currentWheelProfileId);
  if (!profile) return;
  const name = prompt('Rename profile:', profile.name);
  if (!name || !name.trim()) return;
  try {
    const updated = await api.put(`/api/wheel/profiles/${profile.id}`, { name: name.trim(), options: state.wheelOptions, colors: state.wheelColors });
    profile.name = updated.name;
    renderChancePage();
    toast('Profile renamed', 'success');
  } catch (e) {
    toast('Failed to rename profile', 'error');
  }
}

async function saveWheelProfile() {
  const profile = state.wheelProfiles.find(p => p.id === state.currentWheelProfileId);
  if (!profile) return;
  const cleanedOptions = [];
  const cleanedColors = [];
  state.wheelOptions.forEach((opt, i) => {
    const trimmed = opt.trim();
    if (trimmed) {
      cleanedOptions.push(trimmed);
      cleanedColors.push(state.wheelColors[i] || WHEEL_COLORS[i % WHEEL_COLORS.length]);
    }
  });
  if (cleanedOptions.length < 2) { toast('Add at least 2 options', 'warning'); return; }
  try {
    const updated = await api.put(`/api/wheel/profiles/${profile.id}`, { name: profile.name, options: cleanedOptions, colors: cleanedColors });
    profile.options = updated.options;
    profile.colors = updated.colors;
    state.wheelOptions = [...cleanedOptions];
    state.wheelColors = [...cleanedColors];
    renderWheelOptionsList();
    drawWheel();
    toast('Wheel saved', 'success');
  } catch (e) {
    toast('Failed to save wheel', 'error');
  }
}

async function deleteWheelProfile() {
  if (state.wheelProfiles.length <= 1) { toast("Can't delete your only profile", 'warning'); return; }
  const profile = state.wheelProfiles.find(p => p.id === state.currentWheelProfileId);
  if (!profile) return;
  try {
    await api.del(`/api/wheel/profiles/${profile.id}`);
    state.wheelProfiles = state.wheelProfiles.filter(p => p.id !== profile.id);
    const next = state.wheelProfiles[0];
    loadWheelProfileIntoState(next);
    localStorage.setItem('cq-wheel-profile', next.id);
    renderChancePage();
    toast('Profile deleted', 'success');
  } catch (e) {
    toast('Failed to delete profile', 'error');
  }
}