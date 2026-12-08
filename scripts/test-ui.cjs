const assert = require("node:assert/strict");
const fs = require("node:fs");
const http = require("node:http");
const path = require("node:path");
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || "playwright");

const root = path.resolve(__dirname, "..");
const output = path.join(root, "ui-test-results");
const html = path.join(root, "build", "preview.html");

async function checkReadability(page) {
  await page.evaluate(() => document.fonts.ready);
  const client = await page.context().newCDPSession(page);
  await client.send("DOM.enable");
  await client.send("CSS.enable");
  const { root: documentRoot } = await client.send("DOM.getDocument");
  const { nodeId } = await client.send("DOM.querySelector", { nodeId: documentRoot.nodeId, selector: "#quality-heading" });
  const { fonts } = await client.send("CSS.getPlatformFontsForNode", { nodeId });
  assert(fonts.some((font) => font.isCustomFont && font.familyName.includes("Plus Jakarta Sans")), "The embedded Plus Jakarta Sans font did not render");
  await client.detach();
  const problems = await page.evaluate(() => {
    const rgba = (color) => {
      const parts = color.match(/[\d.]+/g).map(Number);
      return [...parts.slice(0, 3), parts[3] ?? 1];
    };
    const blend = (top, bottom) => top.slice(0, 3).map((channel, index) => channel * top[3] + bottom[index] * (1 - top[3]));
    const luminance = (color) => color.map((channel) => {
      const value = channel / 255;
      return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
    }).reduce((sum, channel, index) => sum + channel * [0.2126, 0.7152, 0.0722][index], 0);
    const problems = [];
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
      const node = walker.currentNode;
      const element = node.parentElement;
      const text = node.textContent.trim();
      if (!text || !element || element.closest("script, style, svg, option, .sr-only, [aria-hidden=true]")) continue;
      const style = getComputedStyle(element);
      const range = document.createRange(); range.selectNode(node);
      if (!range.getClientRects().length || style.visibility === "hidden") continue;
      const size = Number.parseFloat(style.fontSize);
      if (size < 12) problems.push(`${text}: ${size}px text`);
      const ancestors = [];
      for (let parent = element; parent; parent = parent.parentElement) ancestors.unshift(parent);
      let background = [255, 255, 255];
      for (const ancestor of ancestors) background = blend(rgba(getComputedStyle(ancestor).backgroundColor), background);
      const foreground = blend(rgba(style.color), background);
      const light = Math.max(luminance(foreground), luminance(background));
      const dark = Math.min(luminance(foreground), luminance(background));
      const ratio = (light + 0.05) / (dark + 0.05);
      if (ratio < 4.5) problems.push(`${text}: contrast ${ratio.toFixed(2)}:1`);
    }
    for (const element of document.querySelectorAll("select, input[type=number], input[type=text], input[type=password], .field label, .form-row label, .check-option, .primary-button, .stop-button")) {
      if (element.getClientRects().length && Number.parseFloat(getComputedStyle(element).fontSize) < 14) problems.push(`${element.id || element.textContent.trim()}: primary control below 14px`);
    }
    return problems;
  });
  assert.deepEqual(problems, [], "Readability regressions");
}

