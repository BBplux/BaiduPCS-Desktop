const fs = require("node:fs/promises");
const path = require("node:path");

// The kernel omits the creation timestamp. Read the original list using the
// same active account; only explicitly mapped fields may cross IPC.
async function readSharePage(directory, uid, page) {
  const store = JSON.parse(
    await fs.readFile(path.join(directory, "config", "accounts.json"), "utf8"),
  );
  const user = store.users.find((item) => String(item.uid) === String(uid));
  if (!user || String(store.active_uid) !== String(uid))
    throw Error("账号已切换，请刷新分享列表");
  const cookie =
    user.cookies ||
    [
      ["BDUSS", user.bduss],
      ["STOKEN", user.stoken],
      ["BAIDUID", user.baiduid],
    ]
      .filter(([, value]) => value)
      .map(([key, value]) => `${key}=${value}`)
      .join("; ");
  const url = new URL("https://pan.baidu.com/share/record");
  url.search = new URLSearchParams({
    page: String(page),
    desc: "1",
    order: "time",
  }).toString();
  const response = await fetch(url, {
    redirect: "error",
    signal: AbortSignal.timeout(12000),
    headers: { Cookie: cookie, Referer: "https://pan.baidu.com/disk/home" },
  });
  if (!response.ok) throw Error(`读取分享列表失败（HTTP ${response.status}）`);
  const data = await response.json();
  if (data.errno !== 0 || !Array.isArray(data.list))
    throw Error(`无法读取分享列表（errno=${Number(data.errno)}）`);
  return data;
}

function normalizePage(raw, page) {
  const seen = new Set();
  const list = [];
  for (const item of raw.list) {
    const id = Number(item.shareId);
    if (!Number.isSafeInteger(id) || id <= 0)
      throw Error("分享记录缺少有效标识，请刷新后重试");
    if (seen.has(id)) continue;
    seen.add(id);
    list.push({
      share_id: id,
      typical_path: item.typicalPath || "",
      fs_ids: item.fsIds || [],
      shortlink: item.shortlink || "",
      status: Number(item.status || 0),
      public: Number(item.public || 0),
      typical_category: Number(item.typicalCategory ?? 0),
      share_time: Number(item.ctime) || 0,
      valid_days: Number(item.opExpireDays) || Number(item.oriExpiredType) || null,
      expired_type: Number(item.expiredType || 0),
      expired_time: Number(item.expiredTime || 0),
      last_expire_time: Number(item.lastExpireTime || 0),
      view_count: Number(item.vCnt || 0),
      download_count: item.dCnt ?? null,
      transfer_count: item.tCnt ?? null,
    });
  }
  return {
    list,
    page,
    total: Number(raw.count ?? list.length),
    count: list.length,
    has_more: Number(raw.nextpage) > 0 && list.length > 0,
  };
}

module.exports = { readSharePage, normalizePage };
