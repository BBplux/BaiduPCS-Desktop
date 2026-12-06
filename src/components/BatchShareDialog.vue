<script setup lang="ts">
import { computed, ref } from "vue";
import { message } from "ant-design-vue";
import { call } from "../api";
import { shareClipboardText } from "../share-link";
const props = defineProps<{ paths: string[] }>();
const emit = defineEmits<{ close: [] }>();
const items = ref(props.paths.map(path => ({ path, link: "", error: "" })));
const period = ref(7), busy = ref(false);
const completed = computed(() => items.value.filter(i => i.link));
async function create() {
  if (busy.value) return;
  busy.value = true;
  try {
    for (const item of items.value) {
      if (item.link) continue;
      item.error = "";
      try {
        const { link, pwd } = await call("shares:create", { paths: [item.path], period: period.value });
        item.link = shareClipboardText(link, pwd, true);
      } catch (e) { item.error = (e as Error).message || "创建失败"; }
    }
  } finally { busy.value = false; }
}
async function copy() {
  try {
    await navigator.clipboard.writeText(completed.value.map(i => `${i.path.split('/').pop()}\n${i.link}`).join('\n\n'));
    message.success("已复制分享链接");
  } catch { message.error("无法写入剪贴板，请重试"); }
}
</script>
<template>
  <a-modal open title="批量分享" :closable="!busy" :mask-closable="!busy" :keyboard="!busy" @cancel="!busy && emit('close')">
    <p>为选中的 {{ items.length }} 项分别创建分享链接。</p>
    <label>有效期：<select v-model="period" :disabled="busy || completed.length > 0"><option v-for="n in [1,7,30,0]" :key="n" :value="n">{{ n ? `${n}天` : '永久有效' }}</option></select></label>
    <ul class="batch-results"><li v-for="item in items" :key="item.path"><span :title="item.path">{{ item.path.split('/').pop() }}</span><span>{{ item.link ? '已创建' : item.error || '待创建' }}</span></li></ul>
    <template #footer>
      <a-button v-if="completed.length" @click="copy">复制已创建的链接</a-button>
      <a-button v-if="completed.length < items.length" type="primary" :loading="busy" @click="create">{{ items.some(i => i.error) ? '重试失败项' : '创建链接' }}</a-button>
    </template>
  </a-modal>
</template>
<style scoped>
.batch-results { max-height: 240px; overflow: auto; padding: 0; }
.batch-results li { display: flex; justify-content: space-between; gap: 16px; padding: 5px 0; overflow-wrap: anywhere; }
</style>
