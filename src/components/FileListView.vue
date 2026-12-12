<script setup lang="ts">
import { ref, onUnmounted } from "vue";
import { entryType } from "../utils/fileType";
import { bytes } from "../api";
import { formatDateDot } from "../utils/format";
import type { FileEntry } from "../types";
import headerSortDefault from "../assets/official/controls/header-sort-default.svg";
import headerSortActive from "../assets/official/controls/header-sort-active.svg";
import FileActionTip from "./FileActionTip.vue";
import Icon from "./Icon.vue";
import FileIcon from "./FileIcon.vue";

defineProps<{
  files: FileEntry[];
  refreshing: boolean;
  renaming?: number;
  selected: ReadonlySet<number>;
  allChecked: boolean;
  hasMore: boolean;
  loggedIn: boolean;
  appliedSearch: string;
  sort: string;
  desc: boolean;
  columnWidths: number[] | null;
  resizingColumn: number | null;
  columnMinimums: readonly number[];
  tableStyle: Record<string, string> | undefined;
  setTableElement: (el: HTMLTableElement | null) => void;
}>();

const emit = defineEmits<{
  toggleAll: [];
  toggle: [file: FileEntry];
  open: [file: FileEntry];
  sortBy: [key: string];
  shareRow: [file: FileEntry];
  downloadRow: [file: FileEntry];
  deleteRow: [file: FileEntry];
  renameRow: [file: FileEntry];
  more: [event: MouseEvent, file: FileEntry];
  contextmenu: [event: MouseEvent, file: FileEntry];
  startColumnResize: [event: PointerEvent, index: number];
  resizeColumnWithKeyboard: [event: KeyboardEvent, index: number];
}>();

const columns = [
  { key: "name", label: "文件名", sortable: true },
  { key: "size", label: "大小", sortable: true },
  { key: "type", label: "类型", sortable: false },
  { key: "time", label: "修改时间", sortable: true },
];

const formatDate = formatDateDot;