async function main() {
  fs.mkdirSync(output, { recursive: true });
  const browser = await chromium.launch({ headless: true, executablePath: process.env.CHROMIUM_PATH || undefined, args: ["--no-sandbox"] });
  const server = http.createServer((request, response) => {
    if (request.url !== "/") { response.writeHead(404); response.end(); return; }
    response.writeHead(200, { "Content-Type": "text/html; charset=utf-8" });
    response.end(fs.readFileSync(html));
  });
  let fixtureURL;
  const consoleErrors = [];
  async function openFixture(mode = "connected", viewport = { width: 1200, height: 850 }) {
    const page = await browser.newPage({ viewport });
    page.setDefaultTimeout(10000);
    page.on("pageerror", (error) => consoleErrors.push(error.message));
    await page.addInitScript(({ mode }) => {
      const defaults = { maxSize: 1024, maxFps: 30, bitRate: 4, codec: "h264", inputMode: "sdk", control: true, audio: true, screenOff: false, stayAwake: false, alwaysOnTop: false, fullscreen: false };
      const state = { settings: { toolPath: "", serial: "", theme: "system", options: defaults }, tools: { scrcpy: "C:\\Tools\\scrcpy\\scrcpy.exe", adb: "C:\\Tools\\scrcpy\\adb.exe", version: "scrcpy 5.0.1 <https://github.com/Genymobile/scrcpy>", error: "" }, running: false, stopping: false, activeSerial: "", startedAt: 0, lastError: "", logs: [] };
      let engineMissing = ["missing-engine", "invalid-engine", "broken-engine"].includes(mode);
      let saveFails = mode === "save-error";
      let scanFails = mode === "scan-error";
      state.settings.toolPath = state.tools.scrcpy;
      if (mode === "persisted-theme") {
        const saved = localStorage.getItem("fixture-settings");
        if (saved) state.settings = JSON.parse(saved);
      }
      if (engineMissing) { state.settings.toolPath = ""; state.tools = { scrcpy: "", adb: "", version: "", error: "Choose the extracted scrcpy folder." }; }
      const devices = mode === "empty" ? [] : [{ serial: "TEST-PHONE-001", name: "Pixel 8", state: mode === "unauthorized" ? "unauthorized" : "device", connection: "USB" }, { serial: "192.168.1.24:5555", name: "Galaxy A52", state: "device", connection: "Wi-Fi" }];
      window.fixture = { state, devices, calls: [], crash() { state.running = false; state.lastError = "scrcpy stopped. Check the logs for details."; state.logs.push({ id: 2, time: "12:00:01", level: "error", text: "ERROR: Device disconnected" }); }, recoverSave() { saveFails = false; }, recoverScan() { scanFails = false; } };
      window.nativeRequest = (_token, id, method, payload) => {
        window.fixture.calls.push({ method, payload: structuredClone(payload) });
        setTimeout(() => {
          let value = null;
          let error = "";
          switch (method) {
            case "state": value = state; break;
            case "scan": if (scanFails) error = "ADB timed out. Check the cable and USB debugging permission."; else if (engineMissing) error = state.tools.error; else if (mode === "broken-engine") { state.tools.error = "Could not run scrcpy: missing DLL."; error = state.tools.error; } else value = { devices, state }; break;
            case "save":
              if (saveFails) { error = "Could not save settings: access denied."; break; }
              if (mode === "invalid-engine") { error = "The selected folder does not contain a valid scrcpy.exe."; break; }
              state.settings = payload;
              if (mode === "persisted-theme") localStorage.setItem("fixture-settings", JSON.stringify(payload));
              if (payload.toolPath) { engineMissing = false; state.tools = { scrcpy: payload.toolPath, adb: "C:\\Tools\\scrcpy\\adb.exe", version: "scrcpy 5.0.1", error: "" }; }
              value = state;
              break;
            case "start":
              state.settings = payload; state.running = true; state.activeSerial = payload.serial; state.startedAt = Date.now();
              state.logs = [{ id: 1, time: "12:00:00", level: "info", text: "INFO: Renderer started <img src=x onerror=alert(1)>" }]; value = state; break;
            case "stop": state.running = false; break;
            case "wireless-pair":
              if (payload.code !== "123456") error = "Pairing failed. Open Pair device with pairing code again and use its current pairing address and code.";
              else value = "Pairing successful. Connect using the address on the main Wireless debugging screen. The connection port is different from the pairing port.";
              break;
            case "wireless-connect":
              if (mode === "wireless-error") { error = "The phone refused the connection. Enable Wireless debugging and use the current connection address from its main screen. The pairing port is different."; break; }
              if (mode !== "wireless-discovery") devices.push({ serial: payload.address, name: "Wireless test phone", state: mode === "wireless-offline" ? "offline" : "device", connection: "Wi-Fi" });
              value = "ADB connection established. Check the Device list for a ready phone before starting mirroring.";
              break;
            case "wireless-disconnect": {
              const index = devices.findIndex((device) => device.serial === payload.address);
              if (index >= 0) devices.splice(index, 1);
              value = "The wireless ADB connection was disconnected.";
              break;
            }
            case "open-author": value = null; break;
            case "browse": value = engineMissing ? "C:\\My Tools\\scrcpy.exe" : ""; break;
            default: error = "Unknown mock method";
          }
          window.layarReply(id, { value: structuredClone(value), error });
        }, 5);
        return Promise.resolve(null);
      };
    }, { mode });
    await page.goto(fixtureURL);
    await page.waitForFunction(() => window.fixture.calls.some((call) => call.method === "scan"));
    await page.waitForTimeout(80);
    return page;
  }
  try {
    await new Promise((resolve, reject) => {
      server.once("error", reject);
      server.listen(0, "127.0.0.1", resolve);
    });
    fixtureURL = `http://127.0.0.1:${server.address().port}/`;
    const page = await openFixture();
    await page.waitForFunction(() => !document.getElementById("start").disabled);
    assert.equal(await page.locator("#devices option").count(), 2);
    assert.equal(await page.locator("#preset").inputValue(), "low");
    assert.equal(await page.locator("#control").isChecked(), true);
    assert.equal(await page.locator("svg:visible").count(), 0);
    assert.equal(await page.locator("#advanced-panel").getAttribute("open"), null);
    assert.equal(await page.locator("#logs-panel").getAttribute("open"), null);
    assert.equal(await page.locator("#max-size").inputValue(), "1024");
    await page.waitForTimeout(750);
    await checkReadability(page);
    await page.screenshot({ path: path.join(output, "connected-fixture.png"), fullPage: true });
    await page.locator("#preset").selectOption("high");
    await page.waitForTimeout(750);
    const saved = await page.evaluate(() => window.fixture.calls.filter((call) => call.method === "save").at(-1).payload);
    assert.equal(saved.options.maxSize, 1920);
    assert.equal(saved.options.bitRate, 12);
    assert.equal(saved.options.maxFps, 60);
    await page.locator("#max-size").selectOption("1280");
    await page.locator("#advanced-panel > summary").click();
    await page.locator("#codec").selectOption("h265");
    await page.locator("#audio").uncheck();
    await page.locator("#screen-off").check();
    assert.match(await page.locator("#command").textContent(), /--max-size=1280/);
    assert.match(await page.locator("#command").textContent(), /--no-audio/);
    await page.locator("#start").click();
    await page.waitForFunction(() => !document.getElementById("stop").hidden);
    assert.equal(await page.locator("#max-size").isDisabled(), true);
    assert.equal(await page.locator("#logs img").count(), 0);
    assert.match(await page.locator("#logs").textContent(), /<img src=x/);
    const started = await page.evaluate(() => window.fixture.calls.find((call) => call.method === "start").payload);
    assert.equal(started.options.screenOff, true);
    assert.equal(started.options.control, true);
    assert.equal(await page.locator("#control").isDisabled(), true);
    assert.equal(await page.locator("#logs-panel").getAttribute("open"), null);
    assert.equal(started.serial, "TEST-PHONE-001");
    assert.match(started.toolPath, /Tools.*scrcpy.*scrcpy\.exe$/);
    await page.screenshot({ path: path.join(output, "running-fixture.png"), fullPage: true });
    await page.locator("#stop").click();
    await page.waitForFunction(() => !document.getElementById("start").hidden);
    assert.equal(await page.locator("#max-size").isEnabled(), true);
    await page.locator("#stay-awake").check();
    await page.locator("#control").uncheck();
    assert.equal(await page.locator("#screen-off").isChecked(), false);
    assert.equal(await page.locator("#stay-awake").isChecked(), false);
    assert.equal(await page.locator("#screen-off").isDisabled(), true);
    assert.equal(await page.locator("#stay-awake").isDisabled(), true);
    assert.match(await page.locator("#command").textContent(), /--no-control/);
    assert.doesNotMatch(await page.locator("#command").textContent(), /--turn-screen-off|--stay-awake/);
    await page.locator("#start").click();
    await page.waitForFunction(() => !document.getElementById("stop").hidden);
    assert.equal(await page.evaluate(() => window.fixture.calls.filter((call) => call.method === "start").at(-1).payload.options.control), false);
    await page.locator("#stop").click();
    await page.waitForFunction(() => !document.getElementById("start").hidden);
    await page.locator("#control").check();
    assert.equal(await page.locator("#screen-off").isEnabled(), true);
    assert.doesNotMatch(await page.locator("#command").textContent(), /--no-control/);
    const launchesBeforeInvalid = await page.evaluate(() => window.fixture.calls.filter((call) => call.method === "start").length);
    await page.locator("#bit-rate").fill("0");
    await page.locator("#start").click();
    assert.equal(await page.evaluate(() => window.fixture.calls.filter((call) => call.method === "start").length), launchesBeforeInvalid);
    await page.locator("#bit-rate").fill("6");
    await page.locator("#start").click();
    await page.waitForFunction(() => !document.getElementById("stop").hidden);
    await page.evaluate(() => window.fixture.crash());
    await page.waitForFunction(() => !document.getElementById("error").hidden);
    assert.match(await page.locator("#error-text").textContent(), /scrcpy stopped/);
    assert.equal(await page.locator("#logs-panel").getAttribute("open"), "");
    await page.close();

    const empty = await openFixture("empty");
    assert.equal(await empty.locator("#start").isDisabled(), true);
    assert.match(await empty.locator("#devices").textContent(), /No devices found/);
    assert.equal(await empty.locator("#devices").isDisabled(), true);
    await empty.locator("#help").click();
    assert.equal(await empty.locator("#help-dialog").isVisible(), true);
    await checkReadability(empty);
    assert.equal(await empty.locator("#author-link").textContent(), "github.com/reinharrt");
    await empty.locator("#author-link").click();
    await empty.waitForFunction(() => window.fixture.calls.some((call) => call.method === "open-author"));
    await empty.keyboard.press("Escape");
    await empty.screenshot({ path: path.join(output, "empty-fixture.png"), fullPage: true });
    await empty.close();

    const unauthorized = await openFixture("unauthorized");
    await unauthorized.locator("#devices").selectOption("TEST-PHONE-001");
    assert.equal(await unauthorized.locator("#start").isDisabled(), true);
    assert.match(await unauthorized.locator("#error-text").textContent(), /allow USB debugging/);
    await unauthorized.locator("#devices").selectOption("192.168.1.24:5555");
    assert.equal(await unauthorized.locator("#start").isEnabled(), true);
    assert.match(await unauthorized.locator("#command").textContent(), /192\.168\.1\.24:5555/);
    await unauthorized.close();

    const missing = await openFixture("missing-engine");
    assert.equal(await missing.locator("#start").isDisabled(), true);
    assert.match(await missing.locator("#error-text").textContent(), /Choose the extracted scrcpy folder/);
    await missing.locator("#browse").click();
    await missing.waitForFunction(() => !document.getElementById("start").disabled);
    assert.match(await missing.locator("#engine-path").textContent(), /My Tools/);
    assert.match(await missing.locator("#setup-notice").textContent(), /scrcpy setup successful/);
    assert.equal(await missing.locator("#setup-notice").isVisible(), true);
    assert.equal(await missing.locator("#setup-hint").isVisible(), false);
    await checkReadability(missing);
    await missing.close();

    for (const mode of ["invalid-engine", "broken-engine"]) {
      const invalid = await openFixture(mode);
      await invalid.locator("#browse").click();
      await invalid.waitForFunction(() => !document.getElementById("error").hidden && !document.getElementById("browse").disabled);
      assert.equal(await invalid.locator("#setup-notice").isVisible(), false);
      assert.equal(await invalid.locator("#start").isDisabled(), true);
      await invalid.close();
    }

    const failure = await openFixture("save-error");
    await failure.locator("#preset").selectOption("balanced");
    await failure.waitForFunction(() => document.getElementById("save-state").textContent === "Save failed");
    assert.match(await failure.locator("#error-text").textContent(), /access denied/);
    await failure.close();

    for (const viewport of [{ width: 960, height: 760 }, { width: 1440, height: 900 }, { width: 800, height: 600 }, { width: 600, height: 425 }, { width: 760, height: 780 }]) {
      const responsive = await openFixture("connected", viewport);
      assert.equal(await responsive.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
      assert.equal(await responsive.locator("#start").isVisible(), true);
      assert.equal(await responsive.locator("svg:visible").count(), 0);
      assert.equal(await responsive.locator("#codec").isVisible(), false);
      await checkReadability(responsive);
      await responsive.locator("#start").scrollIntoViewIfNeeded();
      const action = await responsive.locator("#start").boundingBox();
      assert(action && action.x >= 0 && action.x + action.width <= viewport.width && action.height >= 44, "Primary action must remain reachable and readable");
      await responsive.evaluate(() => window.scrollTo(0, 0));
      await responsive.screenshot({ path: path.join(output, `layout-${viewport.width}.png`), fullPage: true });
      await responsive.emulateMedia({ colorScheme: "dark" });
      await responsive.waitForFunction(() => document.documentElement.dataset.theme === "dark");
      assert.equal(await responsive.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
      await checkReadability(responsive);
      await responsive.screenshot({ path: path.join(output, `layout-dark-${viewport.width}.png`), fullPage: true });
      await responsive.close();
    }
    const themed = await openFixture("persisted-theme", { width: 760, height: 780 });
    assert.equal(await themed.locator("html").getAttribute("lang"), "en");
    await themed.emulateMedia({ colorScheme: "dark" });
    await themed.waitForFunction(() => document.documentElement.dataset.theme === "dark");
    await themed.locator("#app-settings").click();
    await themed.locator("#theme").selectOption("light");
    await themed.waitForFunction(() => window.fixture.state.settings.theme === "light");
    assert.equal(await themed.locator("html").getAttribute("data-theme"), "light");
    await checkReadability(themed);
    await themed.locator("#theme").selectOption("dark");
    await themed.waitForFunction(() => window.fixture.state.settings.theme === "dark");
    await themed.emulateMedia({ colorScheme: "light" });
    assert.equal(await themed.locator("html").getAttribute("data-theme"), "dark");
    await checkReadability(themed);
    await themed.screenshot({ path: path.join(output, "settings-dark-fixture.png"), fullPage: true });
    await themed.keyboard.press("Escape");
    assert.equal(await themed.locator("#settings-dialog").isVisible(), false);
    assert.equal(await themed.locator("#app-settings").evaluate((element) => element === document.activeElement), true);
    assert.equal(await themed.evaluate(() => JSON.parse(localStorage.getItem("fixture-settings")).theme), "dark");
    await themed.reload();
    await themed.waitForFunction(() => document.getElementById("theme").value === "dark");
    assert.equal(await themed.locator("html").getAttribute("data-theme"), "dark");
    await themed.screenshot({ path: path.join(output, "dark-fixture.png"), fullPage: true });
    await checkReadability(themed);
    await themed.locator("#advanced-panel > summary").click();
    await themed.locator("#command-panel > summary").click();
    await checkReadability(themed);
    await themed.locator("#input-mode").selectOption("uhid");
    assert.match(await themed.locator("#command").textContent(), /--keyboard=uhid/);
    assert.match(await themed.locator("#command").textContent(), /--mouse=uhid/);
    await themed.locator("#start").click();
    await themed.waitForFunction(() => !document.getElementById("stop").hidden);
    assert.equal(await themed.evaluate(() => window.fixture.calls.filter((call) => call.method === "start").at(-1).payload.options.inputMode), "uhid");
    await themed.locator("#app-settings").click();
    assert.equal(await themed.locator("#theme").isEnabled(), true);
    await themed.locator("#theme").selectOption("system");
    await themed.waitForFunction(() => window.fixture.state.settings.theme === "system");
    assert.equal(await themed.locator("html").getAttribute("data-theme"), "light");
    await themed.emulateMedia({ colorScheme: "dark" });
    await themed.waitForFunction(() => document.documentElement.dataset.theme === "dark");
    await themed.locator("#settings-done").click();
    await themed.locator("#stop").click();
    await themed.waitForFunction(() => !document.getElementById("start").hidden);
    await themed.locator("#control").uncheck();
    assert.equal(await themed.locator("#input-mode").isDisabled(), true);
    assert.doesNotMatch(await themed.locator("#command").textContent(), /--keyboard=uhid|--mouse=uhid/);
    await themed.locator("#control").check();
    await themed.locator("#start").click();
    await themed.waitForFunction(() => !document.getElementById("stop").hidden);
    await themed.evaluate(() => {
      window.fixture.crash();
      window.fixture.state.logs.push({ id: 3, time: "12:00:02", level: "error", text: "Injecting input events requires INJECT_EVENTS permission" });
    });
    await themed.waitForFunction(() => document.getElementById("error-text").textContent.includes("Android blocked input"));
    await checkReadability(themed);
    await themed.locator("#help").click();
    await checkReadability(themed);
    await themed.keyboard.press("Escape");
    await themed.close();

    const themeFailure = await openFixture("save-error");
    await themeFailure.locator("#app-settings").click();
    await themeFailure.locator("#theme").selectOption("dark");
    await themeFailure.waitForFunction(() => document.getElementById("theme-save-state").textContent.includes("access denied"));
    await checkReadability(themeFailure);
    await themeFailure.close();

    const wireless = await openFixture();
    assert.equal(await wireless.title(), "scrcpy GUI");
    assert.equal(await wireless.locator("h1").textContent(), "scrcpy GUI");
    await wireless.locator("#wireless").click();
    await wireless.locator("#pairing-panel > summary").click();
    await wireless.locator("#pairing-address").fill("192.168.1.70:40321");
    await wireless.locator("#pairing-code").fill("123");
    await wireless.locator("#wireless-pair").click();
    assert.equal(await wireless.evaluate(() => window.fixture.calls.some((call) => call.method === "wireless-pair")), false);
    await wireless.locator("#pairing-code").fill("654321");
    await wireless.locator("#wireless-pair").click();
    await wireless.waitForFunction(() => document.getElementById("wireless-status").textContent.startsWith("Pairing failed"));
    assert.equal(await wireless.locator("#pairing-code").inputValue(), "");
    await wireless.locator("#pairing-code").fill("123456");
    await wireless.locator("#wireless-pair").click();
    await wireless.waitForFunction(() => document.getElementById("wireless-status").textContent.startsWith("Pairing successful"));
    assert.equal(await wireless.locator("#pairing-code").inputValue(), "");
    await checkReadability(wireless);
    await wireless.locator("#wireless-address").fill("192.168.1.70:37123");
    await wireless.locator("#wireless-connect").click();
    await wireless.waitForFunction(() => document.getElementById("wireless-status").textContent.startsWith("Phone is ready"));
    assert.equal(await wireless.locator("#devices").inputValue(), "192.168.1.70:37123");
    assert.doesNotMatch(await wireless.evaluate(() => JSON.stringify(window.fixture.state.settings)), /123456|654321/);
    await wireless.screenshot({ path: path.join(output, "wireless-fixture.png"), fullPage: true });
    await wireless.emulateMedia({ colorScheme: "dark" });
    await wireless.waitForFunction(() => document.documentElement.dataset.theme === "dark");
    await checkReadability(wireless);
    await wireless.screenshot({ path: path.join(output, "wireless-dark-fixture.png"), fullPage: true });
    await wireless.locator("#wireless-disconnect").click();
    await wireless.waitForFunction(() => document.getElementById("wireless-status").textContent.includes("disconnected"));
    await wireless.waitForFunction(() => ![...document.getElementById("devices").options].some((option) => option.value === "192.168.1.70:37123") && !document.getElementById("wireless-connect").disabled);
    assert.equal(await wireless.locator("#devices option[value='192.168.1.70:37123']").count(), 0);
    await wireless.locator("#pairing-code").fill("123456");
    await wireless.keyboard.press("Escape");
    await wireless.waitForFunction(() => !document.getElementById("wireless-dialog").open && document.getElementById("pairing-code").value === "");
    assert.equal(await wireless.locator("#pairing-code").inputValue(), "");
    assert.equal(await wireless.locator("#wireless-dialog").isVisible(), false);
    await wireless.locator("#start").click();
    await wireless.waitForFunction(() => !document.getElementById("stop").hidden);
    assert.equal(await wireless.locator("#wireless").isDisabled(), true);
    await wireless.close();

    for (const mode of ["wireless-error", "wireless-offline", "wireless-discovery"]) {
      const unavailable = await openFixture(mode);
      await unavailable.locator("#wireless").click();
      await unavailable.locator("#wireless-address").fill("192.168.1.70:37123");
      await unavailable.locator("#wireless-connect").click();
      await unavailable.waitForFunction((mode) => {
        const text = document.getElementById("wireless-status").textContent;
        return !document.getElementById("wireless-connect").disabled && text.includes(mode === "wireless-error" ? "refused" : mode === "wireless-offline" ? "not ready" : "choose your Wi-Fi device");
      }, mode);
      if (mode === "wireless-error") assert.match(await unavailable.locator("#wireless-status").textContent(), /refused.*connection port|refused.*connection address/);
      else assert.equal(await unavailable.locator("#start").isDisabled(), true);
      if (mode === "wireless-offline") assert.match(await unavailable.locator("#wireless-status").textContent(), /not ready/);
      if (mode === "wireless-discovery") assert.match(await unavailable.locator("#wireless-status").textContent(), /choose your Wi-Fi device/);
      await unavailable.close();
    }

    const scanFailure = await openFixture("scan-error");
    assert.equal(await scanFailure.locator("#start").isDisabled(), true);
    await scanFailure.evaluate(() => window.fixture.recoverScan());
    await scanFailure.locator("#scan").click();
    await scanFailure.waitForFunction(() => !document.getElementById("start").disabled);
    await scanFailure.close();

    assert.deepEqual(consoleErrors, []);
    console.log("PASS: preset, manual controls, persistence, USB/Wi-Fi selection, unauthorized device, missing engine, failed save, start/stop, disconnect, safe logs, help dialog, responsive layouts, setup confirmation, theme persistence, system theme changes, UHID input, actionable input errors, wireless pairing/connect/disconnect, rejected pairing codes, and scan recovery.");
    console.log("Browser fixtures simulate devices. Real ADB, Windows WebView2 and phone mirroring are not exercised by these UI checks.");
    console.log("PASS: embedded Plus Jakarta Sans rendering, text at least 12px, primary controls at least 14px, computed text contrast at least 4.5:1, and reachable controls at 600px, 800px, 960px and 1440px widths.");

    const logo = await browser.newPage({ viewport: { width: 256, height: 256 } });
    const svg = fs.readFileSync(path.join(root, "ui/icons/monitor-smartphone.svg"), "utf8");
    await logo.setContent(`<html><body style="margin:0;width:256px;height:256px;background:transparent;display:grid;place-items:center"><div style="background:#182526;border-radius:54px;width:256px;height:256px;color:#c0e4cb;display:grid;place-items:center">${svg.replace('width="24"','width="166"').replace('height="24"','height="166"')}</div></body></html>`);
    await logo.screenshot({ path: path.join(root, "build/layar.png"), omitBackground: true });
    await logo.close();
  } finally {
    await browser.close();
    if (server.listening) await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
  }
}
main().catch((error) => { console.error(error); process.exitCode = 1; });
