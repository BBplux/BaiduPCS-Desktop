<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { bytes, call } from '../api';
import type { FileEntry } from '../types';
import { entryType } from "../utils/fileType";
import FileIcon from './FileIcon.vue';

const props = defineProps<{ files: FileEntry[] }>();
const first = props.files[0]!;
const single = props.files.length === 1;
const folder = single && !!first.isdir;
const parent = (path: string) => path.slice(0, path.lastIndexOf('/'));
const sameParent = props.files.every(f => parent(f.path) === parent(first.path));
const location = sameParent
  ? `${single ? '' : '全部位于'}我的网盘${parent(first.path)}`
  : '多个位置';
// 类型只看选中项，不受文件夹内部内容影响。
const type = entryType(first);
const sameType = props.files.every(file => entryType(file) === type);
const typeLabel = single ? type : sameType ? `均为${type}` : '多种类型';
const showIcon = single || (sameType && !!first.isdir);
const modified = first.server_mtime && new Date(first.server_mtime * 1000);
const totals = ref<{ files: number; folders: number; size: number }>();
const failed = ref(false);
const counts = computed(() => totals.value
  ? `${totals.value.files}个文件、${totals.value.folders}个文件夹`
  : '正在计算...');
let closed = false;
onBeforeUnmount(() => { closed = true; });

async function calculate() {
  failed.value = false;
  const result = { files: 0, folders: 0, size: 0 };
  const seen = new Set<string>();
  const pending: string[] = [];
  function include(file: FileEntry) {
    if (seen.has(file.path)) return;
    seen.add(file.path);
    if (file.isdir) {
      // 单个文件夹的“包含”只统计其内容，多选则计入所选文件夹本身。
      if (!folder || file.path !== first.path) result.folders++;
      pending.push(file.path);
    } else {
      result.files++;
      result.size += file.size;
    }
  }
  props.files.forEach(include);
  try {
    while (pending.length && !closed) {
      const dir = pending.pop()!;
      for (let page = 1; ; page++) {
        const data = await call('files:list', { dir, page, order: 'name', desc: false });
        if (closed) return;
        for (const entry of data.list) {
          if (parent(entry.path) === dir) include(entry);
        }
        if (!data.has_more || !data.list.length) break;
      }
    }
    if (!closed) totals.value = result;
  } catch {
    if (!closed) failed.value = true;
  }
}
onMounted(calculate);
</script>
<template>
  <div class="heading">
    <FileIcon v-if="showIcon" :name="first.server_filename" :folder="!!first.isdir" :category="first.category" :size="24" />
    <span :class="{ placeholder: !showIcon }">{{ single ? first.server_filename : failed ? '计算失败' : counts }}</span>
  </div>
  <dl :class="{ multiple: !single }" :aria-busy="!totals && !failed">
    <dt>类型：</dt><dd>{{ typeLabel }}</dd>
    <dt>位置：</dt><dd>{{ location }}</dd>
    <dt>大小：</dt>
    <dd>
      <template v-if="totals">{{ bytes(totals.size, 2).replace(' ', '') }}（{{ totals.size }} 字节）</template>
      <button v-else-if="failed" @click="calculate">计算失败，点击重试</button>
      <template v-else>正在计算...</template>
    </dd>
    <template v-if="folder"><dt>包含：</dt><dd>{{ failed ? '计算失败' : counts }}</dd></template>
    <template v-if="single && modified"><dt>修改时间：</dt><dd>{{ modified.toLocaleDateString('zh-CN',{year:'numeric',month:'long',day:'numeric'}) }}，{{ modified.toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',hour12:false}) }}</dd></template>
  </dl>
</template>
<style scoped>
.heading { display:flex; align-items:center; margin:0 24px 16px; height:28px; gap:8px; font-size:16px; }
.heading > span:last-child { white-space:nowrap; overflow:hidden; text-overflow:ellipsis; }
.heading .placeholder { margin-left:32px; }
dl { margin:0 20px 20px; border:1px solid #e8ebf2; padding:4px 12px; border-radius:8px; display:grid; grid-template-columns:max-content minmax(0,1fr); column-gap:4px; color:#566278; font-size:12px; line-height:16px; user-select:text; }
dl.multiple { padding-bottom:20px; }
dt,dd { margin:0; padding:8px 0; }
dd { text-align:right; overflow-wrap:anywhere; }
button { font:inherit; background:none; padding:0; border:0; color:#258aff; cursor:pointer; }
</style>
