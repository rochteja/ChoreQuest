// ===== CALENDAR PAGE =====

function initCalendarState() {
  if (state.calYear === undefined) {
    const now = new Date();
    state.calYear = now.getFullYear();
    state.calMonth = now.getMonth();
  }
}

function fmtDate(d) {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

function monthRangeDates(year, month) {
  const firstOfMonth = new Date(year, month, 1);
  const lastOfMonth = new Date(year, month + 1, 0);
  const gridStart = new Date(firstOfMonth);
  gridStart.setDate(gridStart.getDate() - gridStart.getDay());
  const gridEnd = new Date(lastOfMonth);
  gridEnd.setDate(gridEnd.getDate() + (6 - gridEnd.getDay()));
  return { gridStart, gridEnd };
}

async function loadCalendar() {
  initCalendarState();
  try {
    state.kids = await api.get('/api/kids') || [];
  } catch (e) {}
  await Promise.all([loadCalendarMonth(), loadUpcomingEvents()]);
  renderCalendarPage();
}

async function loadCalendarMonth() {
  const { gridStart, gridEnd } = monthRangeDates(state.calYear, state.calMonth);
  try {
    const occ = await api.get(`/api/events/occurrences?start=${fmtDate(gridStart)}&end=${fmtDate(gridEnd)}`);
    state.calendarOccurrences = occ || [];
  } catch (e) {
    state.calendarOccurrences = [];
    toast('Failed to load calendar', 'error');
  }
}

async function loadUpcomingEvents() {
  const today = new Date();
  const end = new Date(today);
  end.setDate(end.getDate() + 2);
  try {
    const occ = await api.get(`/api/events/occurrences?start=${fmtDate(today)}&end=${fmtDate(end)}`);
    const sorted = (occ || []).sort((a, b) =>
      (a.date + (a.start_time || '')).localeCompare(b.date + (b.start_time || '')));
    // Multi-day events produce one occurrence per day in the window — collapse to one row.
    const seen = new Set();
    state.upcomingOccurrences = sorted.filter(o => {
      if (seen.has(o.event_id)) return false;
      seen.add(o.event_id);
      return true;
    });
  } catch (e) {
    state.upcomingOccurrences = [];
  }
}

function kidNamesForOccurrence(occ) {
  if (!occ.kid_ids || !occ.kid_ids.length) return 'Everyone';
  return occ.kid_ids.map(id => state.kids.find(k => k.id === id)?.name || '?').join(', ');
}

function renderCalendarPage() {
  const container = document.getElementById('calendar-container');
  if (!container) return;

  const monthName = new Date(state.calYear, state.calMonth, 1).toLocaleDateString(undefined, { month: 'long', year: 'numeric' });

  let html = `
    <div class="section-header">
      <span class="section-title">Family Calendar</span>
      <button class="btn btn-primary btn-sm" onclick="openEventModal()">${svgIcon('plus')} Add Event</button>
    </div>`;

  html += `<div class="section-header" style="margin-top:4px"><span class="section-title" style="font-size:1rem">Upcoming (Next 3 Days)</span></div>`;
  if (!state.upcomingOccurrences.length) {
    html += `<div class="empty-state" style="padding:24px"><p>Nothing on the calendar for the next few days.</p></div>`;
  } else {
    html += `<div class="card" style="margin-bottom:20px"><div class="shopping-list-items">`;
    state.upcomingOccurrences.forEach(occ => { html += renderUpcomingRow(occ); });
    html += `</div></div>`;
  }

  html += `
    <div class="cal-month-nav">
      <button class="btn btn-secondary btn-icon" onclick="changeCalMonth(-1)">
        <svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
      </button>
      <span class="cal-month-label">${monthName}</span>
      <button class="btn btn-secondary btn-icon" onclick="changeCalMonth(1)">
        <svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><polyline points="9 18 15 12 9 6"/></svg>
      </button>
    </div>`;

  html += renderMonthGrid();

  container.innerHTML = html;
}

function renderUpcomingRow(occ) {
  const d = new Date(occ.date + 'T00:00:00');
  const today = new Date(); today.setHours(0, 0, 0, 0);
  const diffDays = Math.round((d - today) / 86400000);
  const isMultiDay = occ.span_start !== occ.span_end;

  let whenLabel;
  if (isMultiDay) {
    const spanStartD = new Date(occ.span_start + 'T00:00:00');
    const spanEndD = new Date(occ.span_end + 'T00:00:00');
    const range = `${spanStartD.toLocaleDateString(undefined,{month:'short',day:'numeric'})} – ${spanEndD.toLocaleDateString(undefined,{month:'short',day:'numeric'})}`;
    whenLabel = diffDays <= 0 ? `Ongoing · ${range}` : range;
  } else {
    whenLabel = diffDays === 0 ? 'Today' : diffDays === 1 ? 'Tomorrow' : d.toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric' });
  }
  const timeLabel = occ.all_day ? 'All day' : (occ.start_time ? occ.start_time + (occ.end_time ? '–' + occ.end_time : '') : '');
  return `
    <div class="shopping-item" style="cursor:pointer" onclick="openEventModal(${occ.event_id})">
      <div class="chore-icon-wrap" style="background:${occ.color}22;color:${occ.color}">${occ.icon}</div>
      <div style="flex:1;min-width:0">
        <div style="font-weight:600">${escHtml(occ.title)}</div>
        <div style="font-size:.78rem;color:var(--text3)">${whenLabel}${isMultiDay ? '' : ' · ' + timeLabel} · ${escHtml(kidNamesForOccurrence(occ))}</div>
      </div>
    </div>`;
}

function renderMonthGrid() {
  const { gridStart } = monthRangeDates(state.calYear, state.calMonth);
  const today = fmtDate(new Date());

  const occByDate = {};
  (state.calendarOccurrences || []).forEach(occ => {
    if (!occByDate[occ.date]) occByDate[occ.date] = [];
    occByDate[occ.date].push(occ);
  });

  let html = `<div class="cal-grid">`;
  ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].forEach(d => {
    html += `<div class="cal-weekday">${d}</div>`;
  });

  const cursor = new Date(gridStart);
  for (let i = 0; i < 42; i++) {
    const dateStr = fmtDate(cursor);
    const inMonth = cursor.getMonth() === state.calMonth;
    const dayOccs = occByDate[dateStr] || [];
    const isToday = dateStr === today;

    html += `<div class="cal-day${inMonth ? '' : ' outside'}${isToday ? ' today' : ''}" onclick="openDayModal('${dateStr}')">
      <div class="cal-day-num">${cursor.getDate()}</div>
      <div class="cal-day-events">`;
    dayOccs.slice(0, 3).forEach(occ => {
      const label = occ.is_start ? `${occ.icon} ${escHtml(occ.title)}` : `↳ ${escHtml(occ.title)}`;
      html += `<div class="cal-day-chip" style="background:${occ.color}22;color:${occ.color}">${label}</div>`;
    });
    if (dayOccs.length > 3) {
      html += `<div class="cal-day-more">+${dayOccs.length - 3} more</div>`;
    }
    html += `</div></div>`;
    cursor.setDate(cursor.getDate() + 1);
  }
  html += `</div>`;
  return html;
}

