// --- State ---
let config = { groups: [] };
let editMode = false;
let selectedIdx = -1;

// --- API ---
async function api(path, options = {}) {
  const res = await fetch(path, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  if (res.status === 204) return {};
  return res.json();
}

async function sendUDP(ip, port, cmd) {
  try {
    const data = await api("/api/send", {
      method: "POST",
      body: JSON.stringify({ ip, port, payload: cmd, mode: "text" }),
    });
    return data.success;
  } catch { return false; }
}

async function saveConfig() {
  try {
    await api("/api/config", { method: "POST", body: JSON.stringify(config) });
    return true;
  } catch { return false; }
}

// --- Helpers ---
function esc(s) {
  const d = document.createElement("div");
  d.textContent = s;
  return d.innerHTML;
}

// --- Toast ---
let toastTimer;
function toast(msg, ok) {
  const el = document.getElementById("toast");
  el.textContent = msg;
  el.className = "toast " + (ok ? "ok" : "err");
  el.hidden = false;
  el.style.opacity = 1;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { el.style.opacity = 0; }, 2000);
}

// --- Modal ---
let modalCallback = null;

function showModal(title, fields, data, onSave) {
  document.getElementById("modal-title").textContent = title;
  const form = document.getElementById("modal-form");
  form.innerHTML = fields.map(f => {
    if (f.type === "checkbox") {
      return `
        <div class="form-group form-checkbox">
          <input id="field-${f.key}" type="checkbox" ${data[f.key] ? "checked" : ""}>
          <label for="field-${f.key}">${f.label}</label>
        </div>`;
    }
    return `
      <div class="form-group">
        <label>${f.label}</label>
        <input id="field-${f.key}" type="${f.type||'text'}"
               value="${esc(String(data[f.key]||''))}"
               placeholder="${f.placeholder||''}">
      </div>`;
  }).join("");
  modalCallback = () => {
    const result = {};
    for (const f of fields) {
      if (f.type === "checkbox") {
        result[f.key] = document.getElementById("field-" + f.key).checked;
      } else {
        result[f.key] = document.getElementById("field-" + f.key).value;
      }
    }
    onSave(result);
  };
  document.getElementById("modal-overlay").hidden = false;
  const first = form.querySelector("input");
  if (first) setTimeout(() => first.focus(), 100);
}

function hideModal() {
  document.getElementById("modal-overlay").hidden = true;
  modalCallback = null;
}

// --- Render ---

function selectGroup(gi) {
  selectedIdx = gi;
  renderSidebar();
  renderDetail();
}

function renderSidebar() {
  const list = document.getElementById("group-list");
  while (list.firstChild) list.removeChild(list.firstChild);

  if (config.groups.length === 0) {
    const empty = document.createElement("div");
    empty.className = "sidebar-empty";
    empty.textContent = editMode ? "点击下方按钮添加区域" : "暂无区域";
    list.appendChild(empty);
    renderDetail();
    return;
  }

  for (let gi = 0; gi < config.groups.length; gi++) {
    const g = config.groups[gi];
    const item = document.createElement("div");
    item.className = "group-nav-item" + (gi === selectedIdx ? " active" : "");

    const label = document.createElement("span");
    label.className = "nav-label";
    label.textContent = g.name;

    item.appendChild(label);

    // Nav actions (edit mode)
    const actions = document.createElement("div");
    actions.className = "group-nav-actions";

    const editBtn = document.createElement("button");
    editBtn.className = "nav-icon-btn";
    editBtn.title = "编辑";
    editBtn.textContent = "✎";
    editBtn.addEventListener("click", (e) => { e.stopPropagation(); openGroupEditor(gi); });
    actions.appendChild(editBtn);

    const delBtn = document.createElement("button");
    delBtn.className = "nav-icon-btn danger";
    delBtn.title = "删除";
    delBtn.textContent = "✕";
    delBtn.addEventListener("click", (e) => { e.stopPropagation(); deleteGroup(gi); });
    actions.appendChild(delBtn);

    item.appendChild(actions);
    item.addEventListener("click", () => selectGroup(gi));
    list.appendChild(item);
  }
}

