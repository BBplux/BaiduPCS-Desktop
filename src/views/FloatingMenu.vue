<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { call } from "../api";
import type { IpcContract } from "../types";

const icons = import.meta.glob<string>("../assets/official/float-menu/*.svg", {
  eager: true, query: "?url", import: "default",
});
const items = [
  ["main", "打开主面板"],
  ["upload", "上传文件至百度网盘"],
  ["resume", "开始全部任务"],
  ["pause", "暂停全部任务"],
  ["hide", "隐藏悬浮球"],
  ["settings", "设置"],
  ["quit", "退出"],
] as const;
const enabled = ref<IpcContract["float:state"]["result"]>({});
async function refresh() {
  enabled.value = await call("float:state").catch(() => ({}));
}
onMounted(() => {
  window.addEventListener("focus", refresh);
  void refresh();
});
onUnmounted(() => window.removeEventListener("focus", refresh));
</script>

<template>
  <div class="float-menu-host" @contextmenu.prevent @click.self="call('float:action', 'dismiss')">
    <a-menu class="float-menu" :selectable="false" aria-label="悬浮窗菜单">
      <template v-for="[key, label] in items" :key="key">
        <a-menu-divider v-if="key === 'upload' || key === 'settings'" />
        <a-menu-item
          :disabled="(key === 'pause' || key === 'resume') && !enabled[key]"
          @click="call('float:action', key)"
        >
          <template #icon>
            <img :src="icons[`../assets/official/float-menu/${key}.svg`]" alt="" draggable="false" />
          </template>
          {{ label }}
        </a-menu-item>
      </template>
    </a-menu>
  </div>
</template>

<style scoped>
.float-menu-host {
  padding: 8px;
  height: 100%;
  user-select: none;
}
.float-menu.ant-menu {
  width: 188px;
  padding: 4px;
  border: 1px solid #e8eaf0;
  border-radius: 15px;
  box-shadow: 0 4px 16px #0000001f;
  font: 400 14px/14px "PingFang SC", "Microsoft YaHei UI", sans-serif;
  color: #030b1a;
}
.float-menu :deep(.ant-menu-item) {
  display: flex;
  align-items: center;
  width: 100%;
  height: 36px;
  line-height: 36px;
  margin: 0;
  padding: 0 0 0 16px;
  border-radius: 8px;
  color: inherit;
}
.float-menu :deep(.ant-menu-item:not(.ant-menu-item-disabled):hover) {
  background: #f1f3f8;
  color: #030b1a;
}
.float-menu :deep(.ant-menu-item-disabled) {
  color: #030b1a !important;
  opacity: 0.4;
}
.float-menu :deep(img) {
  width: 16px;
  height: 16px;
  object-fit: none;
}
.float-menu :deep(.ant-menu-item .ant-menu-title-content) {
  margin-inline-start: 6px;
}
.float-menu :deep(.ant-menu-item-divider) {
  margin: 0;
  border-color: #f5f6fa;
}
</style>
