(() => {
  "use strict";
  const byId = (id) => document.getElementById(id);
  const form = byId("settings");
  const pending = new Map();
  const nativeToken = "__NATIVE_TOKEN__";
  const presets = {
    hemat: { maxSize: 1024, maxFps: 30, bitRate: 4, codec: "h264" },
    seimbang: { maxSize: 1600, maxFps: 60, bitRate: 8, codec: "h264" },
    tajam: { maxSize: 1920, maxFps: 60, bitRate: 12, codec: "h264" },
  };
  const model = {
    settings: { toolPath: "", serial: "", options: {} },
    devices: [], state: null, busy: "", scanning: false, dirty: false,
    sequence: 0, revision: 0, saveTimer: null, pollTimer: null, lastLogID: 0, saving: null,
  };
  const rpc = (method, payload = null) => new Promise((resolve, reject) => {
    if (typeof window.nativeRequest !== "function") {
      reject(new Error("Buka Layar.exe untuk menghubungkan perangkat."));
      return;
    }
    const id = ++model.sequence;
    const timeout = method === "browse" ? null : setTimeout(() => {
      pending.delete(id);
      reject(new Error("Operasi terlalu lama. Periksa koneksi, lalu coba lagi."));
    }, 20000);
    pending.set(id, { resolve, reject, timeout });
    Promise.resolve(window.nativeRequest(nativeToken, id, method, payload)).catch((error) => {
      clearTimeout(timeout);
      pending.delete(id);
      reject(new Error(String(error)));
    });
  });
  window.layarReply = (id, response) => {
    const request = pending.get(id);
    if (!request) return;
    clearTimeout(request.timeout);
    pending.delete(id);
    if (response.error) request.reject(new Error(response.error));
    else request.resolve(response.value);
  };
  const showError = (error) => {
    byId("error-text").textContent = error.message || String(error);
    byId("error").hidden = false;
  };
  const clearError = () => { byId("error").hidden = true; };
  let toastTimer;
  const toast = (message) => {
    byId("toast").textContent = message;
    byId("toast").hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { byId("toast").hidden = true; }, 2400);
  };
  const setSelect = (name, value) => {
    const field = form.elements.namedItem(name);
    if (![...field.options].some((option) => option.value === String(value))) {
      const option = new Option(`${value}${name === "maxSize" ? " px" : " FPS"}`, value);
      field.add(option);
    }
    field.value = String(value);
  };
  function applyOptions(options) {
    for (const name of ["maxSize", "maxFps"]) setSelect(name, options[name]);
    byId("bit-rate").value = options.bitRate;
    byId("codec").value = options.codec;
    for (const name of ["control", "audio", "screenOff", "stayAwake", "alwaysOnTop", "fullscreen"]) {
      form.elements.namedItem(name).checked = name === "control" ? options.control !== false : Boolean(options[name]);
    }
    updateOptions();
  }
  function readOptions() {
    const options = {};
    for (const name of ["maxSize", "maxFps", "bitRate"]) options[name] = Number(form.elements.namedItem(name).value);
    options.codec = byId("codec").value;
    for (const name of ["control", "audio", "screenOff", "stayAwake", "alwaysOnTop", "fullscreen"]) options[name] = form.elements.namedItem(name).checked;
    return options;
  }
  const readSettings = () => ({ ...model.settings, options: readOptions() });
  function updateOptions() {
    const options = readOptions();
    const selectedPreset = Object.entries(presets).find(([, preset]) => Object.entries(preset).every(([name, value]) => options[name] === value));
    byId("preset").value = selectedPreset?.[0] || "custom";
    const serial = model.settings.serial || "DEVICE_SERIAL";
    const args = [`--serial=${serial}`, `--max-size=${options.maxSize}`, `--max-fps=${options.maxFps}`, `--video-bit-rate=${options.bitRate}M`, `--video-codec=${options.codec}`, "--window-title=Layar"];
    for (const [enabled, flag] of [[!options.control, "--no-control"], [!options.audio, "--no-audio"], [options.screenOff, "--turn-screen-off"], [options.stayAwake, "--stay-awake"], [options.alwaysOnTop, "--always-on-top"], [options.fullscreen, "--fullscreen"]]) {
      if (enabled) args.push(flag);
    }
    const quote = (value) => `"${value.replaceAll('"', '\\"')}"`;
    const engine = model.state?.tools.scrcpy || "scrcpy.exe";
    byId("command").textContent = [quote(engine), ...args.map(quote)].join(" ");
  }
  const deviceStatus = (state) => ({ device: "Siap", unauthorized: "Izinkan di HP", offline: "Offline", "no permissions": "Izin USB diperlukan" }[state] || state);
  function renderDevices() {
    const select = byId("devices");
    select.replaceChildren();
    if (!model.devices.length) {
      select.add(new Option("Belum ada perangkat", ""));
    } else {
      for (const device of model.devices) {
        select.add(new Option(`${device.name} (${device.connection}, ${deviceStatus(device.state).toLowerCase()})`, device.serial));
      }
    }
    select.value = model.settings.serial;
    renderControls();
  }
  function renderControls() {
    const state = model.state;
    const running = Boolean(state?.running);
    const device = model.devices.find((device) => device.serial === model.settings.serial);
    const ready = device?.state === "device" && Boolean(state?.tools.scrcpy) && !state?.tools.error;
    byId("options-fieldset").disabled = running || Boolean(model.busy);
    byId("devices").disabled = running || Boolean(model.busy) || model.scanning || !model.devices.length;
    byId("power-options").disabled = !byId("control").checked || running || Boolean(model.busy);
    byId("power-hint").hidden = byId("control").checked;
    byId("browse").disabled = running || Boolean(model.busy) || model.scanning;
    byId("scan").disabled = Boolean(model.busy) || model.scanning;
    byId("scan").querySelector("span").textContent = model.scanning ? "Memindai..." : "Pindai ulang";
    byId("start").hidden = running;
    byId("start").disabled = !ready || Boolean(model.busy) || model.scanning;
    byId("start").querySelector("span").textContent = model.busy === "start" ? "Memulai..." : "Mulai mirroring";
    byId("stop").hidden = !running;
    byId("stop").disabled = Boolean(model.busy) || Boolean(state?.stopping);
    byId("stop").querySelector("span").textContent = model.busy === "stop" || state?.stopping ? "Menghentikan..." : "Hentikan sesi";
    byId("device-hint").textContent = device ? (device.state === "unauthorized" ? "Buka kunci HP, lalu izinkan USB debugging." : device.serial) : "Aktifkan USB debugging, sambungkan HP, lalu izinkan koneksi.";
    byId("session-label").textContent = running ? "Sesi berjalan" : ready ? "Siap" : "Menunggu perangkat";
    byId("elapsed").hidden = !running;
    if (running) {
      const seconds = Math.max(0, Math.floor((Date.now() - state.startedAt) / 1000));
      byId("elapsed").textContent = `${String(Math.floor(seconds / 60)).padStart(2,"0")}:${String(seconds % 60).padStart(2,"0")}`;
    }
    byId("session-hint").textContent = running ? "Hentikan sesi untuk mengubah pengaturan." : ready ? (byId("control").checked ? "Mouse dan keyboard akan aktif." : "Tampilan saja. Input PC dinonaktifkan.") : "Hubungkan perangkat untuk memulai.";
  }
  function renderState(state, initialize = false) {
    const previousError = model.state?.lastError;
    model.state = state;
    if (initialize) { model.settings = state.settings; applyOptions(state.settings.options); }
    byId("engine-version").textContent = state.tools.version ? state.tools.version.split(" <")[0] : "scrcpy belum siap";
    byId("engine-path").textContent = state.tools.scrcpy || "Pilih lokasi engine";
    byId("engine-path").title = state.tools.scrcpy || state.tools.error || "";
    const logs = state.logs || [];
    byId("log-count").textContent = logs.length ? String(logs.length) : "";
    if ((logs.at(-1)?.id || 0) !== model.lastLogID) {
      const container = byId("logs");
      const atBottom = container.scrollHeight - container.scrollTop - container.clientHeight < 30;
      container.replaceChildren();
      for (const entry of logs) {
        const row = document.createElement("div"); row.className = `log-line ${entry.level}`;
        const time = document.createElement("span"); time.className = "log-time"; time.textContent = entry.time;
        const text = document.createElement("span"); text.className = "log-text"; text.textContent = entry.text;
        row.append(time, text); container.append(row);
      }
      if (atBottom) container.scrollTop = container.scrollHeight;
      model.lastLogID = logs.at(-1)?.id || 0;
    }
    if (state.lastError && state.lastError !== previousError) { showError(new Error(state.lastError)); byId("logs-panel").open = true; }
    renderControls(); updateOptions();
  }
  function setSaveState(text, className = "") { byId("save-state").textContent = text; byId("save-state").className = `save-state ${className}`; }
  async function save() {
    if (model.saving) { try { await model.saving; } catch { return; } if (model.dirty) return save(); return; }
    if (!model.dirty) return;
    if (!form.checkValidity()) { setSaveState("Periksa bitrate", "failed"); return; }
    const revision = model.revision;
    const settings = readSettings();
    setSaveState("Menyimpan...");
    try {
      model.saving = rpc("save", settings);
      await model.saving;
      if (model.revision === revision) { model.dirty = false; setSaveState("Disimpan lokal"); }
    } catch (error) { setSaveState("Gagal disimpan", "failed"); showError(error); }
    finally { model.saving = null; }
  }
  function markDirty() {
    model.dirty = true; model.revision++;
    setSaveState("Belum disimpan", "dirty");
    clearTimeout(model.saveTimer);
    model.saveTimer = setTimeout(save, 600);
  }
  async function scan() {
    if (model.scanning || model.busy) return;
    model.scanning = true; clearError(); renderControls();
    try {
      const response = await rpc("scan");
      model.devices = response.devices || [];
      if (!model.devices.some((device) => device.serial === model.settings.serial)) {
        model.settings.serial = model.devices.find((device) => device.state === "device")?.serial || model.devices[0]?.serial || "";
        markDirty();
      }
      renderState(response.state);
    } catch (error) { showError(error); try { renderState(await rpc("state")); } catch {} }
    finally { model.scanning = false; renderDevices(); renderControls(); updateOptions(); }
  }
  async function action(name, operation) {
    if (model.busy) return;
    model.busy = name; clearTimeout(model.saveTimer); clearError(); renderControls(); renderDevices();
    try { if (model.saving) await model.saving; await operation(); }
    catch (error) { showError(error); }
    finally { model.busy = ""; renderControls(); renderDevices(); if (model.dirty) { clearTimeout(model.saveTimer); model.saveTimer = setTimeout(save, 600); } }
  }
  byId("preset").addEventListener("change", () => {
    const preset = presets[byId("preset").value];
    if (preset) { applyOptions({ ...readOptions(), ...preset }); markDirty(); }
  });
  byId("devices").addEventListener("change", () => {
    model.settings.serial = byId("devices").value;
    const device = model.devices.find((device) => device.serial === model.settings.serial);
    renderControls(); updateOptions(); markDirty();
    if (device?.state !== "device") showError(new Error(device?.state === "unauthorized" ? "Buka kunci HP, lalu izinkan USB debugging untuk komputer ini." : "Perangkat belum siap. Periksa kabel atau sambungan ADB."));
    else clearError();
  });
  form.addEventListener("submit", (event) => event.preventDefault());
  form.addEventListener("input", (event) => {
    if (event.target.id === "preset") return;
    if (event.target.id === "control" && !byId("control").checked) {
      byId("screen-off").checked = false;
      byId("stay-awake").checked = false;
    }
    updateOptions(); renderControls();
    if (event.target.id !== "bit-rate") markDirty();
  });
  form.addEventListener("change", (event) => {
    if (event.target.id === "bit-rate") markDirty();
  });
  byId("scan").addEventListener("click", scan);
  byId("start").addEventListener("click", () => {
    if (!form.reportValidity()) return;
    action("start", async () => {
      const state = await rpc("start", readSettings());
      model.dirty = false; setSaveState("Disimpan lokal"); renderState(state);
    });
  });
  byId("stop").addEventListener("click", () => action("stop", async () => { await rpc("stop"); renderState(await rpc("state")); }));
  byId("browse").addEventListener("click", async () => {
    let selected = false;
    await action("browse", async () => {
      const path = await rpc("browse");
      if (!path) return;
      const settings = { ...readSettings(), toolPath: path };
      await rpc("save", settings);
      model.settings.toolPath = path; model.dirty = false; setSaveState("Disimpan lokal");
      selected = true;
    });
    if (selected) await scan();
  });
  byId("dismiss-error").addEventListener("click", clearError);
  byId("author-link").addEventListener("click", () => rpc("open-author").catch(showError));
  byId("help").addEventListener("click", () => byId("help-dialog").showModal());
  for (const id of ["close-help", "help-done"]) byId(id).addEventListener("click", () => byId("help-dialog").close());
  async function copy(text) {
    try {
      if (navigator.clipboard) await navigator.clipboard.writeText(text);
      else {
        const field = document.createElement("textarea"); field.value = text; field.style.position = "fixed"; field.style.opacity = "0";
        document.body.append(field); field.select(); const copied = document.execCommand("copy"); field.remove();
        if (!copied) throw new Error("Clipboard tidak tersedia.");
      }
      toast("Disalin ke clipboard");
    } catch (error) { showError(error); }
  }
  byId("copy-command").addEventListener("click", () => copy(byId("command").textContent));
  byId("copy-logs").addEventListener("click", () => copy((model.state?.logs || []).map((entry) => `[${entry.time}] ${entry.text}`).join("\n")));
  async function poll() {
    try { renderState(await rpc("state")); } catch (error) { showError(error); }
    model.pollTimer = setTimeout(poll, model.state?.running ? 1000 : 3000);
  }
  async function initialize() {
    renderDevices(); updateOptions();
    try { renderState(await rpc("state"), true); await scan(); }
    catch (error) { showError(error); }
    model.pollTimer = setTimeout(poll, 1500);
  }
  window.addEventListener("beforeunload", () => { clearTimeout(model.pollTimer); clearTimeout(model.saveTimer); });
  initialize();
})();
