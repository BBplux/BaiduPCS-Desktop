const path = require("node:path");

function parseCheckFlags(argv, isPackaged) {
  const restartVerification = argv.includes("--verify-restart") && !isPackaged;
  const acceptanceTest = argv.includes("--acceptance-test");
  const floatingTest = argv.includes("--floating-test");
  const gridTest = argv.includes("--grid-test");
  const columnsTest = argv.includes("--columns-test");
  const navigationTest =
    argv.includes("--navigation-test") ||
    argv.includes("--breadcrumb-test") ||
    argv.includes("--file-delete-test");
  const uiStyleTest = argv.includes("--ui-style-test");
  const windowSizeTest = argv.includes("--window-size-test");
  const settingsDragTest =
    argv.includes("--settings-drag-test") || argv.includes("--settings-test");
  const logoutTest = argv.includes("--logout-test");
  const sharesOnly = argv.includes("--shares-test");
  const fileShareOnly = argv.includes("--file-share-test") || argv.includes("--file-menu-test");
  const sharesTransferTest = fileShareOnly || sharesOnly || argv.includes("--shares-transfer-test");
  const smokeTest = argv.includes("--smoke-test");
  const testMode =
    logoutTest ||
    sharesTransferTest ||
    smokeTest ||
    restartVerification ||
    acceptanceTest ||
    floatingTest ||
    gridTest ||
    columnsTest ||
    navigationTest ||
    uiStyleTest ||
    windowSizeTest ||
    settingsDragTest;
  return {
    restartVerification,
    acceptanceTest,
    floatingTest,
    gridTest,
    columnsTest,
    navigationTest,
    uiStyleTest,
    windowSizeTest,
    settingsDragTest,
    logoutTest,
    fileShareOnly,
    sharesOnly,
    sharesTransferTest,
    smokeTest,
    testMode,
  };
}

async function prepareChecks(flags, backendDirectory) {
  if (flags.logoutTest) {
    await require("./check-logout.cjs").prepare(backendDirectory);
  }
}

async function runChecks(flags, ctx) {
  const {
    app,
    mainWindow,
    floatWindow,
    backend,
    dispatch,
    quitApp,
    session,
    screen,
    tray,
    transferFeed,
    createFloat,
    fitWindows,
    getFloatWindow,
    getTrayMenu,
    getSettingsWindow,
  } = ctx;

  if (flags.sharesTransferTest) {
    transferFeed.stop();
    mainWindow.showInactive();
    await require("./check-shares-transfer.cjs").run({
      mainWindow,
      backend,
      sharesOnly: flags.sharesOnly,
      fileShareOnly: flags.fileShareOnly,
      output: path.resolve("artifacts"),
    });
    await quitApp();
    return;
  }

  if (flags.logoutTest) {
    await require("./check-logout.cjs").run({
      mainWindow,
      backend,
      session,
    });
    await quitApp();
    return;
  }

  if (flags.windowSizeTest) {
    transferFeed.stop();
    await require("./check-window-size.cjs").run({ app, mainWindow });
    return;
  }

  if (flags.uiStyleTest) {
    transferFeed.stop();
    mainWindow.showInactive();
    const pages = (
      process.argv
        .find((a) => a.startsWith("--ui-style-pages="))
        ?.split("=")[1] || "files,transfers,settings,floating"
    ).split(",");
    const context = {
      mainWindow,
      backend,
      output: path.resolve("artifacts"),
    };
    if (pages.includes("files"))
      await require("./smoke-files.cjs").run({
        ...context,
        styleOnly: true,
      });
    if (pages.includes("transfers"))
      await require("./smoke-transfers.cjs").run(context);
    if (pages.includes("settings"))
      await require("./check-settings-drag.cjs").run({
        mainWindow,
        dispatch,
        getSettingsWindow,
        verifyStyle: true,
      });
    if (pages.includes("floating")) {
      createFloat();
      await require("./check-ui-style.cjs").floating(getFloatWindow());
    }
    console.log(`UI style checks passed (${pages.join(", ")})`);
    await quitApp();
    return;
  }

  if (flags.settingsDragTest) {
    transferFeed.stop();
    mainWindow.showInactive();
    await require("./check-settings-drag.cjs").run({
      mainWindow,
      dispatch,
      getSettingsWindow,
    });
    await quitApp();
    return;
  }

  if (flags.gridTest || flags.columnsTest || flags.navigationTest) {
    transferFeed.stop();
    mainWindow.showInactive();
    await require(
      flags.navigationTest
        ? "./smoke-files.cjs"
        : flags.columnsTest
          ? "./smoke-columns.cjs"
          : "./smoke-grid.cjs",
    ).run({
      mainWindow,
      backend,
      output: path.resolve("artifacts"),
      navigationOnly: flags.navigationTest,
    });
    console.log(
      flags.navigationTest
        ? "File navigation checks passed"
        : flags.columnsTest
          ? "Column resize checks passed"
          : "Grid view checks passed",
    );
    await quitApp();
    return;
  }

  if (flags.floatingTest) {
    await require("./smoke-floating.cjs").run({
      mainWindow,
      getFloatWindow,
      dispatch,
      screen,
      backend,
      transferFeed,
      fitWindows,
    });
    await quitApp();
    return;
  }

  if (flags.acceptanceTest) {
    await require("./smoke-acceptance.cjs").run({
      app,
      mainWindow,
      backend,
      dispatch,
      quitApp,
      transferFeed,
      getFloatWindow,
    });
    return;
  }

  if (flags.restartVerification) {
    await require("../../scripts/desktop-restart-phase.cjs").run({
      app,
      backend,
      dispatch,
      quitApp,
      getFloatWindow,
    });
    return;
  }

  if (flags.testMode) {
    await require("./smoke.cjs").run({
      app,
      mainWindow,
      floatWindow,
      backend,
      dispatch,
      quitApp,
      getFloatWindow,
      getTrayMenu,
      getSettingsWindow,
      tray,
      transferFeed,
      fitWindows,
    });
  }
}

module.exports = { parseCheckFlags, prepareChecks, runChecks };
