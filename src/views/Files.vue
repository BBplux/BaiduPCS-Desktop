<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { storeToRefs } from "pinia";
import { message } from "ant-design-vue";
import { useDisk } from "../store";
import { bytes, call } from "../api";
import type { FileEntry } from "../types";
import Icon from "../components/Icon.vue";
import EmptyIllustration from "../components/EmptyIllustration.vue";
import FileContextMenu from "../components/FileContextMenu.vue";
import FileBreadcrumb from "../components/FileBreadcrumb.vue";
import FileDeleteDialog from "../components/FileDeleteDialog.vue";
import BatchShareDialog from "../components/BatchShareDialog.vue";
import FileToolbar from "../components/FileToolbar.vue";
import FileGridView from "../components/FileGridView.vue";
import FileListView from "../components/FileListView.vue";
import NewFolderDraft from "../components/NewFolderDraft.vue";
import FileEditModal from "../components/FileEditModal.vue";
import FileTopNav, { type FileNavKey } from "../components/FileTopNav.vue";
import FileSharesView from "../components/FileSharesView.vue";
import FileTransferSyncView from "../components/FileTransferSyncView.vue";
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
  selected = ref<number[]>([]),
  loading = ref(false),
  error = ref(""),
  page = ref(1),
  hasMore = ref(false),
  grid = ref(false),
  category = ref(0),
  sort = ref("name"),
  desc = ref(false);

const NAV_STORAGE_KEY = "desktop:file-nav-tabs";
const DEFAULT_VISIBLE_TABS: Exclude<FileNavKey, "all">[] = [
  "shares",
  "transfer-sync",
  "recycle",
];
const ALL_OPTIONAL_TABS: Exclude<FileNavKey, "all">[] = [
  "cat:4",
  "cat:3",
  "cat:1",
  "cat:2",
  "cat:5",
  "cat:6",
  "hidden",
  "shares",
  "transfer-sync",
  "recycle",
];

function loadVisibleTabs(): Exclude<FileNavKey, "all">[] {
  try {
    const parsed = JSON.parse(localStorage.getItem(NAV_STORAGE_KEY) || "null");
    if (Array.isArray(parsed)) {
      return parsed.filter((k): k is Exclude<FileNavKey, "all"> =>
        ALL_OPTIONAL_TABS.includes(k),
      );
    }
  } catch {}
  return [...DEFAULT_VISIBLE_TABS];
}

const activeTab = ref<FileNavKey>("all");
const visibleTabs = ref<Exclude<FileNavKey, "all">[]>(loadVisibleTabs());
const isFileTab = computed(
  () => activeTab.value === "all" || activeTab.value.startsWith("cat:"),
);

function selectNavTab(key: FileNavKey) {
  folderDraft.value = null;
  activeTab.value = key;
  closeContext();
  selected.value = [];
  if (key === "all") {
    category.value = 0;
  } else if (key.startsWith("cat:")) {
    category.value = Number(key.slice(4)) || 0;
  }
}

function toggleNavTab(key: Exclude<FileNavKey, "all">) {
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
const edit = ref<"rename" | "move" | null>(null),
  input = ref(""),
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
  if (file && !selected.value.includes(file.fs_id))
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

function rowAction(file: FileEntry, action: () => unknown) {
  selected.value = [file.fs_id];
  action();
}

const batchPaths = ref<string[]>([]);
const details = ref<FileEntry[]>([]);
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
  const move = { label: "移动到", action: () => beginEdit("move") };
  const rename = chosen.value.length === 1 && !appliedSearch.value
    ? [{ label: "重命名", action: () => beginEdit("rename") }] : [];
  const remove = { label: "删除", action: deleteSelected };
  const info = { label: "详细信息", action: () => { details.value = [...chosen.value]; } };
  const share = { label: "分享", action: beginShare };
  const save = { label: "下载", action: download };
  if (context.value?.kind === "more") return [move, ...rename, remove, info, share, save];
  return [
    ...(chosen.value.length === 1 && chosen.value[0]?.isdir
      ? [{ label: "打开", action: () => open(chosen.value[0]!) }] : []),
    save, share, { ...remove, divider: true }, ...rename, move, info,
  ];
});

const { appliedSearch } = storeToRefs(store);
const categories = [
  { id: 0, name: "全部文件", icon: "folder" },
  { id: 1, name: "视频", icon: "video" },
  { id: 3, name: "图片", icon: "image" },
  { id: 4, name: "文档", icon: "files" },
  { id: 2, name: "音乐", icon: "music" },
  { id: 5, name: "压缩包", icon: "zip" },
  { id: 6, name: "其他", icon: "more" },
];

