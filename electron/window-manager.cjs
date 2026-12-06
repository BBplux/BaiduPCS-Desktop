const path = require("node:path");
const { pathToFileURL } = require("node:url");
const { app, BrowserWindow, Tray, Menu, nativeImage, screen } = require("electron");
const { visibleBounds } = require("./window-bounds.cjs");
const {
  createFloatingDrag,
  floatingMenuTemplate,
  resumable,
  pausable,
} = require("./floating-controls.cjs");

function createWindowManager({
  testMode,
  settingsStore,
  getBackend,
  getTransferFeed,
  getLoginWindow,
  isQuitting,
  saveSettings,
  quitApp,
}) {
  let mainWindow = null;
  let floatWindow = null;
  let settingsWindow = null;
  let shareWindow = null;
  let shareSelection = { paths: [], foldersOnly: false };
  let tray = null;
  let trayMenu = null;
  let floatDrag = null;
  let floatBatchBusy = false;

  const rootURL =
    (!app.isPackaged && process.env.VITE_DEV_SERVER_URL) ||
    pathToFileURL(path.join(__dirname, "../dist/index.html")).href;
  const page = (name) => `${rootURL}#/${name}`;
  const icon = () =>
    nativeImage.createFromPath(path.join(__dirname, "assets", "logo.ico"));

  function send(data) {
    for (const w of [mainWindow, floatWindow, settingsWindow]) {
      if (w && !w.isDestroyed() && !w.webContents.isDestroyed()) {
        w.webContents.send("desktop:event", data);
      }
    }
  }

  function isTrustedSender(event) {
    return (
      [mainWindow, floatWindow, settingsWindow, shareWindow].some(
        (w) => w && !w.isDestroyed() && w.webContents === event.sender,
      ) && event.senderFrame === event.sender.mainFrame
    );
  }

  function secureWindow(options) {
    const w = new BrowserWindow({
      ...options,
      webPreferences: {
        preload: path.join(__dirname, "preload.cjs"),
        contextIsolation: true,
        nodeIntegration: false,
        sandbox: true,
        spellcheck: false,
        backgroundThrottling: !testMode,
      },
    });
    w.webContents.setWindowOpenHandler(() => ({ action: "deny" }));
    w.webContents.on("will-navigate", (event, url) => {
      if (url.split("#")[0] !== rootURL.split("#")[0]) event.preventDefault();
    });
    return w;
  }

  function fitWindow(w) {
    if (!w || w.isDestroyed() || w.isMaximized()) return;
    const before = w.getBounds();
    // Frameless floating windows can report an enclosing outer rectangle one DIP
    // wider than their actual content at fractional DPI. Do not persist that size.
    const [width, height] =
      w === floatWindow ? w.getContentSize() : w.getSize();
    const after = visibleBounds(
      { ...before, width, height },
      screen.getAllDisplays(),
    );
    if (w === mainWindow || w === settingsWindow) {
      const work = screen.getDisplayMatching(after).workArea;
      w.setMinimumSize(
        Math.min(w === mainWindow ? 1000 : 760, work.width),
        Math.min(w === mainWindow ? 640 : 540, work.height),
      );
    }
    if (Object.keys(after).some((k) => before[k] !== after[k])) {
      w.setBounds(after);
    }
  }

  function fitWindows() {
    for (const w of [
      mainWindow,
      floatWindow,
      settingsWindow,
      getLoginWindow(),
    ]) {
      fitWindow(w);
    }
  }

  function showMain(route) {
    if (route === "/settings") return openSettings();
    if (mainWindow.isMinimized()) mainWindow.restore();
    fitWindow(mainWindow);
    mainWindow.show();
    mainWindow.focus();
    if (route) {
      mainWindow.webContents.send("desktop:event", { type: "navigate", route });
    }
  }

  async function openShare(paths, foldersOnly) {
    if (shareWindow && !shareWindow.isDestroyed()) { shareWindow.focus(); return; }
    const area = screen.getDisplayMatching(mainWindow.getBounds()).workArea;
    const first = paths[0].split("/").pop();
    const w = secureWindow({ width: Math.min(784, area.width), height: Math.min(576, area.height), resizable: false, maximizable: false, minimizable: false, frame: false, parent: mainWindow, modal: true, show: false, title: `分享：${first}${paths.length > 1 ? `等共${paths.length}项` : ""}`, icon: icon() });
    shareWindow = w;
    shareSelection = {paths: [...paths], foldersOnly};
    w.once("closed", () => { shareWindow = null; shareSelection = { paths: [], foldersOnly: false }; });
    try { await w.loadURL(page("share")); if (!w.isDestroyed()) w.show(); }
    catch (error) { if (!w.isDestroyed()) w.destroy(); throw error; }
  }

  async function openSettings(section = "startup") {
    if (settingsWindow && !settingsWindow.isDestroyed()) {
      if (settingsWindow.isMinimized()) settingsWindow.restore();
      settingsWindow.show();
      settingsWindow.focus();
      settingsWindow.webContents.send("desktop:event", {
        type: "settings-section",
        section,
      });
      return;
    }
    const w = (settingsWindow = secureWindow({
      width: 880,
      height: 622,
      minWidth: 760,
      minHeight: 540,
      frame: false,
      backgroundColor: "#ffffff",
      title: "网盘设置",
      parent: mainWindow,
      show: false,
      icon: icon(),
    }));
    w.on("closed", () => {
      if (settingsWindow === w) settingsWindow = null;
    });
    await w.loadURL(
      page("settings") +
        "?section=" +
        (section === "about" ? "about" : "startup"),
    );
    if (!w.isDestroyed()) {
      fitWindow(w);
      w.show();
      w.focus();
    }
  }

  function updateTray() {
    trayMenu = Menu.buildFromTemplate([
      { label: "打开网盘", click: () => showMain("/files") },
      { label: "传输列表", click: () => showMain("/transfers") },
      { type: "separator" },
      {
        label: "桌面悬浮窗",
        type: "checkbox",
        checked: settingsStore.data.floatEnabled,
        click: () =>
          saveSettings({ floatEnabled: !settingsStore.data.floatEnabled }),
      },
      { label: "设置", click: () => showMain("/settings") },
      { type: "separator" },
      { label: "退出", click: () => quitApp() },
    ]);
    tray.setContextMenu(trayMenu);
  }

  function createFloat() {
    if (floatWindow && !floatWindow.isDestroyed()) return;
    const work = screen.getPrimaryDisplay().workArea;
    const pos = settingsStore.data.floatPosition;
    const visible =
      pos &&
      screen
        .getAllDisplays()
        .some(
          (d) =>
            pos.x >= d.workArea.x &&
            pos.y >= d.workArea.y &&
            pos.x + 168 <= d.workArea.x + d.workArea.width &&
            pos.y + 48 <= d.workArea.y + d.workArea.height,
        );
    floatWindow = secureWindow({
      width: 168,
      height: 48,
      x: visible ? pos.x : work.x + work.width - 240,
      y: visible ? pos.y : work.y + 140,
      frame: false,
      transparent: true,
      resizable: false,
      alwaysOnTop: true,
      skipTaskbar: true,
      show: !testMode,
    });
    floatWindow.loadURL(page("float"));
    floatDrag = createFloatingDrag(floatWindow, screen);
    let timer;
    floatWindow.on("moved", () => {
      clearTimeout(timer);
      timer = setTimeout(async () => {
        if (floatWindow && !floatWindow.isDestroyed()) {
          fitWindow(floatWindow);
          const [x, y] = floatWindow.getPosition();
          settingsStore.data.floatPosition = { x, y };
          await settingsStore.persist();
        }
      }, 400);
    });
    floatWindow.on("closed", () => {
      clearTimeout(timer);
      floatWindow = null;
      floatDrag = null;
    });
  }

  async function floatingBatch(action) {
    if (floatBatchBusy) return;
    floatBatchBusy = true;
    try {
      const backend = getBackend();
      const tasks = (await backend.tasks()).filter(
        action === "resume" ? resumable : pausable,
      );
      let failed = 0;
      for (const task of tasks) {
        try {
          await backend.taskAction(task, action);
        } catch {
          failed++;
        }
      }
      getTransferFeed().reconcileSoon();
      if (failed) throw Error(`${failed} 个任务处理失败，请在传输列表中重试。`);
    } finally {
      floatBatchBusy = false;
    }
  }

  function floatingMenu() {
    if (!floatWindow || floatWindow.isDestroyed()) return;
    floatDrag?.("end");
    const guarded = (fn) => () =>
      Promise.resolve()
        .then(fn)
        .catch((error) => {
          if (isQuitting()) return;
          showMain();
          send({ type: "recovery-error", message: error.message });
        });
    const menu = Menu.buildFromTemplate(
      floatingMenuTemplate({
        tasks: getTransferFeed().snapshot(),
        ready: getBackend().state === "ready",
        busy: floatBatchBusy,
        open: () => showMain(),
        upload: () => {
          showMain();
          mainWindow.webContents.send("desktop:event", {
            type: "floating-upload",
          });
        },
        batch: (action) => guarded(() => floatingBatch(action))(),
        hide: guarded(() => saveSettings({ floatEnabled: false })),
        settings: guarded(() => openSettings()),
        quit: guarded(() => quitApp()),
      }),
    );
    menu.popup({ window: floatWindow });
  }

  async function createMainAndTray() {
    const settings = settingsStore.data;
    const initialMainBounds = visibleBounds(
      settings.mainBounds,
      screen.getAllDisplays(),
    );
    mainWindow = secureWindow({
      ...initialMainBounds,
      minWidth: 1000,
      minHeight: 640,
      frame: false,
      backgroundColor: "#ffffff",
      title: "网盘桌面",
      icon: icon(),
      show: false,
    });
    let boundsTimer;
    // Some mouse drivers deliver a Windows app command instead of a DOM
    // side-button event. Route it to the same directory-history action.
    mainWindow.on("app-command", (event, command) => {
      if (command !== "browser-backward" && command !== "browser-forward")
        return;
      event.preventDefault();
      mainWindow.webContents.send("desktop:event", {
        type: "directory-history",
        offset: command === "browser-backward" ? -1 : 1,
      });
    });
    const rememberBounds = () => {
      clearTimeout(boundsTimer);
      boundsTimer = setTimeout(() => {
        if (mainWindow.isDestroyed() || mainWindow.isMinimized()) return;
        settings.mainBounds = mainWindow.getNormalBounds();
        settings.mainMaximized = mainWindow.isMaximized();
        settingsStore.persist().catch(() => {});
      }, 300);
    };
    for (const event of ["move", "resize", "maximize", "unmaximize"]) {
      mainWindow.on(event, rememberBounds);
    }
    for (const event of [
      "display-added",
      "display-removed",
      "display-metrics-changed",
    ]) {
      screen.on(event, fitWindows);
    }
    if (settings.mainMaximized) mainWindow.maximize();
    mainWindow.on("close", (e) => {
      if (!isQuitting()) {
        e.preventDefault();
        if (settingsStore.data.closeToTray) mainWindow.hide();
        else quitApp();
      }
    });
    mainWindow.once("ready-to-show", () => {
      if (!mainWindow.isMaximized()) mainWindow.setBounds(initialMainBounds);
      fitWindow(mainWindow);
      if (!testMode) mainWindow.show();
    });
    tray = new Tray(
      nativeImage.createFromPath(path.join(__dirname, "assets", "tray.png")),
    );
    tray.setToolTip("网盘桌面");
    tray.on("double-click", () => showMain());
    updateTray();
    await mainWindow.loadURL(page("files"));
    if (settings.floatEnabled) createFloat();
    return mainWindow;
  }

  function snapshotWindowBounds() {
    if (mainWindow && !mainWindow.isDestroyed()) {
      settingsStore.data.mainBounds = mainWindow.getNormalBounds();
      settingsStore.data.mainMaximized = mainWindow.isMaximized();
    }
    if (floatWindow && !floatWindow.isDestroyed()) {
      const [x, y] = floatWindow.getPosition();
      settingsStore.data.floatPosition = { x, y };
    }
  }

  function destroyAuxWindows() {
    shareWindow?.destroy();
    settingsWindow?.destroy();
    floatWindow?.destroy();
    tray?.destroy();
  }

  return {
    send,
    isTrustedSender,
    fitWindow,
    fitWindows,
    showMain,
    openSettings,
    openShare,
    getShareSelection: () => shareSelection,
    closeShare: () => shareWindow?.close(),
    closeSettings: () => settingsWindow?.close(),
    updateTray,
    createFloat,
    closeFloat: () => floatWindow?.close(),
    handleFloatPointer: (phase) => floatDrag?.(phase),
    floatingMenu,
    createMainAndTray,
    snapshotWindowBounds,
    destroyAuxWindows,
    getMainWindow: () => mainWindow,
    getFloatWindow: () => floatWindow,
    getSettingsWindow: () => settingsWindow,
    getTray: () => tray,
    getTrayMenu: () => trayMenu,
  };
}

module.exports = { createWindowManager };
