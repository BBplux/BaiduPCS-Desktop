<script setup lang="ts">
import ConfirmDialog from "./ConfirmDialog.vue";

defineProps<{ open: boolean; busy: boolean }>();
const emit = defineEmits<{ confirm: []; cancel: [] }>();
</script>
<template>
  <ConfirmDialog
    :open="open"
    :busy="busy"
    title="确定删除文件？"
    message="删除后，可在回收站中找回删除的文件。"
    ok-text="删除"
    cancel-text="取消"
    @confirm="emit('confirm')"
    @cancel="emit('cancel')"
    @dismiss="emit('cancel')"
  />
</template>
