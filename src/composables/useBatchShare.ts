import { onScopeDispose, ref } from "vue";
import { call } from "../api";
import { shareClipboardText } from "../utils/shareLink";
import type { IpcContract } from "../types";
import { copyText } from "../utils/clipboard";

type Options = Omit<IpcContract["shares:create"]["payload"], "paths">;
interface BatchItem {
  path: string;
  name: string;
  link: string;
  error: string;
}

export function useBatchShare() {
  const items = ref<BatchItem[]>([]);
  const running = ref(false);
  const completed = ref(0);
  const failed = ref(0);
  let stopped = false;
  onScopeDispose(() => {
    stopped = true;
  });

  async function run(paths: string[], options: Options, fill: boolean) {
    if (running.value || stopped) return;
    if (!items.value.length) {
      items.value = paths.map((path) => ({
        path,
        name: path.split("/").pop() || path,
        link: "",
        error: "",
      }));
    }
    const pending = items.value.filter((item) => !item.link);
    for (const item of pending) item.error = "";
    failed.value = 0;
    running.value = true;
    try {
      for (const item of pending) {
        if (stopped) break;
        try {
          const { link, pwd } = await call("shares:create", {
            paths: [item.path],
            ...options,
          });
          item.link = shareClipboardText(link, pwd, fill);
          completed.value++;
        } catch (e) {
          item.error = (e as Error).message || "创建失败";
          failed.value++;
        }
      }
    } finally {
      running.value = false;
    }
  }

  function copyAll() {
    const links = items.value
      .filter((item) => item.link)
      .map((item) => `${item.name}\n${item.link}`);
    return copyText(links.join("\n\n"), "已复制分享链接");
  }
  return { items, running, completed, failed, run, copyAll };
}
