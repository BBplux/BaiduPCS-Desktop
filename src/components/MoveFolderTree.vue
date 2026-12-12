<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { call } from '../api';
import type { FileEntry } from '../types';
import Icon from './Icon.vue';
import FileIcon from './FileIcon.vue';
import NewFolderDraft from './NewFolderDraft.vue';

const props = defineProps<{ files: FileEntry[]; busy: boolean }>();
const emit = defineEmits<{ created: []; error: [message:string]; select: [] }>();
const selected = ref('');
const expanded = ref(new Set(['/']));
const folders = ref(new Map<string, FileEntry[]>());
const loading = ref(new Set<string>());
const failed = ref(new Set<string>());
const draft = ref('');
const creating = ref(false);
const rows = computed(() => {
  const result: {path:string; name:string; depth:number; blocked:boolean}[] = [];
  function visit(path:string, name:string, depth:number) {
    const blocked = props.files.some(f => f.isdir && f.path === path);
    result.push({path, name, depth, blocked});
    if (!blocked && expanded.value.has(path)) {
      for (const f of folders.value.get(path) ?? []) visit(f.path, f.server_filename, depth+1);
    }
  }
  visit('/', '我的文件', 0);
  return result;
});
async function read(dir:string) {
  if (loading.value.has(dir) || folders.value.has(dir)) return;
  loading.value.add(dir);
  failed.value.delete(dir);
  try {
    const children: FileEntry[] = [];
    for (let page=1; ; page++) {
      const data = await call('files:list', {dir, page, order:'name', desc:false});
      children.push(...data.list.filter(f => f.isdir && f.path !== dir && (f.path.slice(0,f.path.lastIndexOf('/')) || '/') === dir));
      if (!data.has_more || !data.list.length) break;
    }
    folders.value.set(dir, children);
  } catch (e) { failed.value.add(dir); emit('error', (e as Error).message); }
  finally { loading.value.delete(dir); }
}
function toggle(path:string) {
  if (expanded.value.has(path)) expanded.value.delete(path);
  else { expanded.value.add(path); void read(path); }
}
function select(path:string) {
  emit('select');
  selected.value = path;
  void read(path);
}
async function create(name:string) {
  const dir = draft.value;
  if (creating.value || !dir) return;
  if (!name) { draft.value = ''; return; }
  emit('error', '');
  creating.value = true;
  try {
    const result = await call('files:mkdir', {dir,name});
    if (result?.kind === 'failed') throw Error(result.message || '创建失败');
    draft.value = '';
    emit('created');
    folders.value.delete(dir);
    await read(dir);
  } catch (e) { emit('error', (e as Error).message); }
  finally { creating.value = false; }
}
onMounted(() => read('/'));
const count = computed(() => folders.value.get(selected.value || '/')?.length);
defineExpose({ selected, creating });
</script>
<template>
  <div class="location"><span>我的文件{{ selected.length > 1 ? selected.replaceAll('/', ' / ') : '' }}</span>
    <small v-if="count !== undefined">共{{ count }}个文件夹</small>
  </div>
  <div class="tree">
    <template v-for="row in rows" :key="row.path">
      <div class="branch" :class="{chosen: selected === row.path}" :style="{paddingLeft: `${row.depth*36}px`}">
        <button class="arrow" :disabled="row.blocked || busy || creating" :aria-expanded="expanded.has(row.path)" :aria-label="`展开或折叠 ${row.name}`" @click="toggle(row.path)">
          <span v-if="!row.blocked && folders.get(row.path)?.length !== 0" />
        </button>
        <button class="target" :disabled="row.blocked || busy || creating" @click="select(row.path)" @dblclick="toggle(row.path)">
          <FileIcon folder :name="row.name" :size="32"/><span class="folder-name">{{ row.name }}</span><i v-if="selected === row.path">✓</i>
        </button>
      </div>
      <div v-if="draft === row.path" :style="{paddingLeft:`${row.depth*36+80}px`}">
        <NewFolderDraft :busy="creating" @cancel="draft=''" @submit="create" />
      </div>
      <button v-if="failed.has(row.path)" @click="read(row.path)">加载失败，点击重试</button>
    </template>
  </div>
  <button v-if="selected" class="create" :disabled="busy || !!draft || count === undefined" @click="expanded.add(selected); draft=selected">
    <Icon name="folder-plus" :size="16" />新建文件夹
  </button>
</template>
<style scoped>
.location,.branch,.target,.create { display:flex; align-items:center; }
.location { justify-content:space-between; padding:0 20px; height:34px; }
.location span,.folder-name { overflow:hidden; white-space:nowrap; text-overflow:ellipsis; }
small { color:#606a7a; flex:none; font-size:12px; }
.tree { height:min(396px, calc(100vh - 202px)); overflow:auto; padding:0 16px 0 8px; }
.branch { height:56px; border-radius:8px; }
.branch:hover,.chosen,.create:hover { background:#f5f7fa; }
button { font:inherit; background:none; border:none; color:inherit; cursor:pointer; }
button:disabled { opacity:.45; cursor:default; }
.arrow { flex:none; width:44px; height:100%; }
.arrow span { display:inline-block; width:7px; height:7px; border:solid #818999; border-width:1px 1px 0 0; transform:rotate(45deg); }
.arrow[aria-expanded=true] span { transform:rotate(135deg); }
.target { min-width:0; flex:1; height:100%; gap:12px; padding:0 18px 0 0; }
.target i { margin-left:auto; font-style:normal; }
.create { position:absolute; left:20px; bottom:20px; height:36px; padding:0 20px; gap:5px; border:1px solid #e8ebf2; border-radius:8px; }
</style>
