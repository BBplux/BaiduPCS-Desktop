<script setup lang="ts">
import { useRowSelection } from "../composables/useRowSelection";
import { ref, watch } from "vue";
import { message } from "ant-design-vue";
import { bytes, call, DesktopError } from "../api";
import { formatDateTime } from "../utils/format";
import type { RecycleItem } from "../types";
import FileContextMenu from "./FileContextMenu.vue";
import recycleFolder from "../assets/official/file-types/recycle-folder.svg";
import loadingRing from "../assets/official/controls/file-loading.png";
import emptyBin from "../assets/official/controls/recycle-empty.svg";
import FileActionTip from "./FileActionTip.vue";
import FileIcon from "./FileIcon.vue";
import ConfirmDialog from "./ConfirmDialog.vue";

const props = defineProps<{
  loggedIn: boolean;
}>();

const items = ref<RecycleItem[]>([]);
const {
  selected: selectedIds, selectedSet, allChecked, toggle: toggleRow, toggleAll,
} = useRowSelection(items, item => item.fs_id);
const loading = ref(false);
const error = ref("");
const page = ref(0);
const hasMore = ref(false);
const busy = ref(false);

const confirmAction = ref<{
  kind: "restore" | "delete" | "clear" | "verify";
  ids: number[];
  title: string;
  message: string;
  okText: string;
} | null>(null);

const menu = ref<{ x: number; y: number } | null>(null);
function openMenu(event: MouseEvent, id: number) {
  if (busy.value) return;
  if (!selectedSet.value.has(id)) selectedIds.value = [id];
  menu.value = { x: event.clientX, y: event.clientY };
}
function leftTimeLabel(days: number) {
  if (!days || days <= 0) return "文件即将被删除";
  return `${days}天`;
}

let loadGeneration = 0;
async function load(reset = true) {
  if (!reset && (loading.value || !hasMore.value)) return;
  const generation = ++loadGeneration;
  if (!props.loggedIn) {
    loading.value = false;
    hasMore.value = false;
    items.value = [];
    selectedIds.value = [];
    error.value = "";
    return;
  }
  loading.value = true;
  error.value = "";
  if (reset) {
    page.value = 0;
    hasMore.value = false;
    selectedIds.value = [];
  }
  try {
    const nextPage = page.value + 1;
    const data = await call("recycle:list", { page: nextPage });
    if (generation !== loadGeneration) return;
    const list = Array.isArray(data?.list) ? data.list : [];
    items.value = reset ? list : [...items.value, ...list];
    page.value = nextPage;
    hasMore.value = Boolean(data?.has_more);
  } catch (e) {
    if (generation !== loadGeneration) return;
    if (reset) items.value = [];
    error.value = (e as Error).message;
  } finally {
    if (generation === loadGeneration) loading.value = false;
  }
}

function ask(kind: "restore" | "delete" | "clear", ids: number[] = []) {
  if (busy.value || (kind !== "clear" && !ids.length)) return;
  const [title, message] = {
    restore: ["确认还原选中的文件？", ""],
    delete: [
      "确认删除选中文件",
      "删除后将无法恢复，您确认要彻底删除所选文件吗？",
    ],
    clear: ["确认清空回收站？", "回收站所有文件都将被永久删除，且无法恢复。"],
  }[kind];
  confirmAction.value = { kind, ids: [...ids], title, message, okText: "确定" };
}
function askRow(kind: "restore" | "delete", id: number) {
  selectedIds.value = [id];
  ask(kind, [id]);
}

async function submitConfirm() {
  if (!confirmAction.value || busy.value) return;
  const act = confirmAction.value;
  busy.value = true;
  try {
    if (act.kind === "verify") {
      await call("recycle:verify");
      confirmAction.value = null;
      // 关闭验证窗口不代表操作成功，以回收站实际内容为准。
      const selected = selectedSet.value;
      await load();
      selectedIds.value = items.value.map((item) => item.fs_id).filter((id) => selected.has(id));
      return;
    }
    if (act.kind === "clear") {
      await call("recycle:clear");
      message.success("已清空回收站");
    } else if (act.kind === "restore") {
      await call("recycle:restore", { fs_ids: act.ids });
      message.success("已还原所选文件");
    } else {
      await call("recycle:delete", { fs_ids: act.ids });
      message.success("已彻底删除");
    }
    confirmAction.value = null;
    await load();
  } catch (e) {
    if (act.kind === "verify") {
      message.error("无法打开验证窗口，请稍后重试");
    } else if (e instanceof DesktopError && e.code === "verification_required") {
      confirmAction.value = {
        kind: "verify",
        ids: [],
        title: "需要安全验证",
        message: "本次操作未完成。请在客户端内打开百度网盘回收站，登录同一账号，重新选择文件并按提示验证。",
        okText: "前往验证",
      };
    } else {
      message.error((e as Error).message);
    }
  } finally {
    busy.value = false;
  }
}