const shown = computed(() =>
  category.value === 0
    ? files.value
    : files.value.filter((f) => f.category === category.value && !f.isdir),
);
const chosen = computed(() =>
  files.value.filter((f) => selected.value.includes(f.fs_id)),
);
const allChecked = computed(
  () =>
    shown.value.length > 0 &&
    shown.value.every((f) => selected.value.includes(f.fs_id)),
);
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
  const type = (f: FileEntry) => categories.find(c => c.id === f.category && c.id !== 0)?.name || "文件";
  return list.sort((a,b) => b.isdir - a.isdir || (descending ? -1 : 1) *
    ((!a.isdir && byName.compare(type(a), type(b))) || byName.compare(a.server_filename,b.server_filename)));
}

// The core has no type order. Read all pages before sorting by the displayed type.
async function listByType(dir: string, descending: boolean, id: number) {
  const entries: FileEntry[] = [];
  for (let n = 1; id === request; n++) {
    const data = await call("files:list", { dir, page: n, order: "name", desc: false });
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
    loading.value = false;
    return;
  }
  loading.value = true;
  error.value = "";
  if (reset) {
    page.value = 1;
    selected.value = [];
  }
  try {
    const data = appliedSearch.value
      ? await call("files:search", {
          key: appliedSearch.value,
          page: page.value,
        })
      : sort.value === "type" ? await listByType(store.directory, desc.value, id)
      : await call("files:list", {
          dir: store.directory,
          page: page.value,
          order: sort.value,
          desc: desc.value,
        });
    if (id !== request) return;
    files.value = reset ? data.list : [...files.value, ...data.list];
    hasMore.value = data.has_more;
  } catch (e) {
    if (id === request) error.value = (e as Error).message;
  } finally {
    if (id === request) loading.value = false;
  }
}

function toggle(f: FileEntry) {
  selected.value = selected.value.includes(f.fs_id)
    ? selected.value.filter((id) => id !== f.fs_id)
    : [...selected.value, f.fs_id];
}

function toggleAll() {
  selected.value = allChecked.value ? [] : shown.value.map((f) => f.fs_id);
}

function navigate(dir: string) {
  activeTab.value = "all";
  category.value = 0;
  store.navigateDirectory(dir);
}

