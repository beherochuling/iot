const STORAGE_KEY = 'beesoft.iot.currentUser';

const state = {
  authMode: 'login',
  currentUser: null,
  authToken: '',
  selectedHomeId: null,
  selectedRoomId: 'all',
  homes: [],
  rooms: [],
  devices: [],
  busy: false,
  error: '',
  notice: ''
};

const app = document.getElementById('app');
const API_BASE = window.BeeSoftIot?.apiBaseUrl || 'http://127.0.0.1:8080';

function safeText(text) {
  const temp = document.createElement('div');
  temp.textContent = String(text ?? '');
  return temp.innerHTML;
}

function setBusy(next) {
  state.busy = next;
}

function setError(message) {
  state.error = message || '';
}

function setNotice(message) {
  state.notice = message || '';
}

function saveCurrentUser() {
  if (state.currentUser && state.authToken) {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({
      user: state.currentUser,
      token: state.authToken
    }));
  } else {
    localStorage.removeItem(STORAGE_KEY);
  }
}

function loadCurrentUser() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    const parsed = raw ? JSON.parse(raw) : null;
    if (parsed?.user && parsed?.token) {
      state.currentUser = parsed.user;
      state.authToken = parsed.token;
      return;
    }

    state.currentUser = null;
    state.authToken = '';
  } catch {
    state.currentUser = null;
    state.authToken = '';
  }
}

async function apiRequest(path, options = {}) {
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {})
  };
  if (state.authToken) {
    headers.Authorization = `Bearer ${state.authToken}`;
  }

  const response = await fetch(`${API_BASE}${path}`, {
    method: options.method || 'GET',
    cache: 'no-store',
    headers,
    body: options.body ? JSON.stringify(options.body) : undefined
  });

  const result = await response.json().catch(() => ({ success: false, message: 'invalid server response' }));
  if (!response.ok || result.success === false) {
    throw new Error(result.message || `request failed: ${response.status}`);
  }
  return result.data;
}

function extractList(payload) {
  if (Array.isArray(payload)) {
    return payload;
  }
  if (Array.isArray(payload?.data)) {
    return payload.data;
  }
  if (Array.isArray(payload?.items)) {
    return payload.items;
  }
  return [];
}

function getSelectedHome() {
  return state.homes.find((item) => item.id === state.selectedHomeId) || null;
}

function getSelectedRoom() {
  return state.rooms.find((item) => item.id === Number(state.selectedRoomId)) || null;
}

function getVisibleDevices() {
  if (state.selectedRoomId === 'all') {
    return state.devices;
  }
  return state.devices.filter((item) => item.room_id === Number(state.selectedRoomId));
}

function getAvatarMarkup(user = state.currentUser) {
  const name = user?.title?.trim() || 'BeeSoft';
  const initial = safeText(name.charAt(0).toUpperCase());
  const avatarUrl = user?.avatar_url?.trim();

  if (avatarUrl) {
    return `<img class="user-avatar-img" src="${safeText(avatarUrl)}" alt="${safeText(name)}" />`;
  }

  return `<span class="user-avatar-fallback">${initial}</span>`;
}

async function loadHomes() {
  if (!state.currentUser) return;
  const data = await apiRequest('/api/homes?per_page=100');
  state.homes = extractList(data);

  if (!state.homes.some((item) => item.id === state.selectedHomeId)) {
    state.selectedHomeId = state.homes[0]?.id || null;
  }
}

async function loadRooms() {
  if (!state.currentUser || !state.selectedHomeId) {
    state.rooms = [];
    state.selectedRoomId = 'all';
    return;
  }

  const data = await apiRequest(`/api/rooms?home_id=${state.selectedHomeId}&per_page=100`);
  state.rooms = extractList(data);

  if (state.selectedRoomId !== 'all' && !state.rooms.some((item) => item.id === Number(state.selectedRoomId))) {
    state.selectedRoomId = 'all';
  }
}

async function loadDevices() {
  if (!state.currentUser || !state.selectedHomeId) {
    state.devices = [];
    return;
  }

  const query = state.selectedRoomId === 'all'
    ? `/api/devices?home_id=${state.selectedHomeId}&per_page=100`
    : `/api/devices?home_id=${state.selectedHomeId}&room_id=${state.selectedRoomId}&per_page=100`;

  const data = await apiRequest(query);
  state.devices = extractList(data);
}

