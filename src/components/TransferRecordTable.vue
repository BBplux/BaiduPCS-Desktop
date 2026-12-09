<script setup lang="ts">
import type { ShareTransferTask } from "../types";
import { formatDateTime } from "../utils/format";
import headerSortDefault from "../assets/official/controls/header-sort-default.svg";
import headerSortActive from "../assets/official/controls/header-sort-active.svg";
import Icon from "./Icon.vue";
import FileIcon from "./FileIcon.vue";

defineProps<{
  tasks: ShareTransferTask[];
  selectedIds: string[];
  allChecked: boolean;
  loggedIn: boolean;
  sortDesc: boolean;
}>();

const emit = defineEmits<{
  toggleAll: [];
  toggleRow: [task: ShareTransferTask];
  toggleSort: [];
  cancel: [task: ShareTransferTask];
  copyUrl: [url: string];
  delete: [task: ShareTransferTask];
  contextmenu: [event: MouseEvent, task: ShareTransferTask];
}>();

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

function guessIsFolder(name?: string | null) {
  if (!name) return true;
  const trimmed = name.trim();
  if (!trimmed || /^https?:\/\//i.test(trimmed)) return true;
  return !/\.[a-zA-Z0-9]{1,8}$/.test(trimmed);
}
</script>
<template>
  <table class="file-table transfer-record-table">
    <thead>
      <tr>
        <th class="check-cell">
          <a-checkbox
            :checked="allChecked"
            :indeterminate="selectedIds.length > 0 && !allChecked"
            @change="emit('toggleAll')"
          />
        </th>
        <th class="name-cell">
          <div class="file-header-content">
            <span>文件名</span>
            <span v-if="selectedIds.length" class="selection-count">
              已选中{{ selectedIds.length }}条
            </span>
            <span v-else-if="loggedIn" class="selection-count">
              已全部加载，共{{ tasks.length }}条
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
              @click="emit('toggleSort')"
            >
              转存时间
              <img
                class="file-header-arrow active"
                :class="{ ascending: !sortDesc }"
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
        v-for="task in tasks"
        :key="task.id"
        :class="{ selected: selectedIds.includes(task.id) }"
        @click="emit('toggleRow', task)"
        @contextmenu.prevent="emit('contextmenu', $event, task)"
      >
        <td class="check-cell" @click.stop>
          <a-checkbox
            :checked="selectedIds.includes(task.id)"
            @change="emit('toggleRow', task)"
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
                @click="emit('cancel', task)"
              >
                取消转存
              </button>
              <button
                v-if="task.share_url"
                @click="emit('copyUrl', task.share_url)"
              >
                复制链接
              </button>
              <button
                class="icon-inline-btn"
                title="删除记录"
                @click="emit('delete', task)"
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
</template>