function changeCalMonth(delta) {
  state.calMonth += delta;
  if (state.calMonth > 11) { state.calMonth = 0; state.calYear++; }
  if (state.calMonth < 0) { state.calMonth = 11; state.calYear--; }
  loadCalendarMonth().then(renderCalendarPage);
}

function openDayModal(dateStr) {
  const occs = (state.calendarOccurrences || []).filter(o => o.date === dateStr);
  const d = new Date(dateStr + 'T00:00:00');
  const label = d.toLocaleDateString(undefined, { weekday: 'long', month: 'long', day: 'numeric' });

  let body = '';
  if (!occs.length) {
    body += `<div class="empty-state" style="padding:20px"><p>No events on this day.</p></div>`;
  } else {
    body += `<div style="display:flex;flex-direction:column;gap:10px">`;
    occs.forEach(occ => {
      const isMultiDay = occ.span_start !== occ.span_end;
      const timeLabel = isMultiDay
        ? `${new Date(occ.span_start+'T00:00:00').toLocaleDateString(undefined,{month:'short',day:'numeric'})} – ${new Date(occ.span_end+'T00:00:00').toLocaleDateString(undefined,{month:'short',day:'numeric'})}`
        : (occ.all_day ? 'All day' : (occ.start_time ? occ.start_time + (occ.end_time ? '–' + occ.end_time : '') : ''));
      body += `
        <div class="card" style="cursor:pointer" onclick="closeModal('day-modal');openEventModal(${occ.event_id})">
          <div class="card-body" style="display:flex;align-items:center;gap:12px;padding:14px 16px">
            <div class="chore-icon-wrap" style="background:${occ.color}22;color:${occ.color}">${occ.icon}</div>
            <div style="flex:1;min-width:0">
              <div style="font-weight:700">${escHtml(occ.title)}</div>
              <div style="font-size:.8rem;color:var(--text2)">${timeLabel} · ${escHtml(kidNamesForOccurrence(occ))}</div>
            </div>
          </div>
        </div>`;
    });
    body += `</div>`;
  }

  const footer = `
    <button class="btn btn-secondary" onclick="closeModal('day-modal')">Close</button>
    <button class="btn btn-primary" onclick="closeModal('day-modal');openEventModal(null,'${dateStr}')">${svgIcon('plus')} Add Event</button>`;

  createModal('day-modal', label, body, footer);
}

