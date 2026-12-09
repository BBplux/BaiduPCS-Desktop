<script setup lang="ts">
import warning from "../assets/official/controls/delete-warning.svg";

withDefaults(
  defineProps<{
    open: boolean;
    title: string;
    message: string;
    okText?: string;
    cancelText?: string;
    busy?: boolean;
    extraClass?: string;
    maskClosable?: boolean;
  }>(),
  {
    okText: "确定",
    cancelText: "取消",
    busy: false,
    extraClass: "",
    maskClosable: false,
  },
);

const emit = defineEmits<{
  confirm: [];
  cancel: [];
  dismiss: [];
}>();
</script>
<template>
  <a-config-provider :auto-insert-space-in-button="false">
    <a-modal
      :open="open"
      :class="['file-delete-modal', extraClass]"
      :width="360"
      centered
      :footer="null"
      :mask-closable="maskClosable"
      :keyboard="!busy"
      :closable="!busy"
      @cancel="!busy && emit('dismiss')"
    >
      <template #title>
        <div class="file-delete-title">
          <img :src="warning" alt="" />
          <span>{{ title }}</span>
        </div>
      </template>
      <template #closeIcon>
        <span class="official-font">&#xe60a;</span>
      </template>
      <p class="file-delete-message">{{ message }}</p>
      <div class="file-delete-actions">
        <a-button
          class="file-delete-cancel"
          :disabled="busy"
          @click="emit('cancel')"
        >
          {{ cancelText }}
        </a-button>
        <a-button
          class="file-delete-confirm"
          type="primary"
          :loading="busy"
          @click="emit('confirm')"
        >
          {{ okText }}
        </a-button>
      </div>
    </a-modal>
  </a-config-provider>
</template>