async function refreshDashboard() {
  if (!state.currentUser) return;
  setBusy(true);
  setError('');

  try {
    await loadHomes();
    await loadRooms();
    await loadDevices();
  } catch (error) {
    setError(error.message);
  } finally {
    setBusy(false);
    render();
  }
}

function renderStatus() {
  const parts = [];
  if (state.error) {
    parts.push(`<p class="status error">${safeText(state.error)}</p>`);
  }
  if (state.notice) {
    parts.push(`<p class="status success">${safeText(state.notice)}</p>`);
  }
  if (state.busy) {
    parts.push('<p class="status info">正在同步后端数据...</p>');
  }
  return parts.join('');
}

function renderAuth() {
  app.innerHTML = `
    <section class="auth-shell">
      <div class="auth-hero">
        <p class="eyebrow">Smart home desktop</p>
        <h1>${safeText(window.BeeSoftIot?.appName || 'BeeSoftIot')}</h1>
        <p class="subtitle">Electron 前端已接入 Rust 后端。登录后即可管理家庭、房间和设备。</p>
        <div class="hero-meta">API: ${safeText(API_BASE)} | 平台: ${safeText(window.BeeSoftIot?.platform || 'unknown')}</div>
      </div>

      <section class="card auth-card">
        <div class="tabs">
          <button class="tab-btn ${state.authMode === 'login' ? 'active' : ''}" data-action="switch-auth" data-mode="login">登录</button>
          <button class="tab-btn ${state.authMode === 'register' ? 'active' : ''}" data-action="switch-auth" data-mode="register">注册</button>
        </div>

        ${renderStatus()}

        <div class="form-grid single">
          ${state.authMode === 'login' ? `
            <label>
              <span>账号</span>
              <input id="auth-account" placeholder="用户名或邮箱" />
            </label>
          ` : `
            <label>
              <span>用户名</span>
              <input id="auth-title" placeholder="例如：beesoft" />
            </label>
            <label>
              <span>邮箱（可选）</span>
              <input id="auth-email" placeholder="例如：me@example.com" />
            </label>
            <label>
              <span>头像地址（可选）</span>
              <input id="auth-avatar-url" placeholder="https://example.com/avatar.png" />
            </label>
          `}
          <label>
            <span>密码</span>
            <input id="auth-password" type="password" placeholder="请输入密码" />
          </label>
        </div>

        <button class="btn-primary stretch" data-action="submit-auth" ${state.busy ? 'disabled' : ''}>${state.authMode === 'login' ? '登录' : '注册并登录'}</button>
      </section>
    </section>
  `;
}

function renderHomeOptions() {
  const currentValue = state.selectedHomeId == null ? '' : String(state.selectedHomeId);
  const homeOptions = state.homes.map((home) => `
    <option value="${home.id}" ${String(home.id) === currentValue ? 'selected' : ''}>${safeText(home.title)}</option>
  `).join('');

  return `
    <option value="" ${currentValue === '' ? 'selected' : ''} ${state.homes.length ? 'disabled' : ''}>${state.homes.length ? '请选择家庭' : '还没有家庭'}</option>
    ${homeOptions}
    <option value="__create__">+ 新增家庭</option>
  `;
}

function renderRoomButtons() {
  const selectedRoomId = state.selectedRoomId;
  const roomButtons = state.rooms.map((room) => `
    <button class="room-chip ${Number(selectedRoomId) === room.id ? 'active' : ''}" data-action="select-room" data-room-id="${room.id}">
      ${safeText(room.title)}
    </button>
  `).join('');

  return `
    <button class="room-chip ${selectedRoomId === 'all' ? 'active' : ''}" data-action="select-room" data-room-id="all">全部房间</button>
    ${roomButtons}
    <button class="room-chip room-chip-add" data-action="create-room" ${state.selectedHomeId && !state.busy ? '' : 'disabled'}>+ 添加房间</button>
  `;
}