// ===== EVENT MODAL (ADD/EDIT) =====

function openEventModal(eventId, presetDate) {
  const existing = eventId ? state.eventsRaw?.find(e => e.id === eventId) : null;

  if (eventId && !existing) {
    api.get('/api/events').then(events => {
      state.eventsRaw = events || [];
      openEventModal(eventId, presetDate);
    }).catch(() => toast('Failed to load event', 'error'));
    return;
  }

  const ev = existing;
  let selectedIcon = ev?.icon || '📅';
  let selectedColor = ev?.color || '#6366f1';
  let selectedKids = ev?.kid_ids ? [...ev.kid_ids] : [];

  const body = `
    <div class="form-group">
      <label class="form-label">Title</label>
      <input class="form-input" id="ev-title" value="${escHtml(ev?.title || '')}" placeholder="e.g. Soccer Practice">
    </div>
    <div class="form-group">
      <label class="form-label">Description (optional)</label>
      <input class="form-input" id="ev-desc" value="${escHtml(ev?.description || '')}" placeholder="Details...">
    </div>
    <div class="form-group">
      <label class="form-label">Start Date</label>
      <input class="form-input" type="date" id="ev-date" value="${ev?.event_date || presetDate || fmtDate(new Date())}">
    </div>
    <div class="form-group">
      <label class="form-label">End Date <span style="font-weight:400;color:var(--text3)">(optional — for multi-day events like trips)</span></label>
      <input class="form-input" type="date" id="ev-end-date" value="${ev?.end_date || ''}">
    </div>
    <div class="form-group" style="flex-direction:row;align-items:center;gap:8px">
      <input type="checkbox" id="ev-all-day" ${ev ? (ev.all_day ? 'checked' : '') : 'checked'} onchange="toggleEventTimeFields()" style="width:18px;height:18px">
      <label class="form-label" style="margin:0" for="ev-all-day">All day</label>
    </div>
    <div id="ev-time-group" style="display:${ev && !ev.all_day ? 'grid' : 'none'};grid-template-columns:1fr 1fr;gap:12px">
      <div class="form-group">
        <label class="form-label">Start Time</label>
        <input class="form-input" type="time" id="ev-start-time" value="${ev?.start_time || ''}">
      </div>
      <div class="form-group">
        <label class="form-label">End Time</label>
        <input class="form-input" type="time" id="ev-end-time" value="${ev?.end_time || ''}">
      </div>
    </div>
    <div class="form-group">
      <label class="form-label">Repeats</label>
      <select class="form-select" id="ev-recurrence" onchange="toggleEventRecurFields()">
        <option value="none"${(!ev || ev.recurrence === 'none') ? ' selected' : ''}>Does not repeat</option>
        <option value="daily"${ev?.recurrence === 'daily' ? ' selected' : ''}>Daily</option>
        <option value="weekly"${ev?.recurrence === 'weekly' ? ' selected' : ''}>Weekly</option>
        <option value="monthly"${ev?.recurrence === 'monthly' ? ' selected' : ''}>Monthly</option>
      </select>
    </div>
    <div class="form-group" id="ev-recur-interval-group" style="display:${ev?.recurrence && ev.recurrence !== 'none' ? 'flex' : 'none'};flex-direction:row;align-items:center;gap:8px">
      <label class="form-label" style="margin:0;white-space:nowrap">Every</label>
      <input class="form-input" type="number" id="ev-recur-interval" min="1" value="${ev?.recur_interval || 1}" style="max-width:80px">
      <span id="ev-recur-interval-unit" style="font-size:.85rem;color:var(--text2)">week(s)</span>
    </div>
    <div class="form-group" id="ev-recur-day-group" style="display:${ev?.recurrence === 'weekly' ? 'flex' : 'none'};flex-direction:column;gap:6px">
      <label class="form-label">Day of Week</label>
      <select class="form-select" id="ev-recur-day">
        ${DAY_NAMES.map((d, i) => `<option value="${i}"${ev?.recur_day === i ? ' selected' : ''}>${d}</option>`).join('')}
      </select>
    </div>
    <div class="form-group" id="ev-recur-end-group" style="display:${ev && ev.recurrence && ev.recurrence !== 'none' ? 'flex' : 'none'};flex-direction:column;gap:6px">
      <label class="form-label">Repeat Until (optional)</label>
      <input class="form-input" type="date" id="ev-recur-end" value="${ev?.recur_end_date || ''}">
    </div>
    <div class="form-group">
      <label class="form-label">Who's involved?</label>
      <div id="ev-kids-picker" style="display:flex;flex-wrap:wrap;gap:8px"></div>
    </div>
    <div class="form-group">
      <label class="form-label">Icon</label>
      <div id="ev-icon-picker"></div>
    </div>
    <div class="form-group">
      <label class="form-label">Color</label>
      <div id="ev-color-picker"></div>
    </div>`;

  const deleteBtn = eventId ? `<button class="btn btn-ghost btn-icon" style="margin-right:auto;color:var(--danger)" title="Delete event" aria-label="Delete event" onclick="confirmDelete(this, () => deleteEvent(${eventId}))">${svgIcon('trash')}</button>` : '';
  const footer = `
    ${deleteBtn}
    <button class="btn btn-secondary" onclick="closeModal('event-modal')">Cancel</button>
    <button class="btn btn-primary" onclick="saveEvent(${eventId || 'null'})">Save</button>`;

  createModal('event-modal', eventId ? 'Edit Event' : 'Add Event', body, footer);

  requestAnimationFrame(() => {
    renderIconPicker('ev-icon-picker', selectedIcon, icon => { selectedIcon = icon; });
    renderColorPicker('ev-color-picker', selectedColor, color => { selectedColor = color; });

    const kidsPicker = document.getElementById('ev-kids-picker');
    if (kidsPicker) {
      const renderKidChips = () => {
        kidsPicker.innerHTML = state.kids.map(k => `
          <button type="button" class="kid-chip${selectedKids.includes(k.id) ? ' selected' : ''}" style="${selectedKids.includes(k.id) ? `background:${k.color};border-color:${k.color};` : `border-color:${k.color};color:${k.color};`}" data-kid="${k.id}">
            <span class="kid-chip-avatar">${k.icon}</span><span>${escHtml(k.name)}</span>
          </button>`).join('') || '<span style="color:var(--text3);font-size:.85rem">No kids added yet</span>';
        kidsPicker.querySelectorAll('.kid-chip').forEach(btn => {
          btn.addEventListener('click', () => {
            const kidId = parseInt(btn.dataset.kid);
            if (selectedKids.includes(kidId)) selectedKids = selectedKids.filter(id => id !== kidId);
            else selectedKids.push(kidId);
            renderKidChips();
          });
        });
      };
      renderKidChips();
    }

    toggleEventRecurFields();
    window._eventData = () => ({ icon: selectedIcon, color: selectedColor, kidIds: selectedKids });
  });
}

