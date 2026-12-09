<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { message } from "ant-design-vue";
import { call } from "../api";
import { copyText } from "../utils/clipboard";
import type { ShareSubscriptionItem, ShareTransferTask } from "../types";
import Icon from "./Icon.vue";
import EmptyIllustration from "./EmptyIllustration.vue";
import FileContextMenu from "./FileContextMenu.vue";
import ConfirmDialog from "./ConfirmDialog.vue";
import TransferRecordTable from "./TransferRecordTable.vue";
import SubscriptionTable from "./SubscriptionTable.vue";
import TransferCreateModal from "./TransferCreateModal.vue";
import SubscriptionCreateModal from "./SubscriptionCreateModal.vue";

const props = defineProps<{
  loggedIn: boolean;
}>();

const subTab = ref<"transfer" | "subscription">("transfer");
const transferSortDesc = ref(true);

const transferModalOpen = ref(false);
const transferTasks = ref<ShareTransferTask[]>([]);
const selectedTransferIds = ref<string[]>([]);
const loadingTransfers = ref(false);
const transferError = ref("");

const subModalOpen = ref(false);
const subscriptions = ref<ShareSubscriptionItem[]>([]);
const selectedSubIds = ref<string[]>([]);
const loadingSubs = ref(false);
const subsError = ref("");

const deleteConfirm = ref<{
  kind: "transfer" | "subscription";
  ids: string[];
  title: string;
  message: string;
  okText: string;
} | null>(null);
const deleting = ref(false);

let menuGeneration = 0;
const context = ref<{
  x: number;
  y: number;
  key: number;
  kind: "transfer" | "subscription";
} | null>(null);

const activeTransferStatuses = new Set([
  "queued",
  "pending",
  "checking",
  "checking_share",
  "transferring",
  "downloading",
  "cleaning",
]);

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
  await copyText(url, "已复制分享链接");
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
      if (activeTransferStatuses.has(target.status)) {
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
        @click="transferModalOpen = true"
      >
        新建转存
      </button>
      <button
        v-else
        type="button"
        class="toolbar-subtle-btn"
        data-action="new-subscription"
        :disabled="!loggedIn"
        @click="subModalOpen = true"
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
              @click="transferModalOpen = true"
            >
              新建转存
            </a-button>
          </div>
          <TransferRecordTable
            v-else-if="sortedTransfers.length"
            :tasks="sortedTransfers"
            :selected-ids="selectedTransferIds"
            :all-checked="allTransfersChecked"
            :logged-in="loggedIn"
            :sort-desc="transferSortDesc"
            @toggle-all="toggleAllTransfers"
            @toggle-row="toggleTransferRow"
            @toggle-sort="transferSortDesc = !transferSortDesc"
            @cancel="cancelTransfer"
            @copy-url="copyUrl"
            @delete="askDeleteTransfers([$event])"
            @contextmenu="showTransferContext"
          />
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
            <a-button v-if="loggedIn" type="primary" @click="subModalOpen = true">
              新建订阅
            </a-button>
          </div>
          <SubscriptionTable
            v-else-if="subscriptions.length"
            :items="subscriptions"
            :selected-ids="selectedSubIds"
            :all-checked="allSubsChecked"
            :logged-in="loggedIn"
            @toggle-all="toggleAllSubs"
            @toggle-row="toggleSubRow"
            @trigger="triggerSub"
            @toggle-enable="toggleSub"
            @delete="askDeleteSubs([$event])"
            @contextmenu="showSubContext"
          />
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

    <TransferCreateModal
      v-model:open="transferModalOpen"
      @created="loadTransfers"
    />

    <SubscriptionCreateModal
      v-model:open="subModalOpen"
      @created="loadSubscriptions"
    />

    <ConfirmDialog
      :open="!!deleteConfirm"
      :busy="deleting"
      :title="deleteConfirm?.title || ''"
      :message="deleteConfirm?.message || ''"
      :ok-text="deleteConfirm?.okText || '删除'"
      @confirm="confirmDelete"
      @cancel="deleteConfirm = null"
      @dismiss="deleteConfirm = null"
    />
  </div>
</template>
