<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from "vue";
import { useRouter } from "vue-router";
import { message, Modal } from "ant-design-vue";
import {
  done,
  transferEntries,
  memberTasks,
  countTransferRoots,
  type TransferEntry,
} from "../utils/transferTasks";
import { useDisk } from "../store";
import { call } from "../api";
import { bytes } from "../utils/format";
import type { Task, TaskAction } from "../types";
import transferSettingsIcon from "../assets/official/controls/settings-transfer.svg";
import headerSortActive from "../assets/official/controls/header-sort-active.svg";
import Icon from "../components/Icon.vue";
import EmptyIllustration from "../components/EmptyIllustration.vue";
import TransferRow from "../components/TransferRow.vue";

const store = useDisk(),
  kind = ref<"download" | "upload">("download"),
  completed = ref(false),
  batchBusy = ref(false),
  busy = ref(new Set<string>());
const router = useRouter();
const kindTasks = computed(() =>
  store.tasks.filter((t) => t.kind === kind.value),
);
const inside = ref<Task["group"]>();
const activeRows = computed(() =>
  transferEntries(
    kindTasks.value,
    false,
    !completed.value ? inside.value?.id : undefined,
  ),
);
const historyRows = computed(() =>
  transferEntries(
    kindTasks.value,
    true,
    completed.value ? inside.value?.id : undefined,
  ),
);
const activeCount = computed(() => activeRows.value.length);
const completedCount = computed(() => historyRows.value.length);
watch([kind, completed], () => {
  inside.value = undefined;
});
const descending = ref(true);
const selected = ref(new Set<string>());
const tasks = computed(() => {
  const list = completed.value ? [...historyRows.value] : activeRows.value;
  return completed.value
    ? list.sort(
        (a, b) =>
          (descending.value ? -1 : 1) *
          ((a.completed_at || 0) - (b.completed_at || 0)),
      )
    : list;
});
watch([kind, completed, inside], () => selected.value.clear());

const listElement = ref<HTMLElement | null>(null),
  scrollTop = ref(0),
  viewportHeight = ref(640);
let resizeObserver: ResizeObserver | undefined;
watch(listElement, (element) => {
  resizeObserver?.disconnect();
  if (!element) return;
  resizeObserver = new ResizeObserver(() => {
    viewportHeight.value = element.clientHeight;
  });
  resizeObserver.observe(element);
});
onUnmounted(() => resizeObserver?.disconnect());

const virtual = computed(() => tasks.value.length > 120);
const visibleCount = computed(() => Math.ceil(viewportHeight.value / 60) + 10);
const startRow = computed(() =>
  virtual.value
    ? Math.min(
        Math.max(0, tasks.value.length - visibleCount.value),
        Math.max(0, Math.floor((scrollTop.value - 48) / 60) - 5),
      )
    : 0,
);
const visibleTasks = computed(() =>
  virtual.value
    ? tasks.value.slice(startRow.value, startRow.value + visibleCount.value)
    : tasks.value,
);
watch([kind, completed, descending, inside], () => {
  scrollTop.value = 0;
  if (listElement.value) listElement.value.scrollTop = 0;
});
watch(tasks, (list) => {
  const keys = new Set(list.map(key));
  selected.value = new Set([...selected.value].filter((k) => keys.has(k)));
});

const allSelected = computed(
  () =>
    tasks.value.length > 0 &&
    tasks.value.every((t) => selected.value.has(key(t))),
);
const key = (t: Task) => t.kind + ":" + t.id;
function selectTask(t: Task) {
  const k = key(t);
  if (selected.value.has(k)) selected.value.delete(k);
  else selected.value.add(k);
}
function selectAll() {
  selected.value = allSelected.value
    ? new Set()
    : new Set(tasks.value.map(key));
}

const runningInView = computed(() =>
  activeRows.value.some((t) => ["uploading", "downloading"].includes(t.status)),
);
const summary = computed(() => {
  const active = activeRows.value;
  const total = active.reduce((n, t) => n + t.total_size, 0);
  const current = active.reduce(
    (n, t) =>
      n + ((t.kind === "upload" ? t.uploaded_size : t.downloaded_size) || 0),
    0,
  );
  return total ? Math.min(100, Math.floor((100 * current) / total)) : 0;
});
const countFor = (kind: Task["kind"]) =>
  countTransferRoots(store.tasks.filter((t) => t.kind === kind && !done(t)));
const uploadDir = "/上传文件";
let unsubscribe: (() => void) | undefined;
onMounted(() => {
  unsubscribe = window.desktop.on(async (event) => {
    if (
      event.type !== "transfer-upload-drop" ||
      kind.value !== "upload" ||
      !store.user ||
      !event.paths.length
    )
      return;
    try {
      await call("upload:drop", { paths: event.paths, dir: uploadDir });
      await store.refreshTasks();
    } catch (e) {
      message.error((e as Error).message);
    }
  });
});
onUnmounted(() => unsubscribe?.());
const canResume = (t: Task) => ["paused", "failed"].includes(t.status);
const canPause = (t: Task) =>
  ["pending", "queued", "uploading", "downloading"].includes(t.status);
