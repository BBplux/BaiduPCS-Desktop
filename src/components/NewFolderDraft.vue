<script setup lang="ts">
import { ref, onMounted } from "vue";
import FileIcon from "./FileIcon.vue";
defineProps<{ grid?: boolean; busy: boolean }>();
const emit = defineEmits<{ submit: [name: string]; cancel: [] }>();
const field = ref<HTMLInputElement>();
const name = ref("新建文件夹");
onMounted(() => { field.value?.scrollIntoView({block:"nearest"}); field.value?.focus({preventScroll:true}); field.value?.select(); });
function key(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229) return;
  if (e.key === "Enter") { e.preventDefault(); emit('submit', name.value.trim()); }
  if (e.key === "Escape") { e.preventDefault(); emit('cancel'); }
}
</script>
<template>
  <div class="folder-draft" :class="{ 'grid-draft': grid }" @click.stop @dblclick.stop @contextmenu.stop.prevent>
    <FileIcon name="" folder :size="grid ? 74 : 32" />
    <input ref="field" v-model="name" aria-label="新文件夹名称" :readonly="busy" @keydown.stop="key" @blur="emit('submit', name.trim())" />
  </div>
</template>
<style scoped>
.folder-draft { display: flex; align-items: center; gap: 8px; }
.folder-draft input { width: 220px; min-width: 0; max-width: 100%; height: 26px; border: 1px solid #258aff; border-radius: 4px; padding: 0 5px; outline: none; color: #030b1a; font: inherit; }
.grid-draft { flex-direction: column; }
.folder-draft:not(.grid-draft) { gap: 16px; padding-right: 12px; }
.folder-draft:not(.grid-draft) input {
  flex: 0 1 426px; height: 32px; padding: 0 12px; border: 1px solid #dcdfe6;
  border-radius: 6px; background: #f7f9fc; font-size: 14px; line-height: 22px;
}
.folder-draft input::selection { color: white; background: #258aff; }
</style>
