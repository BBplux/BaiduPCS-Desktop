import { toRaw } from "vue";
import { Events } from "@wailsio/runtime";
import { DesktopService } from "./bindings/github.com/BBplux/BaiduPCS-Desktop/internal/app";
import { installDevMockBridge } from "./devMock";
import type { DesktopEvent, IpcCommand, IpcContract } from "./types";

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
    call: (command, payload) => DesktopService.Call(command, payload ?? null),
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
    unwrapIpcPayload(payload),
  );
  if (!result?.ok) throw new DesktopError(result?.error || "操作失败", result?.code);
  return result.data;
}