function activateListName(event: MouseEvent, file: FileEntry) {
  if (file.isdir) {
    // The second click of a double-click must not enter the next folder too.
    if (event.detail <= 1) emit("open", file);
  } else emit("toggle", file);
}
const nameTip = ref<{ text: string; x: number; y: number; above: boolean } | null>(null);
let nameTimer: ReturnType<typeof setTimeout> | undefined;
function hideNameTip() {
  clearTimeout(nameTimer);
  nameTip.value = null;
  window.removeEventListener("scroll", hideNameTip, true);
  window.removeEventListener("blur", hideNameTip);
}
function scheduleNameTip(event: MouseEvent, text: string) {
  hideNameTip();
  const el = event.currentTarget as HTMLElement;
  const mouseX = event.clientX;
  window.addEventListener("scroll", hideNameTip, true);
  window.addEventListener("blur", hideNameTip);
  nameTimer = setTimeout(() => {
    if (!el.isConnected || el.textContent !== text) return;
    const box = el.getBoundingClientRect();
    const above = box.bottom + 82 > innerHeight - 8;
    nameTip.value = { text, above, x: Math.max(8, Math.min(mouseX, innerWidth - 488)), y: above ? box.top - 4 : box.bottom + 4 };
  }, 1000);
}
onUnmounted(hideNameTip);
</script>
<template>
  <table
    :ref="(el) => setTableElement(el as HTMLTableElement | null)"
    class="file-table"
    :style="tableStyle"
  >
    <thead>
      <tr>
        <th class="check-cell">
          <a-checkbox
            :checked="allChecked"
            :indeterminate="selected.size > 0 && !allChecked"
            :disabled="refreshing"
            @change="emit('toggleAll')"
          />
        </th>
        <th
          v-for="(column, columnIndex) in columns"
          :key="column.key"
          :class="`${column.key === 'time' ? 'date' : column.key}-cell`"
          :style="
            columnWidths
              ? { width: `${columnWidths[columnIndex]}px` }
              : undefined
          "
          :aria-sort="
            column.sortable
              ? sort === column.key
                ? desc
                  ? 'descending'
                  : 'ascending'
                : 'none'
              : undefined
          "
        >
          <div class="file-header-content">
            <button
              v-if="column.sortable"
              class="file-header-sort"
              :disabled="!!appliedSearch"
              @click="emit('sortBy', column.key)"
            >
              {{ column.label }}
              <img
                v-if="!appliedSearch"
                class="file-header-arrow"
                :class="{
                  active: sort === column.key,
                  ascending: sort === column.key && !desc,
                }"
                :src="
                  sort === column.key ? headerSortActive : headerSortDefault
                "
                alt=""
                draggable="false"
              />
            </button>
            <span v-else>{{ column.label }}</span>
            <span
              v-if="column.key === 'name' && selected.size"
              class="selection-count"
              >已选中{{ selected.size }}个文件/文件夹</span
            >
            <span
              v-else-if="column.key === 'name' && loggedIn"
              class="selection-count"
              >{{ hasMore ? "已加载前" : "已全部加载，共"
              }}{{ files.length }}个</span
            >
          </div>
          <span
            class="file-column-resizer"
            :class="{ active: resizingColumn === columnIndex }"
            role="separator"
            aria-orientation="vertical"
            :aria-label="`调整${column.label}列宽`"
            :aria-valuemin="columnMinimums[columnIndex]"
            :aria-valuenow="
              columnWidths ? Math.round(columnWidths[columnIndex]!) : undefined
            "
            tabindex="0"
            @pointerdown.stop.prevent="
              emit('startColumnResize', $event, columnIndex)
            "
            @click.stop.prevent
            @dblclick.stop.prevent
            @keydown.stop="
              emit('resizeColumnWithKeyboard', $event, columnIndex)
            "
          />
        </th>
      </tr>
    </thead>
    <tbody v-if="!refreshing">
      <tr v-if="$slots.draft" class="folder-draft-row">
        <td class="check-cell"><span class="draft-check" aria-hidden="true" /></td>
        <td class="file-name-cell"><slot name="draft" /></td>
        <td>-</td><td>文件夹</td><td>-</td>
      </tr>
      <tr
        v-for="f in files"
        :key="f.fs_id"
        :class="{ selected: selected.has(f.fs_id) }"
        @click="emit('toggle', f)"
        @dblclick="emit('open', f)"
        tabindex="0"
        @contextmenu.stop.prevent="emit('contextmenu', $event, f)"
      >
        <td class="check-cell" @click.stop>
          <a-checkbox
            :checked="selected.has(f.fs_id)"
            @change="emit('toggle', f)"
          />
        </td>
        <td class="file-name-cell">
          <div v-if="renaming === f.fs_id" class="rename-row">
            <FileIcon :name="f.server_filename" :folder="!!f.isdir" :category="f.category" :size="32" />
            <slot name="rename" />
          </div>
          <div v-else class="file-name-content">
            <button
              class="file-name"
              @click.stop="activateListName($event, f)"
              @dblclick.stop="!f.isdir && emit('open', f)"
            >
              <span
                class="file-symbol"
                :class="{ folder: f.isdir }"
                @click.stop="emit('toggle', f)"
                ><FileIcon
                  :name="f.server_filename"
                  :folder="!!f.isdir"
                  :category="f.category"
                  :size="32" /></span
              ><span @mouseenter="scheduleNameTip($event, f.server_filename)" @mouseleave="hideNameTip" @pointerdown="hideNameTip">{{ f.server_filename }}</span>
            </button>
            <div class="file-hover-actions" @click.stop @dblclick.stop>
              <FileActionTip text="分享"><button type="button"  aria-label="分享" @click="emit('shareRow', f)">
                <Icon name="file-row-share" :size="16" />
              </button></FileActionTip>
              <FileActionTip text="下载"><button aria-label="下载" @click="emit('downloadRow', f)">
                <Icon name="download" :size="17" />
              </button></FileActionTip>
              <FileActionTip text="删除"><button aria-label="删除" @click="emit('deleteRow', f)">
                <Icon name="trash" :size="17" />
              </button></FileActionTip>
              <FileActionTip v-if="!f.isdir && !appliedSearch" text="重命名">
                <button type="button" aria-label="重命名" @click="emit('renameRow', f)">
                  <Icon name="file-row-rename" :size="16" />
                </button>
              </FileActionTip>
              <FileActionTip text="更多"><button
                aria-label="更多"
                aria-haspopup="menu"
                @click="emit('more', $event, f)"
              >
                <Icon name="more" :size="18" />
              </button></FileActionTip>
            </div>
          </div>
        </td>
        <td class="muted">{{ f.isdir ? "-" : bytes(f.size) }}</td>
        <td class="muted">
          {{ entryType(f) }}
        </td>
        <td class="muted">
          {{ formatDate(f.server_mtime) }}
        </td>
      </tr>
    </tbody>
  </table>
  <Teleport to="body"><div v-if="nameTip" class="filename-hover-tip" aria-hidden="true" :style="{ left: `${nameTip.x}px`, top: `${nameTip.y}px`, transform: nameTip.above ? 'translateY(-100%)' : undefined }">{{ nameTip.text }}</div></Teleport>
</template>

<style scoped>
.rename-row { display:flex; align-items:center; gap:16px; padding-right:12px; }
.filename-hover-tip { position: fixed; z-index: 1000; width: max-content; max-width: min(480px, calc(100vw - 16px)); max-height: 78px; padding: 6px 8px; border: 1px solid #e8ebf2; border-radius: 8px; background: white; box-shadow: 0 4px 12px rgb(73 83 102 / 16%); color: #030b1a; font-weight: 400; font-size: 12px; line-height: 16px; overflow-wrap: anywhere; overflow: hidden; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 4; pointer-events: none; }

.file-table .folder-draft-row td { background: #f5f7fa; cursor: default; }
.draft-check { display: inline-grid; place-items: center; vertical-align: middle; width: 16px; height: 16px; border-radius: 4px; background: #258aff; }
.draft-check::after { content: ""; width: 5px; height: 9px; border: solid white; border-width: 0 1.6px 1.6px 0; transform: translateY(-1px) rotate(45deg); }
</style>
