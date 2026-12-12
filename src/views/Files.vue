<script setup lang="ts">
import { useRowSelection } from "../composables/useRowSelection";
import { ref, computed, watch } from "vue";
import { storeToRefs } from "pinia";
import { message } from "ant-design-vue";
import { entryType } from "../utils/fileType";
import { useDisk } from "../store";
import { call } from "../api";
import type { FileEntry } from "../types";
import Icon from "../components/Icon.vue";
import EmptyIllustration from "../components/EmptyIllustration.vue";
import FileContextMenu from "../components/FileContextMenu.vue";
import FileBreadcrumb from "../components/FileBreadcrumb.vue";
import FileDeleteDialog from "../components/FileDeleteDialog.vue";
import FileToolbar from "../components/FileToolbar.vue";
import loadingRing from "../assets/official/controls/file-loading.png";
import FileGridView from "../components/FileGridView.vue";
import FileListView from "../components/FileListView.vue";
import NewFolderDraft from "../components/NewFolderDraft.vue";
import ShareDialog from "../components/ShareDialog.vue";
import FileActionDialog from "../components/FileActionDialog.vue";
import FileRenameInput from "../components/FileRenameInput.vue";
import FileTopNav, { type FileNavKey } from "../components/FileTopNav.vue";
import FileSharesView from "../components/FileSharesView.vue";
import FileTransferSyncView from "../components/FileTransferSyncView.vue";
import FileRecycleView from "../components/FileRecycleView.vue";
import { useFileColumns } from "../composables/useFileColumns";

const {
  table: fileTable,
  widths: columnWidths,
  resizing: resizingColumn,
  minimums: columnMinimums,
  tableStyle,
  start: startColumnResize,
  stop: stopColumnResize,
  keyboard: resizeColumnWithKeyboard,
} = useFileColumns();

const store = useDisk(),
  files = ref<FileEntry[]>([]),
  loading = ref(false),
  refreshing = ref(false),
  error = ref(""),
  page = ref(1),
  hasMore = ref(false),
  grid = ref(false),
  sort = ref("name"),
  desc = ref(false);

const { selected, selectedSet, chosen, allChecked, toggle, toggleAll } =
  useRowSelection(files, file => file.fs_id);

const NAV_STORAGE_KEY = "desktop:file-nav-tabs";
const DEFAULT_VISIBLE_TABS: Exclude<FileNavKey, "all">[] = [
  "shares",
  "transfer-sync",
  "recycle",
];

function loadVisibleTabs(): Exclude<FileNavKey, "all">[] {
  try {
    const parsed = JSON.parse(localStorage.getItem(NAV_STORAGE_KEY) || "null");
    if (Array.isArray(parsed)) {
      return DEFAULT_VISIBLE_TABS.filter(key =>
        key === "recycle" || parsed.includes(key),
      );
    }
  } catch {}
  return [...DEFAULT_VISIBLE_TABS];
}

const activeTab = ref<FileNavKey>("all");
const visibleTabs = ref<Exclude<FileNavKey, "all">[]>(loadVisibleTabs());

function selectNavTab(key: FileNavKey) {
  folderDraft.value = null;
  renaming.value = null;
  if (activeTab.value === key) return;
  activeTab.value = key;
  closeContext();
  selected.value = [];
  if (key !== "all") {
    ++request;
    return;
  }
  const clearingSearch = !!store.appliedSearch;
  if (clearingSearch) store.search = store.appliedSearch = "";
  files.value = [];
  hasMore.value = false;
  if (!clearingSearch) void load();
}

function toggleNavTab(key: Exclude<FileNavKey, "all">) {
  if (key === "recycle") return;
  const exists = visibleTabs.value.includes(key);
  visibleTabs.value = exists
    ? visibleTabs.value.filter((k) => k !== key)
    : [...visibleTabs.value, key];
  try {
    localStorage.setItem(NAV_STORAGE_KEY, JSON.stringify(visibleTabs.value));
  } catch {}
  if (exists && activeTab.value === key) {
    selectNavTab("all");
  }
}