function renderDetail() {
  const addCtrl = document.getElementById("detail-add-ctrl");
  addCtrl.style.display = (editMode && selectedIdx >= 0) ? "block" : "none";

  const nameEl = document.getElementById("detail-name");
  const list = document.getElementById("control-list");
  while (list.firstChild) list.removeChild(list.firstChild);

  if (selectedIdx < 0 || selectedIdx >= config.groups.length) {
    nameEl.textContent = config.groups.length === 0 ? "暂无区域" : "请选择区域";
    return;
  }

  const group = config.groups[selectedIdx];
  nameEl.textContent = group.name;

  for (let ci = 0; ci < group.controls.length; ci++) {
    const ctrl = group.controls[ci];
    const btn = document.createElement("button");
    btn.className = "ctrl-btn" +
      (ctrl.danger ? " danger" : "") +
      (ctrl.placeholder ? " placeholder" : "");

    const label = document.createElement("span");
    label.className = "btn-label";
    if (ctrl.label) {
      label.textContent = ctrl.label;
    }
    btn.appendChild(label);

    // Control actions (edit mode)
    const actions = document.createElement("div");
    actions.className = "ctrl-actions";

    const editBtn = document.createElement("button");
    editBtn.className = "nav-icon-btn";
    editBtn.title = "编辑";
    editBtn.textContent = "✎";
    editBtn.addEventListener("click", (e) => { e.stopPropagation(); openControlEditor(selectedIdx, ci); });
    actions.appendChild(editBtn);

    const delBtn = document.createElement("button");
    delBtn.className = "nav-icon-btn danger";
    delBtn.title = "删除";
    delBtn.textContent = "✕";
    delBtn.addEventListener("click", (e) => { e.stopPropagation(); deleteControl(selectedIdx, ci); });
    actions.appendChild(delBtn);

    btn.appendChild(actions);

    if (ctrl.placeholder) {
      btn.addEventListener("click", (e) => {
        if (e.target.closest(".ctrl-actions")) return;
      });
    } else {
      btn.addEventListener("click", async (e) => {
        if (e.target.closest(".ctrl-actions")) return;
        btn.classList.add("sending");
        label.textContent = "发送中...";
        const cmd = ctrl.cmd || ctrl.onCmd || "";
        const ok = await sendUDP(group.ip, group.port, cmd);
        btn.classList.remove("sending");
        label.textContent = ctrl.label;
        toast(ctrl.label + (ok ? " 已发送" : " 发送失败"), ok);
      });
    }

    list.appendChild(btn);
  }

  if (group.controls.length === 0) {
    const hint = document.createElement("p");
    hint.style.cssText = "color:var(--text-muted);font-size:0.85rem;padding:16px 0;";
    hint.textContent = editMode ? "点击下方按钮添加控制按钮" : "此区域还没有按钮，点右上角编辑添加";
    list.appendChild(hint);
  }
}

// --- Edit mode ---

function setEditMode(on) {
  editMode = on;
  const btn = document.getElementById("btn-edit-toggle");
  const sidebarAdd = document.getElementById("sidebar-add-group");
  const layout = document.querySelector(".layout");

  if (on) {
    btn.textContent = "✓";
    btn.title = "退出编辑";
    btn.classList.add("active");
    layout.classList.add("editing");
    sidebarAdd.style.display = "block";
  } else {
    btn.textContent = "⚙";
    btn.title = "编辑模式";
    btn.classList.remove("active");
    layout.classList.remove("editing");
    sidebarAdd.style.display = "none";
  }
  renderSidebar();
  renderDetail();
}

// --- Editors ---

function openGroupEditor(gi) {
  const isNew = gi < 0;
  const group = isNew ? { name: "", ip: "192.168.1.", port: "8888" } : config.groups[gi];
  showModal(isNew ? "添加区域" : "编辑区域", [
    { key: "name", label: "区域名称", placeholder: "例: 会议室 A" },
    { key: "ip", label: "目标 IP" },
    { key: "port", label: "端口" },
  ], group, (data) => {
    const newGroup = {
      name: data.name || "未命名",
      ip: data.ip,
      port: parseInt(data.port) || 8888,
      controls: isNew ? [] : config.groups[gi].controls,
    };
    if (isNew) {
      config.groups.push(newGroup);
      selectedIdx = config.groups.length - 1;
    } else {
      config.groups[gi] = newGroup;
    }
    saveConfig().then(() => { renderSidebar(); renderDetail(); });
    hideModal();
  });
}

