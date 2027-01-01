<script setup lang="ts">
withDefaults(
  defineProps<{
    text: string;
    completedTransfer?: boolean;
    delay?: number;
    placement?: "top" | "bottom";
  }>(),
  {
    placement: "top",
    delay: 0.5,
  },
);
</script>
<template>
  <a-tooltip
    :title="text"
    :placement="placement"
    :mouse-enter-delay="delay"
    :mouse-leave-delay="0"
    :trigger="['hover', 'focus']"
    transition-name=""
    :overlay-class-name="
      completedTransfer
        ? 'file-action-tip completed-transfer-tip'
        : 'file-action-tip'
    "
    :arrow="!completedTransfer"
    :align="completedTransfer ? { offset: [0, -8] } : undefined"
    ><slot
  /></a-tooltip>
</template>
<style>
.file-action-tip.ant-tooltip {
  --antd-arrow-background-color: rgba(0, 0, 0, 0.85);
}
.file-action-tip .ant-tooltip-inner {
  min-width: 0;
  min-height: 26px;
  padding: 5px 10px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.85);
  color: white;
  font-size: 12px;
  font-weight: 500;
  line-height: 16px;
  box-shadow: none;
}
.completed-transfer-tip .ant-tooltip-inner {
  font-family: "PingFang SC", sans-serif;
  letter-spacing: 0;
  white-space: nowrap;
}
.completed-transfer-tip .ant-tooltip-inner::after {
  content: "";
  position: absolute;
  left: 50%;
  top: 100%;
  transform: translateX(-50%);
  border: 4px solid transparent;
  border-top-color: rgba(0, 0, 0, 0.85);
  border-bottom: 0;
}
</style>