const folderDraft = ref<{dir: string; busy: boolean} | null>(null);
const dialog = ref<{mode: "move" | "copy" | "details" | "download"; files: FileEntry[]} | null>(null);
const renaming = ref<FileEntry | null>(null),
  saving = ref(false),
  dragging = ref(false);
let request = 0;
const pendingSort = ref<{ key: string; descending: boolean } | null>(null);
const byName = new Intl.Collator("zh-CN", { numeric: true, sensitivity: "base" });
let menuGeneration = 0;

const context = ref<{
  x: number;
  y: number;
  kind: "blank" | "context" | "more";
  key: number;
} | null>(null);
let contextOrigin: HTMLElement | null = null;

function closeContext() {
  context.value = null;
  if (document.activeElement?.closest(".file-context-menu"))
    contextOrigin?.focus({ preventScroll: true });
}

function showContext(event: MouseEvent, file?: FileEntry) {
  if (!store.user) return;
  if (file && !selectedSet.value.has(file.fs_id))
    selected.value = [file.fs_id];
  if (!file) selected.value = [];
  placeMenu(event, file ? "context" : "blank");
}

function showMore(event: MouseEvent, file?: FileEntry) {
  if (!store.user) return;
  if (file) selected.value = [file.fs_id];
  if (selected.value.length) placeMenu(event, "more");
}

function placeMenu(event: MouseEvent, kind: "blank" | "context" | "more") {
  contextOrigin = event.currentTarget as HTMLElement;
  const rect = contextOrigin.getBoundingClientRect();
  context.value = {
    x: kind === "more" ? rect.left : event.clientX || rect.left + 24,
    y: kind === "more" ? rect.bottom + 4 : event.clientY || rect.top + 24,
    kind,
    key: ++menuGeneration,
  };
}

function beginRename(file: FileEntry) {
  selected.value = [file.fs_id];
  renaming.value = file;
}

function rowAction(file: FileEntry, action: () => unknown) {
  selected.value = [file.fs_id];
  action();
}

function beginBatchShare() {
  if (store.batchPaths.length) return message.info("请先关闭右下角的批量分享任务");
  if (chosen.value.length > 500) return message.warning("一次最多创建500个分享链接");
  store.batchPaths = chosen.value.map(f => f.path);
}
function showDialog(mode: "move" | "copy" | "details" | "download") {
  if (chosen.value.length) dialog.value = {mode, files: [...chosen.value]};
}
function closeDialog() {
  if (dialog.value?.mode === "details") selected.value = [];
  dialog.value = null;
}
function download() { showDialog("download"); }
const menuItems = computed(() => {
  const anchor = context.value;
  if (anchor?.kind === "blank") return [
    { label: "上传文件", action: () => upload(false) },
    { label: "上传文件夹", action: () => upload(true) },
    ...(!appliedSearch.value ? [{ label: "新建文件夹", action: beginFolder }] : []),
    { label: "刷新", action: () => load(), divider: true },
    ...(!appliedSearch.value ? [{ label: "排序", children: [
      ...([["name", "名称"], ["size", "大小"], ["type", "类型"], ["time", "修改时间"]] as const).map(([key, label]) => ({ label, action: () => selectSort(key), checked: sort.value === key })),
      { label: "升序", divider: true, checked: !desc.value, action: () => selectSort(sort.value, false) },
      { label: "降序", checked: desc.value, action: () => selectSort(sort.value, true) },
    ] }] : []),
  ];
  const move = { label: "移动到", action: () => showDialog("move") };
  const copy = { label: "复制到", action: () => showDialog("copy") };
  const rename = chosen.value.length === 1 && !appliedSearch.value
    ? [{ label: "重命名", action: () => beginRename(chosen.value[0]!) }] : [];
  const remove = { label: "删除", action: deleteSelected };
  const info = { label: "详细信息", action: () => showDialog("details") };
  const share = { label: "分享", action: beginShare };
  const batch = chosen.value.length > 1 ? [{ label: "批量分享", action: beginBatchShare }] : [];
  const save = { label: "下载", action: download };
  if (anchor?.kind === "more") return [
    move, copy, ...rename, remove,
    ...(!appliedSearch.value ? [{ label: "新建文件夹", action: beginFolder }] : []),
    info, share, ...batch, save,
  ];
  return [
    ...(chosen.value.length === 1 && chosen.value[0]?.isdir
      ? [{ label: "打开", action: () => open(chosen.value[0]!) }] : []),
    save, share, ...batch, { ...remove, divider: true }, ...rename, move, copy, info,
  ];
});