const actionScope = computed(() =>
  (selected.value.size
    ? tasks.value.filter((t) => selected.value.has(key(t)))
    : tasks.value
  ).flatMap(memberTasks),
);
const resumeAvailable = computed(() => actionScope.value.some(canResume));
const pauseAvailable = computed(() => actionScope.value.some(canPause));

async function upload(folder = false) {
  try {
    const added = await call("upload:choose", {
      dir: uploadDir,
      folder,
    });
    if (added?.length) {
      await store.refreshTasks();
      message.success("已加入上传列表");
    }
  } catch (error) {
    message.error((error as Error).message);
  }
}

async function openFile(t: TransferEntry) {
  try {
    await call(
      "tasks:open-file",
      t.members
        ? { id: t.members[0]!.id, kind: t.kind, group: true }
        : { id: t.id, kind: t.kind },
    );
  } catch (error) {
    message.error((error as Error).message);
  }
}

async function openDirectory(t: TransferEntry) {
  try {
    if (t.kind === "upload" && done(t)) {
      store.navigateDirectory(
        t.remote_path.slice(0, t.remote_path.lastIndexOf("/")) || "/",
      );
      await router.push("/files");
      return;
    }
    await call(
      "tasks:open-directory",
      t.members
        ? { id: t.members[0]!.id, kind: t.kind, group: true }
        : { id: t.id, kind: t.kind },
    );
  } catch (error) {
    message.error((error as Error).message);
  }
}

async function action(t: TransferEntry, actionName: TaskAction) {
  if (busy.value.has(key(t))) return;
  busy.value.add(key(t));
  try {
    if (t.members) {
      const targets = t.members.filter(
        actionName === "pause" ? canPause : canResume,
      );
      if (!targets.length) return;
      const res = await call("tasks:batch", {
        kind: t.kind,
        ids: targets.map((t) => t.id),
        action: actionName,
      });
      if (res.failed) message.error(`${res.failed} 个任务处理失败，请重试`);
    } else
      await call("tasks:action", {
        id: t.id,
        kind: t.kind,
        action: actionName,
      });
    await store.refreshTasks();
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    busy.value.delete(key(t));
  }
}

async function batch(actionName: "pause" | "resume") {
  if (batchBusy.value) return;
  const targets = actionScope.value.filter(
    actionName === "pause" ? canPause : canResume,
  );
  if (!targets.length) return;
  batchBusy.value = true;
  try {
    const result = await call("tasks:batch", {
      kind: kind.value,
      ids: targets.map((t) => t.id),
      action: actionName,
    });
    await store.refreshTasks();
    if (result.failed) message.error(`${result.failed} 个任务处理失败，请重试`);
  } catch (error) {
    message.error((error as Error).message);
  } finally {
    batchBusy.value = false;
  }
}

