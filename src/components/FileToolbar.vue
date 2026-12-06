<script setup lang="ts">
import sortCheck from "../assets/official/controls/sort-check.svg";
import Icon from "./Icon.vue";

defineProps<{
  loggedIn: boolean;
  loading: boolean;
  appliedSearch: string;
  selectedCount: number;
  singleFileSelected: boolean;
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
  move: [];
  delete: [];
  more: [event: MouseEvent];
  selectSort: [key: string, desc?: boolean];
  "update:grid": [value: boolean];
  refresh: [];
}>();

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
    <div class="toolbar-space" />
    <div
      v-if="selectedCount"
      class="selection-actions file-selection-actions"
      aria-label="选中文件操作"
    >
      <button type="button" title="分享" aria-label="分享" @click="emit('share')">
        <Icon name="file-row-share" :size="16" /><span v-if="singleFileSelected">分享</span>
      </button>
      <button v-if="selectedCount > 1" type="button" title="批量分享" aria-label="批量分享" @click="emit('batchShare')">
        <Icon name="batch-share" :size="16" />
      </button>
      <button title="下载" @click="emit('download')">
        <Icon name="download" :size="17" />
      </button>
      <button title="移动到" @click="emit('move')">
        <Icon name="move" :size="17" />
      </button>
      <button title="删除" @click="emit('delete')">
        <Icon name="trash" :size="17" />
      </button>
      <button type="button" title="更多" aria-haspopup="menu" @click="emit('more', $event)">
        <Icon name="more" :size="18" />
      </button>
    </div>
    <a-dropdown
      :trigger="['hover', 'click']"
      :disabled="!loggedIn || !!appliedSearch"
      overlay-class-name="file-sort-dropdown"
    >
      <button
        class="view-control"
        title="排序"
        :disabled="!loggedIn || !!appliedSearch"
      >
        <Icon name="sort" :size="16" />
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
      <button
        title="列表视图"
        :aria-pressed="!grid"
        :class="{ active: !grid }"
        @click="emit('update:grid', false)"
      >
        <Icon name="list" :size="16" />
      </button>
      <button
        title="网格视图"
        :aria-pressed="grid"
        :class="{ active: grid }"
        @click="emit('update:grid', true)"
      >
        <Icon name="grid" :size="16" />
      </button>
    </div>
    <button
      class="view-control"
      title="刷新文件列表"
      :disabled="!loggedIn || loading"
      @click="emit('refresh')"
    >
      <Icon name="refresh" :size="18" />
    </button>
  </div>
</template>
