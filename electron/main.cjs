const {
  app,
  ipcMain,
  dialog,
  session,
  safeStorage,
  screen,
  powerMonitor,
} = require("electron");
const path = require("node:path");

app.setName("网盘桌面");
// Keep the established profile when renaming the application so accounts,
// settings, and saved transfers remain available. Test mode overrides it below.
app.setPath("userData", path.join(app.getPath("appData"), "网盘桌面"));

const { Backend } = require("./backend.cjs");
const { TransferFeed } = require("./transfer-feed.cjs");
const { bindPowerEvents } = require("./desktop-power.cjs");
const { finished } = require("./policy.cjs");
const { createSettingsStore } = require("./settings-store.cjs");
const { createOfficialLogin } = require("./official-login.cjs");
const { createWindowManager } = require("./window-manager.cjs");
const { createDispatcher } = require("./ipc-handlers.cjs");

const checkRunner = app.isPackaged ? null : require("./checks/runner.cjs");
const packageCheck = app.isPackaged && process.argv.includes("--verify-package");
const checkFlags = checkRunner
  ? checkRunner.parseCheckFlags(process.argv, app.isPackaged)
  : { testMode: false };
const testMode = checkFlags.testMode || packageCheck;

if (testMode) {
  app.setPath(
    "userData",
    packageCheck ? require("node:fs").mkdtempSync(path.join(app.getPath("temp"), "pcs-package-check-")) :
    checkFlags.restartVerification
      ? path.resolve(
          process.argv
            .find((arg) => arg.startsWith("--verification-root="))
            .slice("--verification-root=".length),
        )
      : path.resolve(
          checkFlags.logoutTest
            ? ".runtime/logout"
            : checkFlags.acceptanceTest
              ? ".runtime/acceptance"
              : ".runtime/smoke",
        ),
  );
}

const settingsStore = createSettingsStore(app);
let backend = null;
let transferFeed = null;
let quitting = false;
let quittingPromise = null;
let restarting = null;
let loggingOut = null;

const windows = createWindowManager({
  testMode,
  settingsStore,
  getBackend: () => backend,
  getTransferFeed: () => transferFeed,
  getLoginWindow: () => officialLogin.getWindow(),
  isQuitting: () => quitting,
  saveSettings,
  quitApp,
});

const officialLogin = createOfficialLogin({
  session,
  getMainWindow: () => windows.getMainWindow(),
  getBackend: () => backend,
  send: (data) => windows.send(data),
});

async function saveSettings(patch) {
  const settings = settingsStore.applyPatch(patch);
  await settingsStore.persist();
  if (!testMode) {
    app.setLoginItemSettings({ openAtLogin: settings.startAtLogin });
  }
  if (settings.floatEnabled) windows.createFloat();
  else windows.closeFloat();
  windows.updateTray();
  windows.send({ type: "settings", settings });
  return settings;
}

async function restartBackend() {
  if (restarting) return restarting;
  if (backend.state === "ready") return backend.status();
  restarting = (async () => {
    transferFeed.stop();
    await backend.stop();
    await backend.start();
    if (backend.state !== "ready") throw new Error(backend.error);
    try {
      await backend.recoverTransfers(settingsStore.data.autoResume);
    } catch {
      windows.send({
        type: "recovery-error",
        message: "后台已恢复，部分传输未能恢复，请在传输列表中重试。",
      });
    } finally {
      transferFeed.start();
    }
    return backend.status();
  })();
  try {
    return await restarting;
  } finally {
    restarting = null;
  }
}

async function logoutAccount() {
  windows.closeShare();
  if (loggingOut) return loggingOut;
  loggingOut = (async () => {
    if (quittingPromise || restarting) {
      throw Error("客户端正在重启或退出，请稍候");
    }
    const { active_uid } = await backend.request("/accounts/list");
    officialLogin.close();
    const loginSession = session.fromPartition("official-login");
    await loginSession.clearStorageData();
    await loginSession.clearCache();
    if (active_uid != null) {
      // Stop pauses transfers and waits for the kernel to exit. Do not use the
      // kernel account-deletion API: it also removes the user's transfer history.
      await backend.stop();
      try {
        await require("./account-logout.cjs").forgetCurrentAccount(
          path.join(backend.directory, "config"),
          active_uid,
        );
        transferFeed.tasks.clear();
        windows.send({ type: "logged-out" });
      } finally {
        await backend.start();
        if (backend.state === "ready") transferFeed.start();
      }
    } else {
      windows.send({ type: "logged-out" });
    }
  })();
  try {
    return await loggingOut;
  } finally {
    loggingOut = null;
  }
}

