<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { Window, Events } from "@wailsio/runtime";
import { call } from "../api";
const maximised = ref(false);
const off: Array<() => void> = [];
onMounted(() => {
  if (!(window as WindowWithWebView).chrome?.webview) return;
  const sync = () =>
    Window.IsMaximised()
      .then((value) => {
        maximised.value = value;
      })
      .catch(() => {});
  off.push(
    Events.On(Events.Types.Common.WindowMaximise, sync),
    Events.On(Events.Types.Common.WindowRestore, sync),
  );
  void sync();
});
type WindowWithWebView = typeof window & { chrome?: { webview?: unknown } };
onUnmounted(() => off.forEach((stop) => stop()));
</script>
<template>
  <div class="caption-actions" role="group" aria-label="窗口操作">
    <button aria-label="最小化" @click="call('window:minimize')">
      <svg viewBox="0 0 12 12" aria-hidden="true"><path d="M1 6.5h10" /></svg>
    </button>
    <button
      :aria-label="maximised ? '还原' : '最大化'"
      @click="call('window:maximize')"
    >
      <svg viewBox="0 0 12 12" aria-hidden="true">
        <path
          :d="
            maximised
              ? 'M3.5 3.5v-2h7v7h-2 M1.5 3.5h7v7h-7z'
              : 'M1.5 2.5h9v7h-9z'
          "
        />
      </svg>
    </button>
    <button
      class="window-close"
      aria-label="关闭"
      @click="call('window:close')"
    >
      <svg viewBox="0 0 12 12" aria-hidden="true">
        <path d="m2 2 8 8 M10 2l-8 8" />
      </svg>
    </button>
  </div>
</template>