async function beginShare() {
  if (!chosen.value.length) return;
  try { await call("share-window:open", { paths: chosen.value.map(f => f.path), foldersOnly: chosen.value.every(f => !!f.isdir) }); }
  catch (error) { message.error((error as Error).message); }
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

function beginEdit(type: "rename" | "move") {
  edit.value = type;
  input.value =
    type === "rename"
      ? chosen.value[0]?.server_filename || ""
      : type === "move"
        ? "/"
        : "";
}

async function saveEdit() {
  saving.value = true;
  try {
    let result;
    if (edit.value === "rename") {
      const target = chosen.value[0];
      if (!target) return;
      result = await call("files:rename", {
        path: target.path,
        id: target.fs_id,
        name: input.value,
      });
    }
    if (edit.value === "move")
      result = await call("files:move", {
        items: chosen.value.map((f) => ({
          path: f.path,
          name: f.server_filename,
        })),
        dest: input.value,
      });
    if (result?.kind === "failed")
      throw new Error(result.message || "操作未完成");
    edit.value = null;
    message.success("操作成功");
    await load();
  } catch (e) {
    message.error((e as Error).message);
  } finally {
    saving.value = false;
  }
}

async function download() {
  try {
    const result = await call("download", {
      items: chosen.value.map((f) => ({
        fs_id: f.fs_id,
        path: f.path,
        name: f.server_filename,
        is_dir: !!f.isdir,
        size: f.size,
      })),
    });
    if (result.failed?.length)
      message.warning(`${result.failed.length} 项未能加入下载，请重试`);
    else message.success("已加入下载列表");
    await store.refreshTasks();
  } catch (e) {
    message.error((e as Error).message);
  }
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
        : await call("files:list", { dir: store.directory, page: n, order: key, desc: descending });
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
  () => [store.directory, store.appliedSearch, store.refreshTick],
  () => {
    activeTab.value = "all";
    category.value = 0;
    load();
  },
);
watch(category, () => {
  closeContext();
  selected.value = [];
});
watch(grid, () => {
  stopColumnResize();
  closeContext();
});
watch(
  () => store.user,
  () => load(),
  { immediate: true },
);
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
        v-else-if="activeTab === 'shares'"
        :logged-in="!!store.user"
      />
      <FileTransferSyncView
        v-else-if="activeTab === 'transfer-sync'"
        :logged-in="!!store.user"
      />
      <div
        v-else-if="activeTab === 'hidden' || activeTab === 'recycle'"
        class="empty-state feature-placeholder"
      >
        <EmptyIllustration />
        <h3>{{ activeTab === "hidden" ? "隐藏空间" : "回收站" }}暂未接入</h3>
        <p>
          当前 BaiduPCS-Rust
          内核暂未提供{{
            activeTab === "hidden" ? "隐藏空间" : "回收站列表与还原"
          }}接口，待上游内核支持后接入。
        </p>
        <a-button @click="selectNavTab('all')">返回全部文件</a-button>
      </div>
      <template v-else-if="isFileTab">
        <FileToolbar
          :logged-in="!!store.user"
          :loading="loading"
          :applied-search="appliedSearch"
          :selected-count="selected.length"
          :single-file-selected="chosen.length === 1 && chosen[0]?.isdir === 0"
          :sort="sort"
          :desc="desc"
          :grid="grid"
          @upload="upload"
          @mkdir="beginFolder()"
          @share="beginShare"
          @more="showMore"
          @download="download"
          @batch-share="batchPaths = chosen.map(f => f.path)"
          @move="beginEdit('move')"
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
          <a-spin :spinning="loading" class="file-spin"
            ><div
              v-if="!folderDraft && !shown.length && !loading && !error"
              class="empty-state"
            >
              <EmptyIllustration />
              <h3>
                {{ appliedSearch ? "没有找到相关文件" : "这里还没有文件" }}
              </h3>
              <p>
                {{
                  category
                    ? "当前已加载文件中没有此类型，可继续加载更多文件"
                    : "点击上传，或将文件拖到这里"
                }}
              </p>
            </div>
            <FileGridView
              v-else-if="grid"
              :files="shown"
              :selected="selected"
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
            </FileGridView>
            <FileListView
              v-else
              :files="shown"
              :selected="selected"
              :all-checked="allChecked"
              :has-more="hasMore"
              :logged-in="!!store.user"
              :applied-search="appliedSearch"
              :sort="sort"
              :desc="desc"
              :categories="categories"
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
              @contextmenu="showContext"
              @start-column-resize="startColumnResize"
              @resize-column-with-keyboard="resizeColumnWithKeyboard"
            >
              <template v-if="folderDraft" #draft>
                <NewFolderDraft :busy="folderDraft.busy" @submit="createFolder" @cancel="cancelFolder" />
              </template>
            </FileListView>
            <div v-if="hasMore" class="load-more">
              <a-button
                :loading="loading"
                :disabled="!!pendingSort"
                @click="
                  page++;
                  load(false);
                "
                >加载更多</a-button
              >
            </div>
          </a-spin>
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
    <a-modal :open="details.length > 0" title="详细信息" :footer="null" @cancel="details = []">
      <template v-if="details.length === 1 && details[0]">
        <p>名称：{{ details[0].server_filename }}</p>
        <p style="overflow-wrap: anywhere">网盘路径：{{ details[0].path }}</p>
        <p>类型：{{ details[0].isdir ? '文件夹' : '文件' }}</p>
        <p v-if="!details[0].isdir">大小：{{ bytes(details[0].size) }}</p>
        <p v-if="details[0].server_mtime">修改时间：{{ new Date(details[0].server_mtime * 1000).toLocaleString() }}</p>
      </template>
      <p v-else>已选择 {{ details.filter(f => !f.isdir).length }} 个文件、{{ details.filter(f => f.isdir).length }} 个文件夹</p>
    </a-modal>
    <BatchShareDialog v-if="batchPaths.length" :paths="batchPaths" @close="batchPaths = []" />
    <FileEditModal
      :mode="edit"
      :value="input"
      :saving="saving"
      @update:value="input = $event"
      @save="saveEdit"
      @cancel="edit = null"
    />
    <FileDeleteDialog
      :open="deletePaths.length > 0"
      :busy="deleting"
      @confirm="confirmDelete"
      @cancel="!deleting && (deletePaths = [])"
    />

  </div>
</template>