function renderOverview() {
  const currentHome = getSelectedHome();
  const currentRoom = getSelectedRoom();
  const visibleDevices = getVisibleDevices();

  if (!currentHome) {
    return `
      <section class="card panel empty-panel">
        <p class="eyebrow">Workspace</p>
        <h2>先创建一个家庭</h2>
        <p class="subtitle">你可以从顶部家庭下拉中直接新增，也可以在头像菜单里进入家庭管理。</p>
        <div class="entity-actions wrap">
          <button class="btn-primary" data-action="create-home" ${state.busy ? 'disabled' : ''}>新增家庭</button>
        </div>
      </section>
    `;
  }

  return `
    <section class="card panel overview-panel">
      <div class="overview-head">
        <div>
          <p class="eyebrow">Current Home</p>
          <h2>${safeText(currentHome.title)}</h2>
          <p class="subtitle">${safeText(currentHome.address || currentHome.description || '还没有补充家庭地址或描述。')}</p>
        </div>
        <div class="metric-row">
          <div class="metric-pill">
            <strong>${state.rooms.length}</strong>
            <span>房间</span>
          </div>
          <div class="metric-pill">
            <strong>${state.devices.length}</strong>
            <span>设备总数</span>
          </div>
          <div class="metric-pill">
            <strong>${visibleDevices.length}</strong>
            <span>${currentRoom ? '当前房间设备' : '当前可见设备'}</span>
          </div>
        </div>
      </div>
    </section>
  `;
}

function renderDeviceCards() {
  const devices = getVisibleDevices();
  if (!devices.length) {
    return '<p class="empty">当前筛选下没有设备。</p>';
  }

  return devices.map((device) => {
    const room = state.rooms.find((item) => item.id === device.room_id);
    return `
      <article class="device-card">
        <div class="device-top">
          <div>
            <div class="entity-title">${safeText(device.title)}</div>
            <div class="entity-meta">${safeText(device.device_type)} | ${safeText(room?.title || '未知房间')}</div>
          </div>
          <span class="badge ${device.is_on ? 'on' : 'off'}">${device.is_on ? '开启' : '关闭'}</span>
        </div>
        <p class="device-desc">${safeText(device.description || '暂无描述')}</p>
        <div class="entity-actions wrap">
          <button class="btn-primary" data-action="toggle-device" data-device-id="${device.id}">${device.is_on ? '关闭' : '开启'}</button>
          <button class="btn-ghost" data-action="edit-device" data-device-id="${device.id}">编辑</button>
          <button class="btn-danger" data-action="delete-device" data-device-id="${device.id}">删除</button>
        </div>
      </article>
    `;
  }).join('');
}

function renderDashboard() {
  const currentHome = getSelectedHome();

  app.innerHTML = `
    <header class="topbar topbar-dashboard">
      <div class="brand-block">
        <p class="eyebrow">Connected workspace</p>
        <h1>${safeText(window.BeeSoftIot?.appName || 'BeeSoftIot')}</h1>
      </div>

      <div class="workspace-actions">
        <label class="switcher-field">
          <span>家庭</span>
          <select data-action="change-home" ${state.busy ? 'disabled' : ''}>
            ${renderHomeOptions()}
          </select>
        </label>
        <button class="btn-danger toolbar-danger" data-action="delete-current-home" ${currentHome && !state.busy ? '' : 'disabled'}>Delete Home</button>

        <details class="user-menu">
          <summary class="user-trigger">
            <span class="user-avatar">${getAvatarMarkup()}</span>
            <span class="user-meta">
              <strong>${safeText(state.currentUser?.title || '未登录用户')}</strong>
              <small>${safeText(state.currentUser?.email || state.currentUser?.phone || '智能家居工作台')}</small>
            </span>
            <span class="user-caret">▾</span>
          </summary>

          <div class="user-dropdown">
            <button class="dropdown-btn" data-action="refresh-profile">刷新</button>
            <button class="dropdown-btn" data-action="manage-homes">管理家庭</button>
            <button class="dropdown-btn" data-action="manage-rooms" ${currentHome ? '' : 'disabled'}>管理房间</button>
            <button class="dropdown-btn dropdown-danger" data-action="logout">退出</button>
          </div>
        </details>
      </div>
    </header>

    ${renderStatus()}
    ${renderOverview()}

    <section class="card panel toolbar-panel">
      <div class="panel-head compact">
        <div>
          <p class="eyebrow">Rooms</p>
          <h2>${safeText(currentHome?.title || '请选择家庭')}</h2>
        </div>
      </div>
      <div class="room-toolbar">
        ${renderRoomButtons()}
        <button class="btn-danger toolbar-danger" data-action="delete-current-room" ${getSelectedRoom() && !state.busy ? '' : 'disabled'}>Delete Room</button>
      </div>
    </section>

    <section class="card panel">
      <div class="panel-head">
        <div>
          <p class="eyebrow">Devices</p>
          <h2>设备</h2>
        </div>
        <button class="btn-primary" data-action="create-device" ${currentHome && state.rooms.length && !state.busy ? '' : 'disabled'}>新增设备</button>
      </div>
      <div class="device-grid">${renderDeviceCards()}</div>
    </section>
  `;
}

