import type { Task } from "../types";

const FINISHED_STATUSES: readonly string[] = [
  "completed",
  "rapid_upload_success",
  "skipped",
  "cancelled",
];
const ACTIVE_SPEED_STATUSES: readonly string[] = [
  "downloading",
  "uploading",
];

export const done = (t: Task) => FINISHED_STATUSES.includes(t.status);

export const taskName = (t: Task) =>
  t.remote_path.split("/").filter(Boolean).at(-1) ||
  t.local_path.split(/[\\/]/).at(-1) ||
  "传输任务";

export const transferring = (t: Task) => ACTIVE_SPEED_STATUSES.includes(t.status);
export const transferred = (t: Task) =>
  (t.kind === "download" ? t.downloaded_size : t.uploaded_size) || 0;

export const progress = (t: Task) =>
  t.total_size > 0
    ? Math.min(100, Math.round((transferred(t) / t.total_size) * 100))
    : done(t) ? 100 : 0;

export interface TransferEntry extends Task {
  members?: Task[];
  remainingCount?: number;
  fileCount?: number;
}

// Each folder selection has its own identity, even for repeated transfers of the same path.
export function transferEntries(
  tasks: Task[],
  history: boolean,
  inside?: string,
): TransferEntry[] {
  if (inside)
    return tasks.filter((t) => t.group?.id === inside && done(t) === history);
  const entries: TransferEntry[] = [],
    groups = new Map<string, Task[]>();
  for (const t of tasks) {
    if (!t.group) continue;
    const g = groups.get(t.group.id);
    if (g) g.push(t);
    else groups.set(t.group.id, [t]);
  }
  for (const t of tasks) {
    if (!t.group) {
      if (done(t) === history) entries.push(t);
      continue;
    }
    const all = groups.get(t.group.id);
    if (!all) continue;
    groups.delete(t.group.id);
    const members = all.filter((m) => done(m) === history);
    if (!members.length) continue;
    const live =
      members.find(transferring) ||
      members.find((m) => ["queued", "pending"].includes(m.status)) ||
      members.find((m) => m.status === "failed") ||
      members[0]!;
    const count = history ? all.length - members.length : members.length;
    const entry: TransferEntry = {
      ...t,
      ...t.group,
      group: t.group,
      folder: true,
      members,
      remainingCount: count,
      fileCount: all.length,
      status: history ? "completed" : live.status,
      error: live.error,
      failure_reason: live.failure_reason,
      total_size: 0,
      downloaded_size: 0,
      uploaded_size: 0,
      speed: 0,
      completed_at: 0,
    };
    for (const m of all) {
      entry.total_size += m.total_size;
      const n = done(m) ? m.total_size : transferred(m);
      if (m.kind === "upload") entry.uploaded_size! += n;
      else entry.downloaded_size! += n;
      if (transferring(m)) entry.speed += m.speed;
      entry.completed_at = Math.max(
        entry.completed_at || 0,
        m.completed_at || 0,
      );
    }
    entries.push(entry);
  }
  return entries;
}
export const memberTasks = (entry: TransferEntry) => entry.members || [entry];
export const countTransferRoots = (tasks: Task[]) =>
  new Set(tasks.map((t) => t.kind + ":" + (t.group?.id || t.id))).size;
