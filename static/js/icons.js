// ChoreQuest Icon Library — curated emoji set
const ICONS = {
  // People & Activities
  people: ['👦','👧','🧒','👶','🧑','👩','👨','🧔','👴','👵','🧓','👮','🧑‍🍳','🧑‍🎓','🧑‍🏫','🧑‍🔧','🧑‍💻','🧑‍🎤','🧑‍🎨','🧑‍🚀'],
  // Home & Chores
  home: ['🏠','🏡','🛋️','🛏️','🚿','🛁','🪥','🧹','🧺','🧻','🧼','🫧','🪣','🗑️','🔧','🔨','🪛','🪜','🪟','🚪'],
  // Nature
  nature: ['⭐','🌟','✨','💫','🌈','☀️','🌙','🌸','🌺','🌻','🌹','🌷','🍀','🌿','🌱','🌲','🌳','🌴','🌵','🍁'],
  // Food
  food: ['🍎','🍊','🍋','🍇','🍓','🫐','🍔','🍕','🌮','🍜','🍣','🍦','🎂','🍪','🍩','🥤','☕','🧁','🥕','🥦'],
  // Sports & Play
  sports: ['⚽','🏀','🏈','⚾','🎾','🏐','🎯','🎮','🧸','🎨','🎭','🎪','🎡','🛹','🛼','🎠','🏋️','🤸','🧗','🚴'],
  // Animals
  animals: ['🐶','🐱','🐰','🐻','🐼','🐨','🐸','🦁','🐯','🦊','🐺','🐮','🐷','🐸','🐧','🐦','🦋','🐝','🐠','🦄'],
  // Objects
  objects: ['📚','📖','✏️','🖊️','📝','🎒','🧩','🎁','🏆','🥇','🎖️','🏅','💎','💡','🔑','🎵','🎶','📱','💻','⌚'],
  // Transport
  transport: ['🚗','🚕','🚙','🏎️','🚓','🚑','🚒','✈️','🚀','🛸','🚂','⛵','🛶','🏍️','🛴','🚲','🛺','🚁','🛰️','⚓'],
  // Symbols
  symbols: ['❤️','🧡','💛','💚','💙','💜','🖤','🤍','💗','💖','💝','✅','☑️','🔥','💥','🎉','🎊','🌊','💧','⚡'],
};

const ALL_ICONS = Object.values(ICONS).flat();

const COLOR_PALETTE = [
  '#ef4444','#f97316','#f59e0b','#eab308','#84cc16',
  '#22c55e','#10b981','#14b8a6','#06b6d4','#3b82f6',
  '#6366f1','#8b5cf6','#a855f7','#ec4899','#f43f5e',
  '#64748b','#78716c','#6b7280','#1e40af','#065f46',
];

function renderIconPicker(containerId, currentIcon, onSelect) {
  const container = document.getElementById(containerId);
  if (!container) return;

  let html = `<div class="icon-picker-grid" id="${containerId}-grid">`;
  ALL_ICONS.forEach(icon => {
    html += `<button class="icon-picker-btn${icon===currentIcon?' selected':''}" data-icon="${icon}" type="button">${icon}</button>`;
  });
  html += '</div>';
  container.innerHTML = html;

  container.querySelector(`#${containerId}-grid`).addEventListener('click', e => {
    const btn = e.target.closest('.icon-picker-btn');
    if (!btn) return;
    const icon = btn.dataset.icon;
    container.querySelectorAll('.icon-picker-btn').forEach(b => b.classList.remove('selected'));
    btn.classList.add('selected');
    if (onSelect) onSelect(icon);
  });
}

function renderColorPicker(containerId, currentColor, onSelect) {
  const container = document.getElementById(containerId);
  if (!container) return;

  let html = '<div class="color-palette">';
  COLOR_PALETTE.forEach(c => {
    html += `<div class="color-swatch${c===currentColor?' selected':''}" style="background:${c}" data-color="${c}" title="${c}"></div>`;
  });
  html += '</div>';
  html += `<div class="color-input-row">
    <div class="color-preview" id="${containerId}-preview" style="background:${currentColor}"></div>
    <input type="text" class="form-input" id="${containerId}-hex" value="${currentColor}" placeholder="#ffffff" maxlength="7" style="font-family:monospace;max-width:130px">
  </div>`;
  container.innerHTML = html;

  let selected = currentColor;

  function updateSelected(color) {
    selected = color;
    container.querySelectorAll('.color-swatch').forEach(s => {
      s.classList.toggle('selected', s.dataset.color === color);
    });
    const preview = document.getElementById(`${containerId}-preview`);
    if (preview) preview.style.background = color;
    const hexInput = document.getElementById(`${containerId}-hex`);
    if (hexInput) hexInput.value = color;
    if (onSelect) onSelect(color);
  }

  container.querySelector('.color-palette').addEventListener('click', e => {
    const swatch = e.target.closest('.color-swatch');
    if (!swatch) return;
    updateSelected(swatch.dataset.color);
  });

  const hexInput = document.getElementById(`${containerId}-hex`);
  if (hexInput) {
    hexInput.addEventListener('input', e => {
      const val = e.target.value.trim();
      if (/^#[0-9a-fA-F]{6}$/.test(val)) {
        updateSelected(val);
      } else {
        const preview = document.getElementById(`${containerId}-preview`);
        if (preview) preview.style.background = val;
      }
    });
  }
}