function render() {
  if (!state.currentUser) {
    renderAuth();
    return;
  }
  renderDashboard();
}

function createDialogField(field) {
  const label = document.createElement('label');
  label.className = 'dialog-field';

  const title = document.createElement('span');
  title.textContent = field.label;
  label.appendChild(title);

  let control;
  if (field.type === 'textarea') {
    control = document.createElement('textarea');
    control.rows = field.rows || 4;
  } else if (field.type === 'select') {
    control = document.createElement('select');
    for (const option of field.options || []) {
      const optionElement = document.createElement('option');
      optionElement.value = String(option.value);
      optionElement.textContent = option.label;
      if (String(option.value) === String(field.value ?? '')) {
        optionElement.selected = true;
      }
      control.appendChild(optionElement);
    }
  } else {
    control = document.createElement('input');
    control.type = field.type || 'text';
    if (field.value != null) {
      control.value = String(field.value);
    }
  }

  control.name = field.name;
  control.placeholder = field.placeholder || '';
  control.required = Boolean(field.required);
  label.appendChild(control);

  return { label, control };
}

function openFormDialog({ title, description = '', confirmText = '确定', fields = [], danger = false }) {
  return new Promise((resolve) => {
    const overlay = document.createElement('div');
    overlay.className = 'dialog-backdrop';

    const dialog = document.createElement('div');
    dialog.className = 'dialog-card';

    const heading = document.createElement('h3');
    heading.className = 'dialog-title';
    heading.textContent = title;
    dialog.appendChild(heading);

    if (description) {
      const desc = document.createElement('p');
      desc.className = 'dialog-copy';
      desc.textContent = description;
      dialog.appendChild(desc);
    }

    const form = document.createElement('form');
    form.className = 'dialog-form';
    dialog.appendChild(form);

    const fieldControls = [];
    for (const field of fields) {
      const { label, control } = createDialogField(field);
      form.appendChild(label);
      fieldControls.push({ field, control });
    }

    const actions = document.createElement('div');
    actions.className = 'dialog-actions';

    const cancelButton = document.createElement('button');
    cancelButton.type = 'button';
    cancelButton.className = 'btn-ghost';
    cancelButton.textContent = '取消';

    const confirmButton = document.createElement('button');
    confirmButton.type = 'submit';
    confirmButton.className = danger ? 'btn-danger' : 'btn-primary';
    confirmButton.textContent = confirmText;

    actions.append(cancelButton, confirmButton);
    form.appendChild(actions);
    overlay.appendChild(dialog);
    document.body.appendChild(overlay);

    const cleanup = (result) => {
      document.removeEventListener('keydown', onKeyDown);
      overlay.remove();
      resolve(result);
    };

    const onKeyDown = (event) => {
      if (event.key === 'Escape') {
        cleanup(null);
      }
    };

    cancelButton.addEventListener('click', () => cleanup(null));
    overlay.addEventListener('click', (event) => {
      if (event.target === overlay) {
        cleanup(null);
      }
    });

    form.addEventListener('submit', (event) => {
      event.preventDefault();
      const values = {};

      for (const { field, control } of fieldControls) {
        const rawValue = control.value.trim();
        if (field.required && !rawValue) {
          control.focus();
          return;
        }

        if (field.type === 'number') {
          values[field.name] = rawValue ? Number(rawValue) : null;
        } else {
          values[field.name] = rawValue;
        }
      }

      cleanup(values);
    });

    document.addEventListener('keydown', onKeyDown);
    fieldControls[0]?.control.focus();
  });
}