const { appliedSearch } = storeToRefs(store);
const selectedFileSize = computed(() => {
  if (!chosen.value.length || chosen.value.length !== selected.value.length) return;
  let total = 0;
  for (const file of chosen.value) {
    if (file.isdir !== 0 || !Number.isFinite(file.size) || file.size < 0) return;
    total += file.size;
  }
  return total;
});
const crumbs = computed(() => [
  { name: "全部文件", path: "/" },
  ...store.directory
    .split("/")
    .filter(Boolean)
    .map((name, i, parts) => ({
      name,
      path: "/" + parts.slice(0, i + 1).join("/"),
    })),
]);

function sortType(list: FileEntry[], descending: boolean) {
  return list.sort((a,b) => b.isdir - a.isdir || (descending ? -1 : 1) *
    ((!a.isdir && byName.compare(entryType(a), entryType(b))) || byName.compare(a.server_filename,b.server_filename)));
}

function listPage(dir: string, page: number, order: string, desc: boolean) {
  return call("files:list", { dir, page, order, desc });
}

// The core has no type order. Read all pages before sorting by the displayed type.
async function listByType(dir: string, descending: boolean, id: number) {
  const entries: FileEntry[] = [];
  for (let n = 1; id === request; n++) {
    const data = await listPage(dir,n,"name",false);
    entries.push(...data.list);
    if (!data.has_more || !data.list.length) break;
  }
  return { list: sortType(entries, descending), has_more: false };
}

async function load(reset = true) {
  closeContext();
  folderDraft.value = null;
  const id = ++request;
  pendingSort.value = null;
  if (!store.user) {
    files.value = [];
    selected.value = [];
    error.value = "";
    refreshing.value = loading.value = false;
    return;
  }
  refreshing.value = reset;
  loading.value = true;
  error.value = "";
  if (reset) {
    renaming.value = null;
    page.value = 1;
    selected.value = [];
  }
  const nextPage = reset ? 1 : page.value + 1;
  try {
    const data = appliedSearch.value
      ? await call("files:search", {
          key: appliedSearch.value,
          page: nextPage,
        })
      : sort.value === "type" ? await listByType(store.directory, desc.value, id)
      : await listPage(store.directory, nextPage, sort.value, desc.value);
    if (id !== request) return;
    page.value = nextPage;
    files.value = reset ? data.list : [...files.value, ...data.list];
    hasMore.value = data.has_more;
  } catch (e) {
    if (id === request) error.value = (e as Error).message;
  } finally {
    if (id === request) refreshing.value = loading.value = false;
  }
}

function navigate(dir: string) {
  activeTab.value = "all";
  store.navigateDirectory(dir);
}

const sharePaths = ref<string[]>([]);
function beginShare() {
  if (!chosen.value.length) return;
  if (chosen.value.length > 100) return message.warning("请选择 1 至 100 个文件或文件夹");
  sharePaths.value = chosen.value.map(f => f.path);
}

function open(f: FileEntry) {
  if (f.isdir) navigate(f.path);
  else {
    selected.value = [f.fs_id];
    message.info("首版暂不提供在线预览，可下载后打开");
  }
}

