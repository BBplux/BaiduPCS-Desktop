<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { message } from "ant-design-vue";
import eyeHidden from "../assets/official/controls/share-eye-hidden.svg";
import eyeVisible from "../assets/official/controls/share-eye-visible.svg";
import loadingRing from "../assets/official/controls/content-loading.gif";
import checkedIcon from "../assets/official/controls/sort-check.svg";
import { shareClipboardText } from "../share-link";
import { call } from "../api";
import type { ShareRecord } from "../types";
import warningIcon from "../assets/official/controls/delete-warning.svg";
import rowCopyIcon from "../assets/official/controls/share-row-copy.svg";
import rowCancelIcon from "../assets/official/controls/share-row-cancel.svg";
import copyIcon from "../assets/official/controls/share-toolbar-copy.svg";
import cancelIcon from "../assets/official/controls/share-toolbar-cancel.svg";
import exportIcon from "../assets/official/controls/share-toolbar-export.svg";
import sortArrow from "../assets/official/controls/header-sort-active.svg";
import FileIcon from "./FileIcon.vue";
import EmptyIllustration from "./EmptyIllustration.vue";
import FileContextMenu from "./FileContextMenu.vue";

const props = defineProps<{
  loggedIn: boolean;
}>();

const records = ref<ShareRecord[]>([]);
const oldestFirst = ref(true);
const canSortTime = computed(() => records.value.some(item => item.share_time > 0));
const sortedRecords = computed(() => [...records.value].sort((a, b) => {
  if (!a.share_time || !b.share_time) return Number(!a.share_time) - Number(!b.share_time);
  return oldestFirst.value ? a.share_time - b.share_time : b.share_time - a.share_time;
}));
const selectedIds = ref<number[]>([]);
const loading = ref(false);
const error = ref("");
const page = ref(1);
const hasMore = ref(false);
const total = ref(0);
const pendingCopy = ref<{ link: string; pwd: string } | null>(null);
const activeExpiry = ref<number | null>(null);
const copyingId = ref<number | null>(null);
const batchBusy = ref(false);

const showPwdAll = ref(false);
const revealedPwdIds = ref<number[]>([]);
const pwdMap = ref<Record<number, string>>({});
const loadingPwdIds = ref<number[]>([]);

const expireIds = ref<number[]>([]);
const expireDays = ref(7);
const savingExpire = ref(false);

const cancelIds = ref<number[]>([]);
const cancelling = ref(false);

let menuGeneration = 0;
const context = ref<{ x: number; y: number; key: number } | null>(null);

const expireOptions = [
  { value: 1, label: "1天" },
  { value: 3, label: "3天" },
  { value: 7, label: "7天" },
  { value: 30, label: "30天" },
  { value: -1, label: "永久有效" },
];

function isExpired(item: ShareRecord) {
  if (item.expired_type === -1) return true;
  if (item.expired_type === 1) return false;
  const now = Math.floor(Date.now() / 1000);
  if (item.last_expire_time && item.last_expire_time > 0) {
    return item.last_expire_time < now;
  }
  if (item.expired_time > 1e9) {
    return item.expired_time < now;
  }
  return false;
}

function isPermanent(item: ShareRecord) {
  if (isExpired(item)) return false;
  if (item.expired_type === 1) return true;
  return (
    (!item.last_expire_time || item.last_expire_time === 0) &&
    item.expired_time === 0
  );
}

function expireTimestamp(item: ShareRecord) {
  if (isExpired(item) || isPermanent(item)) return 0;
  if (item.last_expire_time && item.last_expire_time > 0) {
    return item.last_expire_time;
  }
  if (item.expired_time > 1e9) {
    return item.expired_time;
  }
  if (item.expired_time > 0) {
    return Math.floor(Date.now() / 1000) + item.expired_time;
  }
  return 0;
}