function openManagementDialog({ title, description, emptyText, getItems, getItemTitle, getItemMeta, createText, onCreate, onEdit, onDelete }) {
  const overlay = document.createElement('div');
  overlay.className = 'dialog-backdrop';

  const dialog = document.createElement('div');
  dialog.className = 'dialog-card dialog-card-wide';

  const heading = document.createElement('h3');
  heading.className = 'dialog-title';
  heading.textContent = title;
  dialog.appendChild(heading);

  const desc = document.createElement('p');
  desc.className = 'dialog-copy';
  desc.textContent = description;
  dialog.appendChild(desc);

  const body = document.createElement('div');
  body.className = 'manager-list';
  dialog.appendChild(body);

  const footer = document.createElement('div');
  footer.className = 'dialog-actions';

  const closeButton = document.createElement('button');
  closeButton.type = 'button';
  closeButton.className = 'btn-ghost';
  closeButton.textContent = '关闭';

  const createButton = document.createElement('button');
  createButton.type = 'button';
  createButton.className = 'btn-primary';
  createButton.textContent = createText;

  footer.append(closeButton, createButton);
  dialog.appendChild(footer);
  overlay.appendChild(dialog);
  document.body.appendChild(overlay);

  const cleanup = () => {
    document.removeEventListener('keydown', onKeyDown);
    overlay.remove();
  };

  const renderList = () => {
    const items = getItems();
    if (!items.length) {
      body.innerHTML = `<p class="empty">${safeText(emptyText)}</p>`;
      return;
    }

    body.innerHTML = items.map((item) => `
      <article class="manager-item">
        <div>
          <div class="entity-title">${safeText(getItemTitle(item))}</div>
          <div class="entity-meta">${safeText(getItemMeta(item))}</div>
        </div>
        <div class="entity-actions">
          <button class="btn-ghost" data-role="edit" data-id="${item.id}">编辑</button>
          <button class="btn-danger" data-role="delete" data-id="${item.id}">删除</button>
        </div>
      </article>
    `).join('');
  };

  const runAction = async (action) => {
    try {
      dialog.classList.add('is-busy');
      await action();
      renderList();
    } finally {
      dialog.classList.remove('is-busy');
    }
  };

  const onKeyDown = (event) => {
    if (event.key === 'Escape') cleanup();
  };

  closeButton.addEventListener('click', cleanup);
  createButton.addEventListener('click', () => runAction(onCreate));
  body.addEventListener('click', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement)) return;

    const id = Number(target.dataset.id);
    if (!id) return;

    if (target.dataset.role === 'edit') {
      runAction(() => onEdit(id));
    }

    if (target.dataset.role === 'delete') {
      runAction(() => onDelete(id));
    }
  });
  overlay.addEventListener('click', (event) => {
    if (event.target === overlay) cleanup();
  });

  document.addEventListener('keydown', onKeyDown);
  renderList();
}

function confirmDialog(title, description, confirmText = '确定') {
  return openFormDialog({
    title,
    description,
    confirmText,
    danger: true,
    fields: []
  }).then((result) => Boolean(result));
}

async function handleAuthSubmit() {
  const account = document.getElementById('auth-account')?.value.trim() || '';
  const title = document.getElementById('auth-title')?.value.trim() || '';
  const email = document.getElementById('auth-email')?.value.trim() || '';
  const password = document.getElementById('auth-password')?.value.trim() || '';
  const avatarUrl = document.getElementById('auth-avatar-url')?.value.trim() || '';

  const identity = state.authMode === 'login' ? account : title;
  if (!identity || !password) {
    setError(state.authMode === 'login' ? '账号和密码不能为空。' : '用户名和密码不能为空。');
    render();
    return;
  }

  setBusy(true);
  setError('');
  setNotice('');
  render();

  try {
    const path = state.authMode === 'login' ? '/api/auth/login' : '/api/auth/register';
    const body = state.authMode === 'login'
      ? { account, password }
      : { title, email: email || null, avatar_url: avatarUrl || null, password };

    const data = await apiRequest(path, { method: 'POST', body });
    state.currentUser = data.user;
    state.authToken = data.token || '';
    state.selectedHomeId = null;
    state.selectedRoomId = 'all';
    saveCurrentUser();
    setNotice(state.authMode === 'login' ? '登录成功。' : '注册成功，已自动登录。');
    await refreshDashboard();
  } catch (error) {
    setError(error.message);
    setBusy(false);
    render();
  }
}

