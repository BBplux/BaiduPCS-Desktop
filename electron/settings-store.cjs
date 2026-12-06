const fs = require("node:fs/promises");
const path = require("node:path");
const {
  downloadConflicts: DOWNLOAD_CONFLICTS,
  uploadConflicts: UPLOAD_CONFLICTS,
} = require("./transfer-constants.json");

const BOOLEAN_KEYS = [
  "closeToTray",
  "floatEnabled",
  "startAtLogin",
  "autoResume",
  "confirmExit",
];

function createSettingsStore(app) {
  let filePath = "";
  let writeQueue = Promise.resolve();
  const data = {
    downloadDir: "",
    closeToTray: true,
    floatEnabled: true,
    startAtLogin: false,
    autoResume: false,
    confirmExit: true,
    downloadConflict: "auto_rename",
    uploadConflict: "auto_rename",
    floatPosition: null,
    mainBounds: null,
    mainMaximized: false,
  };

  async function load({ resetWindowBounds = false } = {}) {
    const userData = app.getPath("userData");
    filePath = path.join(userData, "settings.json");
    await fs.mkdir(userData, { recursive: true });
    data.downloadDir = app.getPath("downloads");
    try {
      Object.assign(data, JSON.parse(await fs.readFile(filePath, "utf8")));
    } catch {}
    if (resetWindowBounds) {
      data.mainBounds = null;
      data.mainMaximized = false;
    }
    return data;
  }

  async function persist() {
    const snapshot = JSON.stringify(data, null, 2);
    writeQueue = writeQueue
      .catch(() => {})
      .then(async () => {
        await fs.writeFile(filePath + ".tmp", snapshot);
        await fs.rename(filePath + ".tmp", filePath);
      });
    return writeQueue;
  }

  function applyPatch(patch) {
    for (const key of BOOLEAN_KEYS) {
      if (typeof patch[key] === "boolean") data[key] = patch[key];
    }
    if (DOWNLOAD_CONFLICTS.includes(patch.downloadConflict)) {
      data.downloadConflict = patch.downloadConflict;
    }
    if (UPLOAD_CONFLICTS.includes(patch.uploadConflict)) {
      data.uploadConflict = patch.uploadConflict;
    }
    return data;
  }

  return { data, load, persist, applyPatch };
}

module.exports = { createSettingsStore };
