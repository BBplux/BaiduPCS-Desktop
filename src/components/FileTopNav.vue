<script setup lang="ts">
import { computed, ref } from "vue";

export type FileNavKey =
  | "all"
  | "cat:4"
  | "cat:3"
  | "cat:1"
  | "cat:2"
  | "cat:5"
  | "cat:6"
  | "hidden"
  | "shares"
  | "transfer-sync"
  | "recycle";

interface NavOption {
  key: Exclude<FileNavKey, "all">;
  label: string;
  group: "category" | "feature";
}

const NAV_OPTIONS: readonly NavOption[] = [
  { key: "cat:4", label: "文档", group: "category" },
  { key: "cat:3", label: "图片", group: "category" },
  { key: "cat:1", label: "视频", group: "category" },
  { key: "cat:2", label: "音频", group: "category" },
  { key: "cat:5", label: "压缩包", group: "category" },
  { key: "cat:6", label: "其它", group: "category" },
  { key: "hidden", label: "隐藏空间", group: "feature" },
  { key: "shares", label: "我的分享", group: "feature" },
  { key: "transfer-sync", label: "转存和订阅", group: "feature" },
  { key: "recycle", label: "回收站", group: "feature" },
];

const categoryOptions = NAV_OPTIONS.filter((o) => o.group === "category");
const featureOptions = NAV_OPTIONS.filter((o) => o.group === "feature");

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
    <template v-for="(tab, index) in shownTabs" :key="tab.key">
      <span
        v-if="tab.group === 'feature' && shownTabs[index - 1]?.group !== 'feature'"
        class="file-nav-divider" aria-hidden="true"
      />
      <button
        :class="{ active: activeTab === tab.key }"
        :data-nav-tab="tab.key"
        @click="emit('select', tab.key)"
      >
        {{ tab.label }}
      </button>
    </template>
    <a-dropdown
      v-model:open="configOpen"
      :trigger="['click']"
      placement="bottomLeft"
      overlay-class-name="file-nav-config-dropdown"
    >
      <button
        class="file-filter"
        :aria-expanded="configOpen"
        title="自定义导航栏"
        aria-label="自定义导航栏"
      >
        <span class="file-nav-config-icon" aria-hidden="true" />
      </button>
      <template #overlay>
        <div class="file-nav-config-panel" @click.stop>
          <div class="file-nav-config-group">
            <label
              v-for="item in categoryOptions"
              :key="item.key"
              class="file-nav-config-item"
            >
              <a-checkbox
                :checked="visibleTabs.includes(item.key)"
                @change="emit('toggleTab', item.key)"
              >
                {{ item.label }}
              </a-checkbox>
            </label>
          </div>
          <div class="file-nav-config-divider" />
          <div class="file-nav-config-group">
            <label
              v-for="item in featureOptions"
              :key="item.key"
              class="file-nav-config-item"
            >
              <a-checkbox
                :checked="visibleTabs.includes(item.key)"
                @change="emit('toggleTab', item.key)"
              >
                {{ item.label }}
              </a-checkbox>
            </label>
          </div>
        </div>
      </template>
    </a-dropdown>
  </nav>
</template>
