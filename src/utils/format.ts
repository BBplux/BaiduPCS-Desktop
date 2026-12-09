function pad2(n: number) {
  return String(n).padStart(2, "0");
}

function toDate(ts: number) {
  if (!ts) return null;
  const ms = ts > 1e12 ? ts : ts * 1000;
  const d = new Date(ms);
  return Number.isNaN(d.getTime()) ? null : d;
}

export function formatDateDot(seconds: number) {
  const d = toDate(seconds);
  if (!d) return "-";
  return `${d.getFullYear()}.${pad2(d.getMonth() + 1)}.${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

export function formatDateYMD(seconds: number) {
  const d = toDate(seconds);
  if (!d) return "-";
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

export function formatDateTime(ts: number) {
  const d = toDate(ts);
  if (!d) return "-";
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

export function formatInterval(secs?: number) {
  if (!secs) return "每1小时";
  if (secs < 3600) return `每${Math.max(1, Math.round(secs / 60))}分钟`;
  if (secs < 86400) return `每${Math.round(secs / 3600)}小时`;
  return secs === 86400 ? "每天" : `每${Math.round(secs / 86400)}天`;
}
