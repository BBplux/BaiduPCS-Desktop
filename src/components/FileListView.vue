<script setup lang="ts">
import { bytes } from "../api";
import type { FileEntry } from "../types";
import headerSortDefault from "../assets/official/controls/header-sort-default.svg";
import headerSortActive from "../assets/official/controls/header-sort-active.svg";
import Icon from "./Icon.vue";
import FileIcon from "./FileIcon.vue";

defineProps<{
  files: FileEntry[];
  selected: number[];
  allChecked: boolean;
  hasMore: boolean;
  loggedIn: boolean;
  appliedSearch: string;
  sort: string;
  desc: boolean;
  categories: Array<{ id: number; name: string; icon: string }>;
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

function formatDate(seconds: number) {
  const d = new Date(seconds * 1000);
  const pad = (n: number) => String(n).padStart(2, "0");
  return (
    d.getFullYear() +
    "." +
    pad(d.getMonth() + 1) +
    "." +
    pad(d.getDate()) +
    " " +
    pad(d.getHours()) +
    ":" +
    pad(d.getMinutes())
  );
}

function iconFor(f: FileEntry) {
  return f.isdir
    ? "folder"
    : (
        { 1: "video", 2: "music", 3: "image", 4: "files", 5: "zip" } as Record<
          number,
          string
        >
      )[f.category] || "files";
}

function activateListName(event: MouseEvent, file: FileEntry) {
  if (file.isdir) {
    // The second click of a double-click must not enter the next folder too.
    if (event.detail <= 1) emit("open", file);
  } else emit("toggle", file);
}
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
            :indeterminate="selected.length > 0 && !allChecked"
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
              v-if="column.key === 'name' && selected.length"
              class="selection-count"
              >已选中{{ selected.length }}个文件/文件夹</span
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
    <tbody>
      <tr v-if="$slots.draft" class="folder-draft-row">
        <td class="check-cell"><span class="draft-check" aria-hidden="true" /></td>
        <td class="file-name-cell"><slot name="draft" /></td>
        <td>-</td><td>文件夹</td><td>-</td>
      </tr>
      <tr
        v-for="f in files"
        :key="f.fs_id"
        :class="{ selected: selected.includes(f.fs_id) }"
        @click="emit('toggle', f)"
        @dblclick="emit('open', f)"
        tabindex="0"
        @contextmenu.stop.prevent="emit('contextmenu', $event, f)"
      >
        <td class="check-cell" @click.stop>
          <a-checkbox
            :checked="selected.includes(f.fs_id)"
            @change="emit('toggle', f)"
          />
        </td>
        <td class="file-name-cell">
          <div class="file-name-content">
            <button
              class="file-name"
              @click.stop="activateListName($event, f)"
              @dblclick.stop="!f.isdir && emit('open', f)"
            >
              <span
                class="file-symbol"
                :class="iconFor(f)"
                @click.stop="emit('toggle', f)"
                ><FileIcon
                  :name="f.server_filename"
                  :folder="!!f.isdir"
                  :category="f.category"
                  :size="32" /></span
              ><span :title="f.server_filename">{{ f.server_filename }}</span>
            </button>
            <div class="file-hover-actions" @click.stop @dblclick.stop>
              <button type="button" title="分享" aria-label="分享" @click="emit('shareRow', f)">
                <Icon name="file-row-share" :size="16" />
              </button>
              <button title="下载" @click="emit('downloadRow', f)">
                <Icon name="download" :size="17" />
              </button>
              <button title="删除" @click="emit('deleteRow', f)">
                <Icon name="trash" :size="17" />
              </button>
              <button
                title="更多"
                aria-haspopup="menu"
                @click="emit('more', $event, f)"
              >
                <Icon name="more" :size="18" />
              </button>
            </div>
          </div>
        </td>
        <td class="muted">{{ f.isdir ? "-" : bytes(f.size) }}</td>
        <td class="muted">
          {{
            f.isdir
              ? "文件夹"
              : categories.find((c) => c.id === f.category)?.name || "文件"
          }}
        </td>
        <td class="muted">
          {{ formatDate(f.server_mtime) }}
        </td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.file-table .folder-draft-row td { background: #f5f7fa; cursor: default; }
.draft-check { display: inline-grid; place-items: center; vertical-align: middle; width: 16px; height: 16px; border-radius: 4px; background: #258aff; }
.draft-check::after { content: ""; width: 5px; height: 9px; border: solid white; border-width: 0 1.6px 1.6px 0; transform: translateY(-1px) rotate(45deg); }
</style>
