<script setup lang="ts">
import { onMounted, ref } from 'vue';
import type { FileEntry } from '../types';
const props = defineProps<{ file: FileEntry; busy: boolean }>();
const emit = defineEmits<{ save: [name: string]; cancel: [] }>();
const field = ref<HTMLInputElement>();
const name = ref(props.file.server_filename);
let cancelled = false;
onMounted(() => {
  const input = field.value!;
  input.scrollIntoView({block:'nearest'});
  input.focus({preventScroll:true});
  const dot = name.value.lastIndexOf('.');
  input.setSelectionRange(0, !props.file.isdir && dot > 0 ? dot : name.value.length);
});
function submit() {
  if (!cancelled && !props.busy) emit('save', name.value.trim());
}
function key(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229 || props.busy) return;
  if (event.key === 'Enter') submit();
  if (event.key === 'Escape') { cancelled = true; emit('cancel'); }
}
</script>
<template>
  <input ref="field" v-model="name" class="rename-input" aria-label="重命名" :readonly="busy"
    @click.stop @dblclick.stop @contextmenu.stop @keydown.stop="key" @blur="submit" />
</template>
<style scoped>
.rename-input { width:100%; min-width:0; height:32px; border:1px solid #258aff; border-radius:6px; padding:0 12px; outline:none; font:inherit; font-size:14px; color:#030b1a; background:white; }
.rename-input::selection { background:#258aff; color:white; }
.file-card .rename-input { height:26px; padding:0 5px; }
</style>
