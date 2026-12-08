(() => {
  "use strict";
  const byId = (id) => document.getElementById(id);
  const form = byId("settings");
  const pending = new Map();
  const nativeToken = "__NATIVE_TOKEN__";
  const presets = {
    low: { maxSize: 1024, maxFps: 30, bitRate: 4, codec: "h264" },
    balanced: { maxSize: 1600, maxFps: 60, bitRate: 8, codec: "h264" },
    high: { maxSize: 1920, maxFps: 60, bitRate: 12, codec: "h264" },
  };
  const model = {
    settings: { toolPath: "", serial: "", theme: "system", options: {} },
    devices: [], state: null, busy: "", scanning: false, dirty: false,
    sequence: 0, revision: 0, saveTimer: null, pollTimer: null, lastLogID: 0, saving: null,
  };
  const systemTheme = window.matchMedia("(prefers-color-scheme: dark)");
  function applyTheme() {
    const theme = model.settings.theme || "system";
    byId("theme").value = theme;
    document.documentElement.dataset.theme = theme === "system" ? (systemTheme.matches ? "dark" : "light") : theme;
  }
  systemTheme.addEventListener("change", applyTheme);
  applyTheme();
  const rpc = (method, payload = null) => new Promise((resolve, reject) => {
    if (typeof window.nativeRequest !== "function") {
      reject(new Error("Open scrcpy-gui.exe to connect a device."));
      return;
    }
    const id = ++model.sequence;
    const timeout = method === "browse" ? null : setTimeout(() => {
      pending.delete(id);
      reject(new Error("The operation timed out. Check the connection and try again."));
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
    if (byId("wireless-dialog").open) wirelessStatus(error.message || String(error), "error");
  };
  function wirelessStatus(message, level = "") {
    const status = byId("wireless-status");
    status.className = `wireless-status ${level}`;
    status.setAttribute("role", level === "error" ? "alert" : "status");
    status.textContent = message;
    status.hidden = !message;
  }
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
    byId("input-mode").value = options.inputMode || "sdk";
    for (const name of ["control", "audio", "screenOff", "stayAwake", "alwaysOnTop", "fullscreen"]) {
      form.elements.namedItem(name).checked = name === "control" ? options.control !== false : Boolean(options[name]);
    }
    updateOptions();
  }
  function readOptions() {
    const options = {};
    for (const name of ["maxSize", "maxFps", "bitRate"]) options[name] = Number(form.elements.namedItem(name).value);
    options.codec = byId("codec").value;
    options.inputMode = byId("input-mode").value;
    for (const name of ["control", "audio", "screenOff", "stayAwake", "alwaysOnTop", "fullscreen"]) options[name] = form.elements.namedItem(name).checked;
    return options;
  }
  const readSettings = () => ({ ...model.settings, options: readOptions() });
  function updateOptions() {
    const options = readOptions();
    const selectedPreset = Object.entries(presets).find(([, preset]) => Object.entries(preset).every(([name, value]) => options[name] === value));
    byId("preset").value = selectedPreset?.[0] || "custom";
    const serial = model.settings.serial || "DEVICE_SERIAL";
    const args = [`--serial=${serial}`, `--max-size=${options.maxSize}`, `--max-fps=${options.maxFps}`, `--video-bit-rate=${options.bitRate}M`, `--video-codec=${options.codec}`, "--window-title=scrcpy GUI"];
    if (options.control && options.inputMode === "uhid") args.push("--keyboard=uhid", "--mouse=uhid");
    for (const [enabled, flag] of [[!options.control, "--no-control"], [!options.audio, "--no-audio"], [options.screenOff, "--turn-screen-off"], [options.stayAwake, "--stay-awake"], [options.alwaysOnTop, "--always-on-top"], [options.fullscreen, "--fullscreen"]]) {
      if (enabled) args.push(flag);
    }
    const quote = (value) => `"${value.replaceAll('"', '\\"')}"`;
    const engine = model.state?.tools.scrcpy || "scrcpy.exe";
    byId("command").textContent = [quote(engine), ...args.map(quote)].join(" ");
  }
  const deviceStatus = (state) => ({ device: "Ready", unauthorized: "Allow on phone", offline: "Offline", "no permissions": "USB permission required" }[state] || state);
  function renderDevices() {
    const select = byId("devices");
    select.replaceChildren();
    if (!model.devices.length) {
      select.add(new Option("No devices found", ""));
    } else {
      if (!model.settings.serial) select.add(new Option("Choose a device", ""));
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
    byId("theme").disabled = Boolean(model.busy);
    byId("wireless").disabled = running || Boolean(model.busy) || model.scanning || !state?.tools.scrcpy || Boolean(state?.tools.error);
    byId("wireless").title = state?.tools.scrcpy ? "" : "Choose the scrcpy folder first";
    byId("wireless-fields").disabled = running || Boolean(model.busy) || model.scanning;
    byId("devices").disabled = running || Boolean(model.busy) || model.scanning || !model.devices.length;
    byId("power-options").disabled = !byId("control").checked || running || Boolean(model.busy);
    byId("input-mode").disabled = !byId("control").checked || running || Boolean(model.busy);
    byId("power-hint").hidden = byId("control").checked;
    byId("browse").disabled = running || Boolean(model.busy) || model.scanning;
    byId("scan").disabled = Boolean(model.busy) || model.scanning;
    byId("scan").querySelector("span").textContent = model.scanning ? "Scanning..." : "Refresh";
    byId("start").hidden = running;
    byId("start").disabled = !ready || Boolean(model.busy) || model.scanning;
    byId("start").querySelector("span").textContent = model.busy === "start" ? "Starting..." : "Start mirroring";
    byId("stop").hidden = !running;
    byId("stop").disabled = Boolean(model.busy) || Boolean(state?.stopping);
    byId("stop").querySelector("span").textContent = model.busy === "stop" || state?.stopping ? "Stopping..." : "Stop session";
    const deviceHint = {
      unauthorized: "Unlock your phone and allow USB debugging for this computer.",
      offline: "Device offline. Reconnect USB or use the current Wireless debugging address, then Refresh.",
      "no permissions": "USB access is unavailable. Check the phone's debugging permission and the manufacturer's Windows USB driver.",
    };
    byId("device-hint").textContent = device ? (deviceHint[device.state] || device.serial) : "Use a USB data cable and allow debugging, or choose Connect over Wi-Fi. Then Refresh.";
    byId("session-label").textContent = running ? "Session running" : ready ? "Ready" : "Waiting for a device";
    byId("elapsed").hidden = !running;
    if (running) {
      const seconds = Math.max(0, Math.floor((Date.now() - state.startedAt) / 1000));
      byId("elapsed").textContent = `${String(Math.floor(seconds / 60)).padStart(2,"0")}:${String(seconds % 60).padStart(2,"0")}`;
    }
    byId("session-hint").textContent = running ? (byId("control").checked ? "Click inside the scrcpy window to control your phone." : "Read-only mirroring. PC input disabled.") : ready ? (byId("control").checked ? "Mouse and keyboard control enabled." : "Read-only mirroring. PC input disabled.") : "Connect a device to get started.";
  }
  function renderState(state, initialize = false) {
    const previousError = model.state?.lastError;
    model.state = state;
    if (initialize) { model.settings = state.settings; applyTheme(); applyOptions(state.settings.options); }
    byId("engine-version").textContent = state.tools.version ? state.tools.version.split(" <")[0] : "scrcpy is not ready";
    byId("engine-path").textContent = state.tools.scrcpy || "Choose the scrcpy folder";
    byId("engine-path").title = state.tools.scrcpy || state.tools.error || "";
    byId("setup-hint").hidden = Boolean(state.tools.scrcpy) && !state.tools.error;
    const logs = state.logs || [];
    let inputBlocked = false;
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
      inputBlocked = logs.some((entry) => entry.id > model.lastLogID && /INJECT_EVENTS|Injecting input events requires/.test(entry.text));
      model.lastLogID = logs.at(-1)?.id || 0;
    }
    if (state.lastError && state.lastError !== previousError) { showError(new Error(state.lastError)); byId("logs-panel").open = true; }
    if (inputBlocked) {
      showError(new Error("Android blocked input. Enable USB debugging (Security Settings) on your phone and reboot, or stop the session and try UHID under Advanced options > Input mode."));
      byId("logs-panel").open = true;
    }
    renderControls(); updateOptions();
  }
  function setSaveState(text, className = "") {
    for (const id of ["save-state", "theme-save-state"]) {
      byId(id).textContent = text;
      byId(id).className = `save-state ${className}`;
    }
  }
  async function save() {
    if (model.saving) { try { await model.saving; } catch { return; } if (model.dirty) return save(); return; }
    if (!model.dirty) return;
    if (!form.checkValidity()) { setSaveState("Check the bitrate", "failed"); return; }
    const revision = model.revision;
    const settings = readSettings();
    setSaveState("Saving...");
    try {
      model.saving = rpc("save", settings);
      await model.saving;
      if (model.revision === revision) { model.dirty = false; setSaveState("Saved locally"); }
    } catch (error) { setSaveState("Save failed", "failed"); byId("theme-save-state").textContent = `Save failed. ${error.message}`; showError(error); }
    finally { model.saving = null; }
  }
  function markDirty() {
    model.dirty = true; model.revision++;
    setSaveState("Unsaved changes", "dirty");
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
      return true;
    } catch (error) { model.devices = []; showError(error); try { renderState(await rpc("state")); } catch {} return false; }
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
    if (device?.state !== "device") showError(new Error(device?.state === "unauthorized" ? "Unlock your phone and allow USB debugging for this computer." : "The device is not ready. Check the cable or ADB connection."));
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
      model.dirty = false; setSaveState("Saved locally"); renderState(state);
    });
  });
  byId("stop").addEventListener("click", () => action("stop", async () => { await rpc("stop"); renderState(await rpc("state")); }));
  byId("browse").addEventListener("click", async () => {
    let selected = false;
    byId("setup-notice").hidden = true;
    await action("browse", async () => {
      const path = await rpc("browse");
      if (!path) return;
      const settings = { ...readSettings(), toolPath: path };
      await rpc("save", settings);
      model.settings.toolPath = path; model.dirty = false; setSaveState("Saved locally");
      selected = true;
    });
    if (selected && await scan()) {
      const version = byId("engine-version").textContent;
      byId("setup-notice").textContent = `scrcpy setup successful. ${version} is ready. Choose a device to start mirroring.`;
      byId("setup-notice").hidden = false;
    }
  });
  byId("dismiss-error").addEventListener("click", clearError);
  byId("wireless").addEventListener("click", () => byId("wireless-dialog").showModal());
  byId("close-wireless").addEventListener("click", () => byId("wireless-dialog").close());
  byId("wireless-dialog").addEventListener("close", () => { byId("pairing-code").value = ""; });
  async function wirelessAction(method) {
    const pairing = method === "wireless-pair";
    const wirelessForm = byId(pairing ? "wireless-pair-form" : "wireless-connect-form");
    if (!wirelessForm.reportValidity()) return;
    const address = byId(pairing ? "pairing-address" : "wireless-address").value.trim();
    const payload = { address };
    if (pairing) payload.code = byId("pairing-code").value;
    let completed = false;
    await action(method, async () => {
      wirelessStatus(pairing ? "Pairing... Keep the phone's pairing dialog open." : method === "wireless-connect" ? "Connecting..." : "Disconnecting...");
      try {
        const message = await rpc(method, payload);
        wirelessStatus(message, "success");
        completed = true;
      } finally { byId("pairing-code").value = ""; }
    });
    if (completed && !pairing && await scan()) {
      const device = model.devices.find((entry) => entry.serial === address);
      if (method === "wireless-connect") {
        model.settings.serial = device?.serial || "";
        markDirty(); renderDevices(); updateOptions();
        if (device?.state === "device") wirelessStatus("Phone is ready over Wi-Fi. Close this dialog and click Start mirroring.", "success");
        else if (device) showError(new Error("ADB connected, but the phone is not ready. Unlock it, check Wireless debugging, and reconnect using the current connection address."));
        else wirelessStatus("ADB connection established. Close this dialog and choose your Wi-Fi device in the Device list. If it is missing, click Refresh.", "success");
      }
    }
  }
  byId("wireless-connect-form").addEventListener("submit", (event) => { event.preventDefault(); wirelessAction("wireless-connect"); });
  byId("wireless-pair-form").addEventListener("submit", (event) => { event.preventDefault(); wirelessAction("wireless-pair"); });
  byId("wireless-disconnect").addEventListener("click", () => wirelessAction("wireless-disconnect"));
  byId("theme").addEventListener("change", () => {
    model.settings.theme = byId("theme").value;
    applyTheme(); markDirty();
  });
  byId("app-settings").addEventListener("click", () => byId("settings-dialog").showModal());
  for (const id of ["close-settings", "settings-done"]) byId(id).addEventListener("click", () => byId("settings-dialog").close());
  byId("author-link").addEventListener("click", () => rpc("open-author").catch(showError));
  byId("help").addEventListener("click", () => byId("help-dialog").showModal());
  for (const id of ["close-help", "help-done"]) byId(id).addEventListener("click", () => byId("help-dialog").close());
  async function copy(text) {
    try {
      if (navigator.clipboard) await navigator.clipboard.writeText(text);
      else {
        const field = document.createElement("textarea"); field.value = text; field.style.position = "fixed"; field.style.opacity = "0";
        document.body.append(field); field.select(); const copied = document.execCommand("copy"); field.remove();
        if (!copied) throw new Error("The clipboard is unavailable.");
      }
      toast("Copied to clipboard");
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