async function createHome() {
  const values = await openFormDialog({
    title: '新增家庭',
    description: '创建一个新的家庭空间。',
    confirmText: '创建家庭',
    fields: [
      { name: 'title', label: '家庭名称', required: true, placeholder: '例如：上海的家' },
      { name: 'address', label: '家庭地址', placeholder: '可留空' },
      { name: 'description', label: '家庭描述', type: 'textarea', placeholder: '可留空' }
    ]
  });
  if (!values) return;

  const createdHome = await apiRequest('/api/homes', {
    method: 'POST',
    body: {
      title: values.title,
      address: values.address || null,
      description: values.description || null,
      user_id: state.currentUser.id
    }
  });

  setNotice('家庭已创建。');
  if (createdHome?.id) {
    state.homes = [
      createdHome,
      ...state.homes.filter((item) => item.id !== createdHome.id)
    ];
    state.selectedHomeId = createdHome.id;
    state.selectedRoomId = 'all';
    state.rooms = [];
    state.devices = [];
  }
  await loadRooms();
  await loadDevices();
  render();
}

async function editHome(homeId) {
  const home = state.homes.find((item) => item.id === homeId);
  if (!home) return;

  const values = await openFormDialog({
    title: '编辑家庭',
    description: '更新家庭的名称和说明。',
    confirmText: '保存修改',
    fields: [
      { name: 'title', label: '家庭名称', required: true, value: home.title },
      { name: 'address', label: '家庭地址', value: home.address || '' },
      { name: 'description', label: '家庭描述', type: 'textarea', value: home.description || '' }
    ]
  });
  if (!values) return;

  await apiRequest(`/api/homes/${homeId}`, {
    method: 'PUT',
    body: {
      title: values.title,
      address: values.address || null,
      description: values.description || null
    }
  });

  setNotice('家庭已更新。');
  await loadDevices();
  render();
}

async function deleteHome(homeId) {
  const confirmed = await confirmDialog('删除家庭', '删除家庭会同时删除该家庭下的房间和设备，确定继续吗？', '确认删除');
  if (!confirmed) return;

  await apiRequest(`/api/homes/${homeId}`, { method: 'DELETE' });
  if (state.selectedHomeId === homeId) {
    state.selectedHomeId = null;
    state.selectedRoomId = 'all';
  }
  setNotice('家庭已删除。');
  await refreshDashboard();
}

async function createRoom() {
  if (!state.selectedHomeId) return;

  const values = await openFormDialog({
    title: '新增房间',
    description: '为当前家庭添加一个房间。',
    confirmText: '创建房间',
    fields: [
      { name: 'title', label: '房间名称', required: true, placeholder: '例如：客厅' },
      { name: 'room_type', label: '房间类型', placeholder: '例如：living_room / bedroom' },
      { name: 'description', label: '房间描述', type: 'textarea', placeholder: '可留空' }
    ]
  });
  if (!values) return;

  const createdRoom = await apiRequest('/api/rooms', {
    method: 'POST',
    body: {
      home_id: state.selectedHomeId,
      title: values.title,
      room_type: values.room_type || null,
      description: values.description || null
    }
  });

  setNotice('房间已创建。');
  if (createdRoom?.id) {
    state.rooms = [
      createdRoom,
      ...state.rooms.filter((item) => item.id !== createdRoom.id)
    ];
    state.selectedRoomId = createdRoom.id;
  }
  await refreshDashboard();
}

