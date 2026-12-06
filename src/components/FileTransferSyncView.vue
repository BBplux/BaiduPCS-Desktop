<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { message } from "ant-design-vue";
import { bytes, call } from "../api";
import type {
  SharedFileItem,
  ShareSubscriptionItem,
  ShareTransferTask,
} from "../types";
import warningIcon from "../assets/official/controls/delete-warning.svg";
import headerSortDefault from "../assets/official/controls/header-sort-default.svg";
import headerSortActive from "../assets/official/controls/header-sort-active.svg";
import Icon from "./Icon.vue";
import FileIcon from "./FileIcon.vue";
import EmptyIllustration from "./EmptyIllustration.vue";
import FileContextMenu from "./FileContextMenu.vue";

const props = defineProps<{
  loggedIn: boolean;
}>();

const subTab = ref<"transfer" | "subscription">("transfer");
const transferSortDesc = ref(true);

// --- 转存记录 ---
const transferModalOpen = ref(false);
const shareUrl = ref("");
const sharePwd = ref("");
const savePath = ref("/");
const previewing = ref(false);
const transferring = ref(false);
const previewFiles = ref<SharedFileItem[]>([]);
const selectedFsIds = ref<number[]>([]);
const transferTasks = ref<ShareTransferTask[]>([]);
const selectedTransferIds = ref<string[]>([]);
const loadingTransfers = ref(false);
const transferError = ref("");

// --- 订阅管理 ---
const subscriptions = ref<ShareSubscriptionItem[]>([]);
const selectedSubIds = ref<string[]>([]);
const loadingSubs = ref(false);
const subsError = ref("");
const subModalOpen = ref(false);
const savingSub = ref(false);
const subForm = ref({
  name: "",
  share_url: "",
  password: "",
  remote_path: "/",
  interval_secs: 3600,
});

// --- 删除确认框 ---
const deleteConfirm = ref<{
  kind: "transfer" | "subscription";
  ids: string[];
  title: string;
  message: string;
  okText: string;
} | null>(null);
const deleting = ref(false);

// --- 右键菜单 ---
let menuGeneration = 0;
const context = ref<{
  x: number;
  y: number;
  key: number;
  kind: "transfer" | "subscription";
} | null>(null);

const intervalOptions = [
  { value: 900, label: "15分钟" },
  { value: 3600, label: "1小时" },
  { value: 21600, label: "6小时" },
  { value: 86400, label: "每天" },
];

const activeTransferStatuses = new Set([
  "queued",
  "pending",
  "checking",
  "checking_share",
  "transferring",
  "downloading",
  "cleaning",
]);

const transferStatusLabels: Record<string, string> = {
  queued: "排队中",
  pending: "等待中",
  checking: "解析中",
  checking_share: "检查分享信息",
  transferring: "转存中",
  transferred: "已转存",
  downloading: "下载中",
  cleaning: "清理临时文件",
  completed: "已完成",
  transfer_failed: "转存失败",
  download_failed: "下载失败",
  failed: "转存失败",
  cancelled: "已取消",
};

function isActiveTransfer(status: string) {
  return activeTransferStatuses.has(status);
}

function isFailedTransfer(status: string) {
  return ["failed", "transfer_failed", "download_failed"].includes(status);
}

