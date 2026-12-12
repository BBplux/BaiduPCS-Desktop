<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { message } from 'ant-design-vue';
import { call } from '../api';
import { useDisk } from '../store';
import type { FileEntry } from '../types';
import FileDetails from './FileDetails.vue';
import FileIcon from './FileIcon.vue';
import Icon from './Icon.vue';
import MoveFolderTree from './MoveFolderTree.vue';

const props = defineProps<{ mode:'move'|'copy'|'download'|'details'; files:FileEntry[] }>();
const emit = defineEmits<{ close: []; refresh: [] }>();
const store = useDisk();
const modal = ref<HTMLDialogElement>();
const tree = ref<InstanceType<typeof MoveFolderTree>>();
const busy = ref(false);
const error = ref('');
const locked = computed(() => busy.value || tree.value?.creating);
const directory = ref(store.settings?.downloadDir || '');
const setDefault = ref(false);
const choosingFolder = props.mode === 'move' || props.mode === 'copy';
const title = { move:'移动到', copy:'复制到', details:'详细信息', download:'设置下载路径' }[props.mode];
const first = props.files[0]!;
const single = props.files.length === 1;
const parent = (path:string) => path.slice(0,path.lastIndexOf('/'));
let changed = false;
onMounted(() => modal.value?.showModal());
function close() {
  modal.value?.close();
  emit('close');
  if (changed) emit('refresh');
}
async function pick() {
  error.value = '';
  busy.value = true;
  try { directory.value = await call('directory:pick') || directory.value; }
  catch (e) { error.value = (e as Error).message; }
  finally { busy.value = false; }
}
async function confirm() {
  if (locked.value) return;
  error.value = '';
  busy.value = true;
  try {
    if (props.mode === 'copy' || props.mode === 'move') {
      const dest = tree.value?.selected;
      if (!dest) return;
      if (props.files.some(f => (parent(f.path) || '/') === dest)) {
        error.value = '目标文件夹与原文件夹相同'; return;
      }
      const items = props.files.map(f => ({path:f.path, name:f.server_filename}));
      const action = props.mode === 'copy' ? '复制' : '移动';
      const result = await call(props.mode === 'copy' ? 'files:copy' : 'files:move', {items, dest});
      if (result?.kind === 'failed') throw Error(result.message || `${action}失败`);
      changed = true;
      close();
      message.success(`${action}成功`);
    } else if (props.mode === 'download') {
      const items = props.files.map(f => ({fs_id:f.fs_id, path:f.path, name:f.server_filename, is_dir:!!f.isdir, size:f.size}));
      const result = await call('download', {items, directory:directory.value, setDefault:setDefault.value});
      close();
      if (result.defaultFailed) message.warning('已加入下载列表，默认路径保存失败');
      else if (result.failed?.length) message.warning(`${result.failed.length} 项未能加入下载，请重试`);
      else message.success('已加入下载列表');
      await store.refreshTasks().catch(e => message.error(e.message));
    }
  } catch (e) { error.value = (e as Error).message; }
  finally { busy.value = false; }
}
</script>
<template>
  <dialog ref="modal" :class="mode" :aria-label="title" @cancel.prevent="!locked && close()">
    <header>{{ title }}<button class="official-font" aria-label="关闭" :disabled="locked" @click="close">&#xe60a;</button></header>
    <MoveFolderTree v-if="choosingFolder" ref="tree" :files="files" :busy="busy" @created="changed=true" @error="error=$event" @select="error=''" />
    <FileDetails v-else-if="mode === 'details'" :files="files" />
    <template v-else>
      <div class="summary">
        <FileIcon :name="first.server_filename" :folder="!!first.isdir" :category="first.category" :size="32" />
        <span>{{ first.server_filename }}{{ single ? '' : ` 等${files.length}项` }}</span>
      </div>
      <button class="path" :disabled="busy" @click="pick">下载到：<span>{{ directory || '选择下载目录' }}</span><Icon name="folder-outline" :size="16" /></button>
      <a-checkbox v-model:checked="setDefault" :disabled="busy">设为默认路径</a-checkbox>
    </template>
    <div v-if="error" role="alert">{{ error }}</div>
    <footer v-if="mode !== 'details'">
      <button :disabled="locked" @click="close">取消</button>
      <button class="primary" :disabled="locked || (choosingFolder ? !tree?.selected : !directory)" @click="confirm">{{ choosingFolder ? '确认' : '下载' }}</button>
    </footer>
  </dialog>
</template>
<style scoped>
dialog { margin:auto; padding:0; width:504px; max-width:calc(100vw - 32px); border:none; background:white; color:#030b1a; font-size:14px; box-shadow:0 2px 10px #0003; }
dialog::backdrop { background:transparent; }
.details { border-radius:16px; }
.details::backdrop { background:rgb(0 0 0 / 30%); }
.move,.copy { width:696px; }
header,.summary,.path,footer { display:flex; align-items:center; }
header { height:56px; padding:0 20px; justify-content:space-between; font-size:16px; font-weight:600; }
button { background:none; color:inherit; cursor:pointer; border:none; padding:0; }
header button { width:20px; height:24px; color:#606a7a; font-size:14px; }
.summary { margin:0 24px 16px; height:28px; gap:8px; font-size:16px; }
.summary span,.path span { white-space:nowrap; overflow:hidden; text-overflow:ellipsis; }
.download .summary { height:56px; margin:0 24px; font-size:14px; }
.path,footer button { border:1px solid #e8ebf2; border-radius:8px; height:36px; }
.path { width:calc(100% - 40px); margin:0 20px 10px; padding:0 12px; color:#818999; }
.path span { flex:1; min-width:0; text-align:left; direction:rtl; unicode-bidi:plaintext; }
.download :deep(.ant-checkbox-wrapper) { margin-left:20px; color:#818999; height:22px; }
[role=alert] { padding:4px 20px; color:#d43838; overflow-wrap:anywhere; max-height:60px; overflow:auto; }
footer { justify-content:flex-end; gap:16px; padding:20px; }
.download footer { padding-top:28px; }
footer button { width:96px; }
footer button:hover,.path:hover { background:#f5f7fa; }
footer .primary { color:white; background:#258aff; border:none; }
footer .primary:hover { background:#409eff; }
button:disabled { opacity:.3; cursor:default; }
</style>