async function editRoom(roomId) {
  const room = state.rooms.find((item) => item.id === roomId);
  if (!room) return;

  const values = await openFormDialog({
    title: '编辑房间',
    description: '更新房间信息。',
    confirmText: '保存修改',
    fields: [
      { name: 'title', label: '房间名称', required: true, value: room.title },
      { name: 'room_type', label: '房间类型', value: room.room_type || room.type_field || '' },
      { name: 'description', label: '房间描述', type: 'textarea', value: room.description || '' }
    ]
  });
  if (!values) return;

  await apiRequest(`/api/rooms/${roomId}`, {
    method: 'PUT',
    body: {
      title: values.title,
      room_type: values.room_type || null,
      description: values.description || null
    }
  });

  setNotice('房间已更新。');
  await refreshDashboard();
}

async function deleteRoom(roomId) {
  const confirmed = await confirmDialog('删除房间', '删除房间会同时删除房间内设备，确定继续吗？', '确认删除');
  if (!confirmed) return;

  await apiRequest(`/api/rooms/${roomId}`, { method: 'DELETE' });
  if (Number(state.selectedRoomId) === roomId) {
    state.selectedRoomId = 'all';
  }
  setNotice('房间已删除。');
  await refreshDashboard();
}

async function createDevice() {
  if (!state.rooms.length) {
    setError('请先创建房间。');
    render();
    return;
  }

  const defaultRoom = state.selectedRoomId === 'all' ? state.rooms[0].id : Number(state.selectedRoomId);
  const values = await openFormDialog({
    title: '新增设备',
    description: '为当前家庭创建一个设备。',
    confirmText: '创建设备',
    fields: [
      { name: 'title', label: '设备名称', required: true, placeholder: '例如：客厅主灯' },
      { name: 'device_type', label: '设备类型', value: 'light', placeholder: '例如：light / sensor / switch' },
      { name: 'description', label: '设备描述', type: 'textarea', placeholder: '可留空' },
      {
        name: 'room_id',
        label: '所属房间',
        type: 'select',
        value: defaultRoom,
        options: state.rooms.map((room) => ({ value: room.id, label: `${room.title} (ID: ${room.id})` }))
      }
    ]
  });
  if (!values) return;

  await apiRequest('/api/devices', {
    method: 'POST',
    body: {
      room_id: Number(values.room_id),
      title: values.title,
      device_type: values.device_type,
      description: values.description || null,
      is_on: false
    }
  });

  setNotice('设备已创建。');
  await refreshDashboard();
}

async function editDevice(deviceId) {
  const device = state.devices.find((item) => item.id === deviceId);
  if (!device) return;

  const values = await openFormDialog({
    title: '编辑设备',
    description: '更新设备信息。',
    confirmText: '保存修改',
    fields: [
      { name: 'title', label: '设备名称', required: true, value: device.title },
      { name: 'device_type', label: '设备类型', value: device.device_type },
      { name: 'description', label: '设备描述', type: 'textarea', value: device.description || '' },
      {
        name: 'room_id',
        label: '所属房间',
        type: 'select',
        value: device.room_id,
        options: state.rooms.map((room) => ({ value: room.id, label: `${room.title} (ID: ${room.id})` }))
      }
    ]
  });
  if (!values) return;

  await apiRequest(`/api/devices/${deviceId}`, {
    method: 'PUT',
    body: {
      title: values.title,
      device_type: values.device_type,
      description: values.description || null,
      room_id: Number(values.room_id),
      is_on: device.is_on
    }
  });

  setNotice('设备已更新。');
  await refreshDashboard();
}

async function toggleDevice(deviceId) {
  const device = state.devices.find((item) => item.id === deviceId);
  if (!device) return;

  await apiRequest(`/api/devices/${deviceId}`, {
    method: 'PUT',
    body: {
      is_on: !device.is_on
    }
  });

  setNotice(`设备已${device.is_on ? '关闭' : '开启'}。`);
  await refreshDashboard();
}

async function deleteDevice(deviceId) {
  const confirmed = await confirmDialog('删除设备', '确定删除这个设备吗？', '确认删除');
  if (!confirmed) return;

  await apiRequest(`/api/devices/${deviceId}`, { method: 'DELETE' });
  setNotice('设备已删除。');
  await refreshDashboard();
}

function openHomeManager() {
  openManagementDialog({
    title: '管理家庭',
    description: '在这里维护你的家庭列表，也可以新增家庭。',
    emptyText: '还没有家庭，先创建一个。',
    createText: '新增家庭',
    getItems: () => state.homes,
    getItemTitle: (home) => home.title,
    getItemMeta: (home) => home.address || home.description || '暂无地址和描述',
    onCreate: createHome,
    onEdit: editHome,
    onDelete: deleteHome
  });
}

