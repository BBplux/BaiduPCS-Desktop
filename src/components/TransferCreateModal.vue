<script setup lang="ts">
import { ref, watch } from "vue";
import { message } from "ant-design-vue";
import { bytes, call } from "../api";
import { parseShareText } from "../share-link";
import type { SharedFileItem } from "../types";
import FileIcon from "./FileIcon.vue";

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{
  "update:open": [value: boolean];
  created: [];
}>();

const shareUrl = ref("");
const sharePwd = ref("");
const savePath = ref("/");
const previewing = ref(false);
const transferring = ref(false);
const previewFiles = ref<SharedFileItem[]>([]);
const selectedFsIds = ref<number[]>([]);

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return;
    shareUrl.value = "";
    sharePwd.value = "";
    savePath.value = "/";
    previewFiles.value = [];
    selectedFsIds.value = [];
  },
);

function handleUrlInput(value: string) {
  const parsed = parseShareText(value);
  shareUrl.value = parsed.url;
  if (parsed.pwd && !sharePwd.value.trim()) {
    sharePwd.value = parsed.pwd;
  }
}

async function previewShare() {
  if (!shareUrl.value.trim()) {
    message.warning("请输入分享链接");
    return;
  }
  previewing.value = true;
  try {
    const data = await call("transfers:preview", {
      share_url: shareUrl.value.trim(),
      password: sharePwd.value.trim() || undefined,
    });
    previewFiles.value = Array.isArray(data?.files) ? data.files : [];
    selectedFsIds.value = previewFiles.value.map((f) => f.fs_id);
    if (!previewFiles.value.length) message.info("该分享链接下没有可预览文件");
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    previewing.value = false;
  }
}

function togglePreviewFile(id: number) {
  selectedFsIds.value = selectedFsIds.value.includes(id)
    ? selectedFsIds.value.filter((x) => x !== id)
    : [...selectedFsIds.value, id];
}

async function startTransfer() {
  if (!shareUrl.value.trim()) {
    message.warning("请输入分享链接");
    return;
  }
  if (previewFiles.value.length && !selectedFsIds.value.length) {
    message.warning("请至少选择一个要转存的文件");
    return;
  }
  transferring.value = true;
  try {
    const res = await call("transfers:create", {
      share_url: shareUrl.value.trim(),
      password: sharePwd.value.trim() || undefined,
      save_path: savePath.value.trim() || "/",
      selected_fs_ids: previewFiles.value.length
        ? selectedFsIds.value
        : undefined,
    });
    if (res.need_password) {
      message.warning("该分享需要提取码，请填写后重试");
      return;
    }
    message.success("已创建转存任务");
    emit("update:open", false);
    emit("created");
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    transferring.value = false;
  }
}
</script>
<template>
  <a-config-provider :auto-insert-space-in-button="false">
    <a-modal
      :open="open"
      class="feature-dialog-modal"
      :width="500"
      centered
      :footer="null"
      :mask-closable="false"
      :keyboard="!transferring"
      :closable="!transferring"
      @cancel="!transferring && emit('update:open', false)"
    >
      <template #title>
        <span class="feature-dialog-title">新建链接转存</span>
      </template>
      <template #closeIcon>
        <span class="official-font">&#xe60a;</span>
      </template>
      <div class="feature-modal-form">
        <label>
          分享链接
          <a-input
            :value="shareUrl"
            placeholder="粘贴百度网盘分享链接（支持整段含提取码文案）"
            @update:value="handleUrlInput"
          />
        </label>
        <div class="feature-modal-row">
          <label style="flex: 0 0 148px">
            提取码（可选）
            <a-input
              v-model:value="sharePwd"
              :maxlength="8"
              placeholder="4位提取码"
            />
          </label>
          <label style="flex: 1">
            保存到网盘路径
            <a-input v-model:value="savePath" placeholder="/" />
          </label>
        </div>
        <div v-if="previewFiles.length" class="preview-share-box">
          <div class="preview-share-header">
            <span>
              已解析 {{ previewFiles.length }} 项（已选
              {{ selectedFsIds.length }} 项）
            </span>
            <button
              type="button"
              class="preview-clear-btn"
              @click="previewFiles = []"
            >
              收起
            </button>
          </div>
          <div class="preview-share-list">
            <label
              v-for="f in previewFiles"
              :key="f.fs_id"
              class="preview-share-item"
            >
              <a-checkbox
                :checked="selectedFsIds.includes(f.fs_id)"
                @change="togglePreviewFile(f.fs_id)"
              />
              <FileIcon
                :name="f.name || ''"
                :folder="!!f.is_dir"
                :size="22"
              />
              <span class="preview-share-name" :title="f.name">{{
                f.name
              }}</span>
              <span class="muted">{{
                f.is_dir ? "文件夹" : bytes(f.size)
              }}</span>
            </label>
          </div>
        </div>
      </div>
      <div class="file-delete-actions feature-dialog-footer">
        <a-button
          class="file-delete-cancel"
          :loading="previewing"
          :disabled="transferring"
          @click="previewShare"
        >
          解析文件
        </a-button>
        <div class="toolbar-space" />
        <a-button
          class="file-delete-cancel"
          :disabled="transferring"
          @click="emit('update:open', false)"
        >
          取消
        </a-button>
        <a-button
          class="file-delete-confirm"
          type="primary"
          :loading="transferring"
          @click="startTransfer"
        >
          立即转存
        </a-button>
      </div>
    </a-modal>
  </a-config-provider>
</template>
