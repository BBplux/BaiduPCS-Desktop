<script setup lang="ts">
import FileActionTip from "./FileActionTip.vue";
import { computed, ref } from "vue";

export type FileNavKey =
  | "all"
  | "shares"
  | "transfer-sync"
  | "recycle";

interface NavOption {
  key: Exclude<FileNavKey, "all">;
  label: string;
}

const NAV_OPTIONS: readonly NavOption[] = [
  { key: "shares", label: "我的分享" },
  { key: "transfer-sync", label: "转存和订阅" },
  { key: "recycle", label: "回收站" },
];

const props = defineProps<{
  activeTab: FileNavKey;
  visibleTabs: Exclude<FileNavKey, "all">[];
}>();

const emit = defineEmits<{
  select: [key: FileNavKey];
  toggleTab: [key: Exclude<FileNavKey, "all">];
}>();

const configOpen = ref(false);

const shownTabs = computed(() =>
  NAV_OPTIONS.filter((item) => props.visibleTabs.includes(item.key)),
);
</script>
<template>
  <nav class="file-top-nav" aria-label="文件导航">
    <button
      :class="{ active: activeTab === 'all' }"
      data-nav-tab="all"
      @click="emit('select', 'all')"
    >
      全部
    </button>
    <span v-if="shownTabs.length" class="file-nav-divider" aria-hidden="true" />
    <button
      v-for="tab in shownTabs"
      :key="tab.key"
      :class="{ active: activeTab === tab.key }"
      :data-nav-tab="tab.key"
      @click="emit('select', tab.key)"
    >
      {{ tab.label }}
    </button>
    <a-dropdown
      v-model:open="configOpen"
      :trigger="['click']"
      placement="bottomLeft"
      overlay-class-name="file-nav-config-dropdown"
    >
      <button
        class="file-filter"
        :aria-expanded="configOpen"
        aria-label="自定义设置"
      >
        <FileActionTip :text="configOpen ? '' : '自定义设置'" :delay="0.3">
          <span class="file-nav-config-icon" aria-hidden="true" />
        </FileActionTip>
      </button>
      <template #overlay>
        <div class="file-nav-config-panel" @click.stop>
          <div class="file-nav-config-group">
            <label
              v-for="item in NAV_OPTIONS"
              :key="item.key"
              class="file-nav-config-item"
            >
              <input
                type="checkbox"
                :disabled="item.key === 'recycle'"
                :checked="visibleTabs.includes(item.key)"
                @change="emit('toggleTab', item.key)"
              />
              <span class="file-nav-check" aria-hidden="true" />
              <span>{{ item.label }}</span>
            </label>
          </div>
        </div>
      </template>
    </a-dropdown>
  </nav>
</template>
