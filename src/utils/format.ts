import dayjs from "dayjs";

export function bytes(value = 0, decimals = 1): string {
  if (!Number.isFinite(value) || value <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"],
    i = Math.min(4, Math.floor(Math.log(value) / Math.log(1024)));
  return `${(value / 1024 ** i).toFixed(i > 0 ? decimals : 0)} ${units[i]}`;
}

function formatTimestamp(ts: number, pattern: string) {
  if (!ts) return "-";
  const date = ts > 1e12 ? dayjs(ts) : dayjs.unix(ts);
  return date.isValid() ? date.format(pattern) : "-";
}

export const formatDateDot = (ts: number) => formatTimestamp(ts, "YYYY.MM.DD HH:mm");
export const formatDateYMD = (ts: number) => formatTimestamp(ts, "YYYY-MM-DD");
export const formatDateTime = (ts: number) => formatTimestamp(ts, "YYYY-MM-DD HH:mm");

export function formatInterval(secs?: number) {
  if (!secs) return "每1小时";
  if (secs < 3600) return `每${Math.max(1, Math.round(secs / 60))}分钟`;
  if (secs < 86400) return `每${Math.round(secs / 3600)}小时`;
  return secs === 86400 ? "每天" : `每${Math.round(secs / 86400)}天`;
}