function toggleEventTimeFields() {
  const allDay = document.getElementById('ev-all-day')?.checked;
  const group = document.getElementById('ev-time-group');
  if (group) group.style.display = allDay ? 'none' : 'grid';
}

function toggleEventRecurFields() {
  const rec = document.getElementById('ev-recurrence')?.value;
  const dayGroup = document.getElementById('ev-recur-day-group');
  const endGroup = document.getElementById('ev-recur-end-group');
  const intervalGroup = document.getElementById('ev-recur-interval-group');
  const intervalUnit = document.getElementById('ev-recur-interval-unit');
  if (dayGroup) dayGroup.style.display = rec === 'weekly' ? 'flex' : 'none';
  if (endGroup) endGroup.style.display = rec !== 'none' ? 'flex' : 'none';
  if (intervalGroup) intervalGroup.style.display = rec !== 'none' ? 'flex' : 'none';
  if (intervalUnit) intervalUnit.textContent = rec === 'daily' ? 'day(s)' : rec === 'monthly' ? 'month(s)' : 'week(s)';
}

async function saveEvent(eventId) {
  const title = document.getElementById('ev-title')?.value.trim();
  if (!title) { toast('Title required', 'error'); return; }
  const { icon, color, kidIds } = window._eventData();
  const allDay = document.getElementById('ev-all-day')?.checked;
  const recurrence = document.getElementById('ev-recurrence')?.value;
  const eventDate = document.getElementById('ev-date')?.value;

  if (!eventDate) { toast('Date required', 'error'); return; }

  const endDateVal = document.getElementById('ev-end-date')?.value || null;
  if (endDateVal && endDateVal < eventDate) { toast('End date must be after start date', 'error'); return; }

  const payload = {
    title,
    description: document.getElementById('ev-desc')?.value.trim() || '',
    icon, color,
    event_date: eventDate,
    end_date: endDateVal,
    all_day: allDay,
    start_time: allDay ? null : (document.getElementById('ev-start-time')?.value || null),
    end_time: allDay ? null : (document.getElementById('ev-end-time')?.value || null),
    recurrence,
    recur_day: recurrence === 'weekly' ? parseInt(document.getElementById('ev-recur-day')?.value) : null,
    recur_interval: recurrence !== 'none' ? (parseInt(document.getElementById('ev-recur-interval')?.value) || 1) : 1,
    recur_end_date: recurrence !== 'none' ? (document.getElementById('ev-recur-end')?.value || null) : null,
    kid_ids: kidIds,
  };

  try {
    if (eventId) {
      await api.put(`/api/events/${eventId}`, payload);
      toast('Event updated', 'success');
    } else {
      await api.post('/api/events', payload);
      toast('Event added', 'success');
    }
    closeModal('event-modal');
    state.eventsRaw = null;
    await loadCalendarMonth();
    await loadUpcomingEvents();
    renderCalendarPage();
  } catch (e) {
    toast(e.message || 'Save failed', 'error');
  }
}

async function deleteEvent(eventId) {
  try {
    await api.del(`/api/events/${eventId}`);
    toast('Event deleted', 'success');
    closeModal('event-modal');
    state.eventsRaw = null;
    await loadCalendarMonth();
    await loadUpcomingEvents();
    renderCalendarPage();
  } catch (e) {
    toast('Delete failed', 'error');
  }
}