function openControlEditor(gi, ci) {
  const isNew = ci < 0;
  const ctrl = isNew
    ? { type: "button", label: "", cmd: "", danger: false, placeholder: false }
    : config.groups[gi].controls[ci];

  showModal(isNew ? "添加按钮" : "编辑按钮", [
    { key: "label", label: "按钮名称", placeholder: "例: 会议模式" },
    { key: "cmd", label: "发送的命令", placeholder: "例: mode:meeting" },
    { key: "danger", label: "红色背景", type: "checkbox" },
    { key: "placeholder", label: "占位（不触发功能）", type: "checkbox" },
  ], ctrl, (data) => {
    const newCtrl = {
      type: "button",
      label: data.label || "未命名",
      cmd: data.cmd || "",
      danger: data.danger || false,
      placeholder: data.placeholder || false,
    };
    if (isNew) config.groups[gi].controls.push(newCtrl);
    else config.groups[gi].controls[ci] = newCtrl;
    saveConfig().then(() => renderDetail());
    hideModal();
  });
}

async function deleteGroup(gi) {
  if (!confirm("确定要删除「" + config.groups[gi].name + "」吗？")) return;
  config.groups.splice(gi, 1);
  await saveConfig();
  if (config.groups.length === 0) selectedIdx = -1;
  else if (selectedIdx >= config.groups.length) selectedIdx = config.groups.length - 1;
  else if (gi < selectedIdx) selectedIdx--;
  renderSidebar();
  renderDetail();
  toast("区域已删除", true);
}

async function deleteControl(gi, ci) {
  if (!confirm("确定要删除「" + config.groups[gi].controls[ci].label + "」吗？")) return;
  config.groups[gi].controls.splice(ci, 1);
  await saveConfig();
  renderDetail();
  toast("按钮已删除", true);
}

// --- Event setup ---

function setupEvents() {
  document.getElementById("btn-edit-toggle").addEventListener("click", () => {
    setEditMode(!editMode);
  });

  // Title editing
  const titleEl = document.getElementById("header-title");
  const savedTitle = localStorage.getItem("panelTitle");
  if (savedTitle) titleEl.textContent = savedTitle;

  titleEl.addEventListener("click", (e) => {
    if (!editMode) return; // Only editable in edit mode
    if (titleEl.querySelector("input")) return;
    const input = document.createElement("input");
    input.value = titleEl.textContent;
    input.style.cssText = "font-size:1.4rem;font-weight:700;text-align:center;background:transparent;border:none;border-bottom:1px solid #00c896;color:#e8e8f0;min-width:160px;max-width:100%;outline:none;font-family:inherit;";
    titleEl.textContent = "";
    titleEl.appendChild(input);
    input.focus();
    input.select();
    const save = () => {
      const val = input.value.trim() || "中控面板";
      titleEl.textContent = val;
      localStorage.setItem("panelTitle", val);
    };
    input.addEventListener("blur", save);
    input.addEventListener("keydown", (ev) => { if (ev.key === "Enter") { input.blur(); } });
  });


  document.getElementById("sidebar-add-group").addEventListener("click", () => openGroupEditor(-1));
  document.getElementById("detail-add-ctrl").addEventListener("click", () => {
    if (selectedIdx >= 0) openControlEditor(selectedIdx, -1);
  });

  document.getElementById("modal-cancel").addEventListener("click", hideModal);
  document.getElementById("modal-save").addEventListener("click", () => {
    if (modalCallback) modalCallback();
  });
  document.getElementById("modal-overlay").addEventListener("click", (e) => {
    if (e.target === e.currentTarget) hideModal();
  });

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") hideModal();
  });
}

// --- Live reload ---
function startLiveReload() {
  let currentVersion = null;
  async function check() {
    try {
      const data = await api("/api/watch");
      if (currentVersion === null) currentVersion = data.version;
      else if (data.version !== currentVersion) location.reload();
    } catch {}
  }
  setInterval(check, 1000);
}

// --- Init ---
async function init() {
  try {
    config = await api("/api/config");
  } catch {
    toast("无法加载配置", false);
  }
  if (config.groups.length > 0) selectedIdx = 0;
  setupEvents();
  setEditMode(false);
  startLiveReload();
}

document.addEventListener("DOMContentLoaded", init);