function beginFolder() {
  if (folderDraft.value || appliedSearch.value || !store.user) return;
  selected.value = [];
  folderDraft.value = { dir: store.directory, busy: false };
}
function cancelFolder() {
  if (!folderDraft.value?.busy) folderDraft.value = null;
}
async function createFolder(name: string) {
  const draft = folderDraft.value;
  if (!draft || draft.busy) return;
  if (!name) { message.warning("文件夹名称不能为空"); cancelFolder(); return; }
  draft.busy = true;
  try {
    const result = await call("files:mkdir", {dir: draft.dir, name});
    if (result?.kind === "failed") throw Error(result.message || "创建失败");
    if (folderDraft.value !== draft) return;
    folderDraft.value = null;
    message.success("创建成功");
    await load();
  } catch (e) { message.error((e as Error).message); }
  finally { draft.busy = false; }
}

async function rename(name: string) {
  const file = renaming.value;
  if (!file || saving.value) return;
  if (!name || name === file.server_filename) {
    renaming.value = null;
    return;
  }
  saving.value = true;
  try {
    const result = await call("files:rename", { path: file.path, id: file.fs_id, name });
    if (result?.kind === "failed") throw Error(result.message || "重命名失败");
    if (renaming.value === file) {
      renaming.value = null;
      await load();
    }
  } catch (e) { message.error((e as Error).message); }
  finally { saving.value = false; }
}

const deletePaths = ref<string[]>([]),
  deleting = ref(false);

function deleteSelected() {
  if (deletePaths.value.length || deleting.value) return;
  deletePaths.value = chosen.value.map((f) => f.path);
}

async function confirmDelete() {
  if (!deletePaths.value.length || deleting.value) return;
  deleting.value = true;
  try {
    const result = await call("files:delete", {
      paths: [...deletePaths.value],
    });
    deletePaths.value = [];
    if (result.failed_paths?.length)
      message.warning(`${result.failed_paths.length} 个项目未能删除`);
    else message.success("已移入回收站");
    await load();
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    deleting.value = false;
  }
}

async function upload(folder: boolean) {
  try {
    const result = await call("upload:choose", { dir: store.directory, folder });
    if (result?.length) message.success("已加入上传列表");
  } catch (e) {
    message.error((e as Error).message);
  }
}

async function drop(e: DragEvent) {
  dragging.value = false;
  if (!store.user) {
    store.loginOpen = true;
    return;
  }
  try {
    const paths = Array.from(e.dataTransfer?.files || [])
      .map((f) => window.desktop.filePath(f))
      .filter(Boolean);
    await call("upload:drop", { paths, dir: store.directory });
    message.success("已加入上传列表");
  } catch (e) {
    message.error((e as Error).message);
  }
}

function sortBy(key: string) {
  const current = pendingSort.value ?? { key: sort.value, descending: desc.value };
  void selectSort(key, current.key === key ? !current.descending : false);
}

async function selectSort(key: string, descending = desc.value) {
  if (appliedSearch.value || loading.value || !store.user) return;
  if (pendingSort.value?.key === key && pendingSort.value.descending === descending) return;
  if (key === sort.value && descending === desc.value) {
    if (pendingSort.value) { ++request; pendingSort.value = null; }
    return;
  }
  closeContext();
  if (!hasMore.value) {
    const direction = descending ? -1 : 1;
    files.value = key === "type" ? sortType([...files.value], descending) : [...files.value].sort((a, b) => {
      if (a.isdir !== b.isdir) return b.isdir - a.isdir;
      const diff = key === "size" ? a.size - b.size : key === "time" ? a.server_mtime - b.server_mtime : 0;
      return direction * (diff || byName.compare(a.server_filename, b.server_filename));
    });
    sort.value = key;
    desc.value = descending;
    return;
  }
  // A partial directory needs the server's global order. Keep the current rows
  // visible until the replacement pages are ready, including on failure.
  const id = ++request;
  pendingSort.value = { key, descending };
  try {
    const next: FileEntry[] = [];
    for (let n = 1; n <= page.value; n++) {
      const data = key === "type" ? await listByType(store.directory, descending, id)
        : await listPage(store.directory,n,key,descending);
      if (id !== request) return;
      next.push(...data.list);
      if (!data.has_more || n === page.value) {
        files.value = next;
        page.value = n;
        hasMore.value = data.has_more;
        const visible = new Set(next.map(f => f.fs_id));
        selected.value = selected.value.filter(id => visible.has(id));
        sort.value = key;
        desc.value = descending;
        break;
      }
    }
  } catch (e) {
    if (id === request) message.error((e as Error).message);
  } finally {
    if (id === request) pendingSort.value = null;
  }
}