watch(
  () => props.loggedIn,
  () => load(),
  { immediate: true },
);
</script>
<template>
  <div v-if="loading && page === 0" class="feature-pane recycle-loading" role="status" aria-label="正在加载回收站">
    <img :src="loadingRing" width="32" height="32" alt="" />
  </div>
  <div v-else class="feature-pane recycle-page">
    <div v-if="items.length" class="recycle-toolbar">
      <div class="recycle-actions" aria-label="回收站操作">
        <button
          :disabled="busy || !selectedIds.length"
          @click="ask('restore', selectedIds)"
        >
          <i class="restore" />还原
        </button>
        <button
          :disabled="busy || !selectedIds.length"
          @click="ask('delete', selectedIds)"
        >
          <i class="delete" />清空已选
        </button>
        <button :disabled="busy" @click="ask('clear')">
          <i class="clear" />清空全部
        </button>
      </div>
      <span class="recycle-notice"
        >提示：回收站不占用网盘空间，文件超过保留期后将被自动清除。</span
      >
      <button
        class="recycle-refresh"
        aria-label="刷新回收站"
        :disabled="loading || busy"
        @click="load()"
      >
        <i />
      </button>
    </div>

    <div v-if="error" class="inline-error">
      {{ error }}
      <a-button type="link" @click="load(page === 0)">重试</a-button>
    </div>

    <div v-if="!items.length && !loading && !error" class="recycle-empty">
      <img :src="emptyBin" width="96" height="96" alt="" />
      <p>您的回收站为空哦～</p>
    </div>
    <div class="file-list-viewport">
      <div class="file-spin">
        <table v-if="items.length" class="file-table recycle-table">
          <colgroup>
            <col style="width: 32px" />
            <col style="width: 35%" />
            <col v-for="i in 4" :key="i" style="width: 15%" />
          </colgroup>
          <thead>
            <tr>
              <th class="check-cell">
                <a-checkbox
                  :checked="allChecked"
                  :indeterminate="selectedIds.length > 0 && !allChecked"
                  @change="toggleAll"
                />
              </th>
              <th class="name-cell">
                <div class="file-header-content">
                  <span>回收站文件</span>
                  <span v-if="selectedIds.length" class="selection-count">
                    已选中{{ selectedIds.length }}个文件/文件夹
                  </span>
                  <span v-else-if="loggedIn" class="selection-count">
                    {{
                      hasMore
                        ? `已加载前${items.length}个`
                        : `已全部加载，共${items.length}个`
                    }}
                  </span>
                </div>
              </th>
              <th aria-label="单项操作"></th>
              <th class="size-cell">大小</th>
              <th class="feature-interval-cell">有效时间</th>
              <th class="date-cell">删除时间</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in items"
              :key="item.fs_id"
              :class="{ selected: selectedSet.has(item.fs_id) }"
              @contextmenu.prevent.stop="openMenu($event, item.fs_id)"
              @click="toggleRow(item)"
            >
              <td class="check-cell" @click.stop>
                <a-checkbox
                  :checked="selectedSet.has(item.fs_id)"
                  @change="toggleRow(item)"
                />
              </td>
              <td>
                <div class="file-name-content">
                  <div class="file-name">
                    <img
                      v-if="item.isdir === 1"
                      class="recycle-folder-icon"
                      :src="recycleFolder"
                      width="44"
                      height="44"
                      alt=""
                      draggable="false"
                    />
                    <FileIcon v-else :name="item.server_filename" :size="44" />
                    <span class="share-title-text" :title="item.server_filename">{{
                      item.server_filename
                    }}</span>
                  </div>
                </div>
              </td>
              <td class="recycle-action-cell">
                <div class="recycle-row-actions" @click.stop>
                  <FileActionTip text="还原" :delay="0">
                    <button
                      aria-label="还原"
                      :disabled="busy"
                      @click="askRow('restore', item.fs_id)"
                    >
                      <i class="row-restore" />
                    </button>
                  </FileActionTip>
                  <FileActionTip text="删除" :delay="0">
                    <button
                      aria-label="删除"
                      :disabled="busy"
                      @click="askRow('delete', item.fs_id)"
                    >
                      <i class="row-delete" />
                    </button>
                  </FileActionTip>
                </div>
              </td>
              <td class="size-cell muted">
                {{ item.isdir === 1 ? "-" : bytes(item.size) }}
              </td>
              <td
                class="feature-interval-cell muted"
                :class="{ emergency: item.left_time < 6 }"
              >
                {{ leftTimeLabel(item.left_time) }}
              </td>
              <td class="date-cell muted">
                {{ formatDateTime(item.server_mtime || item.server_ctime) }}
              </td>
            </tr>
          </tbody>
        </table>
        <div v-if="hasMore" class="load-more">
          <a-button
            :loading="loading"
            @click="load(false)"
            >加载更多</a-button
          >
        </div>
      </div>
    </div>

    <FileContextMenu
      v-if="menu"
      :x="menu.x"
      :y="menu.y"
      :items="[
        { label: '还原', action: () => ask('restore', selectedIds) },
        { label: '彻底删除', action: () => ask('delete', selectedIds) },
      ]"
      @close="menu = null"
    />
    <ConfirmDialog
      :open="!!confirmAction"
      :busy="busy"
      :title="confirmAction?.title || ''"
      :message="confirmAction?.message || ''"
      :ok-text="confirmAction?.okText || '确定'"
      @confirm="submitConfirm"
      @cancel="confirmAction = null"
      @dismiss="confirmAction = null"
    />
  </div>