function removeAll(task?: TransferEntry) {
  if (batchBusy.value || busy.value.size) return;
  const targets = task ? memberTasks(task) : [...actionScope.value];
  if (!targets.length) return;
  const history = done(targets[0]!);
  const targeted = !!task || selected.value.size > 0;
  const label = kind.value === "upload" ? "上传" : "下载";
  async function remove() {
    batchBusy.value = true;
    try {
      const result = await call("tasks:batch", {
        kind: targets[0]!.kind,
        ids: targets.map((t) => t.id),
        action: "delete",
      });
      await store.refreshTasks();
      if (result.failed)
        message.error(`${result.failed} 个任务处理失败，请重试`);
    } catch (e) {
      message.error((e as Error).message);
    } finally {
      batchBusy.value = false;
    }
  }
  if (history && targeted) {
    void remove();
    return;
  }
  batchBusy.value = true;
  Modal.confirm({
    title: history
      ? "确定要清空全部传输记录吗？"
      : `确定删除${targeted ? "选中的" : "全部"}${label}任务吗？`,
    content: history
      ? "仅清除当前列表的传输记录。"
      : `将停止并移除 ${targets.length} 个${label}任务。`,
    okText: "确定",
    cancelText: "取消",
    onOk: remove,
    onCancel: () => {
      batchBusy.value = false;
    },
  });
}
</script>
<template>
  <div class="transfer-layout">
    <nav class="transfer-sidebar" aria-label="传输类型">
      <button
        :class="{ active: kind === 'upload' }"
        data-kind="upload"
        @click="kind = 'upload'"
      >
        上传
        <span v-if="countFor('upload')" class="transfer-badge">{{
          countFor("upload")
        }}</span>
      </button>
      <button
        :class="{ active: kind === 'download' }"
        data-kind="download"
        @click="kind = 'download'"
      >
        下载
        <span v-if="countFor('download')" class="transfer-badge">{{
          countFor("download")
        }}</span>
      </button>
    </nav>
    <section
      id="transfer-pane"
      class="transfer-page"
      :data-file-drop-target="kind === 'upload' && store.user ? '' : undefined"
    >
      <h1 class="visually-hidden">传输列表</h1>
      <div class="transfer-heading">
        <div class="transfer-tabs" role="tablist" aria-label="传输状态">
          <button
            role="tab"
            :aria-selected="!completed"
            :class="{ active: !completed }"
            data-status="active"
            @click="completed = false"
          >
            {{ kind === "upload" ? "上传中" : "下载中" }}({{ activeCount }})
          </button>
          <button
            role="tab"
            :aria-selected="completed"
            :class="{ active: completed }"
            data-status="completed"
            @click="completed = true"
          >
            已完成({{ completedCount }})
          </button>
        </div>
        <div class="transfer-summary" v-if="!completed && activeCount">
          <span>当前进度：{{ summary }}%</span><i aria-hidden="true" /><span>{{
            store.speeds[kind]
              ? bytes(store.speeds[kind], 2).replace(" ", "") + "/S"
              : runningInView
                ? "正在请求中..."
                : "0KB/S"
          }}</span>
        </div>
        <button
          class="transfer-settings"
          @click="
            call('settings:open', { section: 'transfer' }).catch((e) =>
              message.error(e.message),
            )
          "
        >
          <img :src="transferSettingsIcon" width="14" height="14" alt="" />
          <span>传输设置</span>
        </button>
      </div>
      <div class="transfer-toolbar">
        <a-dropdown
          v-if="kind === 'upload'"
          :trigger="['click']"
          :disabled="!store.user"
        >
          <a-button type="primary" :disabled="!store.user"
            ><Icon name="upload" :size="16" />上传</a-button
          >
          <template #overlay
            ><a-menu
              ><a-menu-item @click="upload(false)">上传文件</a-menu-item
              ><a-menu-item @click="upload(true)"
                >上传文件夹</a-menu-item
              ></a-menu
            ></template
          >
        </a-dropdown>
        <template v-if="!completed">
          <a-button
            :disabled="!pauseAvailable || batchBusy || busy.size > 0"
            @click="batch('pause')"
            ><Icon name="pause" :size="16" />{{
              selected.size ? "暂停" : "全部暂停"
            }}</a-button
          >
          <a-button
            :disabled="!resumeAvailable || batchBusy || busy.size > 0"
            @click="batch('resume')"
            ><Icon name="play" :size="16" />{{
              selected.size ? "开始" : "全部开始"
            }}</a-button
          >
        </template>
        <a-button
          data-action="remove-all"
          :disabled="!tasks.length || batchBusy || busy.size > 0"
          @click="removeAll()"
          ><Icon name="trash" :size="16" />{{
            completed
              ? selected.size
                ? "清除记录"
                : "清空全部"
              : selected.size
                ? "删除"
                : "全部删除"
          }}</a-button
        >
      </div>
      <div v-if="inside" class="transfer-breadcrumb">
        <button @click="inside = undefined">全部文件</button> /
        {{ inside.remote_path.split("/").pop() }}
      </div>
      <div v-if="!tasks.length" class="empty-state">
        <EmptyIllustration :kind="kind" />
        <p v-if="kind === 'upload'" class="transfer-empty-caption">
          点击
          <button type="button" :disabled="!store.user" @click="upload(false)">
            上传文件
          </button>
          或 将文件拖拽至此上传
        </p>
        <p v-else class="transfer-empty-caption">
          {{ completed ? "暂无传输完成的文件" : "暂无正在下载的文件" }}
        </p>
      </div>
      <div
        v-else
        ref="listElement"
        class="task-list"
        @scroll="scrollTop = ($event.target as HTMLElement).scrollTop"
        :class="{
          'active-task-list': !completed,
          'completed-task-list': completed,
        }"
      >
        <div class="task-table-header">
          <div class="task-name-heading">
            <a-checkbox
              :checked="allSelected"
              :indeterminate="selected.size > 0 && !allSelected"
              aria-label="全选传输任务"
              @change="selectAll"
            /><span>文件名</span
            ><span class="task-loaded">已全部加载，共{{ tasks.length }}个</span>
          </div>
          <span v-if="completed">{{
            kind === "upload" ? "云端上传位置" : "本地下载位置"
          }}</span>
          <span>大小</span><span v-if="!completed">状态</span>
          <button
            v-if="completed"
            class="task-time-heading"
            @click="descending = !descending"
          >
            完成时间
            <img
              class="task-sort-arrow"
              :class="{ ascending: !descending }"
              :src="headerSortActive"
              alt=""
            />
          </button>
        </div>
        <div
          v-if="virtual"
          aria-hidden="true"
          :style="{ height: startRow * 60 + 'px' }"
        />
        <TransferRow
          v-for="t in visibleTasks"
          :key="key(t)"
          :task="t"
          :task-key="key(t)"
          :selected="selected.has(key(t))"
          :busy="busy.has(key(t))"
          :batch-busy="batchBusy"
          :any-busy="busy.size > 0"
          :completed="completed"
          @enter="inside = $event.group"
          @select="selectTask"
          @action="action"
          @open-directory="openDirectory"
          @open-file="openFile"
          @remove="removeAll"
        />
        <div
          v-if="virtual"
          aria-hidden="true"
          :style="{
            height:
              Math.max(0, tasks.length - startRow - visibleTasks.length) * 60 +
              'px',
          }"
        />
      </div>
    </section>
  </div>
</template>