function openRoomManager() {
  if (!state.selectedHomeId) {
    setError('请先选择一个家庭。');
    render();
    return;
  }

  openManagementDialog({
    title: '管理房间',
    description: `当前家庭：${getSelectedHome()?.title || ''}`,
    emptyText: '当前家庭还没有房间，先创建一个。',
    createText: '新增房间',
    getItems: () => state.rooms,
    getItemTitle: (room) => room.title,
    getItemMeta: (room) => room.room_type || room.description || '暂无类型和描述',
    onCreate: createRoom,
    onEdit: editRoom,
    onDelete: deleteRoom
  });
}

app.addEventListener('click', async (event) => {
  const target = event.target;
  if (!(target instanceof HTMLElement)) return;

  const actionElement = target.closest('[data-action]');
  if (!(actionElement instanceof HTMLElement)) return;

  const action = actionElement.dataset.action;
  if (!action || state.busy && action !== 'switch-auth') return;

  try {
    if (action === 'switch-auth') {
      state.authMode = actionElement.dataset.mode === 'register' ? 'register' : 'login';
      setError('');
      setNotice('');
      render();
      return;
    }

    if (action === 'submit-auth') {
      await handleAuthSubmit();
      return;
    }

    if (action === 'logout') {
      state.currentUser = null;
      state.authToken = '';
      state.selectedHomeId = null;
      state.selectedRoomId = 'all';
      state.homes = [];
      state.rooms = [];
      state.devices = [];
      setError('');
      setNotice('已退出登录。');
      saveCurrentUser();
      render();
      return;
    }

    if (action === 'refresh-profile') {
      setNotice('已开始刷新。');
      await refreshDashboard();
      return;
    }

    if (action === 'manage-homes') {
      openHomeManager();
      return;
    }

    if (action === 'manage-rooms') {
      openRoomManager();
      return;
    }

    if (action === 'delete-current-home') {
      if (state.selectedHomeId) {
        setBusy(true);
        render();
        await deleteHome(state.selectedHomeId);
      }
      return;
    }

    if (action === 'delete-current-room') {
      const selectedRoom = getSelectedRoom();
      if (selectedRoom) {
        setBusy(true);
        render();
        await deleteRoom(selectedRoom.id);
      }
      return;
    }

    if (action === 'select-room') {
      state.selectedRoomId = actionElement.dataset.roomId === 'all' ? 'all' : Number(actionElement.dataset.roomId);
      await loadDevices();
      render();
      return;
    }

    setBusy(true);
    setError('');
    setNotice('');
    render();

    if (action === 'create-home') await createHome();
    if (action === 'create-room') await createRoom();
    if (action === 'create-device') await createDevice();
    if (action === 'edit-device') await editDevice(Number(actionElement.dataset.deviceId));
    if (action === 'toggle-device') await toggleDevice(Number(actionElement.dataset.deviceId));
    if (action === 'delete-device') await deleteDevice(Number(actionElement.dataset.deviceId));
  } catch (error) {
    setError(error.message || '操作失败');
    render();
  } finally {
    setBusy(false);
    render();
  }
});

app.addEventListener('change', async (event) => {
  const target = event.target;
  if (!(target instanceof HTMLSelectElement)) return;
  if (target.dataset.action !== 'change-home') return;

  try {
    if (target.value === '__create__') {
      setBusy(true);
      render();
      await createHome();
      return;
    }

    state.selectedHomeId = target.value ? Number(target.value) : null;
    state.selectedRoomId = 'all';
    await refreshDashboard();
  } catch (error) {
    setError(error.message || '切换家庭失败');
    render();
  } finally {
    setBusy(false);
    render();
  }
});

app.addEventListener('keydown', async (event) => {
  if (event.key === 'Enter' && !state.currentUser && !state.busy) {
    await handleAuthSubmit();
  }
});

async function bootstrap() {
  loadCurrentUser();
  render();

  if (state.currentUser) {
    setNotice('已恢复本地登录状态。');
    await refreshDashboard();
  }
}

bootstrap();
