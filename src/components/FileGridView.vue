<script setup lang="ts">
import type { FileEntry } from "../types";
import FileIcon from "./FileIcon.vue";

defineProps<{
  files: FileEntry[];
  refreshing: boolean;
  renaming?: number;
  selected: ReadonlySet<number>;
  allChecked: boolean;
  hasMore: boolean;
}>();

const emit = defineEmits<{
  toggleAll: [];
  clearSelection: [];
  toggle: [file: FileEntry];
  open: [file: FileEntry];
  contextmenu: [event: MouseEvent, file: FileEntry];
}>();
</script>
<template>
  <div class="file-grid-header">
    <div class="check-cell">
      <a-checkbox
        aria-label="全选文件"
        :checked="allChecked"
        :indeterminate="selected.size > 0 && !allChecked"
        :disabled="refreshing"
        @change="emit('toggleAll')"
      />
    </div>
    <span>文件名</span>
    <span class="selection-count">{{
      selected.size
        ? `已选中${selected.size}个文件/文件夹`
        : `${hasMore ? "已加载前" : "已全部加载，共"}${files.length}个`
    }}</span>
  </div>
  <div
    v-if="!refreshing"
    class="file-grid"
    :class="{ 'has-selection': selected.size }"
    @click.self="emit('clearSelection')"
  >
    <div v-if="$slots.draft" class="file-card"><slot name="draft" /></div>
    <div
      v-for="f in files"
      :key="f.fs_id"
      class="file-card"
      :class="{ selected: selected.has(f.fs_id) }"
      tabindex="0"
      :aria-label="f.server_filename"
      @click="emit('toggle', f)"
      @dblclick="emit('open', f)"
      @keydown.enter.self.prevent="emit('open', f)"
      @keydown.space.self.prevent="emit('toggle', f)"
      @contextmenu.stop.prevent="emit('contextmenu', $event, f)"
    >
      <div class="file-card-artwork">
        <FileIcon
          :name="f.server_filename"
          :folder="!!f.isdir"
          :category="f.category"
          :size="74"
        />
        <div class="file-card-check" @click.stop @dblclick.stop @keydown.stop>
          <a-checkbox
            :aria-label="`选择 ${f.server_filename}`"
            :checked="selected.has(f.fs_id)"
            @change="emit('toggle', f)"
          />
        </div>
      </div>
      <slot v-if="renaming === f.fs_id" name="rename" />
      <span v-else class="file-card-name" :title="f.server_filename">{{
        f.server_filename
      }}</span>
    </div>
  </div>
</template>
