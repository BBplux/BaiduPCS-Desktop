<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { bytes } from "../utils/format";

const props = defineProps<{ used: number; total: number }>();
const percent = computed(() => (Math.max(0, props.used) / props.total) * 100);
const level = computed(() =>
  percent.value > 90 ? "over" : percent.value >= 70 ? "warn" : "normal",
);
const width = computed(() => `${Math.min(100, percent.value)}%`);
const format = (value: number) =>
  bytes(value)
    .replace(" ", "")
    .replace(/([KMGT])B$/, "$1");
const visible = ref(false);
let timer: ReturnType<typeof setTimeout> | undefined;
function show() {
  clearTimeout(timer);
  visible.value = true;
}
function hide() {
  clearTimeout(timer);
  visible.value = false;
}
function leave() {
  timer = setTimeout(hide, 300);
}
onBeforeUnmount(() => clearTimeout(timer));
</script>
<template>
  <div
    class="header-capacity"
    :class="level"
    tabindex="0"
    @mouseenter="show"
    @mouseleave="leave"
    @focus="show"
    @keydown.esc="hide"
    @blur="hide"
  >
    <span>{{ format(used) }} / {{ format(total) }}</span>
    <div class="track"><div :style="{ width }" /></div>
    <div
      v-if="visible"
      class="capacity-card"
      role="tooltip"
      @mouseenter="show"
      @mouseleave="hide"
    >
      <div class="track"><div :style="{ width }" /></div>
      <div class="summary">
        <span>{{ format(used) }}/{{ format(total) }}</span
        ><span>{{ Math.floor(percent) }}%</span>
      </div>
    </div>
  </div>
</template>
<style scoped>
.header-capacity {
  --fill: #258aff;
  --track: #c8e2ff;
  position: relative;
  flex: 0 0 auto;
  min-width: 155px;
  padding: 6px 12px 6px 11px;
  border-radius: 8px;
  background: #fff6e8;
  color: #030b1a;
  font:
    500 10px/12px "Baidu Number Plus",
    "Microsoft YaHei UI",
    sans-serif;
  white-space: nowrap;
}
.warn {
  --fill: #f73;
  --track: #fdc;
}
.over {
  --fill: #ff5462;
  --track: #ffd4d8;
}
.track {
  margin-top: 2.5px;
  height: 1.5px;
  background: var(--track);
  border-radius: 11px;
  overflow: hidden;
}
.track > div {
  height: 100%;
  background: var(--fill);
  border-radius: inherit;
}
.capacity-card {
  position: absolute;
  z-index: 100;
  top: calc(100% + 4px);
  right: 0;
  width: 198px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 16px 2px rgb(73 83 102 / 16%);
  padding: 16px 16px 14px;
}
.capacity-card .track {
  margin: 0 0 4px;
  height: 3px;
  background: #f1f3f8;
}
.summary {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  line-height: 16px;
}
</style>
