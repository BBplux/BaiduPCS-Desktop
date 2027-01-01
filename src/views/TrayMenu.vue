<script setup lang="ts">
import { onUnmounted, ref } from "vue";
import { Events } from "@wailsio/runtime";
import { call } from "../api";
import type { IpcContract } from "../types";

const icons = import.meta.glob<string>("../assets/official/tray-menu/*.png", {
  eager: true, query: "?url", import: "default",
});
function icon(name: string) {
  const url = (suffix: string) => icons[`../assets/official/tray-menu/${name}${suffix}.png`];
  return { src: url(""), srcset: `${url("-20")} 1.25x, ${url("-24")} 1.5x, ${url("-32")} 2x` };
}

const state = ref<IpcContract["tray:state"]["result"]>();
onUnmounted(Events.On("tray:opened", (event) => {
  state.value = event.data;
}));
void call("tray:state").then((initial) => { state.value ??= initial; });

function run(action: IpcContract["tray:action"]["payload"]) {
  void call("tray:action", action);
}
</script>

<template>
  <div class="tray-host" @contextmenu.prevent @click.self="run('dismiss')">
    <a-menu v-if="state" class="tray-list" :selectable="false" aria-label="系统托盘菜单">
      <a-menu-item v-if="state.loggedIn" class="info" disabled>{{ state.name }}</a-menu-item>
      <a-menu-item v-else @click="run('login')">{{ state.name }}</a-menu-item>
      <a-menu-item v-if="state.quota" class="info" disabled>{{ state.quota }}</a-menu-item>
      <a-menu-divider />
      <a-menu-item @click="run('main')"><img v-bind="icon('home')" alt="" />打开主面板</a-menu-item>
      <a-menu-item @click="run('website')">访问百度网盘网站</a-menu-item>
      <a-menu-item :disabled="!state.loggedIn" @click="run('recycle')">进入回收站</a-menu-item>
      <a-menu-divider />
      <a-menu-item @click="run('upload')"><img v-bind="icon('upload')" alt="" />上传文件至百度网盘</a-menu-item>
      <a-menu-item :disabled="!state.enabled.resume" @click="run('resume')">开始全部任务</a-menu-item>
      <a-menu-item :disabled="!state.enabled.pause" @click="run('pause')">暂停全部任务</a-menu-item>
      <a-menu-divider />
      <a-menu-item @click="run(state.floating ? 'hide' : 'show')">{{ state.floating ? "隐藏" : "显示" }}悬浮窗</a-menu-item>
      <a-menu-divider />
      <a-menu-item @click="run('settings')">设置</a-menu-item>
      <a-menu-item @click="run('feedback')">一键反馈</a-menu-item>
      <a-menu-divider />
      <a-menu-item @click="run('quit')"><img v-bind="icon('exit')" alt="" />退出网盘</a-menu-item>
    </a-menu>
  </div>
</template>

<style scoped>
.tray-host {
  padding: 8px;
  user-select: none;
  height: 100vh;
}
.tray-list.ant-menu {
  padding: 2px 1px;
  background: white;
  border: 1px solid #d8dbe2;
  border-radius: 0;
  box-shadow: 0 2px 8px #0003;
  font: 12px/23px "Microsoft YaHei UI", sans-serif;
  color: #000;
}
.tray-list :deep(.ant-menu-item) {
  cursor: default;
  width: 100%;
  margin: 0;
  height: 23px;
  line-height: 23px;
  padding: 0 10px 0 35px;
  border-radius: 0;
}
.tray-list :deep(.ant-menu-item:not(.ant-menu-item-disabled):hover) {
  background: #e6e6e6;
  color: #000;
}
.tray-list :deep(.ant-menu-item-disabled.info) {
  color: #000 !important;
  cursor: default !important;
}
.tray-list :deep(.ant-menu-item-divider) {
  margin: 0;
  height: 10px;
  border: 0;
  background: linear-gradient(#d8dbe2, #d8dbe2) center / 100% 1px no-repeat;
}
.tray-list img {
  position: absolute;
  width: 16px;
  height: 16px;
  left: 7px;
  top: 3.5px;
}
</style>