watch(
  [() => store.directory, () => store.appliedSearch, () => store.refreshTick],
  () => {
    activeTab.value = "all";
    closeContext();
    load();
  },
);
watch(grid, () => {
  stopColumnResize();
  closeContext();
});
watch(
  () => store.user,
  () => { dialog.value = null; load(); },
  { immediate: true },
);
watch(() => store.user?.uid, () => { sharePaths.value = []; });
const shareRevision = ref(0);
watch(() => store.showShares, show => {
  if (!show) return;
  store.showShares = false;
  if (!visibleTabs.value.includes("shares")) visibleTabs.value.unshift("shares");
  selectNavTab("shares");
  shareRevision.value++;
}, { immediate: true });
</script>
<template>
  <div class="files-page">
    <section
      class="file-area"
      @dragover.prevent="dragging = true"
      @dragleave.self="dragging = false"
      @drop.prevent="drop"
    >
      <FileTopNav
        :active-tab="activeTab"
        :visible-tabs="visibleTabs"
        @select="selectNavTab"
        @toggle-tab="toggleNavTab"
      />
      <template v-if="!store.user">
        <div class="empty-state">
          <EmptyIllustration />
          <h3>登录，查看你的网盘文件</h3>
          <p>在这里管理文件，随时上传与下载</p>
          <a-button
            type="primary"
            :disabled="store.backend.state !== 'ready'"
            @click="store.loginOpen = true"
            >登录百度账号</a-button
          >
          <p v-if="store.backend.error" class="error-text">
            {{ store.backend.error }}
          </p>
        </div>
      </template>
      <FileSharesView
        v-else-if="activeTab === 'shares'" :key="shareRevision"
        :logged-in="!!store.user"
      />
      <FileTransferSyncView
        v-else-if="activeTab === 'transfer-sync'"
        :logged-in="!!store.user"
      />
      <FileRecycleView
        v-else-if="activeTab === 'recycle'"
        :logged-in="!!store.user"
      />
      <template v-else>
        <FileToolbar
          :logged-in="!!store.user"
          :loading="loading"
          :applied-search="appliedSearch"
          :selected-count="selected.length"
          :selected-file-size="selectedFileSize"
          :sort="sort"
          :desc="desc"
          :grid="grid"
          @upload="upload"
          @mkdir="beginFolder()"
          @share="beginShare"
          @more="showMore"
          @download="download"
          @batch-share="beginBatchShare"
          @delete="deleteSelected"
          @select-sort="selectSort"
          @update:grid="grid = $event"
          @refresh="load()"
        />
        <FileBreadcrumb
          v-if="store.directory !== '/' || appliedSearch"
          :items="crumbs"
          :search="appliedSearch"
          @navigate="navigate"
        />
        <div v-if="error" class="inline-error">
          {{ error
          }}<a-button
            v-if="/errno\s*=\s*-6(?!\d)/i.test(error)"
            type="link"
            @click="store.loginOpen = true"
            >重新登录</a-button
          ><a-button type="link" @click="load()">重试</a-button>
        </div>
        <div
          class="file-list-viewport"
          @contextmenu.prevent="showContext($event)"
        >
          <div class="file-spin" :class="{ 'file-refreshing': refreshing }">
            <div
              v-if="!folderDraft && !files.length && !loading && !error"
              class="empty-state"
            >
              <EmptyIllustration />
              <h3>
                {{ appliedSearch ? "没有找到相关文件" : "这里还没有文件" }}
              </h3>
              <p>点击上传，或将文件拖到这里</p>
            </div>
            <FileGridView
              :renaming="renaming?.fs_id"
              v-else-if="grid"
              :refreshing="refreshing"
              :files="files"
              :selected="selectedSet"
              :all-checked="allChecked"
              :has-more="hasMore"
              @toggle-all="toggleAll"
              @clear-selection="selected = []"
              @toggle="toggle"
              @open="open"
              @contextmenu="showContext"
            >
              <template v-if="folderDraft" #draft>
                <NewFolderDraft grid :busy="folderDraft.busy" @submit="createFolder" @cancel="cancelFolder" />
              </template>
              <template v-if="renaming" #rename>
                <FileRenameInput :file="renaming" :busy="saving" @save="rename" @cancel="renaming = null" />
              </template>
            </FileGridView>
            <FileListView
              :renaming="renaming?.fs_id"
              v-else
              :refreshing="refreshing"
              :files="files"
              :selected="selectedSet"
              :all-checked="allChecked"
              :has-more="hasMore"
              :logged-in="!!store.user"
              :applied-search="appliedSearch"
              :sort="sort"
              :desc="desc"
              :column-widths="columnWidths"
              :resizing-column="resizingColumn"
              :column-minimums="columnMinimums"
              :table-style="tableStyle"
              :set-table-element="(el) => (fileTable = el)"
              @toggle-all="toggleAll"
              @toggle="toggle"
              @open="open"
              @sort-by="sortBy"
              @more="showMore"
              @share-row="rowAction($event, beginShare)"
              @download-row="rowAction($event, download)"
              @delete-row="rowAction($event, deleteSelected)"
              @rename-row="beginRename"
              @contextmenu="showContext"
              @start-column-resize="startColumnResize"
              @resize-column-with-keyboard="resizeColumnWithKeyboard"
            >
              <template v-if="folderDraft" #draft>
                <NewFolderDraft :busy="folderDraft.busy" @submit="createFolder" @cancel="cancelFolder" />
              </template>
              <template v-if="renaming" #rename>
                <FileRenameInput :file="renaming" :busy="saving" @save="rename" @cancel="renaming = null" />
              </template>
            </FileListView>
            <div v-if="refreshing" class="file-loading" role="status">
              <img :src="loadingRing" width="30" height="30" alt="" />
              文件加载中...
            </div>
            <div v-else-if="hasMore" class="load-more">
              <a-button
                :loading="loading"
                :disabled="!!pendingSort"
                @click="load(false)"
                >加载更多</a-button
              >
            </div>
          </div>
        </div>
      </template>
      <div v-if="dragging" class="drop-overlay">
        <Icon name="upload" :size="52" />
        <h2>松开即可上传</h2>
        <p>上传至 {{ store.directory }}</p>
      </div>
    </section>
    <FileContextMenu
      v-if="context"
      :key="context.key"
      :x="context.x"
      :y="context.y"
      :items="menuItems"
      @close="closeContext"
    />
    <ShareDialog v-if="sharePaths.length" :paths="sharePaths" @close="sharePaths = []" />
    <FileActionDialog v-if="dialog" v-bind="dialog" @close="closeDialog" @refresh="load()" />
    <FileDeleteDialog
      :open="deletePaths.length > 0"
      :busy="deleting"
      @confirm="confirmDelete"
      @cancel="!deleting && (deletePaths = [])"
    />

  </div>
</template>
