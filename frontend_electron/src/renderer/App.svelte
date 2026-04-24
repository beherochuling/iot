<script>
  import { onMount } from 'svelte';

  const STORAGE_KEY = 'beesoft.iot.session';
  const appMeta = window.BeeSoftIot || {
    appName: 'BeeSoftIot',
    platform: 'web',
    apiBaseUrl: 'http://localhost:8080'
  };

  let authMode = 'login';
  let currentUser = null;
  let authToken = '';
  let selectedHomeId = null;
  let selectedRoomId = 'all';
  let homes = [];
  let rooms = [];
  let devices = [];
  let busy = false;
  let error = '';
  let notice = '';
  let menuOpen = false;
  let managerType = null;
  let modal = null;
  let modalResolver = null;

  let loginAccount = '';
  let loginPassword = '';
  let registerTitle = '';
  let registerEmail = '';
  let registerPassword = '';

  const API_BASE = appMeta.apiBaseUrl || 'http://localhost:8080';

  $: currentHome = homes.find((item) => item.id === selectedHomeId) || null;
  $: currentRoom = rooms.find((item) => item.id === Number(selectedRoomId)) || null;
  $: visibleDevices = selectedRoomId === 'all'
    ? devices
    : devices.filter((item) => item.room_id === Number(selectedRoomId));

  function avatarText(user = currentUser) {
    return (user?.title || 'B').trim().charAt(0).toUpperCase() || 'B';
  }

  function saveSession() {
    if (currentUser && authToken) {
      localStorage.setItem(STORAGE_KEY, JSON.stringify({ user: currentUser, token: authToken }));
    } else {
      localStorage.removeItem(STORAGE_KEY);
    }
  }

  function loadSession() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      const parsed = raw ? JSON.parse(raw) : null;
      if (parsed?.user && parsed?.token) {
        currentUser = parsed.user;
        authToken = parsed.token;
      }
    } catch {
      currentUser = null;
      authToken = '';
    }
  }

  function resetSession() {
    currentUser = null;
    authToken = '';
    selectedHomeId = null;
    selectedRoomId = 'all';
    homes = [];
    rooms = [];
    devices = [];
    saveSession();
  }

  async function apiRequest(path, options = {}) {
    const headers = {
      'Content-Type': 'application/json',
      ...(options.headers || {})
    };

    if (authToken) {
      headers.Authorization = `Bearer ${authToken}`;
    }

    const response = await fetch(`${API_BASE}${path}`, {
      method: options.method || 'GET',
      cache: 'no-store',
      headers,
      body: options.body ? JSON.stringify(options.body) : undefined
    });

    const result = await response.json().catch(() => ({
      success: false,
      message: 'invalid server response'
    }));

    if (response.status === 401) {
      resetSession();
    }

    if (!response.ok || result.success === false) {
      throw new Error(result.message || `request failed: ${response.status}`);
    }

    return result.data;
  }

  function extractList(payload) {
    if (Array.isArray(payload)) return payload;
    if (Array.isArray(payload?.data)) return payload.data;
    if (Array.isArray(payload?.items)) return payload.items;
    return [];
  }

  async function loadHomes() {
    if (!currentUser) return;
    const data = await apiRequest('/api/homes?per_page=100');
    homes = extractList(data);
    if (!homes.some((item) => item.id === selectedHomeId)) {
      selectedHomeId = homes[0]?.id ?? null;
    }
  }

  async function loadRooms() {
    if (!currentUser || !selectedHomeId) {
      rooms = [];
      selectedRoomId = 'all';
      return;
    }

    const data = await apiRequest(`/api/rooms?home_id=${selectedHomeId}&per_page=100`);
    rooms = extractList(data);
    if (selectedRoomId !== 'all' && !rooms.some((item) => item.id === Number(selectedRoomId))) {
      selectedRoomId = 'all';
    }
  }

  async function loadDevices() {
    if (!currentUser || !selectedHomeId) {
      devices = [];
      return;
    }

    const query = selectedRoomId === 'all'
      ? `/api/devices?home_id=${selectedHomeId}&per_page=100`
      : `/api/devices?home_id=${selectedHomeId}&room_id=${selectedRoomId}&per_page=100`;
    const data = await apiRequest(query);
    devices = extractList(data);
  }

  async function refreshDashboard() {
    if (!currentUser) return;
    busy = true;
    error = '';
    try {
      await loadHomes();
      await loadRooms();
      await loadDevices();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  function openFormModal(config) {
    return new Promise((resolve) => {
      modalResolver = resolve;
      modal = {
        type: 'form',
        title: config.title,
        description: config.description || '',
        confirmText: config.confirmText || '保存',
        danger: Boolean(config.danger),
        fields: config.fields || [],
        values: Object.fromEntries((config.fields || []).map((field) => [field.name, field.value ?? '']))
      };
    });
  }

  function openConfirmModal(config) {
    return new Promise((resolve) => {
      modalResolver = resolve;
      modal = {
        type: 'confirm',
        title: config.title,
        description: config.description || '',
        confirmText: config.confirmText || '确定',
        danger: true
      };
    });
  }

  function closeModal(result = null) {
    if (modalResolver) {
      modalResolver(result);
    }
    modalResolver = null;
    modal = null;
  }

  function switchAuth(mode) {
    authMode = mode;
    error = '';
    notice = '';
  }

  async function handleAuthSubmit() {
    const isLogin = authMode === 'login';
    const identity = isLogin ? loginAccount.trim() : registerTitle.trim();
    const password = isLogin ? loginPassword.trim() : registerPassword.trim();

    if (!identity || !password) {
      error = isLogin ? '账号和密码不能为空。' : '用户名和密码不能为空。';
      return;
    }

    busy = true;
    error = '';
    notice = '';

    try {
      const data = await apiRequest(isLogin ? '/api/auth/login' : '/api/auth/register', {
        method: 'POST',
        body: isLogin
          ? { account: loginAccount.trim(), password: loginPassword }
          : {
              title: registerTitle.trim(),
              email: registerEmail.trim() || null,
              password: registerPassword
            }
      });

      currentUser = data.user;
      authToken = data.token || '';
      selectedHomeId = null;
      selectedRoomId = 'all';
      saveSession();
      notice = isLogin ? '登录成功。' : '注册成功，已自动登录。';
      menuOpen = false;
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function createHome() {
    const values = await openFormModal({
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

    busy = true;
    error = '';
    try {
      const createdHome = await apiRequest('/api/homes', {
        method: 'POST',
        body: {
          title: values.title,
          address: values.address || null,
          description: values.description || null
        }
      });
      notice = '家庭已创建。';
      if (createdHome?.id) {
        homes = [createdHome, ...homes.filter((item) => item.id !== createdHome.id)];
        selectedHomeId = createdHome.id;
        selectedRoomId = 'all';
      }
      await loadRooms();
      await loadDevices();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function editHome(home) {
    const values = await openFormModal({
      title: '编辑家庭',
      description: '更新家庭信息。',
      confirmText: '保存修改',
      fields: [
        { name: 'title', label: '家庭名称', required: true, value: home.title },
        { name: 'address', label: '家庭地址', value: home.address || '' },
        { name: 'description', label: '家庭描述', type: 'textarea', value: home.description || '' }
      ]
    });
    if (!values) return;

    busy = true;
    error = '';
    try {
      await apiRequest(`/api/homes/${home.id}`, {
        method: 'PUT',
        body: {
          title: values.title,
          address: values.address || null,
          description: values.description || null
        }
      });
      notice = '家庭已更新。';
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function deleteHome(homeId) {
    const confirmed = await openConfirmModal({
      title: '删除家庭',
      description: '删除家庭会同时删除其下的房间和设备，确认继续吗？',
      confirmText: '确认删除'
    });
    if (!confirmed) return;

    busy = true;
    error = '';
    try {
      await apiRequest(`/api/homes/${homeId}`, { method: 'DELETE' });
      notice = '家庭已删除。';
      if (selectedHomeId === homeId) {
        selectedHomeId = null;
        selectedRoomId = 'all';
      }
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function createRoom() {
    if (!selectedHomeId) {
      error = '请先选择家庭。';
      return;
    }

    const values = await openFormModal({
      title: '新增房间',
      description: '为当前家庭添加一个房间。',
      confirmText: '创建房间',
      fields: [
        { name: 'title', label: '房间名称', required: true, placeholder: '例如：客厅' },
        { name: 'room_type', label: '房间类型', placeholder: '例如：living_room' },
        { name: 'description', label: '房间描述', type: 'textarea', placeholder: '可留空' }
      ]
    });
    if (!values) return;

    busy = true;
    error = '';
    try {
      const createdRoom = await apiRequest('/api/rooms', {
        method: 'POST',
        body: {
          home_id: selectedHomeId,
          title: values.title,
          room_type: values.room_type || null,
          description: values.description || null
        }
      });
      notice = '房间已创建。';
      if (createdRoom?.id) {
        rooms = [createdRoom, ...rooms.filter((item) => item.id !== createdRoom.id)];
        selectedRoomId = createdRoom.id;
      }
      await loadDevices();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function editRoom(room) {
    const values = await openFormModal({
      title: '编辑房间',
      description: '更新房间信息。',
      confirmText: '保存修改',
      fields: [
        { name: 'title', label: '房间名称', required: true, value: room.title },
        { name: 'room_type', label: '房间类型', value: room.room_type || room.type || '' },
        { name: 'description', label: '房间描述', type: 'textarea', value: room.description || '' }
      ]
    });
    if (!values) return;

    busy = true;
    error = '';
    try {
      await apiRequest(`/api/rooms/${room.id}`, {
        method: 'PUT',
        body: {
          title: values.title,
          room_type: values.room_type || null,
          description: values.description || null
        }
      });
      notice = '房间已更新。';
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function deleteRoom(roomId) {
    const confirmed = await openConfirmModal({
      title: '删除房间',
      description: '删除房间会同时删除其下设备，确认继续吗？',
      confirmText: '确认删除'
    });
    if (!confirmed) return;

    busy = true;
    error = '';
    try {
      await apiRequest(`/api/rooms/${roomId}`, { method: 'DELETE' });
      notice = '房间已删除。';
      if (Number(selectedRoomId) === roomId) {
        selectedRoomId = 'all';
      }
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function createDevice() {
    if (!rooms.length) {
      error = '请先创建房间。';
      return;
    }

    const defaultRoom = selectedRoomId === 'all' ? rooms[0]?.id : Number(selectedRoomId);
    const values = await openFormModal({
      title: '新增设备',
      description: '为当前家庭创建一个设备。',
      confirmText: '创建设备',
      fields: [
        { name: 'title', label: '设备名称', required: true, placeholder: '例如：客厅主灯' },
        { name: 'device_type', label: '设备类型', value: 'light' },
        { name: 'description', label: '设备描述', type: 'textarea', placeholder: '可留空' },
        {
          name: 'room_id',
          label: '所属房间',
          type: 'select',
          value: defaultRoom,
          options: rooms.map((room) => ({ value: room.id, label: room.title }))
        }
      ]
    });
    if (!values) return;

    busy = true;
    error = '';
    try {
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
      notice = '设备已创建。';
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function editDevice(device) {
    const values = await openFormModal({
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
          options: rooms.map((room) => ({ value: room.id, label: room.title }))
        }
      ]
    });
    if (!values) return;

    busy = true;
    error = '';
    try {
      await apiRequest(`/api/devices/${device.id}`, {
        method: 'PUT',
        body: {
          room_id: Number(values.room_id),
          title: values.title,
          device_type: values.device_type,
          description: values.description || null
        }
      });
      notice = '设备已更新。';
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function toggleDevice(device) {
    busy = true;
    error = '';
    try {
      await apiRequest(`/api/devices/${device.id}`, {
        method: 'PUT',
        body: { is_on: !device.is_on }
      });
      notice = device.is_on ? '设备已关闭。' : '设备已开启。';
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  async function deleteDevice(deviceId) {
    const confirmed = await openConfirmModal({
      title: '删除设备',
      description: '确认删除这个设备吗？',
      confirmText: '确认删除'
    });
    if (!confirmed) return;

    busy = true;
    error = '';
    try {
      await apiRequest(`/api/devices/${deviceId}`, { method: 'DELETE' });
      notice = '设备已删除。';
      await refreshDashboard();
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }

  function handleLogout() {
    resetSession();
    notice = '已退出登录。';
    menuOpen = false;
  }

  onMount(async () => {
    loadSession();
    if (currentUser && authToken) {
      notice = '已恢复本地登录状态。';
      await refreshDashboard();
    }
  });
</script>

<svelte:head>
  <title>BeeSoftIot</title>
</svelte:head>

{#if !currentUser}
  <section class="auth-shell">
    <div class="auth-hero">
      <h1>BeeSoftIOT</h1>
    </div>

    <section class="card auth-card">
      <div class="tabs">
        <button class:active={authMode === 'login'} class="tab-btn" on:click={() => switchAuth('login')}>登录</button>
        <button class:active={authMode === 'register'} class="tab-btn" on:click={() => switchAuth('register')}>注册</button>
      </div>

      {#if error}
        <p class="status error">{error}</p>
      {/if}
      {#if notice}
        <p class="status success">{notice}</p>
      {/if}
      {#if busy}
        <p class="status info">正在同步后端数据...</p>
      {/if}

      <div class="form-grid">
        {#if authMode === 'login'}
          <label>
            <span>账号</span>
            <input bind:value={loginAccount} placeholder="用户名或邮箱" />
          </label>
        {:else}
          <label>
            <span>用户名</span>
            <input bind:value={registerTitle} placeholder="例如：beesoft" />
          </label>
          <label>
            <span>邮箱（可选）</span>
            <input bind:value={registerEmail} placeholder="例如：me@example.com" />
          </label>
        {/if}

        {#if authMode === 'login'}
          <label>
            <span>密码</span>
            <input bind:value={loginPassword} type="password" placeholder="请输入密码" />
          </label>
        {:else}
          <label>
            <span>密码</span>
            <input bind:value={registerPassword} type="password" placeholder="请输入密码" />
          </label>
        {/if}
      </div>

      <div class="auth-submit">
        <button class="btn-primary stretch" disabled={busy} on:click={handleAuthSubmit}>
          {authMode === 'login' ? '登录' : '注册并登录'}
        </button>
      </div>
    </section>
  </section>
{:else}
  <section class="dashboard-shell">
    <header class="topbar card">
      <div class="toolbar toolbar-single-row">
        <div class="room-toolbar compact">
          <div class="chip-row">
            <button class:selected={selectedRoomId === 'all'} class="chip" on:click={async () => { selectedRoomId = 'all'; await loadDevices(); }}>
              全部
            </button>
            {#each rooms as room}
              <button
                class:selected={Number(selectedRoomId) === room.id}
                class="chip"
                on:click={async () => { selectedRoomId = room.id; await loadDevices(); }}
              >
                {room.title}
              </button>
            {/each}
          </div>
        </div>

        <div class="toolbar-right">
          <label class="select-field compact">
            <select bind:value={selectedHomeId} disabled={busy} on:change={async () => { selectedRoomId = 'all'; await refreshDashboard(); }}>
              {#if homes.length === 0}
                <option value={null}>还没有家庭</option>
              {/if}
              {#each homes as home}
                <option value={home.id}>{home.title}</option>
              {/each}
            </select>
          </label>

          <div class="user-menu-wrap">
            <button class="user-trigger" on:click={() => (menuOpen = !menuOpen)}>
              <span class="avatar-shell">
                {#if currentUser.avatar_url}
                  <img class="avatar-image" src={currentUser.avatar_url} alt={currentUser.title} />
                {:else}
                  <span class="avatar-fallback">{avatarText()}</span>
                {/if}
              </span>
              <span class="user-copy">
                <strong>{currentUser.title}</strong>
                <small>{currentUser.email || currentUser.phone || '智能家居工作台'}</small>
              </span>
            </button>

            {#if menuOpen}
              <div class="dropdown-panel">
                <button class="dropdown-btn" on:click={async () => { menuOpen = false; await refreshDashboard(); }}>刷新</button>
                <button class="dropdown-btn" on:click={() => { managerType = 'homes'; menuOpen = false; }}>管理家庭</button>
                <button class="dropdown-btn" on:click={() => { managerType = 'rooms'; menuOpen = false; }}>管理房间</button>
                <button class="dropdown-btn danger" on:click={handleLogout}>退出</button>
              </div>
            {/if}
          </div>
        </div>
      </div>
    </header>

    {#if error}
      <p class="status error">{error}</p>
    {/if}
    {#if notice}
      <p class="status success">{notice}</p>
    {/if}
    {#if busy}
      <p class="status info">正在同步后端数据...</p>
    {/if}

    <section class="card devices-panel">
      <div class="section-head">
        <div>
          <p class="eyebrow">Devices</p>
          <h2>{currentRoom ? `${currentRoom.title} 设备` : '全部设备'}</h2>
          <p class="subtitle">
            {#if !currentHome}
              先创建或选择一个家庭。
            {:else if currentRoom}
              当前仅展示所选房间下的设备。
            {:else}
              当前展示该家庭下所有设备。
            {/if}
          </p>
        </div>
        <button class="btn-primary" disabled={busy || !currentHome} on:click={createDevice}>新增设备</button>
      </div>

      {#if !currentHome}
        <p class="empty">还没有家庭，先创建一个家庭后再添加设备。</p>
      {:else if visibleDevices.length === 0}
        <p class="empty">当前筛选下没有设备。</p>
      {:else}
        <div class="device-grid">
          {#each visibleDevices as device}
            <article class="device-card">
              <div class="device-head">
                <div>
                  <div class="device-title">{device.title}</div>
                  <div class="device-meta">
                    {device.device_type}
                    {#if rooms.find((room) => room.id === device.room_id)}
                      · {rooms.find((room) => room.id === device.room_id).title}
                    {/if}
                  </div>
                </div>
                <span class:off={!device.is_on} class="badge">{device.is_on ? '开启' : '关闭'}</span>
              </div>

              <p class="subtitle">{device.description || '暂无描述'}</p>

              <div class="inline-actions">
                <button class="btn-primary" disabled={busy} on:click={() => toggleDevice(device)}>
                  {device.is_on ? '关闭' : '开启'}
                </button>
                <button class="btn-ghost" disabled={busy} on:click={() => editDevice(device)}>编辑</button>
                <button class="btn-danger" disabled={busy} on:click={() => deleteDevice(device.id)}>删除</button>
              </div>
            </article>
          {/each}
        </div>
      {/if}
    </section>
  </section>
{/if}

{#if managerType}
  <div
    class="overlay"
    role="presentation"
    tabindex="-1"
    on:click={() => (managerType = null)}
    on:keydown={(event) => event.key === 'Escape' && (managerType = null)}
  >
    <section
      class="manager-card card"
      role="dialog"
      aria-modal="true"
      tabindex="-1"
      on:click|stopPropagation
      on:keydown|stopPropagation
    >
      <div class="section-head">
        <div>
          <p class="eyebrow">{managerType === 'homes' ? 'Homes' : 'Rooms'}</p>
          <h2>{managerType === 'homes' ? '管理家庭' : '管理房间'}</h2>
        </div>
        <button class="btn-ghost" on:click={() => (managerType = null)}>关闭</button>
      </div>

      <div class="stack">
        {#if managerType === 'homes'}
          <button class="btn-primary" disabled={busy} on:click={createHome}>新增家庭</button>
          {#each homes as home}
            <article class="manager-row">
              <div>
                <strong>{home.title}</strong>
                <p>{home.address || home.description || '暂无补充信息'}</p>
              </div>
              <div class="inline-actions">
                <button class="btn-ghost" disabled={busy} on:click={() => editHome(home)}>编辑</button>
                <button class="btn-danger" disabled={busy} on:click={() => deleteHome(home.id)}>删除</button>
              </div>
            </article>
          {/each}
        {:else}
          <button class="btn-primary" disabled={busy || !currentHome} on:click={createRoom}>新增房间</button>
          {#each rooms as room}
            <article class="manager-row">
              <div>
                <strong>{room.title}</strong>
                <p>{room.description || room.room_type || '暂无补充信息'}</p>
              </div>
              <div class="inline-actions">
                <button class="btn-ghost" disabled={busy} on:click={() => editRoom(room)}>编辑</button>
                <button class="btn-danger" disabled={busy} on:click={() => deleteRoom(room.id)}>删除</button>
              </div>
            </article>
          {/each}
        {/if}
      </div>
    </section>
  </div>
{/if}

{#if modal}
  <div
    class="overlay"
    role="presentation"
    tabindex="-1"
    on:click={() => closeModal(null)}
    on:keydown={(event) => event.key === 'Escape' && closeModal(null)}
  >
    <section
      class="modal-card card"
      role="dialog"
      aria-modal="true"
      tabindex="-1"
      on:click|stopPropagation
      on:keydown|stopPropagation
    >
      <div class="section-head">
        <div>
          <p class="eyebrow">Action</p>
          <h2>{modal.title}</h2>
        </div>
        <button class="btn-ghost" on:click={() => closeModal(null)}>关闭</button>
      </div>

      {#if modal.description}
        <p class="subtitle">{modal.description}</p>
      {/if}

      {#if modal.type === 'form'}
        <div class="form-grid">
          {#each modal.fields as field}
            <label>
              <span>{field.label}</span>
              {#if field.type === 'textarea'}
                <textarea bind:value={modal.values[field.name]} placeholder={field.placeholder || ''}></textarea>
              {:else if field.type === 'select'}
                <select bind:value={modal.values[field.name]}>
                  {#each field.options || [] as option}
                    <option value={option.value}>{option.label}</option>
                  {/each}
                </select>
              {:else}
                <input bind:value={modal.values[field.name]} placeholder={field.placeholder || ''} />
              {/if}
            </label>
          {/each}
        </div>
      {/if}

      <div class="inline-actions end">
        <button class="btn-ghost" on:click={() => closeModal(null)}>取消</button>
        <button
          class={modal.danger ? 'btn-danger' : 'btn-primary'}
          on:click={() => closeModal(modal.type === 'form' ? modal.values : true)}
        >
          {modal.confirmText}
        </button>
      </div>
    </section>
  </div>
{/if}