function formatDateYMD(seconds: number) {
  if (!seconds) return "-";
  const d = new Date(seconds * 1000);
  if (Number.isNaN(d.getTime())) return "-";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function shareName(item: ShareRecord) {
  const parts = (item.typical_path || "").split("/").filter(Boolean);
  return parts.at(-1) || "未命名分享";
}

function validitySettingLabel(item: ShareRecord) {
  if (isExpired(item)) return "已失效";
  if (isPermanent(item)) return "永久有效";
  if (item.valid_days && item.valid_days > 0) return `${item.valid_days}天有效`;
  return "有限期";
}

function expireDateLabel(item: ShareRecord) {
  if (isPermanent(item)) return "-";
  if (isExpired(item)) return "已过期";
  const ts = expireTimestamp(item);
  return ts > 0 ? formatDateYMD(ts) : "-";
}

function isPwdVisible(id: number) {
  return showPwdAll.value || revealedPwdIds.value.includes(id);
}

const selectedRecords = computed(() =>
  records.value.filter((item) => selectedIds.value.includes(item.share_id)),
);

const allChecked = computed(
  () =>
    records.value.length > 0 &&
    records.value.every((item) => selectedIds.value.includes(item.share_id)),
);

function toggleRow(item: ShareRecord) {
  selectedIds.value = selectedIds.value.includes(item.share_id)
    ? selectedIds.value.filter((id) => id !== item.share_id)
    : [...selectedIds.value, item.share_id];
}

function toggleAll() {
  selectedIds.value = allChecked.value
    ? []
    : records.value.map((item) => item.share_id);
}

function closeContext() {
  context.value = null;
}

function showContext(event: MouseEvent, item: ShareRecord) {
  if (!selectedIds.value.includes(item.share_id)) {
    selectedIds.value = [item.share_id];
  }
  context.value = {
    x: event.clientX,
    y: event.clientY,
    key: ++menuGeneration,
  };
}

const contextMenuItems = computed(() => {
  const chosen = selectedRecords.value;
  if (!chosen.length) return [];
  const items: { label: string; action: () => unknown; divider?: boolean }[] =
    [];
  if (chosen.length === 1 && !isExpired(chosen[0]!)) {
    items.push({ label: "复制链接", action: () => copyLink(chosen[0]!) });
    items.push({ label: "复制提取码", action: () => copyPwdOnly(chosen[0]!) });
  } else if (chosen.length > 1) {
    items.push({
      label: "复制链接",
      action: () => copyBatchLinks(chosen),
    });
  }
  items.push({
    label: "修改有效期",
    action: () => openExpire(chosen),
  });
  items.push({
    label: "导出链接",
    action: () => exportLinks(chosen),
  });
  items.push({
    label: "取消分享",
    action: () => openCancel(chosen.map((item) => item.share_id)),
    divider: true,
  });
  return items;
});

async function ensurePwd(item: ShareRecord) {
  if (item.share_id in pwdMap.value) return pwdMap.value[item.share_id];
  if (loadingPwdIds.value.includes(item.share_id)) return "";
  loadingPwdIds.value = [...loadingPwdIds.value, item.share_id];
  try {
    const detail = await call("shares:detail", { id: item.share_id });
    const pwd = detail.pwd || "-";
    pwdMap.value = {
      ...pwdMap.value,
      [item.share_id]: pwd,
    };
    return pwd;
  } catch {
    return "";
  } finally {
    loadingPwdIds.value = loadingPwdIds.value.filter(
      (id) => id !== item.share_id,
    );
  }
}

async function toggleRowPwd(item: ShareRecord) {
  if (isPwdVisible(item.share_id)) {
    revealedPwdIds.value = revealedPwdIds.value.filter(
      (id) => id !== item.share_id,
    );
    if (showPwdAll.value) {
      showPwdAll.value = false;
    }
    return;
  }
  revealedPwdIds.value = [...revealedPwdIds.value, item.share_id];
  await ensurePwd(item);
}

async function copyPwdOnly(item: ShareRecord) {
  const pwd = await ensurePwd(item);
  if (!pwd || pwd === "-") {
    message.info("该分享未设置提取码");
    return;
  }
  try {
    await navigator.clipboard.writeText(pwd);
    message.success(`已复制提取码（${pwd}）`);
  } catch (e) {
    message.error((e as Error).message);
  }
}

async function toggleShowPwdAll() {
  showPwdAll.value = !showPwdAll.value;
  if (!showPwdAll.value) {
    revealedPwdIds.value = [];
    return;
  }
  for (const item of records.value.slice(0, 20)) {
    if (!(item.share_id in pwdMap.value)) {
      void ensurePwd(item);
    }
  }
}

let loadGeneration = 0;
async function load(reset = true) {
  const generation = ++loadGeneration;
  closeContext();
  if (!props.loggedIn) {
    loading.value = false;
    records.value = [];
    selectedIds.value = [];
    error.value = "";
    return;
  }
  loading.value = true;
  error.value = "";
  if (reset) {
    page.value = 1;
    selectedIds.value = [];
  }
  try {
    const data = await call("shares:list", { page: page.value });
    if (generation !== loadGeneration) return;
    const list = data.list;
    if (!Array.isArray(list) || list.some(item => !Number.isSafeInteger(item.share_id) || item.share_id <= 0)) {
      throw Error("分享记录标识无效，请重新打开客户端后重试");
    }
    const combined = reset ? list : [...records.value, ...list];
    records.value = [...new Map(combined.map(item => [item.share_id, item])).values()];
    hasMore.value = Boolean(data?.has_more);
    total.value = data?.total || records.value.length;
  } catch (e) {
    if (generation !== loadGeneration) return;
    if (reset) records.value = [];
    error.value = (e as Error).message;
  } finally {
    if (generation === loadGeneration) loading.value = false;
  }
}

async function resolveShareLine(item: ShareRecord) {
  const detail = await call("shares:detail", { id: item.share_id });
  if (detail.pwd) {
    pwdMap.value = { ...pwdMap.value, [item.share_id]: detail.pwd };
  }
  const link = detail.shorturl || item.shortlink;
  const text = detail.pwd ? `链接：${link} 提取码：${detail.pwd}` : link;
  return { link, pwd: detail.pwd || "", text };
}

async function copyLink(item: ShareRecord) {
  if (isExpired(item)) {
    message.warning("该分享已失效，无法复制有效链接");
    return;
  }
  copyingId.value = item.share_id;
  try {
    const { link, pwd } = await resolveShareLine(item);
    if (pwd) pendingCopy.value = { link, pwd };
    else await writeShareLink(link, "", false);
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    copyingId.value = null;
  }
}

async function writeShareLink(link: string, pwd: string, fill: boolean) {
  await navigator.clipboard.writeText(shareClipboardText(link, pwd, fill));
  message.success("已复制分享链接");
}

async function finishCopy(fill: boolean) {
  const copy = pendingCopy.value;
  if (!copy) return;
  pendingCopy.value = null;
  try { await writeShareLink(copy.link, copy.pwd, fill); }
  catch { message.error("无法写入剪贴板，请重试"); }
}

async function copyBatchLinks(items: ShareRecord[]) {
  const valid = items.filter((item) => !isExpired(item));
  if (!valid.length) {
    message.warning("所选分享均已失效");
    return;
  }
  if (valid.length === 1) {
    await copyLink(valid[0]!);
    return;
  }
  batchBusy.value = true;
  try {
    const lines: string[] = [];
    for (const item of valid) {
      const { text } = await resolveShareLine(item);
      lines.push(`${shareName(item)}\n${text}`);
    }
    await navigator.clipboard.writeText(lines.join("\n\n"));
    message.success(`已复制 ${lines.length} 条分享链接`);
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    batchBusy.value = false;
  }
}

async function exportLinks(items: ShareRecord[]) {
  if (!items.length || batchBusy.value) return;
  batchBusy.value = true;
  try {
    const lines: string[] = [];
    for (const item of items) {
      let text = item.shortlink;
      if (!isExpired(item)) {
        try {
          const resolved = await resolveShareLine(item);
          text = resolved.text;
        } catch {
          text = item.shortlink;
        }
      }
      lines.push(
        `${shareName(item)}\t${text}\t${validitySettingLabel(item)}\t${expireDateLabel(item)}`,
      );
    }
    const content = `文件名\t分享链接\t有效期\t到期时间\n${lines.join("\n")}\n`;
    const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `我的分享链接-${formatDateYMD(Math.floor(Date.now() / 1000))}.txt`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    message.success(`已导出 ${items.length} 条分享链接`);
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    batchBusy.value = false;
  }
}

function toggleExpiryMenu(id: number, open: boolean) {
  if (open) activeExpiry.value = id;
  else if (activeExpiry.value === id) activeExpiry.value = null;
}

function selectExpiry(item: ShareRecord, key: string | number) {
  activeExpiry.value = null;
  const days = Number(key);
  if (isExpired(item) || days !== (isPermanent(item) ? -1 : item.valid_days)) {
    void saveExpire([item.share_id], days);
  }
}

function openExpire(items: ShareRecord[]) {
  if (!items.length) return;
  expireIds.value = items.map((item) => item.share_id);
  const first = items[0]!;
  expireDays.value = isPermanent(first) ? -1 : 7;
}

async function saveExpire(ids = expireIds.value, days = expireDays.value) {
  if (!ids.length || savingExpire.value) return;
  savingExpire.value = true;
  try {
    const res = (await call("shares:expire", {
      share_ids: [...ids],
      days,
    })) as {
      failedCount?: number;
      results?: Array<{ success?: boolean; error?: string }>;
    };
    expireIds.value = [];
    if (res && Number(res.failedCount) > 0) {
      const firstErr = res.results?.find((r) => !r.success)?.error;
      message.warning(firstErr || `部分修改失败（${res.failedCount} 条）`);
    } else {
      message.success("已更新有效期");
    }
    await load();
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    savingExpire.value = false;
  }
}

function openCancel(ids: number[]) {
  if (!ids.length) return;
  cancelIds.value = ids;
}

const cancelMessage = computed(() => cancelIds.value.length > 1
  ? `取消分享后，所选 ${cancelIds.value.length} 条分享记录将被删除，好友将无法再访问这些分享链接。您确认要取消分享吗？`
  : "取消分享后，该条分享记录将被删除，好友将无法再访问此分享链接。您确认要取消分享吗？");

async function confirmCancel() {
  if (!cancelIds.value.length || cancelling.value) return;
  cancelling.value = true;
  try {
    await call("shares:cancel", { share_ids: [...cancelIds.value] });
    cancelIds.value = [];
    selectedIds.value = [];
    message.success("已取消分享");
    await load();
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    cancelling.value = false;
  }
}

watch(
  () => props.loggedIn,
  () => load(),
  { immediate: true },
);
</script>
<template>
  <div v-if="loading && page === 1" class="feature-pane share-loading" role="status" aria-label="正在加载分享记录">
    <img :src="loadingRing" width="32" height="32" alt="" />
  </div>
  <div v-else class="feature-pane share-page">
    <div class="share-top-bar">
      <span class="share-notice-text">
        链接分享(分享失败超过1年以上的链接记录将被自动清理)
      </span>
      <div class="toolbar-space" />
      <div
        v-if="selectedRecords.length"
        class="share-batch-bar"
        aria-label="选中分享操作"
      >
        <button
          v-if="selectedRecords.length === 1"
          :disabled="batchBusy || copyingId !== null"
          @click="copyBatchLinks(selectedRecords)"
        >
          <img :src="copyIcon" alt="" />
          <span>复制链接</span>
        </button>
        <button
          :disabled="batchBusy"
          @click="openCancel(selectedRecords.map((item) => item.share_id))"
        >
          <img :src="cancelIcon" alt="" />
          <span>取消分享</span>
        </button>
        <button :disabled="batchBusy" @click="exportLinks(selectedRecords)">
          <img :src="exportIcon" alt="" />
          <span>导出链接</span>
        </button>
        <button v-if="selectedRecords.length > 1" :disabled="batchBusy || copyingId !== null" @click="copyBatchLinks(selectedRecords)">
          <img :src="copyIcon" alt="" />
          <span>批量复制</span>
        </button>
      </div>
    </div>
    <div v-if="error" class="inline-error">
      {{ error }}
      <a-button type="link" @click="load()">重试</a-button>
    </div>
    <div class="file-list-viewport">
      <div class="file-spin">
        <div v-if="!records.length && !loading && !error" class="empty-state">
          <EmptyIllustration />
          <h3>暂无分享记录</h3>
          <p>在「全部」中选中文件并右键点击「分享」即可生成链接</p>
        </div>
        <table v-else-if="records.length" class="file-table share-table">
          <thead>
            <tr>
              <th class="check-cell">
                <a-checkbox
                  :checked="allChecked"
                  :indeterminate="selectedRecords.length > 0 && !allChecked"
                  @change="toggleAll"
                />
              </th>
              <th class="name-cell">
                <div class="file-header-content">
                  <template v-if="selectedRecords.length">
                    <span class="share-selected-heading">
                      已选中{{ selectedRecords.length }}个文件/文件夹
                    </span>
                  </template>
                  <template v-else>
                    <span>文件</span>
                    <span v-if="loggedIn" class="selection-count">
                      {{
                        hasMore
                          ? `已加载前${records.length}个`
                          : `已全部加载，共${records.length}个`
                      }}
                    </span>
                  </template>
                </div>
              </th>
              <th class="share-pwd-cell">
                <button
                  type="button"
                  class="share-pwd-toggle"
                  :title="showPwdAll ? '隐藏提取码' : '显示提取码'"
                  @click="toggleShowPwdAll"
                >
                  <span>提取码</span>
                  <img :src="showPwdAll ? eyeVisible : eyeHidden" class="pwd-eye-icon" alt="" />
                </button>
              </th>
              <th class="share-view-cell">浏览次数</th>
              <th class="share-validity-cell">有效期设置</th>
              <th class="share-expire-cell">到期时间</th>
              <th class="share-time-cell" :aria-sort="canSortTime ? (oldestFirst ? 'ascending' : 'descending') : 'none'">
                <button class="file-header-sort" type="button" :disabled="!canSortTime" @click="oldestFirst = !oldestFirst">
                  分享时间<img :src="sortArrow" alt="" :class="{ ascending: oldestFirst }" />
                </button>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in sortedRecords"
              :key="item.share_id"
              :class="{
                selected: selectedIds.includes(item.share_id),
                'is-expired': isExpired(item),
              }"
              @click="toggleRow(item)"
              @contextmenu.prevent="showContext($event, item)"
            >
              <td class="check-cell" @click.stop>
                <a-checkbox
                  :checked="selectedIds.includes(item.share_id)"
                  @change="toggleRow(item)"
                />
              </td>
              <td>
                <div class="file-name-content">
                  <div class="file-name" :title="item.typical_path">
                    <FileIcon
                      folder-color="blue"
                      :name="shareName(item)"
                      :folder="item.typical_category === -1"
                      :category="item.typical_category"
                      :size="36"
                    />
                    <span class="share-title-text">{{ shareName(item) }}</span>
                  </div>
                  <div class="file-hover-actions share-row-hover" @click.stop>
                    <a-tooltip
                      v-if="!isExpired(item)"
                      title="复制链接"
                      placement="top"
                    >
                      <button
                        type="button"
                        aria-label="复制链接"
                        :disabled="copyingId === item.share_id"
                        @click="copyLink(item)"
                      >
                        <img :src="rowCopyIcon" alt="" />
                      </button>
                    </a-tooltip>
                    <a-tooltip title="取消分享" placement="top">
                      <button
                        type="button"
                        aria-label="取消分享"
                        @click="openCancel([item.share_id])"
                      >
                        <img :src="rowCancelIcon" alt="" />
                      </button>
                    </a-tooltip>
                  </div>
                </div>
              </td>
              <td class="share-pwd-cell muted" @click.stop>
                <div class="share-pwd-cell-inner">
                  <span
                    class="share-pwd-value"
                    :title="
                      isPwdVisible(item.share_id) ? '点击复制提取码' : undefined
                    "
                    @click="
                      isPwdVisible(item.share_id)
                        ? copyPwdOnly(item)
                        : toggleRowPwd(item)
                    "
                  >
                    {{
                      isPwdVisible(item.share_id)
                        ? pwdMap[item.share_id] || "..."
                        : "****"
                    }}
                  </span>
                  <button
                    type="button"
                    class="share-row-eye"
                    :title="
                      isPwdVisible(item.share_id) ? '隐藏提取码' : '查看提取码'
                    "
                    @click="toggleRowPwd(item)"
                  >
                    <img :src="isPwdVisible(item.share_id) ? eyeVisible : eyeHidden" class="pwd-eye-icon" alt="" />
                  </button>
                </div>
              </td>
              <td class="share-view-cell muted">
                {{ item.view_count ?? 0 }}次
              </td>
              <td class="share-validity-cell muted" @click.stop>
                <a-dropdown :trigger="['click']" placement="bottomLeft" :open="activeExpiry === item.share_id" @open-change="toggleExpiryMenu(item.share_id, $event)">
                  <button type="button" class="share-validity-btn" :disabled="savingExpire" :aria-expanded="activeExpiry === item.share_id">
                    {{ validitySettingLabel(item) }}<span class="share-expiry-arrow" aria-hidden="true" />
                  </button>
                  <template #overlay>
                    <a-menu class="share-expiry-menu" @click="selectExpiry(item, $event.key)">
                      <a-menu-item v-for="opt in expireOptions" :key="opt.value">
                        {{ opt.value === -1 ? opt.label : `${opt.value}天有效` }}
                        <img v-if="!isExpired(item) && opt.value === (isPermanent(item) ? -1 : item.valid_days)" :src="checkedIcon" alt="当前选项" />
                      </a-menu-item>
                    </a-menu>
                  </template>
                </a-dropdown>
              </td>
              <td class="share-expire-cell muted">
                {{ expireDateLabel(item) }}
              </td>
              <td class="share-time-cell muted">{{ formatDateYMD(item.share_time) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-if="hasMore" class="load-more">
          <a-button
            :loading="loading"
            @click="
              page++;
              load(false);
            "
            >加载更多</a-button
          >
        </div>
      </div>
    </div>

    <FileContextMenu
      v-if="context"
      :key="context.key"
      :x="context.x"
      :y="context.y"
      :items="contextMenuItems"
      @close="closeContext"
    />

    <a-modal v-if="pendingCopy" :open="true" class="file-delete-modal share-copy-modal" :width="360" centered :footer="null" @cancel="pendingCopy = null">
      <template #title><div class="file-delete-title"><img :src="warningIcon" alt="" /><span>复制分享链接</span></div></template>
      <p class="file-delete-message">是否开启「自动填充提取码」，开启「自动填充提取码」后，访问者无需输入提取码，可直接查看分享文件</p>
      <div class="file-delete-actions"><button class="ant-btn file-delete-cancel" @click="finishCopy(false)">取消</button><button class="ant-btn ant-btn-primary file-delete-confirm" @click="finishCopy(true)">确定</button></div>
    </a-modal>
    <a-config-provider :auto-insert-space-in-button="false">
      <a-modal
        :open="expireIds.length > 0"
        class="feature-dialog-modal"
        :width="440"
        centered
        :footer="null"
        :mask-closable="false"
        :keyboard="!savingExpire"
        :closable="!savingExpire"
        @cancel="!savingExpire && (expireIds = [])"
      >
        <template #title>
          <span class="feature-dialog-title">修改有效期</span>
        </template>
        <template #closeIcon>
          <span class="official-font">&#xe60a;</span>
        </template>
        <p class="feature-dialog-desc">
          {{
            expireIds.length > 1
              ? `为所选 ${expireIds.length} 条分享设置新的有效期：`
              : "选择新的分享有效期："
          }}
        </p>
        <div
          class="expire-pill-group five-cols"
          role="radiogroup"
          aria-label="分享有效期"
        >
          <button
            v-for="opt in expireOptions"
            :key="opt.value"
            type="button"
            role="radio"
            :aria-checked="expireDays === opt.value"
            :class="{ active: expireDays === opt.value }"
            @click="expireDays = opt.value"
          >
            {{ opt.label }}
          </button>
        </div>
        <div class="file-delete-actions">
          <a-button
            class="file-delete-cancel"
            :disabled="savingExpire"
            @click="expireIds = []"
            >取消</a-button
          >
          <a-button
            class="file-delete-confirm"
            type="primary"
            :loading="savingExpire"
            @click="saveExpire()"
            >确定</a-button
          >
        </div>
      </a-modal>
    </a-config-provider>

    <a-config-provider :auto-insert-space-in-button="false">
      <a-modal
        :open="cancelIds.length > 0"
        class="file-delete-modal share-cancel-modal"
        :width="360"
        centered
        :footer="null"
        :mask-closable="false"
        :keyboard="!cancelling"
        :closable="!cancelling"
        @cancel="!cancelling && (cancelIds = [])"
      >
        <template #title>
          <div class="file-delete-title">
            <img :src="warningIcon" alt="" />
            <span>确认取消分享</span>
          </div>
        </template>
        <template #closeIcon>
          <span class="official-font">&#xe60a;</span>
        </template>
        <p class="file-delete-message">{{ cancelMessage }}</p>
        <div class="file-delete-actions">
          <a-button
            class="file-delete-cancel"
            :disabled="cancelling"
            @click="cancelIds = []"
            >取消</a-button
          >
          <a-button
            class="file-delete-confirm"
            type="primary"
            :loading="cancelling"
            @click="confirmCancel"
            >确定</a-button
          >
        </div>
      </a-modal>
    </a-config-provider>
  </div>
</template>

<style scoped>
.share-loading {
  align-items: center;
  justify-content: center;
  background: #fff;
}
</style>
