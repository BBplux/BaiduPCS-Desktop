<script setup lang="ts">
defineProps<{
  mode: "rename" | "move" | null;
  value: string;
  saving: boolean;
}>();

const emit = defineEmits<{
  "update:value": [value: string];
  save: [];
  cancel: [];
}>();
</script>
<template>
  <a-modal
    :open="!!mode"
    :title="
      mode === 'rename' ? '重命名' : '移动到'
    "
    :confirm-loading="saving"
    ok-text="确定"
    cancel-text="取消"
    @ok="emit('save')"
    @cancel="emit('cancel')"
    ><p v-if="mode === 'move'" class="hint">
      输入目标网盘目录的完整路径，同名文件默认保留两份。
    </p>
    <a-input
      :value="value"
      :placeholder="mode === 'move' ? '/目标文件夹' : '输入名称'"
      @update:value="emit('update:value', $event)"
      @pressEnter="emit('save')"
  /></a-modal>
</template>