</template>
<style scoped>
.recycle-folder-icon {
  flex: none;
  object-fit: contain;
}
.recycle-table :deep(.file-artwork img) {
  width: 100%;
  height: 100%;
}
.recycle-page {
  position: relative;
}
.recycle-toolbar,
.recycle-actions,
.recycle-row-actions {
  display: flex;
  align-items: center;
}
.recycle-toolbar {
  margin: 0 36px;
  padding: 5px 0 12px;
  gap: 12px;
}
.recycle-actions {
  flex: none;
  gap: 12px;
  margin-right: 4px;
}
.recycle-actions button,
.recycle-refresh,
.recycle-row-actions button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: white;
  border: 1px solid #e8ebf2;
}
.recycle-actions button {
  height: 36px;
  padding: 0 15px;
  gap: 6px;
  border-radius: 8px;
  color: #030b1a;
  font-size: 14px;
  font-weight: 400;
  line-height: 1;
}
.recycle-refresh {
  flex: none;
  width: 28px;
  height: 28px;
  padding: 0;
  border-radius: 6px;
  color: #566278;
}
.recycle-toolbar button:not(:disabled):hover {
  background: #f5f7fa;
}
.recycle-toolbar button:not(:disabled):active {
  background: #f1f3f8;
}
.recycle-toolbar button:disabled {
  opacity: 1;
  color: #ccd4df;
  cursor: not-allowed;
}
.recycle-toolbar i,
.recycle-row-actions i {
  display: block;
  width: 16px;
  height: 16px;
  background: currentColor;
  mask: var(--icon) center / contain no-repeat;
}
.restore {
  --icon: url("../assets/official/controls/recycle-restore.svg");
}
.delete {
  --icon: url("../assets/official/controls/recycle-delete.svg");
}
.clear {
  --icon: url("../assets/official/controls/recycle-clear.svg");
}
.recycle-refresh i {
  width: 14px;
  height: 14px;
  --icon: url("../assets/official/controls/recycle-refresh.svg");
}
.row-restore {
  --icon: url("../assets/official/controls/recycle-row-restore.svg");
}
.row-delete {
  --icon: url("../assets/official/controls/recycle-row-delete.svg");
}
.recycle-notice {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: right;
  color: #818999;
  font-size: 13px;
  line-height: 22px;
}
.recycle-empty {
  position: absolute;
  inset: 50% auto auto 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: #818999;
}
.recycle-empty img {
  display: block;
  margin: auto;
}
.recycle-empty p {
  margin: 8px 0 0;
  font-size: 14px;
  line-height: 24px;
  white-space: nowrap;
}
.recycle-table {
  min-width: 690px;
}
.recycle-table .check-cell {
  width: 32px;
  padding: 0;
  text-align: right;
  vertical-align: middle;
}
.recycle-table .check-cell :deep(.ant-checkbox-wrapper) {
  display: flex;
  margin-left: 16px;
  width: 16px;
  height: 16px;
  line-height: 1;
}
.recycle-table tr > :nth-child(2) {
  padding-left: 21px;
}
.recycle-table th {
  line-height: 16px;
  color: #566278;
}
.recycle-table .emergency {
  color: #ff436a;
}
.recycle-row-actions {
  justify-content: flex-end;
  margin-right: 32px;
  opacity: 0;
  pointer-events: none;
}
.recycle-table tr:hover .recycle-row-actions,
.recycle-table tr:has(:focus-visible) .recycle-row-actions {
  opacity: 1;
  pointer-events: auto;
}
.recycle-table td.recycle-action-cell {
  padding: 0 0 0 4px;
}
.recycle-row-actions button {
  flex: none;
  padding: 8px;
  width: 32px;
  height: 32px;
  background: transparent;
  border: none;
  border-radius: 8px;
  color: #030b1a;
}
.recycle-row-actions button:hover {
  background: #e8ebf2;
}
.recycle-table thead:hover th { background: #f5f7fa; }
.recycle-table tbody tr:not(.selected):hover td { background: #f7f9fc; }
</style>
