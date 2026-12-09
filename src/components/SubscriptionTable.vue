<script setup lang="ts">
import type { ShareSubscriptionItem } from "../types";
import { formatInterval } from "../utils/format";
import Icon from "./Icon.vue";
import FileIcon from "./FileIcon.vue";

defineProps<{
  items: ShareSubscriptionItem[];
  selectedIds: string[];
  allChecked: boolean;
  loggedIn: boolean;
}>();

const emit = defineEmits<{
  toggleAll: [];
  toggleRow: [item: ShareSubscriptionItem];
  trigger: [item: ShareSubscriptionItem];
  toggleEnable: [item: ShareSubscriptionItem];
  delete: [item: ShareSubscriptionItem];
  contextmenu: [event: MouseEvent, item: ShareSubscriptionItem];
}>();

function targetSummary(item: ShareSubscriptionItem) {
  return (
    item.targets
      ?.map((t) => t.remote_path || t.local_path)
      .filter(Boolean)
      .join("，") || "/"
  );
}
</script>
<template>
  <table class="file-table subscription-table">
    <thead>
      <tr>
        <th class="check-cell">
          <a-checkbox
            :checked="allChecked"
            :indeterminate="selectedIds.length > 0 && !allChecked"
            @change="emit('toggleAll')"
          />
        </th>
        <th class="name-cell">
          <div class="file-header-content">
            <span>订阅名称</span>
            <span v-if="selectedIds.length" class="selection-count">
              已选中{{ selectedIds.length }}条
            </span>
            <span v-else-if="loggedIn" class="selection-count">
              已全部加载，共{{ items.length }}条
            </span>
          </div>
        </th>
        <th class="feature-path-cell">保存位置</th>
        <th class="feature-interval-cell">同步周期</th>
        <th class="feature-status-right-cell">状态</th>
      </tr>
    </thead>
    <tbody>
      <tr
        v-for="item in items"
        :key="item.id"
        :class="{
          selected: selectedIds.includes(item.id),
          'is-expired': item.link_invalid,
        }"
        @click="emit('toggleRow', item)"
        @contextmenu.prevent="emit('contextmenu', $event, item)"
      >
        <td class="check-cell" @click.stop>
          <a-checkbox
            :checked="selectedIds.includes(item.id)"
            @change="emit('toggleRow', item)"
          />
        </td>
        <td>
          <div class="file-name-content">
            <div class="file-name" :title="item.share_url">
              <FileIcon :name="item.name" :folder="true" :size="36" />
              <span class="feature-title-stack">
                <span class="feature-title-main">{{ item.name }}</span>
                <span
                  v-if="item.link_invalid"
                  class="feature-title-sub error"
                >
                  {{ item.link_invalid_reason || "分享链接已失效" }}
                </span>
              </span>
            </div>
            <div class="feature-inline-actions" @click.stop>
              <button class="primary-inline" @click="emit('trigger', item)">
                立即同步
              </button>
              <button @click="emit('toggleEnable', item)">
                {{ item.enabled ? "停用" : "启用" }}
              </button>
              <button
                class="icon-inline-btn"
                title="删除订阅"
                @click="emit('delete', item)"
              >
                <Icon name="trash" :size="16" />
              </button>
            </div>
          </div>
        </td>
        <td class="feature-path-cell muted" :title="targetSummary(item)">
          <span class="feature-ellipsis">{{ targetSummary(item) }}</span>
        </td>
        <td class="feature-interval-cell muted">
          {{ formatInterval(item.poll_config?.interval_secs) }}
        </td>
        <td
          class="feature-status-right-cell"
          :class="item.link_invalid ? 'error-text' : 'muted'"
        >
          {{
            item.link_invalid
              ? "链接失效"
              : item.enabled
                ? "已启用"
                : "已停用"
          }}
        </td>
      </tr>
    </tbody>
  </table>
</template>
