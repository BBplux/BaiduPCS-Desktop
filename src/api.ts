import { toRaw } from "vue";
import { Events } from "@wailsio/runtime";
import { DesktopService } from "./bindings/github.com/BBplux/BaiduPCS-Desktop/internal/app";
import { installDevMockBridge } from "./dev-mock";
import type { DesktopEvent, IpcCommand, IpcContract, Task } from "./types";

export const FINISHED_STATUSES: readonly string[] = [
  "completed",
  "rapid_upload_success",
  "skipped",
  "cancelled",
];
export const ACTIVE_SPEED_STATUSES: readonly string[] = [
  "downloading",
  "uploading",
];

function unwrapIpcPayload(value: unknown): unknown {
  const raw = toRaw(value);
  if (raw === null || typeof raw !== "object") return raw;
  if (Array.isArray(raw)) return raw.map(unwrapIpcPayload);
  if (Object.getPrototypeOf(raw) === Object.prototype) {
    const plain: Record<string, unknown> = {};
    for (const [key, item] of Object.entries(raw)) {
      plain[key] = unwrapIpcPayload(item);
    }
    return plain;
  }
  return raw;
}

export class DesktopError extends Error {
  constructor(message: string, readonly code?: string) {
    super(message);
  }
}

function ensureWailsBridge() {
  if (typeof window === "undefined" || window.desktop) return;
  if (
    import.meta.env.DEV &&
    new URLSearchParams(window.location.search).get("mock") === "1"
  ) {
    installDevMockBridge();
    return;
  }
  window.desktop = {
    call: async (command: string, payload?: unknown) => {
      const res = await DesktopService.Call(
        command,
        payload === undefined ? null : payload,
      );
      return res;
    },
    filePath: (file: File) => (file as File & { path?: string }).path || file.name,
    on: (callback: (event: DesktopEvent) => void) => {
      return Events.On("desktop:event", (ev) => {
        if (ev?.data) callback(ev.data as DesktopEvent);
      });
    },
  };
}

ensureWailsBridge();

type CommandsWithoutRequiredPayload = {
  [K in IpcCommand]: undefined extends IpcContract[K]["payload"] ? K : never;
}[IpcCommand];

export function call<K extends CommandsWithoutRequiredPayload>(
  command: K,
  payload?: IpcContract[K]["payload"],
): Promise<IpcContract[K]["result"]>;
export function call<K extends IpcCommand>(
  command: K,
  payload: IpcContract[K]["payload"],
): Promise<IpcContract[K]["result"]>;
export async function call(command: IpcCommand, payload?: unknown) {
  ensureWailsBridge();
  if (!window.desktop) throw new Error("请使用桌面客户端打开此页面");
  const result = await window.desktop.call(
    command,
    payload === undefined ? undefined : unwrapIpcPayload(payload),
  );
  if (!result?.ok) throw new DesktopError(result?.error || "操作失败", result?.code);
  return result.data;
}

export function bytes(value = 0, decimals = 1): string {
  if (!Number.isFinite(value) || value <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"],
    i = Math.min(4, Math.floor(Math.log(value) / Math.log(1024)));
  return `${(value / 1024 ** i).toFixed(i > 0 ? decimals : 0)} ${units[i]}`;
}

export const done = (t: Task) => FINISHED_STATUSES.includes(t.status);

export const taskName = (t: Task) =>
  t.remote_path.split("/").filter(Boolean).at(-1) ||
  t.local_path.split(/[\\/]/).at(-1) ||
  "传输任务";

export const progress = (t: Task) =>
  t.total_size > 0
    ? Math.min(
        100,
        Math.round(
          (((t.kind === "download" ? t.downloaded_size : t.uploaded_size) ||
            0) /
            t.total_size) *
            100,
        ),
      )
    : done(t)
      ? 100
      : 0;
