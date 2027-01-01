<script setup lang="ts">
import { ref } from "vue";
import { useDisk } from "../store";
import { call } from "../api";
import { bytes } from "../utils/format";
import Icon from "../components/Icon.vue";
const store = useDisk(),
  note = ref(""),
  drag = ref(false);
const report = (error: unknown) => {
  note.value = (error as Error).message;
};
function openMain() {
  call("window:show", {}).catch(report);
}
function contextMenu({ clientX: x, clientY: y }: MouseEvent) {
  call("float:menu", { x: Math.round(x), y: Math.round(y) }).catch(report);
}
async function drop(event: DragEvent) {
  drag.value = false;
  try {
    if (!store.user) {
      await call("window:show", { route: "/files" });
      note.value = "请先在主窗口登录";
      return;
    }
    const paths = Array.from(event.dataTransfer?.files || [])
      .map((f) => window.desktop.filePath(f))
      .filter(Boolean);
    await call("upload:drop", { paths, dir: "/" });
    note.value = "已加入上传队列";
  } catch (e) {
    note.value = (e as Error).message;
  }
  setTimeout(() => (note.value = ""), 4000);
}
</script>
<template>
  <div
    class="floating-panel"
    :class="{ drag }"
    role="button"
    tabindex="0"
    title="拖动悬浮窗，双击打开主面板，右键打开菜单"
    @dblclick="openMain"
    @keydown.enter.prevent="openMain"
    @keydown.space.prevent="openMain"
    @contextmenu.prevent="contextMenu"
    @dragover.prevent="drag = true"
    @dragleave="drag = false"
    @drop.prevent="drop"
  >
    <div class="floating-grip" title="拖动悬浮窗">
      <Icon name="floating-brand" />
    </div>
    <div class="floating-speeds">
      <template v-if="note || drag"
        ><small>{{ drag ? "松开上传到根目录" : note }}</small></template
      ><small v-else-if="store.backend.state === 'failed'"
        >连接中断，双击查看</small
      ><small v-else-if="store.backend.connection === 'polling'"
        >正在重新连接</small
      ><template v-else-if="store.speeds.download || store.speeds.upload"
        ><span><i>↓</i>{{ bytes(store.speeds.download) }}/s</span
        ><span><i>↑</i>{{ bytes(store.speeds.upload) }}/s</span></template
      ><span v-else class="floating-idle">拖拽至此上传</span>
    </div>
  </div>
</template>
