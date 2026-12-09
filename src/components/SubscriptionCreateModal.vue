<script setup lang="ts">
import { ref, watch } from "vue";
import { message } from "ant-design-vue";
import { call } from "../api";
import { parseShareText } from "../share-link";

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{
  "update:open": [value: boolean];
  created: [];
}>();

const intervalOptions = [
  { value: 900, label: "15分钟" },
  { value: 3600, label: "1小时" },
  { value: 21600, label: "6小时" },
  { value: 86400, label: "每天" },
];

const saving = ref(false);
const form = ref({
  name: "",
  share_url: "",
  password: "",
  remote_path: "/",
  interval_secs: 3600,
});

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return;
    form.value = {
      name: "",
      share_url: "",
      password: "",
      remote_path: "/",
      interval_secs: 3600,
    };
  },
);

function handleUrlInput(value: string) {
  const parsed = parseShareText(value);
  form.value.share_url = parsed.url;
  if (parsed.pwd && !form.value.password.trim()) {
    form.value.password = parsed.pwd;
  }
}

async function submit() {
  if (!form.value.name.trim()) {
    message.warning("请输入订阅名称");
    return;
  }
  if (!form.value.share_url.trim()) {
    message.warning("请输入分享链接");
    return;
  }
  saving.value = true;
  try {
    await call("subscriptions:create", {
      name: form.value.name.trim(),
      share_url: form.value.share_url.trim(),
      password: form.value.password.trim() || undefined,
      remote_path: form.value.remote_path.trim() || "/",
      interval_secs: form.value.interval_secs,
    });
    message.success("已创建分享订阅");
    emit("update:open", false);
    emit("created");
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    saving.value = false;
  }
}
</script>
<template>
  <a-config-provider :auto-insert-space-in-button="false">
    <a-modal
      :open="open"
      class="feature-dialog-modal"
      :width="460"
      centered
      :footer="null"
      :mask-closable="false"
      :keyboard="!saving"
      :closable="!saving"
      @cancel="!saving && emit('update:open', false)"
    >
      <template #title>
        <span class="feature-dialog-title">新建分享订阅</span>
      </template>
      <template #closeIcon>
        <span class="official-font">&#xe60a;</span>
      </template>
      <div class="feature-modal-form">
        <label>
          订阅名称
          <a-input
            v-model:value="form.name"
            placeholder="例如：资料库同步"
          />
        </label>
        <label>
          分享链接
          <a-input
            :value="form.share_url"
            placeholder="粘贴百度网盘分享链接（支持整段含提取码文案）"
            @update:value="handleUrlInput"
          />
        </label>
        <div class="feature-modal-row">
          <label style="flex: 0 0 148px">
            提取码（可选）
            <a-input
              v-model:value="form.password"
              :maxlength="8"
              placeholder="4位提取码"
            />
          </label>
          <label style="flex: 1">
            网盘保存路径
            <a-input v-model:value="form.remote_path" placeholder="/" />
          </label>
        </div>
        <label>
          同步周期
          <div class="expire-pill-group" role="radiogroup" aria-label="同步周期">
            <button
              v-for="opt in intervalOptions"
              :key="opt.value"
              type="button"
              role="radio"
              :aria-checked="form.interval_secs === opt.value"
              :class="{ active: form.interval_secs === opt.value }"
              @click="form.interval_secs = opt.value"
            >
              {{ opt.label }}
            </button>
          </div>
        </label>
      </div>
      <div class="file-delete-actions">
        <a-button
          class="file-delete-cancel"
          :disabled="saving"
          @click="emit('update:open', false)"
        >
          取消
        </a-button>
        <a-button
          class="file-delete-confirm"
          type="primary"
          :loading="saving"
          @click="submit"
        >
          创建订阅
        </a-button>
      </div>
    </a-modal>
  </a-config-provider>
</template>
