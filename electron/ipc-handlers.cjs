const path = require("node:path");
const { dialog, shell } = require("electron");
const { verifyDrive } = require("./drive-login.cjs");
const {
  checkDownloadDirectory,
  checkUploadSource,
} = require("./transfer-storage.cjs");
const { validateName, remotePath, joinRemote } = require("./policy.cjs");

function createDispatcher({
  settingsStore,
  windows,
  officialLogin,
  getBackend,
  getTransferFeed,
  saveSettings,
  quitApp,
  logoutAccount,
  isLoggingOut,
  restartBackend,
}) {
  async function uploadPaths(paths, dir) {
    if (!Array.isArray(paths) || paths.length === 0 || paths.length > 1000) {
      throw new Error("请选择要上传的文件");
    }
    remotePath(dir);
    const backend = getBackend();
    const results = [];
    for (const local of paths) {
      if (typeof local !== "string" || !path.isAbsolute(local)) {
        throw new Error("本地文件路径无效");
      }
      const stat = await checkUploadSource(local);
      const remote = joinRemote(dir, path.basename(local));
      const body = stat.isDirectory()
        ? { local_folder: local, remote_folder: remote }
        : { local_path: local, remote_path: remote };
      results.push(
        await backend.request(
          stat.isDirectory() ? "/uploads/folder" : "/uploads",
          "POST",
          { ...body, conflict_strategy: settingsStore.data.uploadConflict },
        ),
      );
    }
    windows.send({ type: "tasks-changed" });
    return results;
  }

  return async function dispatch(command, p = {}) {
    if (
      isLoggingOut() &&
      (command === "backend:restart" ||
        (command.startsWith("auth:") &&
          !["auth:user", "auth:logout"].includes(command)))
    ) {
      throw Error("正在退出账号，请稍候");
    }

    const backend = getBackend();
    const transferFeed = getTransferFeed();
    const settings = settingsStore.data;
    const mainWindow = windows.getMainWindow();
    const settingsWindow = windows.getSettingsWindow();

    switch (command) {
      case "status":
        return { ...backend.status(), connection: transferFeed?.mode };
      case "backend:restart":
        return restartBackend();
      case "settings:get":
        return settings;
      case "settings:save":
        return saveSettings(p);
      case "settings:open":
        await windows.openSettings(p.section);
        return;
      case "settings:close":
        windows.closeSettings();
        return;
      case "window:minimize":
        return mainWindow.minimize();
      case "window:maximize":
        return mainWindow.isMaximized()
          ? mainWindow.unmaximize()
          : mainWindow.maximize();
      case "window:close":
        return mainWindow.close();
      case "window:show":
        return windows.showMain(p.route);
      case "float:pointer":
        if (!["start", "move", "end"].includes(p.phase)) {
          throw Error("无效的悬浮窗操作");
        }
        return windows.handleFloatPointer(p.phase);
      case "float:menu":
        return windows.floatingMenu();
      case "app:quit":
        return quitApp();
      case "auth:official":
        return officialLogin.open();
      case "auth:cookie":
        return officialLogin.loginWithCookie(p.cookies);
      case "auth:user":
        return backend.request("/auth/user");
      case "auth:qr":
        return backend.request("/auth/qrcode/generate", "POST");
      case "auth:qr-status": {
        const result = await backend.request(
          `/auth/qrcode/status?sign=${encodeURIComponent(p.sign)}`,
        );
        if (result.status === "success") await verifyDrive(backend);
        return result;
      }
      case "auth:logout":
        return logoutAccount();
      case "files:list":
        return backend.request(
          `/files?dir=${encodeURIComponent(remotePath(p.dir || "/"))}&page=${Math.max(1, Number(p.page) || 1)}&page_size=100&order=${["name", "size", "time"].includes(p.order) ? p.order : "name"}&desc=${!!p.desc}`,
        );
      case "files:search":
        if (!String(p.key || "").trim()) throw new Error("请输入搜索内容");
        return backend.request(
          `/files/search?key=${encodeURIComponent(p.key)}&page=${Math.max(1, Number(p.page) || 1)}&num=100&recursion=1`,
        );
      case "files:mkdir":
        return backend.request("/files/folder", "POST", {
          path: joinRemote(p.dir, p.name),
        });
      case "files:rename":
        return backend.request("/files/rename", "POST", {
          item: {
            path: remotePath(p.path),
            newname: validateName(p.name),
            id: p.id,
          },
        });
      case "files:move":
        return backend.request("/files/move", "POST", {
          items: p.items.map((i) => ({
            path: remotePath(i.path),
            dest: remotePath(p.dest),
            newname: validateName(i.name),
          })),
          ondup: "newcopy",
        });
      case "files:delete": {
        if (!Array.isArray(p.paths) || !p.paths.length || p.paths.length > 1000)
          throw new Error("请选择要删除的文件");
        const paths = p.paths.map(remotePath);
        if (paths.includes("/")) throw new Error("不能删除网盘根目录");
        // The renderer's file-delete dialog confirms the captured selection before IPC.
        return backend.request("/files/delete", "POST", { paths });
      }
      case "download": {
        if (!Array.isArray(p.items) || !p.items.length || p.items.length > 1000)
          throw Error("请选择要下载的文件");
        const required = p.items.reduce(
          (sum, item) =>
            sum +
            (Number.isSafeInteger(item.size) && item.size > 0 ? item.size : 0),
          0,
        );
        await checkDownloadDirectory(settings.downloadDir, required);
        const result = await backend.request("/downloads/batch", "POST", {
          items: p.items,
          target_dir: settings.downloadDir,
          conflict_strategy: settings.downloadConflict,
        });
        windows.send({ type: "tasks-changed" });
        return result;
      }
      case "upload:choose": {
        const chosen = await dialog.showOpenDialog(mainWindow, {
          title: p.folder ? "选择要上传的文件夹" : "选择要上传的文件",
          properties: p.folder ? ["openDirectory"] : ["openFile", "multiSelections"],
        });
        return chosen.canceled ? [] : uploadPaths(chosen.filePaths, p.dir || "/");
      }
      case "upload:drop":
        return uploadPaths(p.paths, p.dir || "/");
      case "tasks:list":
        return transferFeed.refresh();
      case "tasks:batch": {
        if (
          !["pause", "resume", "delete"].includes(p.action) ||
          !["download", "upload"].includes(p.kind) ||
          !Array.isArray(p.ids) ||
          !p.ids.length ||
          p.ids.length > 10000 ||
          p.ids.some((id) => typeof id !== "string")
        )
          throw new Error("批量传输参数无效");
        const ids = new Set(p.ids);
        const tasks = (await backend.tasks()).filter(
          (t) => t.kind === p.kind && ids.has(t.id),
        );
        let failed = ids.size - tasks.length;
        for (const task of tasks) {
          try {
            await backend.taskAction(task, p.action);
          } catch {
            failed++;
          }
        }
        transferFeed.reconcileSoon();
        return { succeeded: ids.size - failed, failed };
      }
      case "tasks:action": {
        if (
          !["pause", "resume", "delete"].includes(p.action) ||
          !["download", "upload"].includes(p.kind)
        )
          throw new Error("不支持的传输操作");
        const task = (await backend.tasks()).find(
          (t) => t.id === p.id && t.kind === p.kind,
        );
        if (!task) throw new Error("传输任务不存在");
        return backend.taskAction(task, p.action);
      }
      case "tasks:open-directory": {
        const task = (await backend.tasks()).find(
          (t) => t.id === p.id && t.kind === "download",
        );
        if (!task) throw new Error("下载任务不存在");
        if (!task.local_path || !path.isAbsolute(task.local_path))
          throw new Error("该任务没有有效的保存位置");
        const directory = task.folder
          ? task.local_path
          : path.dirname(task.local_path);
        const error = await shell.openPath(directory);
        if (error) throw new Error(`无法打开所在文件夹：${error}`);
        return;
      }
      case "directory:choose": {
        const chosen = await dialog.showOpenDialog(
          settingsWindow || mainWindow,
          {
            defaultPath: settings.downloadDir,
            properties: ["openDirectory", "createDirectory"],
          },
        );
        if (!chosen.canceled) {
          settings.downloadDir = chosen.filePaths[0];
          await settingsStore.persist();
          windows.send({ type: "settings", settings });
        }
        return settings;
      }
      case "directory:open":
        return shell.openPath(settings.downloadDir);
      case "share-window:open": {
        if (!Array.isArray(p.paths) || !p.paths.length || p.paths.length > 100) throw Error("请选择 1 至 100 个文件或文件夹");
        return windows.openShare(p.paths.map(remotePath), p.foldersOnly === true);
      }
      case "share-window:selection": return windows.getShareSelection();
      case "share-window:close": return windows.closeShare();
      case "shares:list": {
        const page = Math.max(1, Number(p.page) || 1);
        return backend.listShares(page);
      }
      case "shares:create": {
        if (!Array.isArray(p.paths) || !p.paths.length || p.paths.length > 100)
          throw new Error("请选择要分享的文件");
        const paths = p.paths.map(remotePath);
        const period = [0, 1, 7, 30].includes(Number(p.period))
          ? Number(p.period)
          : 7;
        const body = { paths, period };
        if (typeof p.pwd === "string" && p.pwd.trim()) {
          body.pwd = p.pwd.trim();
        }
        return backend.request("/shares", "POST", body);
      }
      case "shares:detail":
        if (!p.id) throw new Error("分享 ID 无效");
        return backend.request(`/shares/${encodeURIComponent(String(p.id))}`);
      case "shares:cancel":
        if (!Array.isArray(p.share_ids) || !p.share_ids.length)
          throw new Error("请选择要取消的分享");
        return backend.request("/shares/cancel", "POST", {
          share_ids: p.share_ids.map(Number),
        });
      case "shares:expire": {
        if (!Array.isArray(p.share_ids) || !p.share_ids.length)
          throw new Error("请选择要修改的分享");
        const rawDays = Number(p.days);
        const days = rawDays === 0 ? -1 : rawDays;
        if (![-1, 1, 3, 7, 30].includes(days)) {
          throw new Error("不支持的有效期选项");
        }
        return backend.request("/shares/expire", "POST", {
          share_ids: p.share_ids.map(Number),
          days,
        });
      }
      case "transfers:list":
        return backend.request("/transfers");
      case "transfers:preview":
        if (!String(p.share_url || "").trim())
          throw new Error("请输入分享链接");
        return backend.request("/transfers/preview", "POST", {
          share_url: String(p.share_url).trim(),
          password: p.password ? String(p.password).trim() : null,
        });
      case "transfers:create": {
        if (!String(p.share_url || "").trim())
          throw new Error("请输入分享链接");
        const savePath = remotePath(p.save_path || "/");
        return backend.request("/transfers", "POST", {
          share_url: String(p.share_url).trim(),
          password: p.password ? String(p.password).trim() : null,
          save_path: savePath,
          save_fs_id: 0,
          auto_download: false,
          is_share_direct_download: false,
          ...(Array.isArray(p.selected_fs_ids) && p.selected_fs_ids.length
            ? { selected_fs_ids: p.selected_fs_ids.map(Number) }
            : {}),
        });
      }
      case "transfers:cancel":
        if (!p.id) throw new Error("转存任务 ID 无效");
        return backend.request(
          `/transfers/${encodeURIComponent(String(p.id))}/cancel`,
          "POST",
        );
      case "transfers:delete":
        if (!p.id) throw new Error("转存任务 ID 无效");
        return backend.request(
          `/transfers/${encodeURIComponent(String(p.id))}`,
          "DELETE",
        );
      case "subscriptions:list":
        return backend.request("/share-sync/subscriptions");
      case "subscriptions:create": {
        if (!String(p.name || "").trim()) throw new Error("请输入订阅名称");
        if (!String(p.share_url || "").trim())
          throw new Error("请输入分享链接");
        const savePath = remotePath(p.remote_path || "/");
        return backend.request("/share-sync/subscriptions", "POST", {
          name: String(p.name).trim(),
          share_url: String(p.share_url).trim(),
          password: p.password ? String(p.password).trim() : null,
          include_paths: [],
          exclude_patterns: [],
          exclude_regex_patterns: [],
          include_patterns: [],
          include_regex_patterns: [],
          exclude_paths: [],
          targets: [
            {
              kind: "netdisk",
              remote_path: savePath,
              save_fs_id: 0,
            },
          ],
          poll_config: {
            enabled: true,
            mode: "interval",
            interval_secs: Math.max(300, Number(p.interval_secs) || 3600),
          },
        });
      }
      case "subscriptions:enable":
        if (!p.id) throw new Error("订阅 ID 无效");
        return backend.request(
          `/share-sync/subscriptions/${encodeURIComponent(String(p.id))}/enable`,
          "POST",
        );
      case "subscriptions:disable":
        if (!p.id) throw new Error("订阅 ID 无效");
        return backend.request(
          `/share-sync/subscriptions/${encodeURIComponent(String(p.id))}/disable`,
          "POST",
        );
      case "subscriptions:trigger":
        if (!p.id) throw new Error("订阅 ID 无效");
        return backend.request(
          `/share-sync/subscriptions/${encodeURIComponent(String(p.id))}/trigger`,
          "POST",
        );
      case "subscriptions:delete":
        if (!p.id) throw new Error("订阅 ID 无效");
        return backend.request(
          `/share-sync/subscriptions/${encodeURIComponent(String(p.id))}`,
          "DELETE",
        );
      default:
        throw new Error("未知操作");
    }
  };
}

module.exports = { createDispatcher };
