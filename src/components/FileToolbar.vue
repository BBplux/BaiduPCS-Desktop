<script setup lang="ts">
import { bytes } from "../utils/format";
import sortCheck from "../assets/official/controls/sort-check.svg";
import FileActionTip from "./FileActionTip.vue";
import Icon from "./Icon.vue";

defineProps<{
  loggedIn: boolean;
  loading: boolean;
  appliedSearch: string;
  selectedCount: number;
  selectedFileSize?: number;
  sort: string;
  desc: boolean;
  grid: boolean;
}>();

const emit = defineEmits<{
  upload: [folder: boolean];
  mkdir: [];
  share: [];
  download: [];
  batchShare: [];
  delete: [];
  more: [event: MouseEvent];
  selectSort: [key: string, desc?: boolean];
  "update:grid": [value: boolean];
  refresh: [];
}>();

function downloadSize(size: number) {
  return bytes(size).replace(" ", "").replace(/([KMGT])B$/, "$1");
}

const sortFields = [
  { key: "name", label: "按文件名" },
  { key: "size", label: "按文件大小" },
  { key: "time", label: "按修改时间" },
];
const sortDirections = [
  { key: "asc", label: "正序" },
  { key: "desc", label: "倒序" },
];
</script>
<template>
  <div class="file-toolbar">
    <a-dropdown :trigger="['click']" :disabled="!loggedIn">
      <a-button type="primary" :disabled="!loggedIn"><Icon name="upload" :size="16" />上传</a-button>
      <template #overlay>
        <a-menu>
          <a-menu-item key="file" @click="emit('upload', false)">上传文件</a-menu-item>
          <a-menu-item key="folder" @click="emit('upload', true)">上传文件夹</a-menu-item>
        </a-menu>
      </template>
    </a-dropdown>
    <a-button :disabled="!loggedIn || !!appliedSearch" @click="emit('mkdir')"
      ><Icon name="folder-plus" :size="16" />新建文件夹</a-button
    >
    <div class="file-action-space">
      <div
        v-if="selectedCount"
        class="selection-actions file-selection-actions"
        :class="{ multiple: selectedCount > 1 }"
        aria-label="选中文件操作"
      >
        <FileActionTip text="分享"><button type="button" aria-label="分享" @click="emit('share')">
          <Icon name="toolbar-share" :size="16" /><span class="action-label">分享</span>
        </button></FileActionTip>
        <FileActionTip v-if="selectedCount > 1" text="批量分享"><button type="button" aria-label="批量分享" @click="emit('batchShare')">
          <Icon name="batch-share" :size="16" /><span class="action-label">批量分享</span>
        </button></FileActionTip>
        <FileActionTip text="下载"><button aria-label="下载" @click="emit('download')">
          <Icon name="download" :size="17" /><span class="action-label">下载<span v-if="selectedFileSize !== undefined" class="download-size">({{ downloadSize(selectedFileSize) }})</span></span>
        </button></FileActionTip>
        <FileActionTip text="删除"><button aria-label="删除" @click="emit('delete')">
          <Icon name="trash" :size="17" /><span class="action-label">删除</span>
        </button></FileActionTip>
        <FileActionTip text="更多"><button type="button" aria-label="更多" aria-haspopup="menu" @click="emit('more', $event)">
          <Icon name="more" :size="18" />
        </button></FileActionTip>
      </div>
    </div>
    <a-dropdown
      :trigger="['hover', 'click']"
      :disabled="!loggedIn || !!appliedSearch"
      overlay-class-name="file-sort-dropdown"
    >
      <button
        class="view-control"
        aria-label="排序"
        :disabled="!loggedIn || !!appliedSearch"
      >
        <FileActionTip text="排序"><span class="sort-tip-target"><Icon name="sort" :size="16" /></span></FileActionTip>
      </button>
      <template #overlay>
        <a-menu :selected-keys="[sort, desc ? 'desc' : 'asc']">
          <a-menu-item
            v-for="item in sortFields"
            :key="item.key"
            @click="emit('selectSort', item.key)"
          >
            <span class="sort-option"
              >{{ item.label
              }}<img v-if="sort === item.key" :src="sortCheck" alt=""
            /></span>
          </a-menu-item>
          <a-menu-divider />
          <a-menu-item
            v-for="item in sortDirections"
            :key="item.key"
            @click="emit('selectSort', sort, item.key === 'desc')"
          >
            <span class="sort-option"
              >{{ item.label
              }}<img
                v-if="desc === (item.key === 'desc')"
                :src="sortCheck"
                alt=""
            /></span>
          </a-menu-item> </a-menu
      ></template>
    </a-dropdown>
    <div class="view-switch" aria-label="文件视图">
      <FileActionTip text="列表"><button
        aria-label="列表视图"
        :aria-pressed="!grid"
        :class="{ active: !grid }"
        @click="emit('update:grid', false)"
      >
        <Icon name="list" :size="16" />
      </button></FileActionTip>
      <FileActionTip text="图标"><button
        aria-label="网格视图"
        :aria-pressed="grid"
        :class="{ active: grid }"
        @click="emit('update:grid', true)"
      >
        <Icon name="grid" :size="16" />
      </button></FileActionTip>
    </div>
    <FileActionTip text="刷新"><button
      class="file-list-refresh"
      aria-label="刷新文件列表"
      :disabled="!loggedIn || loading"
      @click="emit('refresh')"
    /></FileActionTip>
  </div>
</template>
