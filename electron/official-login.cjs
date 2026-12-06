const { BrowserWindow } = require("electron");
const { completeCookie, importDriveCookie } = require("./drive-login.cjs");
const { isOfficialLoginUrl, cookieHeader } = require("./policy.cjs");

function createOfficialLogin({ session, getMainWindow, getBackend, send }) {
  let loginWindow = null;

  async function loginWithCookie(cookies) {
    const user = await importDriveCookie(getBackend(), cookies);
    send({ type: "logged-in", user });
    return user;
  }

  async function open() {
    if (loginWindow && !loginWindow.isDestroyed()) {
      loginWindow.focus();
      return;
    }
    // In-memory browser session; upstream's account store remembers the login.
    const authSession = session.fromPartition("official-login");
    authSession.setPermissionRequestHandler((_wc, _permission, callback) =>
      callback(false),
    );
    loginWindow = new BrowserWindow({
      width: 1000,
      height: 760,
      title: "百度官方账号登录",
      parent: getMainWindow(),
      autoHideMenuBar: true,
      webPreferences: {
        session: authSession,
        nodeIntegration: false,
        contextIsolation: true,
        sandbox: true,
      },
    });
    const w = loginWindow;
    w.webContents.setWindowOpenHandler(({ url }) => {
      if (isOfficialLoginUrl(url)) w.loadURL(url);
      return { action: "deny" };
    });
    w.webContents.on("will-navigate", (e, url) => {
      if (!isOfficialLoginUrl(url)) e.preventDefault();
    });
    w.webContents.on("will-redirect", (e, url) => {
      if (!isOfficialLoginUrl(url)) e.preventDefault();
    });

    let pending = false;
    let lastCookie = "";
    let interval;

    const capture = async () => {
      if (pending || w.isDestroyed()) return;
      const current = w.webContents.getURL();
      if (!current.startsWith("https://pan.baidu.com/")) return;
      pending = true;
      try {
        const cookies = cookieHeader(
          await authSession.cookies.get({
            url: "https://pan.baidu.com/api/list",
          }),
        );
        if (w.isDestroyed() || !completeCookie(cookies) || cookies === lastCookie)
          return;
        lastCookie = cookies;
        await loginWithCookie(cookies);
        if (!w.isDestroyed()) w.close();
      } catch {
        if (!w.isDestroyed()) {
          w.setTitle("网盘验证未通过，请刷新网页重试或改用扫码登录");
          send({
            type: "login-error",
            message:
              "尚未验证网盘文件访问权限。请刷新官方页面重试，或改用扫码登录。",
          });
        }
      } finally {
        pending = false;
      }
    };

    w.webContents.on("did-finish-load", () => {
      lastCookie = "";
      void capture();
    });
    interval = setInterval(capture, 2000);
    w.on("closed", () => {
      clearInterval(interval);
      loginWindow = null;
    });

    await authSession.clearStorageData({ storages: ["cookies"] });
    if (!w.isDestroyed()) await w.loadURL("https://pan.baidu.com/");
  }

  return {
    open,
    loginWithCookie,
    getWindow: () => loginWindow,
    close: () => loginWindow?.close(),
    destroy: () => loginWindow?.destroy(),
  };
}

module.exports = { createOfficialLogin };