async function quitApp({ forUpdate = false } = {}) {
  if (quittingPromise) return quittingPromise;
  quittingPromise = (async () => {
    try {
      if (loggingOut) await loggingOut.catch(() => {});
      const tasks = backend.state === "ready" ? await backend.tasks() : [];
      const mainWindow = windows.getMainWindow();
      if (
        !testMode &&
        !forUpdate &&
        settingsStore.data.confirmExit &&
        tasks.some((t) => !finished(t))
      ) {
        const result = await dialog.showMessageBox(mainWindow, {
          type: "question",
          buttons: ["保留后台传输", "退出"],
          defaultId: 0,
          cancelId: 0,
          message: "仍有未完成的传输任务",
          detail: "退出将暂停任务并保存进度，下次启动可继续。",
          checkboxLabel: "下次不再提示",
          checkboxChecked: false,
        });
        if (result.response !== 1) return;
        if (result.checkboxChecked) {
          settingsStore.data.confirmExit = false;
          await settingsStore.persist();
        }
      }
      windows.snapshotWindowBounds();
      await settingsStore.persist();
      await backend.stop();
      quitting = true;
      transferFeed?.stop();
      officialLogin.destroy();
      windows.destroyAuxWindows();
      app.quit();
    } catch (error) {
      if (!testMode) {
        await dialog.showMessageBox(windows.getMainWindow(), {
          type: "error",
          message: "尚未退出",
          detail: `无法确认任务已经保存：${error.message}`,
        });
      }
    } finally {
      quittingPromise = null;
    }
  })();
  return quittingPromise;
}

const dispatch = createDispatcher({
  settingsStore,
  windows,
  officialLogin,
  getBackend: () => backend,
  getTransferFeed: () => transferFeed,
  saveSettings,
  quitApp,
  logoutAccount,
  isLoggingOut: () => Boolean(loggingOut),
  restartBackend,
});

if (!app.requestSingleInstanceLock()) app.quit();
else if (process.argv.includes("--quit-for-update")) app.quit();
else {
  app.on("second-instance", (_event, argv) => {
    if (argv.includes("--quit-for-update")) void quitApp({ forUpdate: true });
    else if (windows.getMainWindow()) windows.showMain();
  });
  app.on("before-quit", (e) => {
    if (!quitting) {
      e.preventDefault();
      quitApp();
    }
  });
  app.on("window-all-closed", () => {});
  app
    .whenReady()
    .then(async () => {
      const settings = await settingsStore.load({
        resetWindowBounds:
          process.argv.includes("--reset-window-bounds") ||
          Boolean(checkFlags.windowSizeTest),
      });
      backend = new Backend({
        executable: app.isPackaged
          ? path.join(process.resourcesPath, "backend/baidu-netdisk-rust.exe")
          : path.join(__dirname, "../vendor/backend/baidu-netdisk-rust.exe"),
        directory: path.join(app.getPath("userData"), "backend"),
        downloads: settings.downloadDir,
        safeStorage,
      });
      if (checkRunner) {
        await checkRunner.prepareChecks(checkFlags, backend.directory);
      }
      transferFeed = new TransferFeed({
        backend,
        onTasks: (tasks) => windows.send({ type: "tasks", tasks }),
        onState: (connection) =>
          windows.send({
            type: "backend",
            status: { ...backend.status(), connection },
          }),
      });
      backend.on("status", (status) => {
        if (status.state !== "ready") transferFeed.stop();
        windows.send({
          type: "backend",
          status: { ...status, connection: transferFeed.mode },
        });
      });
      const unbindPowerEvents = bindPowerEvents(
        powerMonitor,
        backend,
        transferFeed,
      );
      app.once("will-quit", unbindPowerEvents);

      ipcMain.handle("desktop:call", async (event, command, payload) => {
        if (!windows.isTrustedSender(event)) {
          throw new Error("不受信任的调用来源");
        }
        try {
          return { ok: true, data: await dispatch(command, payload) };
        } catch (error) {
          return { ok: false, error: error.message };
        }
      });

      const mainWindow = await windows.createMainAndTray();
      await backend.start();
      windows.send({ type: "backend", status: backend.status() });
      if (backend.state === "ready") {
        try {
          await backend.recoverTransfers(settings.autoResume);
        } catch {
          windows.send({
            type: "recovery-error",
            message: "部分传输未能恢复，请在传输列表中重试。",
          });
        }
        transferFeed.start();
      }
      if (packageCheck) {
        if (backend.state !== "ready" || !await mainWindow.webContents.executeJavaScript("!!document.querySelector('[data-nav-tab=all]')")) {
          throw Error("Packaged renderer or backend did not initialize");
        }
        console.log("Packaged renderer and backend verified");
        await quitApp({ forUpdate: true });
      }
      if (checkRunner && testMode) {
        await checkRunner.runChecks(checkFlags, {
          app,
          mainWindow,
          floatWindow: windows.getFloatWindow(),
          backend,
          dispatch,
          quitApp,
          session,
          screen,
          tray: windows.getTray(),
          transferFeed,
          createFloat: () => windows.createFloat(),
          fitWindows: () => windows.fitWindows(),
          getFloatWindow: () => windows.getFloatWindow(),
          getTrayMenu: () => windows.getTrayMenu(),
          getSettingsWindow: () => windows.getSettingsWindow(),
        });
      }
    })
    .catch((error) => {
      console.error(error.message);
      quitting = true;
      backend?.child?.kill();
      app.exit(1);
    });
}