function formatDateTime(ts: number) {
  if (!ts) return "-";
  const ms = ts > 1e12 ? ts : ts * 1000;
  const d = new Date(ms);
  if (Number.isNaN(d.getTime())) return "-";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function formatInterval(secs?: number) {
  if (!secs) return "每1小时";
  if (secs < 3600) return `每${Math.max(1, Math.round(secs / 60))}分钟`;
  if (secs < 86400) return `每${Math.round(secs / 3600)}小时`;
  return secs === 86400 ? "每天" : `每${Math.round(secs / 86400)}天`;
}

function parseShareText(raw: string) {
  const urlMatch = raw.match(/https?:\/\/[^\s]+/i);
  const pwdMatch =
    raw.match(/(?:提取码|密码|pwd)\s*[:：=]?\s*([a-zA-Z0-9]{4})\b/i) ||
    raw.match(/[?&]pwd=([a-zA-Z0-9]{4})\b/i);
  return {
    url: urlMatch ? urlMatch[0] : raw.trim(),
    pwd: pwdMatch ? pwdMatch[1] : "",
  };
}

function handleTransferUrlInput(value: string) {
  const parsed = parseShareText(value);
  shareUrl.value = parsed.url;
  if (parsed.pwd && !sharePwd.value.trim()) {
    sharePwd.value = parsed.pwd;
  }
}

function handleSubUrlInput(value: string) {
  const parsed = parseShareText(value);
  subForm.value.share_url = parsed.url;
  if (parsed.pwd && !subForm.value.password.trim()) {
    subForm.value.password = parsed.pwd;
  }
}

function guessIsFolder(name?: string | null) {
  if (!name) return true;
  const trimmed = name.trim();
  if (!trimmed || /^https?:\/\//i.test(trimmed)) return true;
  return !/\.[a-zA-Z0-9]{1,8}$/.test(trimmed);
}

const sortedTransfers = computed(() => {
  const list = [...transferTasks.value];
  list.sort((a, b) => {
    const ta = a.updated_at || a.created_at || 0;
    const tb = b.updated_at || b.created_at || 0;
    return transferSortDesc.value ? tb - ta : ta - tb;
  });
  return list;
});

const selectedTransfers = computed(() =>
  sortedTransfers.value.filter((t) => selectedTransferIds.value.includes(t.id)),
);
const allTransfersChecked = computed(
  () =>
    sortedTransfers.value.length > 0 &&
    sortedTransfers.value.every((t) =>
      selectedTransferIds.value.includes(t.id),
    ),
);

const selectedSubs = computed(() =>
  subscriptions.value.filter((s) => selectedSubIds.value.includes(s.id)),
);
const allSubsChecked = computed(
  () =>
    subscriptions.value.length > 0 &&
    subscriptions.value.every((s) => selectedSubIds.value.includes(s.id)),
);

function toggleTransferRow(task: ShareTransferTask) {
  selectedTransferIds.value = selectedTransferIds.value.includes(task.id)
    ? selectedTransferIds.value.filter((id) => id !== task.id)
    : [...selectedTransferIds.value, task.id];
}

function toggleAllTransfers() {
  selectedTransferIds.value = allTransfersChecked.value
    ? []
    : sortedTransfers.value.map((t) => t.id);
}

function toggleSubRow(item: ShareSubscriptionItem) {
  selectedSubIds.value = selectedSubIds.value.includes(item.id)
    ? selectedSubIds.value.filter((id) => id !== item.id)
    : [...selectedSubIds.value, item.id];
}

function toggleAllSubs() {
  selectedSubIds.value = allSubsChecked.value
    ? []
    : subscriptions.value.map((s) => s.id);
}

function closeContext() {
  context.value = null;
}

function showTransferContext(event: MouseEvent, task: ShareTransferTask) {
  if (!selectedTransferIds.value.includes(task.id)) {
    selectedTransferIds.value = [task.id];
  }
  context.value = {
    x: event.clientX,
    y: event.clientY,
    key: ++menuGeneration,
    kind: "transfer",
  };
}

function showSubContext(event: MouseEvent, item: ShareSubscriptionItem) {
  if (!selectedSubIds.value.includes(item.id)) {
    selectedSubIds.value = [item.id];
  }
  context.value = {
    x: event.clientX,
    y: event.clientY,
    key: ++menuGeneration,
    kind: "subscription",
  };
}

async function copyUrl(url: string) {
  try {
    await navigator.clipboard.writeText(url);
    message.success("已复制分享链接");
  } catch (e) {
    message.error((e as Error).message);
  }
}

const contextMenuItems = computed(() => {
  if (!context.value) return [];
  if (context.value.kind === "transfer") {
    const chosen = selectedTransfers.value;
    if (!chosen.length) return [];
    const items: { label: string; action: () => unknown; divider?: boolean }[] =
      [];
    if (chosen.length === 1) {
      const target = chosen[0]!;
      if (isActiveTransfer(target.status)) {
        items.push({
          label: "取消转存",
          action: () => cancelTransfer(target),
        });
      }
      if (target.share_url) {
        items.push({
          label: "复制原链接",
          action: () => copyUrl(target.share_url),
        });
      }
    }
    items.push({
      label: "删除记录",
      action: () => askDeleteTransfers(chosen),
      divider: items.length > 0,
    });
    return items;
  }

  const chosen = selectedSubs.value;
  if (!chosen.length) return [];
  const items: { label: string; action: () => unknown; divider?: boolean }[] =
    [];
  if (chosen.length === 1) {
    const target = chosen[0]!;
    items.push({ label: "立即同步", action: () => triggerSub(target) });
    items.push({
      label: target.enabled ? "停用订阅" : "启用订阅",
      action: () => toggleSub(target),
    });
    if (target.share_url) {
      items.push({
        label: "复制分享链接",
        action: () => copyUrl(target.share_url),
      });
    }
  } else {
    items.push({
      label: "批量启用",
      action: () => batchToggleSubs(chosen, true),
    });
    items.push({
      label: "批量停用",
      action: () => batchToggleSubs(chosen, false),
    });
  }
  items.push({
    label: "删除订阅",
    action: () => askDeleteSubs(chosen),
    divider: true,
  });
  return items;
});

async function loadTransfers() {
  closeContext();
  if (!props.loggedIn) {
    transferTasks.value = [];
    selectedTransferIds.value = [];
    return;
  }
  loadingTransfers.value = true;
  transferError.value = "";
  try {
    const data = await call("transfers:list");
    transferTasks.value = Array.isArray(data?.tasks) ? data.tasks : [];
    const valid = new Set(transferTasks.value.map((t) => t.id));
    selectedTransferIds.value = selectedTransferIds.value.filter((id) =>
      valid.has(id),
    );
  } catch (e) {
    transferTasks.value = [];
    transferError.value = (e as Error).message;
  } finally {
    loadingTransfers.value = false;
  }
}

function openCreateTransfer() {
  shareUrl.value = "";
  sharePwd.value = "";
  savePath.value = "/";
  previewFiles.value = [];
  selectedFsIds.value = [];
  transferModalOpen.value = true;
}

async function previewShare() {
  if (!shareUrl.value.trim()) {
    message.warning("请输入分享链接");
    return;
  }
  previewing.value = true;
  try {
    const data = await call("transfers:preview", {
      share_url: shareUrl.value.trim(),
      password: sharePwd.value.trim() || undefined,
    });
    previewFiles.value = Array.isArray(data?.files) ? data.files : [];
    selectedFsIds.value = previewFiles.value.map((f) => f.fs_id);
    if (!previewFiles.value.length) message.info("该分享链接下没有可预览文件");
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    previewing.value = false;
  }
}

function togglePreviewFile(id: number) {
  selectedFsIds.value = selectedFsIds.value.includes(id)
    ? selectedFsIds.value.filter((x) => x !== id)
    : [...selectedFsIds.value, id];
}

async function startTransfer() {
  if (!shareUrl.value.trim()) {
    message.warning("请输入分享链接");
    return;
  }
  if (previewFiles.value.length && !selectedFsIds.value.length) {
    message.warning("请至少选择一个要转存的文件");
    return;
  }
  transferring.value = true;
  try {
    const res = await call("transfers:create", {
      share_url: shareUrl.value.trim(),
      password: sharePwd.value.trim() || undefined,
      save_path: savePath.value.trim() || "/",
      selected_fs_ids: previewFiles.value.length
        ? [...selectedFsIds.value]
        : undefined,
    });
    if (res.need_password) {
      message.warning("该分享需要提取码，请填写后重试");
      return;
    }
    message.success("已创建转存任务");
    transferModalOpen.value = false;
    shareUrl.value = "";
    sharePwd.value = "";
    previewFiles.value = [];
    selectedFsIds.value = [];
    await loadTransfers();
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    transferring.value = false;
  }
}

async function cancelTransfer(task: ShareTransferTask) {
  try {
    await call("transfers:cancel", { id: task.id });
    message.success("已取消转存");
    await loadTransfers();
  } catch (e) {
    message.error((e as Error).message);
  }
}

function askDeleteTransfers(tasks: ShareTransferTask[]) {
  if (!tasks.length) return;
  deleteConfirm.value = {
    kind: "transfer",
    ids: tasks.map((t) => t.id),
    title: "确定删除转存记录？",
    message:
      tasks.length > 1
        ? `删除所选 ${tasks.length} 条转存记录后不会删除已保存到网盘的文件。`
        : "删除该转存记录后，不会删除已保存到网盘的文件。",
    okText: "删除",
  };
}

async function loadSubscriptions() {
  closeContext();
  if (!props.loggedIn) {
    subscriptions.value = [];
    selectedSubIds.value = [];
    return;
  }
  loadingSubs.value = true;
  subsError.value = "";
  try {
    const data = await call("subscriptions:list");
    subscriptions.value = Array.isArray(data) ? data : [];
    const valid = new Set(subscriptions.value.map((s) => s.id));
    selectedSubIds.value = selectedSubIds.value.filter((id) => valid.has(id));
  } catch (e) {
    subscriptions.value = [];
    subsError.value = (e as Error).message;
  } finally {
    loadingSubs.value = false;
  }
}

function openCreateSub() {
  subForm.value = {
    name: "",
    share_url: "",
    password: "",
    remote_path: "/",
    interval_secs: 3600,
  };
  subModalOpen.value = true;
}

async function createSub() {
  if (!subForm.value.name.trim()) {
    message.warning("请输入订阅名称");
    return;
  }
  if (!subForm.value.share_url.trim()) {
    message.warning("请输入分享链接");
    return;
  }
  savingSub.value = true;
  try {
    await call("subscriptions:create", {
      name: subForm.value.name.trim(),
      share_url: subForm.value.share_url.trim(),
      password: subForm.value.password.trim() || undefined,
      remote_path: subForm.value.remote_path.trim() || "/",
      interval_secs: subForm.value.interval_secs,
    });
    subModalOpen.value = false;
    message.success("已创建分享订阅");
    await loadSubscriptions();
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    savingSub.value = false;
  }
}

async function toggleSub(item: ShareSubscriptionItem) {
  try {
    await call(item.enabled ? "subscriptions:disable" : "subscriptions:enable", {
      id: item.id,
    });
    message.success(item.enabled ? "已停用订阅" : "已启用订阅");
    await loadSubscriptions();
  } catch (e) {
    message.error((e as Error).message);
  }
}

async function batchToggleSubs(items: ShareSubscriptionItem[], enable: boolean) {
  let failed = 0;
  for (const item of items) {
    if (item.enabled === enable) continue;
    try {
      await call(enable ? "subscriptions:enable" : "subscriptions:disable", {
        id: item.id,
      });
    } catch {
      failed++;
    }
  }
  if (failed) {
    message.warning(`${failed} 条订阅状态更新失败`);
  } else {
    message.success(enable ? "已启用所选订阅" : "已停用所选订阅");
  }
  await loadSubscriptions();
}

async function triggerSub(item: ShareSubscriptionItem) {
  try {
    await call("subscriptions:trigger", { id: item.id });
    message.success("已触发立即同步");
  } catch (e) {
    message.error((e as Error).message);
  }
}

function askDeleteSubs(items: ShareSubscriptionItem[]) {
  if (!items.length) return;
  deleteConfirm.value = {
    kind: "subscription",
    ids: items.map((s) => s.id),
    title: "确定删除分享订阅？",
    message:
      items.length > 1
        ? `删除所选 ${items.length} 条订阅后将停止自动同步，已转存的文件不会被删除。`
        : `删除订阅「${items[0]!.name}」后将停止自动同步，已转存的文件不会被删除。`,
    okText: "删除",
  };
}

async function confirmDelete() {
  if (!deleteConfirm.value || deleting.value) return;
  const { kind, ids } = deleteConfirm.value;
  deleting.value = true;
  try {
    let failed = 0;
    for (const id of ids) {
      try {
        await call(
          kind === "transfer" ? "transfers:delete" : "subscriptions:delete",
          { id },
        );
      } catch {
        failed++;
      }
    }
    deleteConfirm.value = null;
    if (kind === "transfer") {
      selectedTransferIds.value = [];
      await loadTransfers();
    } else {
      selectedSubIds.value = [];
      await loadSubscriptions();
    }
    if (failed) {
      message.warning(`部分删除失败（${failed} 项）`);
    } else {
      message.success(kind === "transfer" ? "已删除转存记录" : "已删除订阅");
    }
  } finally {
    deleting.value = false;
  }
}

function targetSummary(item: ShareSubscriptionItem) {
  return (
    item.targets
      ?.map((t) => t.remote_path || t.local_path)
      .filter(Boolean)
      .join("，") || "/"
  );
}

watch(
  [() => props.loggedIn, subTab],
  () => {
    closeContext();
    if (subTab.value === "transfer") loadTransfers();
    else loadSubscriptions();
  },
  { immediate: true },
);
</script>
<template>
  <div class="feature-pane">
    <div class="file-toolbar transfer-subbar">
      <div class="transfer-subtabs" role="tablist" aria-label="转存和订阅视图">
        <button
          role="tab"
          data-subtab="transfer"
          :aria-selected="subTab === 'transfer'"
          :class="{ active: subTab === 'transfer' }"
          @click="subTab = 'transfer'"
        >
          转存记录
        </button>
        <button
          role="tab"
          data-subtab="subscription"
          :aria-selected="subTab === 'subscription'"
          :class="{ active: subTab === 'subscription' }"
          @click="subTab = 'subscription'"
        >
          订阅管理
        </button>
      </div>
      <div class="toolbar-space" />
      <div
        v-if="subTab === 'transfer' && selectedTransfers.length"
        class="selection-actions feature-batch-actions"
        aria-label="选中转存记录操作"
      >
        <button
          class="danger-action"
          @click="askDeleteTransfers(selectedTransfers)"
        >
          删除记录
        </button>
      </div>
      <div
        v-if="subTab === 'subscription' && selectedSubs.length"
        class="selection-actions feature-batch-actions"
        aria-label="选中订阅操作"
      >
        <button @click="batchToggleSubs(selectedSubs, true)">启用</button>
        <button @click="batchToggleSubs(selectedSubs, false)">停用</button>
        <button class="danger-action" @click="askDeleteSubs(selectedSubs)">
          删除
        </button>
      </div>
      <button
        v-if="subTab === 'transfer'"
        type="button"
        class="toolbar-subtle-btn"
        data-action="new-transfer"
        :disabled="!loggedIn"
        @click="openCreateTransfer"
      >
        新建转存
      </button>
      <button
        v-else
        type="button"
        class="toolbar-subtle-btn"
        data-action="new-subscription"
        :disabled="!loggedIn"
        @click="openCreateSub"
      >
        新建订阅
      </button>
      <button
        class="view-control"
        :title="subTab === 'transfer' ? '刷新转存记录' : '刷新订阅管理'"
        :disabled="
          !loggedIn ||
          (subTab === 'transfer' ? loadingTransfers : loadingSubs)
        "
        @click="subTab === 'transfer' ? loadTransfers() : loadSubscriptions()"
      >
        <Icon name="refresh" :size="18" />
      </button>
    </div>

    <div
      v-if="subTab === 'transfer'"
      key="transfer-panel"
      class="feature-pane-body"
    >
      <div v-if="transferError" class="inline-error">
        {{ transferError }}
        <a-button type="link" @click="loadTransfers()">重试</a-button>
      </div>
      <div class="file-list-viewport">
        <a-spin :spinning="loadingTransfers" class="file-spin">
          <div
            v-if="!sortedTransfers.length && !loadingTransfers && !transferError"
            class="empty-state"
          >
            <EmptyIllustration />
            <h3>暂无转存记录</h3>
            <p>粘贴百度网盘分享链接即可解析并转存到你的网盘</p>
            <a-button
              v-if="loggedIn"
              type="primary"
              @click="openCreateTransfer"
            >
              新建转存
            </a-button>
          </div>
          <table
            v-else-if="sortedTransfers.length"
            class="file-table transfer-record-table"
          >
            <thead>
              <tr>
                <th class="check-cell">
                  <a-checkbox
                    :checked="allTransfersChecked"
                    :indeterminate="
                      selectedTransfers.length > 0 && !allTransfersChecked
                    "
                    @change="toggleAllTransfers"
                  />
                </th>
                <th class="name-cell">
                  <div class="file-header-content">
                    <span>文件名</span>
                    <span
                      v-if="selectedTransfers.length"
                      class="selection-count"
                    >
                      已选中{{ selectedTransfers.length }}条
                    </span>
                    <span v-else-if="loggedIn" class="selection-count">
                      已全部加载，共{{ sortedTransfers.length }}条
                    </span>
                  </div>
                </th>
                <th class="feature-path-cell">保存位置</th>
                <th class="feature-status-cell">状态</th>
                <th class="date-cell">
                  <div class="file-header-content">
                    <button
                      type="button"
                      class="file-header-sort"
                      @click="transferSortDesc = !transferSortDesc"
                    >
                      转存时间
                      <img
                        class="file-header-arrow active"
                        :class="{ ascending: !transferSortDesc }"
                        :src="headerSortActive || headerSortDefault"
                        alt=""
                        draggable="false"
                      />
                    </button>
                  </div>
                </th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="task in sortedTransfers"
                :key="task.id"
                :class="{ selected: selectedTransferIds.includes(task.id) }"
                @click="toggleTransferRow(task)"
                @contextmenu.prevent="showTransferContext($event, task)"
              >
                <td class="check-cell" @click.stop>
                  <a-checkbox
                    :checked="selectedTransferIds.includes(task.id)"
                    @change="toggleTransferRow(task)"
                  />
                </td>
                <td>
                  <div class="file-name-content">
                    <div class="file-name" :title="task.share_url">
                      <FileIcon
                        :name="task.file_name || ''"
                        :folder="guessIsFolder(task.file_name)"
                        :size="36"
                      />
                      <span class="feature-title-stack">
                        <span class="feature-title-main">{{
                          task.file_name || task.share_url
                        }}</span>
                        <span v-if="task.error" class="feature-title-sub error">
                          {{ task.error }}
                        </span>
                      </span>
                    </div>
                    <div class="feature-inline-actions" @click.stop>
                      <button
                        v-if="isActiveTransfer(task.status)"
                        @click="cancelTransfer(task)"
                      >
                        取消转存
                      </button>
                      <button
                        v-if="task.share_url"
                        @click="copyUrl(task.share_url)"
                      >
                        复制链接
                      </button>
                      <button
                        class="icon-inline-btn"
                        title="删除记录"
                        @click="askDeleteTransfers([task])"
                      >
                        <Icon name="trash" :size="16" />
                      </button>
                    </div>
                  </div>
                </td>
                <td class="feature-path-cell muted" :title="task.save_path">
                  <span class="feature-ellipsis">{{ task.save_path }}</span>
                </td>
                <td
                  class="feature-status-cell"
                  :class="isFailedTransfer(task.status) ? 'error-text' : 'muted'"
                >
                  {{ transferStatusLabels[task.status] || task.status }}
                  <span v-if="task.total_count > 0" class="status-progress">
                    ({{ task.transferred_count }}/{{ task.total_count }})
                  </span>
                </td>
                <td class="date-cell muted">
                  {{ formatDateTime(task.updated_at || task.created_at) }}
                </td>
              </tr>
            </tbody>
          </table>
        </a-spin>
      </div>
    </div>

    <div v-else key="subscription-panel" class="feature-pane-body">
      <div v-if="subsError" class="inline-error">
        {{ subsError }}
        <a-button type="link" @click="loadSubscriptions()">重试</a-button>
      </div>
      <div class="file-list-viewport">
        <a-spin :spinning="loadingSubs" class="file-spin">
          <div
            v-if="!subscriptions.length && !loadingSubs && !subsError"
            class="empty-state"
          >
            <EmptyIllustration />
            <h3>暂无订阅记录</h3>
            <p>创建订阅后，将按周期自动同步分享链接中的新增文件到网盘</p>
            <a-button v-if="loggedIn" type="primary" @click="openCreateSub">
              新建订阅
            </a-button>
          </div>
          <table
            v-else-if="subscriptions.length"
            class="file-table subscription-table"
          >
            <thead>
              <tr>
                <th class="check-cell">
                  <a-checkbox
                    :checked="allSubsChecked"
                    :indeterminate="selectedSubs.length > 0 && !allSubsChecked"
                    @change="toggleAllSubs"
                  />
                </th>
                <th class="name-cell">
                  <div class="file-header-content">
                    <span>订阅名称</span>
                    <span v-if="selectedSubs.length" class="selection-count">
                      已选中{{ selectedSubs.length }}条
                    </span>
                    <span v-else-if="loggedIn" class="selection-count">
                      已全部加载，共{{ subscriptions.length }}条
                    </span>
                  </div>
                </th>
                <th class="feature-path-cell">保存位置</th>
                <th class="feature-interval-cell">同步周期</th>
                <th class="feature-status-right-cell">状态</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in subscriptions"
                :key="item.id"
                :class="{
                  selected: selectedSubIds.includes(item.id),
                  'is-expired': item.link_invalid,
                }"
                @click="toggleSubRow(item)"
                @contextmenu.prevent="showSubContext($event, item)"
              >
                <td class="check-cell" @click.stop>
                  <a-checkbox
                    :checked="selectedSubIds.includes(item.id)"
                    @change="toggleSubRow(item)"
                  />
                </td>
                <td>
                  <div class="file-name-content">
                    <div class="file-name" :title="item.share_url">
                      <FileIcon :name="item.name" :folder="true" :size="36" />
                      <span class="feature-title-stack">
                        <span class="feature-title-main">{{ item.name }}</span>
                        <span
                          v-if="item.link_invalid"
                          class="feature-title-sub error"
                        >
                          {{ item.link_invalid_reason || "分享链接已失效" }}
                        </span>
                      </span>
                    </div>
                    <div class="feature-inline-actions" @click.stop>
                      <button
                        class="primary-inline"
                        @click="triggerSub(item)"
                      >
                        立即同步
                      </button>
                      <button @click="toggleSub(item)">
                        {{ item.enabled ? "停用" : "启用" }}
                      </button>
                      <button
                        class="icon-inline-btn"
                        title="删除订阅"
                        @click="askDeleteSubs([item])"
                      >
                        <Icon name="trash" :size="16" />
                      </button>
                    </div>
                  </div>
                </td>
                <td
                  class="feature-path-cell muted"
                  :title="targetSummary(item)"
                >
                  <span class="feature-ellipsis">{{
                    targetSummary(item)
                  }}</span>
                </td>
                <td class="feature-interval-cell muted">
                  {{ formatInterval(item.poll_config?.interval_secs) }}
                </td>
                <td
                  class="feature-status-right-cell"
                  :class="item.link_invalid ? 'error-text' : 'muted'"
                >
                  {{
                    item.link_invalid
                      ? "链接失效"
                      : item.enabled
                        ? "已启用"
                        : "已停用"
                  }}
                </td>
              </tr>
            </tbody>
          </table>
        </a-spin>
      </div>
    </div>

    <FileContextMenu
      v-if="context"
      :key="context.key"
      :x="context.x"
      :y="context.y"
      :items="contextMenuItems"
      @close="closeContext"
    />

    <a-config-provider :auto-insert-space-in-button="false">
      <a-modal
        :open="transferModalOpen"
        class="feature-dialog-modal"
        :width="500"
        centered
        :footer="null"
        :mask-closable="false"
        :keyboard="!transferring"
        :closable="!transferring"
        @cancel="!transferring && (transferModalOpen = false)"
      >
        <template #title>
          <span class="feature-dialog-title">新建链接转存</span>
        </template>
        <template #closeIcon>
          <span class="official-font">&#xe60a;</span>
        </template>
        <div class="feature-modal-form">
          <label>
            分享链接
            <a-input
              :value="shareUrl"
              placeholder="粘贴百度网盘分享链接（支持整段含提取码文案）"
              @update:value="handleTransferUrlInput"
            />
          </label>
          <div class="feature-modal-row">
            <label style="flex: 0 0 148px">
              提取码（可选）
              <a-input
                v-model:value="sharePwd"
                :maxlength="8"
                placeholder="4位提取码"
              />
            </label>
            <label style="flex: 1">
              保存到网盘路径
              <a-input v-model:value="savePath" placeholder="/" />
            </label>
          </div>
          <div v-if="previewFiles.length" class="preview-share-box">
            <div class="preview-share-header">
              <span>
                已解析 {{ previewFiles.length }} 项（已选
                {{ selectedFsIds.length }} 项）
              </span>
              <button
                type="button"
                class="preview-clear-btn"
                @click="previewFiles = []"
              >
                收起
              </button>
            </div>
            <div class="preview-share-list">
              <label
                v-for="f in previewFiles"
                :key="f.fs_id"
                class="preview-share-item"
              >
                <a-checkbox
                  :checked="selectedFsIds.includes(f.fs_id)"
                  @change="togglePreviewFile(f.fs_id)"
                />
                <FileIcon
                  :name="f.name || ''"
                  :folder="!!f.is_dir"
                  :size="22"
                />
                <span class="preview-share-name" :title="f.name">{{
                  f.name
                }}</span>
                <span class="muted">{{
                  f.is_dir ? "文件夹" : bytes(f.size)
                }}</span>
              </label>
            </div>
          </div>
        </div>
        <div class="file-delete-actions feature-dialog-footer">
          <a-button
            class="file-delete-cancel"
            :loading="previewing"
            :disabled="transferring"
            @click="previewShare"
          >
            解析文件
          </a-button>
          <div class="toolbar-space" />
          <a-button
            class="file-delete-cancel"
            :disabled="transferring"
            @click="transferModalOpen = false"
          >
            取消
          </a-button>
          <a-button
            class="file-delete-confirm"
            type="primary"
            :loading="transferring"
            @click="startTransfer"
          >
            立即转存
          </a-button>
        </div>
      </a-modal>
    </a-config-provider>

    <a-config-provider :auto-insert-space-in-button="false">
      <a-modal
        :open="subModalOpen"
        class="feature-dialog-modal"
        :width="460"
        centered
        :footer="null"
        :mask-closable="false"
        :keyboard="!savingSub"
        :closable="!savingSub"
        @cancel="!savingSub && (subModalOpen = false)"
      >
        <template #title>
          <span class="feature-dialog-title">新建分享订阅</span>
        </template>
        <template #closeIcon>
          <span class="official-font">&#xe60a;</span>
        </template>
        <div class="feature-modal-form">
          <label>
            订阅名称
            <a-input
              v-model:value="subForm.name"
              placeholder="例如：资料库同步"
            />
          </label>
          <label>
            分享链接
            <a-input
              :value="subForm.share_url"
              placeholder="粘贴百度网盘分享链接（支持整段含提取码文案）"
              @update:value="handleSubUrlInput"
            />
          </label>
          <div class="feature-modal-row">
            <label style="flex: 0 0 148px">
              提取码（可选）
              <a-input
                v-model:value="subForm.password"
                :maxlength="8"
                placeholder="4位提取码"
              />
            </label>
            <label style="flex: 1">
              网盘保存路径
              <a-input v-model:value="subForm.remote_path" placeholder="/" />
            </label>
          </div>
          <label>
            同步周期
            <div class="expire-pill-group" role="radiogroup" aria-label="同步周期">
              <button
                v-for="opt in intervalOptions"
                :key="opt.value"
                type="button"
                role="radio"
                :aria-checked="subForm.interval_secs === opt.value"
                :class="{ active: subForm.interval_secs === opt.value }"
                @click="subForm.interval_secs = opt.value"
              >
                {{ opt.label }}
              </button>
            </div>
          </label>
        </div>
        <div class="file-delete-actions">
          <a-button
            class="file-delete-cancel"
            :disabled="savingSub"
            @click="subModalOpen = false"
          >
            取消
          </a-button>
          <a-button
            class="file-delete-confirm"
            type="primary"
            :loading="savingSub"
            @click="createSub"
          >
            创建订阅
          </a-button>
        </div>
      </a-modal>
    </a-config-provider>

    <a-config-provider :auto-insert-space-in-button="false">
      <a-modal
        :open="!!deleteConfirm"
        class="file-delete-modal"
        :width="360"
        centered
        :footer="null"
        :mask-closable="false"
        :keyboard="!deleting"
        :closable="!deleting"
        @cancel="!deleting && (deleteConfirm = null)"
      >
        <template #title>
          <div class="file-delete-title">
            <img :src="warningIcon" alt="" />
            <span>{{ deleteConfirm?.title }}</span>
          </div>
        </template>
        <template #closeIcon>
          <span class="official-font">&#xe60a;</span>
        </template>
        <p class="file-delete-message">{{ deleteConfirm?.message }}</p>
        <div class="file-delete-actions">
          <a-button
            class="file-delete-cancel"
            :disabled="deleting"
            @click="deleteConfirm = null"
          >
            取消
          </a-button>
          <a-button
            class="file-delete-confirm"
            type="primary"
            :loading="deleting"
            @click="confirmDelete"
          >
            {{ deleteConfirm?.okText || "删除" }}
          </a-button>
        </div>
      </a-modal>
    </a-config-provider>
  </div>
</template>
